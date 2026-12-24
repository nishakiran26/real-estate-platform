package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/rera/property-platform/backend/internal/dto"
	"github.com/rera/property-platform/backend/internal/models"
	"github.com/rera/property-platform/backend/internal/repositories"
	"github.com/rera/property-platform/backend/internal/storage"
	"github.com/rera/property-platform/backend/pkg/logger"
)

// Changes to a live listing.
//
// When an owner or broker edits a listing that is already on the website, the
// website keeps showing the approved version. The edit is kept as a pending
// revision: the owner sees and keeps editing their changes, the administrators
// are told and see exactly which fields changed, and the changes replace the
// live listing only when an administrator approves them. Photos added in the
// meantime stay hidden from the public until then.

// How often the "changes waiting" notice may repeat while someone saves one
// step after another.
const revisionNoticeEvery = 30 * time.Minute

// Edit notes in the approval history start with these, so they can be found.
const (
	noteEditInReview = "Edited while waiting for review"
	noteChangesSent  = "Changes sent for review"
)

// SetReviewSupport wires the pending-changes queue. Without it, an edit to a
// live listing sends the whole listing back to review, as before.
func (s *PropertyService) SetReviewSupport(revisions repositories.RevisionRepository, users repositories.UserRepository, store storage.Storage) {
	s.revisions, s.users, s.store = revisions, users, store
}

func isLive(status models.PropertyStatus) bool {
	return status == models.PropertyStatusPublished || status == models.PropertyStatusApproved
}

// proposeChanges keeps an edit to a live listing as a pending revision.
func (s *PropertyService) proposeChanges(ctx context.Context, live *models.Property, clientID, userID uint, req dto.UpdatePropertyRequest) (*dto.PropertyResponse, error) {
	rev, err := s.revisions.Pending(ctx, live.ID)
	isNew := false
	if errors.Is(err, repositories.ErrNotFound) {
		rev = &models.PropertyRevision{PropertyID: live.ID, Status: models.RevisionPending, Payload: "{}", MediaIDs: "[]"}
		isNew = true
	} else if err != nil {
		return nil, Internal("load pending changes", err)
	}
	merged, err := mergePayload(rev.Payload, req)
	if err != nil {
		return nil, Internal("merge changes", err)
	}
	rev.Payload = merged
	// The changes are checked now, as a direct edit would be, so the owner
	// hears about a mistake while editing rather than when it is reviewed.
	changes, _, _, err := s.revisionChanges(ctx, live, rev)
	if err != nil {
		return nil, err
	}
	if len(changes) == 0 {
		// Nothing differs from the live listing (the edit was undone).
		if !isNew {
			rev.Status = models.RevisionWithdrawn
			rev.Remarks = "No differences left from the live listing"
			if err := s.revisions.Save(ctx, rev); err != nil {
				return nil, Internal("save pending changes", err)
			}
		}
		return s.GetForClient(ctx, live.ID, clientID)
	}
	rev.SubmittedByID = userID
	rev.Changes = encodeChanges(changes)
	if err := s.revisions.Save(ctx, rev); err != nil {
		return nil, Internal("save pending changes", err)
	}
	s.announceRevision(ctx, live, rev, userID, changes, isNew)
	return s.GetForClient(ctx, live.ID, clientID)
}

// AttachPhoto records a photo added to a live listing with its pending
// changes, so it is reviewed with them. It reports whether the photo must wait
// for approval.
func (s *PropertyService) AttachPhoto(ctx context.Context, p *models.Property, m *models.PropertyMedia, userID uint) {
	if s.revisions == nil || !m.PendingReview {
		return
	}
	if userID == 0 {
		if client, err := s.accounts.GetClient(ctx, p.ClientID); err == nil {
			userID = client.UserID
		}
	}
	p.Media = append(p.Media, *m)
	rev, err := s.revisions.Pending(ctx, p.ID)
	isNew := false
	if errors.Is(err, repositories.ErrNotFound) {
		rev = &models.PropertyRevision{PropertyID: p.ID, Status: models.RevisionPending, Payload: "{}", MediaIDs: "[]", SubmittedByID: userID}
		isNew = true
	} else if err != nil {
		logger.Log.Warn("could not load pending changes for a photo", "property_id", p.ID, "error", err)
		return
	}
	ids := decodeIDs(rev.MediaIDs)
	rev.MediaIDs = encodeIDs(append(ids, m.ID))
	changes, _, _, err := s.revisionChanges(ctx, p, rev)
	if err != nil {
		logger.Log.Warn("could not list pending changes", "property_id", p.ID, "error", err)
	}
	rev.Changes = encodeChanges(changes)
	if err := s.revisions.Save(ctx, rev); err != nil {
		logger.Log.Warn("could not save pending photo", "property_id", p.ID, "error", err)
		return
	}
	s.announceRevision(ctx, p, rev, userID, changes, isNew)
}

