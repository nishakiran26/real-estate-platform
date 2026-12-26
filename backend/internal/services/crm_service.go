package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rera/property-platform/backend/internal/config"
	"github.com/rera/property-platform/backend/internal/dto"
	"github.com/rera/property-platform/backend/internal/models"
	"github.com/rera/property-platform/backend/internal/repositories"
	"github.com/rera/property-platform/backend/internal/validators"
	"github.com/rera/property-platform/backend/pkg/logger"
)

// crmZone is Indian Standard Time. "Today's follow-ups" and every date the
// team types mean Indian time whatever zone the server runs in. A fixed zone
// is used because the container image carries no time-zone database.
var crmZone = time.FixedZone("IST", 5*3600+30*60)

// clickRepeatWindow stops a visitor pressing the same button twice, or a page
// reporting one press through two routes, from filling New Enquiries.
const clickRepeatWindow = 30 * time.Minute

// CRMService runs the NestSpace CRM: it records every enquiry and contact
// attempt, keeps one profile per customer, and holds the sales team's notes,
// follow-ups and the Google Sheets copy.
type CRMService struct {
	repo     repositories.CRMRepository
	users    repositories.UserRepository
	accounts repositories.AccountRepository
	props    repositories.PropertyRepository
	cfg      *config.Config
	client   *http.Client
	now      func() time.Time
}

// The background job and the request handlers each build a CRMService, so
// what must be shared across them lives at package level.
var (
	// sheetSyncMu allows one sync at a time: the timer and the "Sync now"
	// button must not send the same leads twice in parallel.
	sheetSyncMu sync.Mutex
	// lastFailureNotice throttles the "sync failed" notification, so a sheet
	// that stays unreachable for a day does not send one every minute.
	failureNoticeMu   sync.Mutex
	lastFailureNotice time.Time
)

func NewCRMService(
	repo repositories.CRMRepository,
	users repositories.UserRepository,
	accounts repositories.AccountRepository,
	props repositories.PropertyRepository,
	cfg *config.Config,
) *CRMService {
	return &CRMService{
		repo: repo, users: users, accounts: accounts, props: props, cfg: cfg,
		client: &http.Client{Timeout: 30 * time.Second},
		now:    time.Now,
	}
}

// LeadCapture is one enquiry or contact attempt, with whatever the customer
// gave.
type LeadCapture struct {
	Source      string
	Name        string
	Mobile      string
	Email       string
	Requirement string
	Purpose     string
	Budget      string
	Location    string
	Message     string
	// Page is where a button was pressed.
	Page       string
	PropertyID *uint
	InquiryID  *uint
	Visitor    Visitor
	// At backdates the record when older enquiries are copied in; zero is now.
	At time.Time
	// Backfill marks a copy of an older enquiry: already seen, no notification.
	Backfill bool
}

// isClick reports whether the source is a button press rather than a form.
func isClick(source string) bool {
	return source == models.LeadSourceWhatsApp || source == models.LeadSourceCall || source == models.LeadSourceEmail
}

// Capture records an enquiry and files it on the customer's profile, creating
// the profile on first contact. A visitor who left no contact details gets an
// entry in New Enquiries but no profile. Failures are logged and returned;
// callers that have already saved their own record treat them as non-fatal.
func (s *CRMService) Capture(ctx context.Context, c LeadCapture) (*models.Lead, error) {
	at := c.At
	if at.IsZero() {
		at = s.now()
	}
	c.Name = strings.TrimSpace(c.Name)
	c.Mobile = validators.NormalizeMobile(c.Mobile)
	c.Email = strings.ToLower(strings.TrimSpace(c.Email))

	// A signed-in visitor has already told us who they are.
	if c.Visitor.UserID != nil && (c.Mobile == "" || c.Name == "") {
		if u, err := s.users.GetByID(ctx, *c.Visitor.UserID); err == nil {
			if c.Name == "" {
				c.Name = u.FullName
			}
			if c.Mobile == "" {
				c.Mobile = validators.NormalizeMobile(u.Mobile)
			}
			if c.Email == "" {
				c.Email = strings.ToLower(string(u.Email))
			}
		}
	}

	if isClick(c.Source) && c.Visitor.SessionID != "" && !c.Backfill {
		repeat, err := s.repo.RecentAttempt(ctx, c.Source, c.Visitor.SessionID, c.PropertyID, at.Add(-clickRepeatWindow))
		if err == nil && repeat {
			return nil, nil
		}
	}

	var lead *models.Lead
	if c.Mobile != "" || c.Email != "" {
		existing, err := s.repo.FindLeadByContact(ctx, c.Mobile, c.Email)
		switch {
		case err == nil:
			lead = existing
			if err := s.mergeInto(ctx, lead, c, at); err != nil {
				return nil, err
			}
		case errors.Is(err, repositories.ErrNotFound):
			lead = s.newLead(c, at)
			if err := s.repo.CreateLead(ctx, lead); err != nil {
				return nil, Internal("create lead", err)
			}
		default:
			return nil, Internal("find lead", err)
		}
	}

	enquiry := &models.LeadEnquiry{
		CreatedAt: at, Source: c.Source, PropertyID: c.PropertyID, InquiryID: c.InquiryID,
		Name: c.Name, Mobile: c.Mobile, Email: c.Email,
		Requirement: strings.TrimSpace(c.Requirement), Budget: strings.TrimSpace(c.Budget),
		Location: strings.TrimSpace(c.Location), Message: strings.TrimSpace(c.Message),
		Page: clip(strings.TrimSpace(c.Page), 255), UserID: c.Visitor.UserID,
		SessionID: c.Visitor.SessionID, IPAddress: c.Visitor.IP,
	}
	if lead != nil {
		enquiry.LeadID = &lead.ID
	}
	if c.Backfill {
		enquiry.SeenAt = &at
	}
	if err := s.repo.CreateEnquiry(ctx, enquiry); err != nil {
		return lead, Internal("record enquiry", err)
	}

	if lead != nil && !c.Backfill {
		s.notifyNewEnquiry(ctx, lead, c)
	}
	return lead, nil
}