// NeedsPhotoReview says whether a photo the owner adds now must wait for
// approval: it does on a live listing, never for an administrator.
func (s *PropertyService) NeedsPhotoReview(p *models.Property, clientID uint) bool {
	return s.revisions != nil && clientID != 0 && isLive(p.PropertyStatus)
}

// revisionChanges applies the pending changes to a copy of the live listing
// and lists what differs. It returns the copy and what would be saved.
func (s *PropertyService) revisionChanges(ctx context.Context, live *models.Property, rev *models.PropertyRevision) ([]dto.FieldChange, *models.Property, repositories.PropertyWrite, error) {
	var req dto.UpdatePropertyRequest
	if err := json.Unmarshal([]byte(rev.Payload), &req); err != nil {
		return nil, nil, repositories.PropertyWrite{}, Internal("read pending changes", err)
	}
	copyOf, err := s.props.GetByID(ctx, live.ID)
	if err != nil {
		return nil, nil, repositories.PropertyWrite{}, Internal("load property", err)
	}
	names := s.amenityNames(ctx)
	before := snapshot(live, nil, names)
	w, err := s.applyUpdate(ctx, copyOf, req, false)
	if err != nil {
		return nil, nil, repositories.PropertyWrite{}, err
	}
	changes := diffSnapshots(before, snapshot(copyOf, &w, names))
	if photos := s.pendingPhotoNames(live, decodeIDs(rev.MediaIDs)); photos != "" {
		changes = append(changes, dto.FieldChange{Field: "New photos", From: "", To: photos})
	}
	return changes, copyOf, w, nil
}

func (s *PropertyService) pendingPhotoNames(p *models.Property, ids []uint) string {
	if len(ids) == 0 {
		return ""
	}
	want := map[uint]bool{}
	for _, id := range ids {
		want[id] = true
	}
	var names []string
	for _, m := range p.Media {
		if want[m.ID] && m.PendingReview {
			names = append(names, humaniseCode(string(m.MediaType)))
		}
	}
	if len(names) == 0 {
		return ""
	}
	return fmt.Sprintf("%d added: %s", len(names), strings.Join(names, ", "))
}

// previewForOwner is the owner's copy of a live listing with its pending
// changes applied, so the form shows what they last saved.
func (s *PropertyService) previewForOwner(ctx context.Context, p *models.Property) (*dto.PropertyResponse, bool) {
	if s.revisions == nil || !isLive(p.PropertyStatus) {
		return nil, false
	}
	rev, err := s.revisions.Pending(ctx, p.ID)
	if err != nil {
		return nil, false
	}
	changes, copyOf, w, err := s.revisionChanges(ctx, p, rev)
	if err != nil {
		logger.Log.Warn("could not preview pending changes", "property_id", p.ID, "error", err)
		return nil, false
	}
	withWrite(copyOf, w, s.amenityList(ctx))
	resp := ToPropertyResponse(copyOf)
	r := toRevisionResponse(rev, changes)
	resp.PendingRevision = &r
	return &resp, true
}

// withWrite puts the related records an edit would save onto p, for display.
func withWrite(p *models.Property, w repositories.PropertyWrite, amenities []models.Amenity) {
	if w.Configurations != nil {
		p.Configurations = w.Configurations
	}
	if w.Rental != nil {
		p.RentalDetails = w.Rental
	}
	if w.RERA != nil {
		status := p.RERADetails.VerificationStatus
		p.RERADetails = *w.RERA
		if p.RERADetails.VerificationStatus == "" {
			p.RERADetails.VerificationStatus = status
		}
	}
	if w.AmenityIDs != nil {
		want := map[uint]bool{}
		for _, id := range w.AmenityIDs {
			want[id] = true
		}
		p.Amenities = p.Amenities[:0:0]
		for _, a := range amenities {
			if want[a.ID] {
				p.Amenities = append(p.Amenities, a)
			}
		}
	}
}

// PendingRevision returns the changes waiting for approval on a listing, or
// nil when there are none.
func (s *PropertyService) PendingRevision(ctx context.Context, propertyID uint) (*dto.RevisionResponse, error) {
	if s.revisions == nil {
		return nil, nil
	}
	p, err := s.loadOwned(ctx, propertyID, 0)
	if err != nil {
		return nil, err
	}
	rev, err := s.revisions.Pending(ctx, propertyID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, Internal("load pending changes", err)
	}
	changes, _, _, err := s.revisionChanges(ctx, p, rev)
	if err != nil {
		// Changes that no longer apply (a locality was removed, say) are still
		// shown as they were recorded, so they can be rejected.
		changes = decodeChanges(rev.Changes)
	}
	r := toRevisionResponse(rev, changes)
	return &r, nil
}

// ListPendingRevisions is the administrator's queue of changes to live
// listings, oldest first.
func (s *PropertyService) ListPendingRevisions(ctx context.Context, page, perPage int) ([]dto.RevisionSummary, *dto.Meta, error) {
	page, perPage = normalizePage(page, perPage)
	if s.revisions == nil {
		return []dto.RevisionSummary{}, newMeta(page, perPage, 0), nil
	}
	list, total, err := s.revisions.ListPending(ctx, (page-1)*perPage, perPage)
	if err != nil {
		return nil, nil, Internal("load pending changes", err)
	}
	out := make([]dto.RevisionSummary, 0, len(list))
	for i := range list {
		rev := &list[i]
		p := rev.Property
		out = append(out, dto.RevisionSummary{
			RevisionResponse: toRevisionResponse(rev, decodeChanges(rev.Changes)),
			PropertyName:     p.Name, PropertySlug: p.Slug, Purpose: string(p.Purpose),
			Locality: p.Locality.Name, City: p.City.Name,
			PostedBy: p.Client.CompanyName, PostedByType: string(p.PostedByType),
		})
	}
	return out, newMeta(page, perPage, total), nil
}

// CountPendingRevisions is how many live listings have changes to review.
func (s *PropertyService) CountPendingRevisions(ctx context.Context) int64 {
	if s.revisions == nil {
		return 0
	}
	n, err := s.revisions.CountPending(ctx)
	if err != nil {
		logger.Log.Warn("could not count pending changes", "error", err)
	}
	return n
}

// ApproveRevision puts the pending changes on the live listing.
func (s *PropertyService) ApproveRevision(ctx context.Context, propertyID, adminID uint) (*dto.PropertyResponse, error) {
	p, rev, err := s.loadPendingRevision(ctx, propertyID)
	if err != nil {
		return nil, err
	}
	changes, copyOf, w, err := s.revisionChanges(ctx, p, rev)
	if err != nil {
		return nil, err
	}
	// The changes were applied with the owner's limits (an owner cannot turn a
	// listing into a project), even though an administrator approves them.
	_ = copyOf
	if err := s.props.Update(ctx, w); err != nil {
		return nil, Internal("apply approved changes", err)
	}
	if err := s.revisions.SetMediaPending(ctx, decodeIDs(rev.MediaIDs), false); err != nil {
		return nil, Internal("publish approved photos", err)
	}
	now := time.Now()
	rev.Status, rev.ReviewedByID, rev.ReviewedAt = models.RevisionApproved, &adminID, &now
	rev.Changes = encodeChanges(changes)
	if err := s.revisions.Save(ctx, rev); err != nil {
		return nil, Internal("save approval", err)
	}
	s.invalidateSearchCache(ctx)
	s.addNote(ctx, p, adminID, "Changes approved and live: "+changeFields(changes))
	s.notifyOwner(ctx, p, "Your changes are live: "+p.Name,
		"The changes you made to "+p.Name+" were approved and are now on the website: "+changeFields(changes)+".",
		fmt.Sprintf("/client/properties/%d/edit", p.ID))
	return s.reload(ctx, p.ID, 0)
}