func (s *CRMService) newLead(c LeadCapture, at time.Time) *models.Lead {
	name := c.Name
	if name == "" {
		name = "Website visitor"
	}
	return &models.Lead{
		Requirement: strings.TrimSpace(c.Requirement), Purpose: strings.ToUpper(strings.TrimSpace(c.Purpose)),
		Budget: strings.TrimSpace(c.Budget), Location: strings.TrimSpace(c.Location),
		PropertyType: strings.TrimSpace(c.Requirement),
		Name:         name, Mobile: c.Mobile, Email: c.Email, Message: strings.TrimSpace(c.Message),
		Source: c.Source, Stage: models.LeadStageNew, PropertyID: c.PropertyID,
		EnquiryCount: 1, LastEnquiryAt: &at, Version: 1,
		UserID: c.Visitor.UserID, IPAddress: c.Visitor.IP,
		BaseModel: models.BaseModel{CreatedAt: at},
	}
}

// mergeInto files a repeat enquiry on an existing profile. What the team has
// recorded is kept; only empty fields are filled from the new enquiry.
func (s *CRMService) mergeInto(ctx context.Context, lead *models.Lead, c LeadCapture, at time.Time) error {
	fields := map[string]any{"enquiry_count": lead.EnquiryCount + 1}
	if lead.LastEnquiryAt == nil || at.After(*lead.LastEnquiryAt) {
		fields["last_enquiry_at"] = at
		if c.PropertyID != nil {
			fields["property_id"] = *c.PropertyID
		}
	}
	fill := func(column, current, value string) {
		if strings.TrimSpace(current) == "" && strings.TrimSpace(value) != "" {
			fields[column] = strings.TrimSpace(value)
		}
	}
	if lead.Name == "Website visitor" && c.Name != "" {
		fields["name"] = c.Name
	}
	fill("mobile", lead.Mobile, c.Mobile)
	fill("email", lead.Email, c.Email)
	fill("requirement", lead.Requirement, c.Requirement)
	fill("property_type", lead.PropertyType, c.Requirement)
	fill("budget", lead.Budget, c.Budget)
	fill("location", lead.Location, c.Location)
	if err := s.repo.UpdateLead(ctx, lead.ID, fields); err != nil {
		return Internal("update lead", err)
	}
	lead.EnquiryCount++

	body := "New enquiry via " + leadSourceName(c.Source)
	if name := s.propertyName(ctx, c.PropertyID); name != "" {
		body += " about " + name
	}
	if msg := strings.TrimSpace(c.Message); msg != "" {
		body += ": " + clip(msg, 300)
	}
	if !c.Backfill {
		s.systemNote(ctx, lead.ID, body+".")
	}
	return nil
}

func (s *CRMService) propertyName(ctx context.Context, id *uint) string {
	if id == nil || s.props == nil {
		return ""
	}
	p, err := s.props.GetByID(ctx, *id)
	if err != nil {
		return ""
	}
	return p.Name
}