// RejectRevision discards the pending changes; the live listing is unchanged.
func (s *PropertyService) RejectRevision(ctx context.Context, propertyID, adminID uint, reason string) error {
	p, rev, err := s.loadPendingRevision(ctx, propertyID)
	if err != nil {
		return err
	}
	reason = strings.TrimSpace(reason)
	now := time.Now()
	rev.Status, rev.ReviewedByID, rev.ReviewedAt, rev.Remarks = models.RevisionRejected, &adminID, &now, reason
	if err := s.revisions.Save(ctx, rev); err != nil {
		return Internal("save decision", err)
	}
	s.dropPendingPhotos(ctx, p.ID, rev)
	s.addNote(ctx, p, adminID, "Changes not approved: "+reason)
	s.notifyOwner(ctx, p, "Changes not approved: "+p.Name,
		"Your changes to "+p.Name+" were not approved: "+reason+
			"\n\nThe website still shows the approved version. You can edit the listing and send the changes again.",
		fmt.Sprintf("/client/properties/%d/edit", p.ID))
	return nil
}

// WithdrawRevision lets the owner discard their own pending changes.
func (s *PropertyService) WithdrawRevision(ctx context.Context, propertyID, clientID, userID uint) (*dto.PropertyResponse, error) {
	if _, err := s.loadOwned(ctx, propertyID, clientID); err != nil {
		return nil, err
	}
	p, rev, err := s.loadPendingRevision(ctx, propertyID)
	if err != nil {
		return nil, err
	}
	rev.Status, rev.Remarks = models.RevisionWithdrawn, "Withdrawn by the owner"
	if err := s.revisions.Save(ctx, rev); err != nil {
		return nil, Internal("withdraw changes", err)
	}
	s.dropPendingPhotos(ctx, p.ID, rev)
	s.addNote(ctx, p, userID, "Pending changes withdrawn by the owner")
	return s.reload(ctx, p.ID, clientID)
}

func (s *PropertyService) loadPendingRevision(ctx context.Context, propertyID uint) (*models.Property, *models.PropertyRevision, error) {
	if s.revisions == nil {
		return nil, nil, NotFound("No changes are waiting for approval on this listing")
	}
	p, err := s.loadOwned(ctx, propertyID, 0)
	if err != nil {
		return nil, nil, err
	}
	rev, err := s.revisions.Pending(ctx, propertyID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, nil, NotFound("No changes are waiting for approval on this listing")
	}
	if err != nil {
		return nil, nil, Internal("load pending changes", err)
	}
	return p, rev, nil
}

func (s *PropertyService) dropPendingPhotos(ctx context.Context, propertyID uint, rev *models.PropertyRevision) {
	keys, err := s.revisions.DeleteMedia(ctx, propertyID, decodeIDs(rev.MediaIDs))
	if err != nil {
		logger.Log.Warn("could not remove photos of discarded changes", "property_id", propertyID, "error", err)
		return
	}
	if s.store != nil {
		for _, k := range keys {
			if k != "" {
				_ = s.store.Delete(ctx, k)
			}
		}
	}
	s.invalidateSearchCache(ctx)
}

// announceRevision records new pending changes in the history and tells the
// administrators, at most every half hour while the owner keeps saving.
func (s *PropertyService) announceRevision(ctx context.Context, p *models.Property, rev *models.PropertyRevision, userID uint, changes []dto.FieldChange, isNew bool) {
	if isNew {
		s.addNote(ctx, p, userID, noteChangesSent+" (the website keeps the approved version meanwhile): "+changeFields(changes))
	}
	if rev.NotifiedAt != nil && time.Since(*rev.NotifiedAt) < revisionNoticeEvery {
		return
	}
	now := time.Now()
	rev.NotifiedAt = &now
	if err := s.revisions.Save(ctx, rev); err != nil {
		logger.Log.Warn("could not record notice time", "property_id", p.ID, "error", err)
	}
	who := s.ownerName(ctx, p)
	s.notifyAdmins(ctx, "Changes to review: "+p.Name,
		who+" changed a live listing. The website keeps showing the approved version until you approve the changes: "+changeFields(changes)+".",
		fmt.Sprintf("/admin/properties/%d", p.ID))
}