// notifyNewEnquiry puts the enquiry in every administrator's notifications.
func (s *CRMService) notifyNewEnquiry(ctx context.Context, lead *models.Lead, c LeadCapture) {
	name := c.Name
	if name == "" {
		name = lead.Name
	}
	contact := c.Mobile
	if contact == "" {
		contact = c.Email
	}
	body := fmt.Sprintf("%s (%s) via %s", name, contact, leadSourceName(c.Source))
	if p := s.propertyName(ctx, c.PropertyID); p != "" {
		body += " about " + p
	}
	if summary := strings.Join(nonEmpty(c.Requirement, c.Budget, c.Location), ", "); summary != "" {
		body += ". Looking for: " + summary
	}
	title := "New enquiry: " + name
	if lead.EnquiryCount > 1 {
		title = "Returning customer: " + name
	}
	s.notifyAdmins(ctx, nil, title, body+".", fmt.Sprintf("/admin/crm/leads/%d", lead.ID))
}

// notifyAdmins sends an in-app notification to one administrator, or to all
// of them when to is nil.
func (s *CRMService) notifyAdmins(ctx context.Context, to *uint, title, body, link string) {
	var ids []uint
	if to != nil {
		ids = []uint{*to}
	} else {
		admins, _, err := s.users.List(ctx, repositories.UserFilter{RoleCode: "ADMIN", Limit: 50})
		if err != nil {
			logger.Log.Warn("could not load administrators for CRM notification", "error", err)
		}
		for _, a := range admins {
			ids = append(ids, a.ID)
		}
	}
	for _, id := range ids {
		if err := s.accounts.CreateNotification(ctx, &models.Notification{
			UserID: id, Type: models.NotificationTypeInApp, Title: clip(title, 255), Message: body, Link: link,
		}); err != nil {
			logger.Log.Warn("could not create CRM notification", "user_id", id, "error", err)
		}
	}
}

func (s *CRMService) systemNote(ctx context.Context, leadID uint, body string) {
	if err := s.repo.CreateNote(ctx, &models.LeadNote{
		CreatedAt: s.now(), LeadID: leadID, Kind: models.LeadNoteSystem, Body: body, AuthorName: "NestSpace",
	}); err != nil {
		logger.Log.Warn("could not record lead history", "lead_id", leadID, "error", err)
	}
}

// ---------------------------------------------------------------------------
// The sales team's side
// ---------------------------------------------------------------------------

// Actor is the administrator making a change, for the history.
type Actor struct {
	ID   uint
	Name string
}

// ActorFor names the administrator making a change.
func (s *CRMService) ActorFor(ctx context.Context, userID uint) Actor {
	a := Actor{ID: userID, Name: "An administrator"}
	if u, err := s.users.GetByID(ctx, userID); err == nil && strings.TrimSpace(u.FullName) != "" {
		a.Name = u.FullName
	}
	return a
}

// ListLeads returns customer profiles for the CRM list.
func (s *CRMService) ListLeads(ctx context.Context, q dto.CRMLeadQuery) ([]dto.CRMLeadResponse, *dto.Meta, error) {
	page, perPage := normalizePage(q.Page, q.PerPage)
	start, end := s.today()
	f := repositories.CRMLeadFilter{
		Stage: strings.ToUpper(strings.TrimSpace(q.Stage)), Priority: strings.ToUpper(strings.TrimSpace(q.Priority)),
		Source: strings.ToUpper(strings.TrimSpace(q.Source)), Search: strings.TrimSpace(q.Search),
		Due: strings.ToLower(strings.TrimSpace(q.Due)), From: start, To: end,
		Offset: (page - 1) * perPage, Limit: perPage,
	}
	switch strings.TrimSpace(q.Assigned) {
	case "":
	case "none":
		zero := uint(0)
		f.AssignedTo = &zero
	default:
		id, err := strconv.ParseUint(q.Assigned, 10, 64)
		if err != nil {
			return nil, nil, Invalid("Unknown sales executive")
		}
		v := uint(id)
		f.AssignedTo = &v
	}
	list, total, err := s.repo.ListLeads(ctx, f)
	if err != nil {
		return nil, nil, Internal("load leads", err)
	}
	out := make([]dto.CRMLeadResponse, 0, len(list))
	for i := range list {
		out = append(out, s.toLeadResponse(&list[i]))
	}
	return out, newMeta(page, perPage, total), nil
}

// GetLead returns one profile with its notes and enquiries.
func (s *CRMService) GetLead(ctx context.Context, id uint) (*dto.CRMLeadDetail, error) {
	lead, err := s.repo.GetLead(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, NotFound("Customer not found")
		}
		return nil, Internal("load lead", err)
	}
	notes, err := s.repo.ListNotes(ctx, id)
	if err != nil {
		return nil, Internal("load notes", err)
	}
	enquiries, err := s.repo.LeadEnquiries(ctx, id)
	if err != nil {
		return nil, Internal("load enquiries", err)
	}
	detail := &dto.CRMLeadDetail{CRMLeadResponse: s.toLeadResponse(lead)}
	detail.Notes = make([]dto.CRMNoteResponse, 0, len(notes))
	for _, n := range notes {
		detail.Notes = append(detail.Notes, toNoteResponse(n))
	}
	detail.Enquiries = make([]dto.CRMEnquiryResponse, 0, len(enquiries))
	for i := range enquiries {
		detail.Enquiries = append(detail.Enquiries, toEnquiryResponse(&enquiries[i]))
	}
	return detail, nil
}

// CreateLead adds a customer by hand. A mobile number already in the CRM
// adds the enquiry to that customer instead of making a second profile.
func (s *CRMService) CreateLead(ctx context.Context, req dto.CreateCRMLeadRequest, actor Actor) (*dto.CRMLeadDetail, bool, error) {
	mobile := validators.NormalizeMobile(req.Mobile)
	existing, err := s.repo.FindLeadByContact(ctx, mobile, "")
	if err == nil {
		s.systemNote(ctx, existing.ID, fmt.Sprintf("%s tried to add this customer again by hand.", actor.Name))
		detail, err := s.GetLead(ctx, existing.ID)
		return detail, true, err
	}
	if !errors.Is(err, repositories.ErrNotFound) {
		return nil, false, Internal("find lead", err)
	}
	lead, err := s.Capture(ctx, LeadCapture{
		Source: models.LeadSourceManual, Name: req.Name, Mobile: mobile, Email: req.Email,
		Requirement: req.PropertyType, Budget: req.Budget, Location: req.Location,
		Visitor: Visitor{}, Backfill: false,
	})
	if err != nil || lead == nil {
		return nil, false, err
	}
	fields := map[string]any{}
	if r := strings.TrimSpace(req.Remarks); r != "" {
		fields["remarks"] = r
	}
	if len(fields) > 0 {
		if err := s.repo.UpdateLead(ctx, lead.ID, fields); err != nil {
			return nil, false, Internal("save remarks", err)
		}
	}
	s.systemNote(ctx, lead.ID, fmt.Sprintf("Added by %s.", actor.Name))
	detail, err := s.GetLead(ctx, lead.ID)
	return detail, false, err
}

// UpdateLead saves the profile form and writes each meaningful change to the
// history.
func (s *CRMService) UpdateLead(ctx context.Context, id uint, req dto.UpdateCRMLeadRequest, actor Actor) (*dto.CRMLeadDetail, error) {
	lead, err := s.repo.GetLead(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, NotFound("Customer not found")
		}
		return nil, Internal("load lead", err)
	}

	stage := strings.ToUpper(strings.TrimSpace(req.Stage))
	if !contains(models.LeadStages, stage) {
		return nil, Invalid("Choose the lead stage from the list")
	}
	callStatus := strings.ToUpper(strings.TrimSpace(req.CallStatus))
	if callStatus != "" && !contains(models.LeadCallStatuses, callStatus) {
		return nil, Invalid("Choose the call status from the list")
	}
	day := strings.TrimSpace(req.PlannedVisitDay)
	if day != "" && !contains(visitDays, day) {
		return nil, Invalid("Choose the planned site visit day from the list")
	}
	mobile := validators.NormalizeMobile(req.Mobile)
	if mobile == "" && strings.TrimSpace(req.Email) == "" {
		return nil, Invalid("Keep a mobile number or an email address for the customer")
	}

	var visitDate *time.Time
	if v := strings.TrimSpace(req.SiteVisitDate); v != "" {
		d, err := time.Parse("2006-01-02", v)
		if err != nil {
			return nil, Invalid("Enter the site visit date as a date")
		}
		visitDate = &d
	}
	followUp, err := parseLocalDateTime(req.NextFollowUpAt)
	if err != nil {
		return nil, err
	}

	var assigned *uint
	assignedName := ""
	if req.AssignedToID != nil && *req.AssignedToID != 0 {
		exec, err := s.executive(ctx, *req.AssignedToID)
		if err != nil {
			return nil, err
		}
		assigned = &exec.ID
		assignedName = exec.FullName
	}

	fields := map[string]any{
		"name": strings.TrimSpace(req.Name), "mobile": mobile,
		"email":         strings.ToLower(strings.TrimSpace(req.Email)),
		"property_type": strings.TrimSpace(req.PropertyType), "location": strings.TrimSpace(req.Location),
		"budget": strings.TrimSpace(req.Budget), "call_status": callStatus, "status": stage,
		"sub_status": strings.TrimSpace(req.SubStatus), "priority": strings.ToUpper(strings.TrimSpace(req.Priority)),
		"planned_visit_day": day, "site_visit_date": visitDate, "next_follow_up_at": followUp,
		"assigned_to_id": assigned, "remarks": strings.TrimSpace(req.Remarks),
	}
	if !sameTime(lead.NextFollowUpAt, followUp) {
		fields["follow_up_reminded_at"] = nil
	}

	// The history says what changed, in words.
	var changes []string
	if lead.Stage != stage {
		changes = append(changes, fmt.Sprintf("Stage: %s → %s", stageLabel(lead.Stage), stageLabel(stage)))
	}
	if lead.CallStatus != callStatus && callStatus != "" {
		changes = append(changes, "Call status: "+humanizeEnum(callStatus))
	}
	if sub := strings.TrimSpace(req.SubStatus); sub != lead.SubStatus && sub != "" {
		changes = append(changes, "Outcome: "+sub)
	}
	if p := strings.ToUpper(strings.TrimSpace(req.Priority)); p != lead.Priority && p != "" {
		changes = append(changes, "Priority: "+humanizeEnum(p))
	}
	if !sameUint(lead.AssignedToID, assigned) {
		if assigned == nil {
			changes = append(changes, "Unassigned")
		} else {
			changes = append(changes, "Assigned to "+assignedName)
		}
	}
	if !sameDate(lead.SiteVisitDate, visitDate) {
		if visitDate == nil {
			changes = append(changes, "Site visit date cleared")
		} else {
			changes = append(changes, "Site visit on "+visitDate.Format("02 Jan 2006"))
		}
	}
	if !sameTime(lead.NextFollowUpAt, followUp) {
		if followUp == nil {
			changes = append(changes, "Next follow-up cleared")
		} else {
			changes = append(changes, "Next follow-up "+followUp.In(crmZone).Format("02 Jan 2006, 3:04 PM"))
		}
	}

	if err := s.repo.UpdateLead(ctx, id, fields); err != nil {
		return nil, Internal("update lead", err)
	}
	if len(changes) > 0 {
		s.systemNote(ctx, id, strings.Join(changes, ". ")+fmt.Sprintf(". (by %s)", actor.Name))
	}
	if assigned != nil && !sameUint(lead.AssignedToID, assigned) && *assigned != actor.ID {
		s.notifyAdmins(ctx, assigned, "Lead assigned to you: "+fields["name"].(string),
			fmt.Sprintf("%s assigned %s (%s) to you.", actor.Name, models.LeadCode(id), fields["name"]),
			fmt.Sprintf("/admin/crm/leads/%d", id))
	}
	return s.GetLead(ctx, id)
}