// noteEditInReview tells the reviewers that a listing waiting for review was
// changed, and what changed.
func (s *PropertyService) noteEditInReview(ctx context.Context, p *models.Property, userID uint, changes []dto.FieldChange) {
	if s.revisions == nil || len(changes) == 0 {
		return
	}
	if last, err := s.revisions.LastEditNote(ctx, p.ID, userID, noteEditInReview); err == nil && last != nil && time.Since(*last) < revisionNoticeEvery {
		return
	}
	s.addNote(ctx, p, userID, noteEditInReview+": "+changeFields(changes))
	s.notifyAdmins(ctx, "Listing edited while in review: "+p.Name,
		s.ownerName(ctx, p)+" changed a listing that is waiting for review: "+changeFields(changes)+".",
		fmt.Sprintf("/admin/properties/%d", p.ID))
}

func (s *PropertyService) addNote(ctx context.Context, p *models.Property, actorID uint, remarks string) {
	if err := s.revisions.AddHistory(ctx, &models.PropertyStatusHistory{
		PropertyID: p.ID, FromStatus: p.PropertyStatus, ToStatus: p.PropertyStatus,
		ActorID: actorID, Remarks: clip(remarks, 2000),
	}); err != nil {
		logger.Log.Warn("could not record history note", "property_id", p.ID, "error", err)
	}
}

func (s *PropertyService) ownerName(ctx context.Context, p *models.Property) string {
	if client, err := s.accounts.GetClient(ctx, p.ClientID); err == nil {
		label := map[models.ProfileType]string{models.ProfileAgent: "Broker", models.ProfileOwner: "Owner", models.ProfileBuilder: "Builder"}[client.ProfileType]
		name := strings.TrimSpace(client.CompanyName)
		if name == "" {
			name = strings.TrimSpace(client.User.FullName)
		}
		if label != "" && name != "" {
			return label + " " + name
		}
		if name != "" {
			return name
		}
	}
	return "The owner"
}

func (s *PropertyService) notifyAdmins(ctx context.Context, title, body, link string) {
	if s.users == nil {
		return
	}
	admins, _, err := s.users.List(ctx, repositories.UserFilter{RoleCode: "ADMIN", Limit: 50})
	if err != nil {
		logger.Log.Warn("could not load administrators", "error", err)
		return
	}
	for _, admin := range admins {
		if err := s.accounts.CreateNotification(ctx, &models.Notification{
			UserID: admin.ID, Type: models.NotificationTypeInApp, Title: clip(title, 250), Message: body, Link: link,
		}); err != nil {
			logger.Log.Warn("could not create notification", "user_id", admin.ID, "error", err)
		}
	}
}

func (s *PropertyService) notifyOwner(ctx context.Context, p *models.Property, title, body, link string) {
	client, err := s.accounts.GetClient(ctx, p.ClientID)
	if err != nil {
		logger.Log.Warn("could not load owner for notification", "client_id", p.ClientID, "error", err)
		return
	}
	if err := s.accounts.CreateNotification(ctx, &models.Notification{
		UserID: client.UserID, Type: models.NotificationTypeInApp, Title: clip(title, 250), Message: body, Link: link,
	}); err != nil {
		logger.Log.Warn("could not create notification", "error", err)
	}
}

func (s *PropertyService) amenityList(ctx context.Context) []models.Amenity {
	list, err := s.geo.ListAmenities(ctx)
	if err != nil {
		logger.Log.Warn("could not load amenities", "error", err)
	}
	return list
}

func (s *PropertyService) amenityNames(ctx context.Context) map[uint]string {
	out := map[uint]string{}
	for _, a := range s.amenityList(ctx) {
		out[a.ID] = a.Name
	}
	return out
}