// AddNote records a call, a meeting or a requirement, optionally setting the
// next follow-up at the same time.
func (s *CRMService) AddNote(ctx context.Context, id uint, req dto.AddCRMNoteRequest, actor Actor) (*dto.CRMLeadDetail, error) {
	if _, err := s.repo.GetLead(ctx, id); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, NotFound("Customer not found")
		}
		return nil, Internal("load lead", err)
	}
	kind := strings.ToUpper(strings.TrimSpace(req.Kind))
	if !contains(models.LeadNoteKinds, kind) {
		return nil, Invalid("Choose what the note is about")
	}
	body := strings.TrimSpace(req.Body)
	if body == "" {
		return nil, Invalid("Write the note first")
	}
	followUp, err := parseLocalDateTime(req.NextFollowUpAt)
	if err != nil {
		return nil, err
	}
	if err := s.repo.CreateNote(ctx, &models.LeadNote{
		CreatedAt: s.now(), LeadID: id, Kind: kind, Body: body, AuthorID: &actor.ID, AuthorName: actor.Name,
	}); err != nil {
		return nil, Internal("save note", err)
	}
	// The latest note goes to Google Sheets, so the lead counts as changed.
	fields := map[string]any{}
	if followUp != nil {
		fields["next_follow_up_at"] = followUp
		fields["follow_up_reminded_at"] = nil
	}
	if err := s.repo.UpdateLead(ctx, id, fields); err != nil {
		return nil, Internal("update lead", err)
	}
	if followUp != nil {
		s.systemNote(ctx, id, "Next follow-up "+followUp.In(crmZone).Format("02 Jan 2006, 3:04 PM")+fmt.Sprintf(". (by %s)", actor.Name))
	}
	return s.GetLead(ctx, id)
}

// ListEnquiries returns the New Enquiries list.
func (s *CRMService) ListEnquiries(ctx context.Context, q dto.CRMEnquiryQuery) ([]dto.CRMEnquiryResponse, *dto.Meta, error) {
	page, perPage := normalizePage(q.Page, q.PerPage)
	list, total, err := s.repo.ListEnquiries(ctx, repositories.CRMEnquiryFilter{
		UnseenOnly: q.Unseen, Source: strings.ToUpper(strings.TrimSpace(q.Source)),
		Search: strings.TrimSpace(q.Search), Offset: (page - 1) * perPage, Limit: perPage,
	})
	if err != nil {
		return nil, nil, Internal("load enquiries", err)
	}
	out := make([]dto.CRMEnquiryResponse, 0, len(list))
	for i := range list {
		out = append(out, toEnquiryResponse(&list[i]))
	}
	return out, newMeta(page, perPage, total), nil
}