func toRevisionResponse(rev *models.PropertyRevision, changes []dto.FieldChange) dto.RevisionResponse {
	if changes == nil {
		changes = []dto.FieldChange{}
	}
	photos := 0
	for _, c := range changes {
		if c.Field == "New photos" {
			photos = len(decodeIDs(rev.MediaIDs))
		}
	}
	return dto.RevisionResponse{
		ID: rev.ID, PropertyID: rev.PropertyID, Status: string(rev.Status),
		Changes: changes, NewPhotos: photos, Remarks: rev.Remarks,
		SubmittedAt: formatTime(rev.CreatedAt), UpdatedAt: formatTime(rev.UpdatedAt),
	}
}

// ---- What changed -----------------------------------------------------------

// snapshot lists a listing's reviewable fields as label → display value. When
// w is given, the related records it would save replace the stored ones.
func snapshot(p *models.Property, w *repositories.PropertyWrite, amenityNames map[uint]string) map[string]string {
	out := map[string]string{}
	set := func(k, v string) { out[k] = strings.TrimSpace(v) }

	set("Title", p.Name)
	set("Project name", p.ProjectName)
	set("Builder name", p.BuilderName)
	set("Property type", humaniseCode(string(p.PropertyType)))
	set("Construction status", humaniseCode(string(p.ConstructionStatus)))
	set("City", p.City.Name)
	set("Locality", p.Locality.Name)
	set("Address", p.Address)
	set("Pincode", p.Pincode)
	set("Description", p.Description)
	set("Possession date", formatDate(p.PossessionDate))
	set("Brokerage", p.BrokerageDetails)

	configs := p.Configurations
	if w != nil && w.Configurations != nil {
		configs = w.Configurations
	}
	for i, c := range configs {
		set(fmt.Sprintf("Unit %d", i+1), configSummary(c))
	}

	rental := p.RentalDetails
	if w != nil && w.Rental != nil {
		rental = w.Rental
	}
	if rental != nil {
		set("Monthly rent", rupees(rental.MonthlyRent))
		set("Security deposit", rupees(rental.SecurityDeposit))
		if rental.DepositMonths > 0 {
			set("Deposit (months)", strconv.Itoa(rental.DepositMonths))
		}
		maintenance := rupees(rental.MaintenanceAmount)
		if rental.MaintenanceIncluded {
			maintenance = "Included in rent"
		}
		set("Maintenance", maintenance)
		set("Available from", formatDate(rental.AvailableFrom))
		set("Furnishing", humaniseCode(string(rental.FurnishingType)))
		set("Preferred tenants", humaniseCode(string(rental.TenantPreference)))
		set("Minimum lease", months(rental.MinLeaseMonths))
		set("Maximum lease", months(rental.MaxLeaseMonths))
		set("Notice period", fmt.Sprintf("%d days", rental.NoticePeriodDays))
		set("Pets allowed", yesNo(rental.PetAllowed))
	}

	rera := p.RERADetails.RegistrationNumber
	if w != nil && w.RERA != nil {
		rera = w.RERA.RegistrationNumber
	}
	set("RERA registration number", rera)

	var amenities []string
	if w != nil && w.AmenityIDs != nil {
		for _, id := range w.AmenityIDs {
			if n := amenityNames[id]; n != "" {
				amenities = append(amenities, n)
			}
		}
	} else {
		for _, a := range p.Amenities {
			amenities = append(amenities, a.Name)
		}
	}
	sort.Strings(amenities)
	set("Amenities", strings.Join(amenities, ", "))
	return out
}

// The order fields are listed in, as on the form.
var changeOrder = []string{
	"Title", "Project name", "Builder name", "Property type", "Construction status",
	"City", "Locality", "Address", "Pincode", "Description", "Possession date", "Brokerage",
	"Monthly rent", "Security deposit", "Deposit (months)", "Maintenance", "Available from",
	"Furnishing", "Preferred tenants", "Minimum lease", "Maximum lease", "Notice period", "Pets allowed",
	"RERA registration number", "Amenities",
}

func diffSnapshots(before, after map[string]string) []dto.FieldChange {
	out := []dto.FieldChange{}
	seen := map[string]bool{}
	add := func(k string) {
		if seen[k] {
			return
		}
		seen[k] = true
		if before[k] != after[k] {
			out = append(out, dto.FieldChange{Field: k, From: before[k], To: after[k]})
		}
	}
	for _, k := range changeOrder {
		if !strings.HasPrefix(k, "Unit ") {
			add(k)
		}
		if k == "Brokerage" {
			// Units come after the basics, in order.
			for i := 1; ; i++ {
				k := fmt.Sprintf("Unit %d", i)
				if _, b := before[k]; !b {
					if _, a := after[k]; !a {
						break
					}
				}
				add(k)
			}
		}
	}
	return out
}

func changeFields(changes []dto.FieldChange) string {
	if len(changes) == 0 {
		return "no fields"
	}
	names := make([]string, 0, len(changes))
	for _, c := range changes {
		names = append(names, strings.ToLower(c.Field[:1])+c.Field[1:])
	}
	return strings.Join(names, ", ")
}

func configSummary(c models.PropertyConfiguration) string {
	parts := []string{c.Name}
	if c.CarpetArea > 0 {
		parts = append(parts, fmt.Sprintf("%s sq.ft. carpet", trimFloat(c.CarpetArea)))
	}
	if c.SuperBuiltUpArea > 0 {
		parts = append(parts, fmt.Sprintf("%s sq.ft. super built-up", trimFloat(c.SuperBuiltUpArea)))
	}
	if c.Price > 0 {
		parts = append(parts, rupees(c.Price))
	}
	if c.NumberOfUnits > 0 {
		parts = append(parts, fmt.Sprintf("%d units", c.NumberOfUnits))
	}
	if c.Availability != "" {
		parts = append(parts, humaniseCode(c.Availability))
	}
	return strings.Join(parts, " · ")
}

// rupees formats an amount the Indian way: ₹65,00,000.
func rupees(v float64) string {
	if v <= 0 {
		return ""
	}
	n := strconv.FormatInt(int64(math.Round(v)), 10)
	if len(n) > 3 {
		head, tail := n[:len(n)-3], n[len(n)-3:]
		var groups []string
		for len(head) > 2 {
			groups = append([]string{head[len(head)-2:]}, groups...)
			head = head[:len(head)-2]
		}
		if head != "" {
			groups = append([]string{head}, groups...)
		}
		n = strings.Join(groups, ",") + "," + tail
	}
	return "₹" + n
}

func trimFloat(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func months(n int) string {
	if n <= 0 {
		return ""
	}
	return fmt.Sprintf("%d months", n)
}

func yesNo(b bool) string {
	if b {
		return "Yes"
	}
	return "No"
}

// humaniseCode turns READY_TO_MOVE into "Ready to move".
func humaniseCode(code string) string {
	code = strings.TrimSpace(strings.ReplaceAll(code, "_", " "))
	if code == "" {
		return ""
	}
	lower := strings.ToLower(code)
	return strings.ToUpper(lower[:1]) + lower[1:]
}

// ---- Stored JSON ------------------------------------------------------------

// mergePayload lays the fields sent now over the ones saved earlier, so saving
// one step does not undo another step's pending changes.
func mergePayload(old string, req dto.UpdatePropertyRequest) (string, error) {
	base := map[string]json.RawMessage{}
	if strings.TrimSpace(old) != "" {
		if err := json.Unmarshal([]byte(old), &base); err != nil {
			return "", err
		}
	}
	raw, err := json.Marshal(req)
	if err != nil {
		return "", err
	}
	incoming := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &incoming); err != nil {
		return "", err
	}
	for k, v := range incoming {
		if string(v) != "null" {
			base[k] = v
		}
	}
	out, err := json.Marshal(base)
	return string(out), err
}

func encodeChanges(c []dto.FieldChange) string {
	if c == nil {
		c = []dto.FieldChange{}
	}
	b, _ := json.Marshal(c)
	return string(b)
}

func decodeChanges(s string) []dto.FieldChange {
	var out []dto.FieldChange
	_ = json.Unmarshal([]byte(s), &out)
	return out
}

func encodeIDs(ids []uint) string {
	if ids == nil {
		ids = []uint{}
	}
	b, _ := json.Marshal(ids)
	return string(b)
}

func decodeIDs(s string) []uint {
	var out []uint
	_ = json.Unmarshal([]byte(s), &out)
	return out
}