// MarkEnquiriesSeen clears enquiries from the unseen count.
func (s *CRMService) MarkEnquiriesSeen(ctx context.Context, req dto.MarkEnquiriesSeenRequest) error {
	ids := req.IDs
	if req.All {
		ids = nil
	} else if ids == nil {
		ids = []uint{}
	}
	if err := s.repo.MarkEnquiriesSeen(ctx, ids, s.now()); err != nil {
		return Internal("mark enquiries seen", err)
	}
	return nil
}

// Summary is the dashboard: counts, the follow-up lists and the sync status.
func (s *CRMService) Summary(ctx context.Context) (*dto.CRMSummary, error) {
	start, end := s.today()
	counts, err := s.repo.Counts(ctx, start, end)
	if err != nil {
		return nil, Internal("count leads", err)
	}
	out := &dto.CRMSummary{
		UnseenEnquiries: counts.UnseenEnquiries, NewLeads: counts.NewLeads,
		TodaysFollowUps: counts.TodaysFollowUps, OverdueFollowUps: counts.OverdueFollowUps,
		TodaysVisits: counts.TodaysVisits, UpcomingVisits: counts.UpcomingVisits,
	}
	lists := []struct {
		due string
		dst *[]dto.CRMLeadResponse
	}{{"today", &out.Today}, {"overdue", &out.Overdue}, {"visits", &out.Visits}}
	for _, l := range lists {
		leads, _, err := s.repo.ListLeads(ctx, repositories.CRMLeadFilter{Due: l.due, From: start, To: end, Limit: 8})
		if err != nil {
			return nil, Internal("load follow-ups", err)
		}
		*l.dst = make([]dto.CRMLeadResponse, 0, len(leads))
		for i := range leads {
			*l.dst = append(*l.dst, s.toLeadResponse(&leads[i]))
		}
	}
	out.Sheets, err = s.SheetStatus(ctx)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Options are the profile form's dropdowns, including the sales executives.
func (s *CRMService) Options(ctx context.Context) (*dto.CRMOptions, error) {
	out := &dto.CRMOptions{VisitDays: visitDays, SubStatuses: subStatusSuggestions}
	for _, v := range models.LeadStages {
		out.Stages = append(out.Stages, dto.CRMOption{Value: v, Label: stageLabel(v)})
	}
	for _, v := range models.LeadCallStatuses {
		out.CallStatus = append(out.CallStatus, dto.CRMOption{Value: v, Label: humanizeEnum(v)})
	}
	for _, v := range models.LeadPriorities {
		out.Priorities = append(out.Priorities, dto.CRMOption{Value: v, Label: humanizeEnum(v)})
	}
	for _, v := range models.LeadNoteKinds {
		out.NoteKinds = append(out.NoteKinds, dto.CRMOption{Value: v, Label: noteKindLabel(v)})
	}
	for _, v := range leadSources {
		out.Sources = append(out.Sources, dto.CRMOption{Value: v, Label: leadSourceName(v)})
	}
	admins, _, err := s.users.List(ctx, repositories.UserFilter{RoleCode: "ADMIN", Limit: 200})
	if err != nil {
		return nil, Internal("load sales executives", err)
	}
	// Employees are NestSpace team members too, and can be given leads.
	employees, _, err := s.users.List(ctx, repositories.UserFilter{RoleCode: "EMPLOYEE", Limit: 200})
	if err != nil {
		return nil, Internal("load sales executives", err)
	}
	admins = append(admins, employees...)
	for _, a := range admins {
		if a.Status != models.StatusActive {
			continue
		}
		out.Executives = append(out.Executives, dto.CRMOption{Value: strconv.FormatUint(uint64(a.ID), 10), Label: a.FullName})
	}
	return out, nil
}

// executive loads an administrator account that leads can be assigned to.
func (s *CRMService) executive(ctx context.Context, id uint) (*models.User, error) {
	u, err := s.users.GetByID(ctx, id)
	if err != nil {
		return nil, Invalid("Choose the sales executive from the list")
	}
	for _, r := range u.Roles {
		if r.Code == "ADMIN" || r.Code == "EMPLOYEE" {
			return u, nil
		}
	}
	return nil, Invalid("Leads can only be assigned to NestSpace team accounts")
}

// SendFollowUpReminders notifies the owner of each lead whose follow-up has
// come due, once per follow-up time. Unassigned leads go to every
// administrator.
func (s *CRMService) SendFollowUpReminders(ctx context.Context) (int, error) {
	now := s.now()
	due, err := s.repo.DueFollowUps(ctx, now, 200)
	if err != nil {
		return 0, Internal("load due follow-ups", err)
	}
	for i := range due {
		lead := &due[i]
		when := lead.NextFollowUpAt.In(crmZone).Format("02 Jan, 3:04 PM")
		s.notifyAdmins(ctx, lead.AssignedToID,
			fmt.Sprintf("Follow-up due: %s (%s)", lead.Name, lead.Code()),
			fmt.Sprintf("Follow up with %s (%s), due %s.", lead.Name, firstNonEmpty(lead.Mobile, lead.Email), when),
			fmt.Sprintf("/admin/crm/leads/%d", lead.ID))
		if err := s.repo.SetReminded(ctx, lead.ID, now); err != nil {
			logger.Log.Warn("could not record follow-up reminder", "lead_id", lead.ID, "error", err)
		}
	}
	return len(due), nil
}

// Backfill copies enquiries from before the CRM into it: each older general
// enquiry gets its enquiry record, and each property enquiry is filed on a
// profile. It does nothing once everything is in.
func (s *CRMService) Backfill(ctx context.Context) error {
	for {
		leads, err := s.repo.LeadsWithoutEnquiries(ctx, 200)
		if err != nil {
			return Internal("load older leads", err)
		}
		if len(leads) == 0 {
			break
		}
		for i := range leads {
			l := &leads[i]
			id := l.ID
			seen := l.CreatedAt
			if err := s.repo.CreateEnquiry(ctx, &models.LeadEnquiry{
				CreatedAt: l.CreatedAt, LeadID: &id, Source: l.Source, PropertyID: l.PropertyID,
				Name: l.Name, Mobile: l.Mobile, Email: l.Email, Requirement: l.Requirement,
				Budget: l.Budget, Location: l.Location, Message: l.Message, UserID: l.UserID, SeenAt: &seen,
			}); err != nil {
				return Internal("copy older lead", err)
			}
		}
	}
	for {
		inquiries, err := s.repo.InquiriesNotInCRM(ctx, 200)
		if err != nil {
			return Internal("load older property enquiries", err)
		}
		if len(inquiries) == 0 {
			return nil
		}
		for i := range inquiries {
			in := &inquiries[i]
			id, pid := in.ID, in.PropertyID
			budget := inquiryBudget(in)
			if _, err := s.Capture(ctx, LeadCapture{
				Source: models.LeadSourceProperty, Name: in.Name, Mobile: in.Mobile, Email: in.Email,
				Requirement: in.ConfigurationLabel, Budget: budget, Message: in.Message,
				PropertyID: &pid, InquiryID: &id, Visitor: Visitor{UserID: in.UserID},
				At: in.CreatedAt, Backfill: true,
			}); err != nil {
				return err
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// today returns the start and end of the current day in Indian time.
func (s *CRMService) today() (time.Time, time.Time) {
	n := s.now().In(crmZone)
	start := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, crmZone)
	return start, start.AddDate(0, 0, 1)
}

func (s *CRMService) toLeadResponse(l *models.Lead) dto.CRMLeadResponse {
	r := dto.CRMLeadResponse{
		ID: l.ID, LeadID: l.Code(), LeadDate: formatTime(l.CreatedAt), EnquiryCount: l.EnquiryCount,
		Name: l.Name, Mobile: l.Mobile, Email: l.Email, Source: l.Source, Requirement: l.Requirement,
		Purpose: l.Purpose, PropertyType: l.PropertyType, Location: l.Location, Budget: l.Budget,
		Message: l.Message, CallStatus: l.CallStatus, Stage: l.Stage, SubStatus: l.SubStatus,
		Priority: l.Priority, PlannedVisitDay: l.PlannedVisitDay, AssignedToID: l.AssignedToID,
		Remarks: l.Remarks, CreatedAt: formatTime(l.CreatedAt), UpdatedAt: formatTime(l.UpdatedAt),
	}
	if l.LastEnquiryAt != nil {
		r.LastEnquiryAt = formatTime(*l.LastEnquiryAt)
	}
	if l.SiteVisitDate != nil {
		r.SiteVisitDate = l.SiteVisitDate.Format("2006-01-02")
	}
	if l.NextFollowUpAt != nil {
		r.NextFollowUpAt = l.NextFollowUpAt.In(crmZone).Format("2006-01-02T15:04")
		if models.LeadIsOpen(l.Stage) {
			start, end := s.today()
			switch {
			case l.NextFollowUpAt.Before(start):
				r.FollowUpState = "overdue"
			case l.NextFollowUpAt.Before(end):
				r.FollowUpState = "today"
			default:
				r.FollowUpState = "upcoming"
			}
		}
	}
	if l.AssignedTo != nil {
		r.AssignedTo = l.AssignedTo.FullName
	}
	if l.Property != nil && l.Property.ID != 0 {
		r.Property = &dto.CRMPropertyRef{ID: l.Property.ID, Name: l.Property.Name, Slug: l.Property.Slug, IsProject: l.Property.IsProject}
	}
	return r
}

func toNoteResponse(n models.LeadNote) dto.CRMNoteResponse {
	return dto.CRMNoteResponse{ID: n.ID, Kind: n.Kind, Body: n.Body, AuthorName: n.AuthorName, CreatedAt: formatTime(n.CreatedAt)}
}

func toEnquiryResponse(e *models.LeadEnquiry) dto.CRMEnquiryResponse {
	r := dto.CRMEnquiryResponse{
		ID: e.ID, Source: e.Source, Name: e.Name, Mobile: e.Mobile, Email: e.Email,
		Requirement: e.Requirement, Budget: e.Budget, Location: e.Location, Message: e.Message,
		Page: e.Page, LeadID: e.LeadID, Seen: e.SeenAt != nil, CreatedAt: formatTime(e.CreatedAt),
	}
	if e.LeadID != nil {
		r.LeadCode = models.LeadCode(*e.LeadID)
	}
	if e.Lead != nil {
		r.LeadStage = e.Lead.Stage
	}
	if e.Property != nil && e.Property.ID != 0 {
		r.Property = &dto.CRMPropertyRef{ID: e.Property.ID, Name: e.Property.Name, Slug: e.Property.Slug, IsProject: e.Property.IsProject}
	}
	return r
}

// parseLocalDateTime reads a date-time input ("2026-12-24T10:30") as Indian
// time. Empty clears the value.
func parseLocalDateTime(value string) (*time.Time, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return nil, nil
	}
	for _, layout := range []string{"2006-01-02T15:04", "2006-01-02T15:04:05", "2006-01-02 15:04", time.RFC3339} {
		if t, err := time.ParseInLocation(layout, v, crmZone); err == nil {
			return &t, nil
		}
	}
	if d, err := time.ParseInLocation("2006-01-02", v, crmZone); err == nil {
		d = d.Add(10 * time.Hour) // a bare date means that morning
		return &d, nil
	}
	return nil, Invalid("Enter the follow-up as a date and time")
}

var visitDays = []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday", "Weekend", "Weekday"}

// subStatusSuggestions are offered in the outcome box; the team can type
// anything else.
var subStatusSuggestions = []string{
	"Call back requested", "Shared project details", "Visit scheduled", "Revisit planned",
	"Budget mismatch", "Location mismatch", "Looking later", "Loan in process",
	"Documents pending", "Booked", "Bought elsewhere", "Not interested",
}

var leadSources = []string{
	models.LeadSourceHomePopup, models.LeadSourceContact, models.LeadSourceBroker,
	models.LeadSourceProperty, models.LeadSourceVisit, models.LeadSourceBrochure,
	models.LeadSourceWhatsApp, models.LeadSourceCall, models.LeadSourceEmail, models.LeadSourceManual,
}

// leadSourceName is a source in words, for notifications and the sheet.
func leadSourceName(source string) string {
	switch source {
	case models.LeadSourceHomePopup:
		return "Homepage pop-up"
	case models.LeadSourceBroker:
		return "Broker form"
	case models.LeadSourceContact:
		return "Contact form"
	case models.LeadSourceProperty:
		return "Property enquiry"
	case models.LeadSourceVisit:
		return "Site visit request"
	case models.LeadSourceBrochure:
		return "Brochure download"
	case models.LeadSourceWhatsApp:
		return "WhatsApp button"
	case models.LeadSourceCall:
		return "Call button"
	case models.LeadSourceEmail:
		return "Email button"
	case models.LeadSourceManual:
		return "Added by the team"
	default:
		return humanizeEnum(source)
	}
}

func stageLabel(stage string) string {
	switch stage {
	case models.LeadStageNew:
		return "New Lead"
	case models.LeadStageClosed:
		return "Deal Closed"
	default:
		return humanizeEnum(stage)
	}
}

func noteKindLabel(kind string) string {
	switch kind {
	case models.LeadNoteCall:
		return "Call"
	case models.LeadNoteMeeting:
		return "Meeting"
	case models.LeadNoteRequirement:
		return "Requirement"
	case models.LeadNoteSiteVisit:
		return "Site visit"
	default:
		return "Note"
	}
}

// clickPage pulls the page path out of a tracked event's metadata.
func clickPage(metadata string) string {
	if strings.TrimSpace(metadata) == "" {
		return ""
	}
	var m struct {
		Page string `json:"page"`
	}
	if err := json.Unmarshal([]byte(metadata), &m); err != nil {
		return ""
	}
	return m.Page
}

func contains(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func sameTime(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Unix() == b.Unix()
}

func sameDate(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Format("2006-01-02") == b.Format("2006-01-02")
}

func sameUint(a, b *uint) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
