package services

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/rera/property-platform/backend/internal/config"
	"github.com/rera/property-platform/backend/internal/dto"
	"github.com/rera/property-platform/backend/internal/models"
	"github.com/rera/property-platform/backend/internal/notification"
	"github.com/rera/property-platform/backend/internal/repositories"
	"github.com/rera/property-platform/backend/internal/storage"
	"github.com/rera/property-platform/backend/internal/validators"
	"github.com/rera/property-platform/backend/pkg/auth"
	"github.com/rera/property-platform/backend/pkg/logger"
)

// brochureLinkTTL is how long a verified download link stays usable.
const brochureLinkTTL = 30 * time.Minute

// maxResumeSize caps a resume upload.
const maxResumeSize = 5 << 20 // 5 MB

// resumeFolder is never served by the public /uploads route.
const resumeFolder = "private/resumes"

// settingDefaults are the values used until an administrator sets them.
// Undecided details (business email, domain) stay empty rather than invented.
var settingDefaults = map[string]string{
	models.SettingContactPhone:   "+91 9373238195",
	models.SettingWhatsAppNumber: "+91 9373238195",
	models.SettingBusinessEmail:  "",
	models.SettingDomain:         "",
	models.SettingGrievance:      "",
	models.SettingServiceArea:    "Pune, Maharashtra",
}

// AgentRERANumber is NestSpace's own MahaRERA agent registration. It is shown
// as the agent's registration, never as a project's.
const AgentRERANumber = "A031262504031"

// SiteService owns what is specific to the NestSpace site: OTP-gated brochure
// access, the Career page, the central contact settings and the launch
// dashboard counts.
type SiteService struct {
	site     repositories.SiteRepository
	props    repositories.PropertyRepository
	media    repositories.MediaRepository
	engage   repositories.EngagementRepository
	users    repositories.UserRepository
	ids      repositories.IdentityRepository
	accounts repositories.AccountRepository
	auth     *AuthService
	store    storage.Storage
	notifier *notification.Dispatcher
	cfg      *config.Config
	crm      *CRMService
}

// SetCRM files each brochure request in the CRM.
func (s *SiteService) SetCRM(crm *CRMService) { s.crm = crm }

func NewSiteService(
	site repositories.SiteRepository,
	props repositories.PropertyRepository,
	media repositories.MediaRepository,
	engage repositories.EngagementRepository,
	users repositories.UserRepository,
	accounts repositories.AccountRepository,
	authSvc *AuthService,
	store storage.Storage,
	notifier *notification.Dispatcher,
	cfg *config.Config,
) *SiteService {
	return &SiteService{site: site, props: props, media: media, engage: engage, users: users,
		accounts: accounts, auth: authSvc, store: store, notifier: notifier, cfg: cfg}
}

// --- Brochures -----------------------------------------------------------------

// brochureFor finds the brochure on a public property: the one asked for, or
// the first.
func (s *SiteService) brochureFor(ctx context.Context, propertyID, documentID uint) (*models.Property, *models.PropertyDocument, error) {
	p, err := s.props.GetByID(ctx, propertyID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, nil, NotFound("Property not found")
		}
		return nil, nil, Internal("load property", err)
	}
	if !p.IsPublic() {
		return nil, nil, NotFound("Property not found")
	}
	for i := range p.Documents {
		d := &p.Documents[i]
		if d.DocType != models.DocBrochure {
			continue
		}
		if documentID == 0 || d.ID == documentID {
			return p, d, nil
		}
	}
	return nil, nil, NotFound("This project has no brochure to download")
}

// RequestBrochureCode records the request and emails a code. The brochure is
// not released until the code is verified.
func (s *SiteService) RequestBrochureCode(ctx context.Context, propertyID uint, req dto.BrochureCodeRequest, v Visitor, meta RequestMeta) (*dto.OTPResponse, error) {
	_, doc, err := s.brochureFor(ctx, propertyID, req.DocumentID)
	if err != nil {
		return nil, err
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	// Filed before the code is sent: the request is a lead even if the email
	// does not arrive.
	if s.crm != nil {
		pid := propertyID
		if _, err := s.crm.Capture(ctx, LeadCapture{
			Source: models.LeadSourceBrochure, Name: req.Name, Email: email,
			Message: "Asked for the brochure: " + doc.Name, PropertyID: &pid, Visitor: v,
		}); err != nil {
			logger.Log.Warn("could not file brochure request in the CRM", "error", err)
		}
	}
	sent, err := s.auth.SendBrochureCode(ctx, req.Name, email, meta)
	if err != nil {
		return nil, err
	}
	if err := s.site.CreateBrochureRequest(ctx, &models.BrochureRequest{
		PropertyID: propertyID, DocumentID: doc.ID, UserID: v.UserID,
		Name: strings.TrimSpace(req.Name), Email: email, IPAddress: v.IP,
	}); err != nil {
		return nil, Internal("record brochure request", err)
	}
	return sent, nil
}

// VerifyBrochureCode checks the code and hands back a short-lived link.
func (s *SiteService) VerifyBrochureCode(ctx context.Context, propertyID uint, req dto.BrochureVerifyRequest) (*dto.BrochureAccessResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	pending, err := s.site.LatestPendingBrochureRequest(ctx, propertyID, email)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, Invalid("Request a code for this brochure first")
		}
		return nil, Internal("load brochure request", err)
	}
	if err := s.auth.CheckBrochureCode(ctx, email, req.Code); err != nil {
		return nil, err
	}
	_, doc, err := s.brochureFor(ctx, propertyID, pending.DocumentID)
	if err != nil {
		return nil, err
	}

	token, err := auth.RandomToken(32)
	if err != nil {
		return nil, Internal("generate download token", err)
	}
	now := time.Now()
	expires := now.Add(brochureLinkTTL)
	if err := s.site.UpdateBrochureRequest(ctx, pending.ID, map[string]any{
		"verified_at": now, "token_hash": auth.HashToken(token), "token_expires_at": expires,
	}); err != nil {
		return nil, Internal("record brochure verification", err)
	}
	return &dto.BrochureAccessResponse{
		DownloadURL: fmt.Sprintf("/api/v1/properties/%d/brochure/download?token=%s", propertyID, token),
		ExpiresIn:   int(brochureLinkTTL.Seconds()),
		FileName:    doc.Name,
	}, nil
}

// DownloadBrochure releases the file for a valid token and logs the download.
func (s *SiteService) DownloadBrochure(ctx context.Context, propertyID uint, token string, v Visitor) (*models.PropertyDocument, error) {
	if strings.TrimSpace(token) == "" {
		return nil, Forbidden("Verify your email address to download this brochure")
	}
	req, err := s.site.BrochureRequestByToken(ctx, auth.HashToken(token))
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, Forbidden("This download link is not valid. Please verify your email again.")
		}
		return nil, Internal("load brochure request", err)
	}
	if req.PropertyID != propertyID || req.VerifiedAt == nil {
		return nil, Forbidden("This download link is not valid. Please verify your email again.")
	}
	if req.TokenExpiresAt == nil || time.Now().After(*req.TokenExpiresAt) {
		return nil, Forbidden("This download link has expired. Please verify your email again.")
	}
	_, doc, err := s.brochureFor(ctx, propertyID, req.DocumentID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if err := s.site.UpdateBrochureRequest(ctx, req.ID, map[string]any{
		"download_count": req.DownloadCount + 1, "last_download_at": now,
	}); err != nil {
		logger.Log.Warn("could not record brochure download", "request_id", req.ID, "error", err)
	}
	if err := s.media.IncrementDownloads(ctx, doc.ID); err != nil {
		logger.Log.Warn("could not increment download count", "error", err)
	}
	pid := propertyID
	if err := s.engage.RecordEvent(ctx, &models.UserPropertyEvent{
		UserID: v.UserID, PropertyID: &pid, EventType: models.EventBrochureDownload,
		SessionID: v.SessionID, IPAddress: v.IP, UserAgent: v.UserAgent,
	}); err != nil {
		logger.Log.Warn("could not record brochure event", "error", err)
	}
	return doc, nil
}

// ListBrochureRequests is the administrator's brochure-access report.
func (s *SiteService) ListBrochureRequests(ctx context.Context, q dto.BrochureListQuery) ([]dto.BrochureRequestResponse, *dto.Meta, error) {
	page, perPage := normalizePage(q.Page, q.PerPage)
	f := repositories.BrochureFilter{
		PropertyID: q.PropertyID, Search: strings.TrimSpace(q.Search),
		Offset: (page - 1) * perPage, Limit: perPage,
	}
	switch strings.ToLower(q.Verified) {
	case "true", "1":
		t := true
		f.Verified = &t
	case "false", "0":
		f2 := false
		f.Verified = &f2
	}
	rows, total, err := s.site.ListBrochureRequests(ctx, f)
	if err != nil {
		return nil, nil, Internal("load brochure requests", err)
	}
	out := make([]dto.BrochureRequestResponse, 0, len(rows))
	for _, r := range rows {
		item := dto.BrochureRequestResponse{
			ID: r.ID, PropertyID: r.PropertyID, PropertyName: r.Property.Name,
			Name: r.Name, Email: r.Email, Verified: r.VerifiedAt != nil,
			DownloadCount: r.DownloadCount, CreatedAt: formatTime(r.CreatedAt),
		}
		if r.VerifiedAt != nil {
			item.VerifiedAt = formatTime(*r.VerifiedAt)
		}
		if r.LastDownloadAt != nil {
			item.LastDownloadAt = formatTime(*r.LastDownloadAt)
		}
		out = append(out, item)
	}
	return out, newMeta(page, perPage, total), nil
}

// --- Careers -------------------------------------------------------------------

func toJobResponse(j *models.Job) dto.JobResponse {
	return dto.JobResponse{
		ID: j.ID, Title: j.Title, Description: j.Description, Eligibility: j.Eligibility,
		Location: j.Location, EmploymentType: j.EmploymentType, Salary: j.Salary,
		Status: j.Status, DisplayOrder: j.DisplayOrder, CreatedAt: formatTime(j.CreatedAt),
	}
}

// ListJobs returns open vacancies for the Career page, or every vacancy for
// the console.
func (s *SiteService) ListJobs(ctx context.Context, openOnly bool) ([]dto.JobResponse, error) {
	jobs, err := s.site.ListJobs(ctx, openOnly)
	if err != nil {
		return nil, Internal("load vacancies", err)
	}
	out := make([]dto.JobResponse, 0, len(jobs))
	for i := range jobs {
		out = append(out, toJobResponse(&jobs[i]))
	}
	return out, nil
}

// SaveJob creates (id 0) or edits a vacancy.
func (s *SiteService) SaveJob(ctx context.Context, id uint, req dto.JobRequest) (*dto.JobResponse, error) {
	job := &models.Job{}
	if id != 0 {
		existing, err := s.site.GetJob(ctx, id)
		if err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				return nil, NotFound("Vacancy not found")
			}
			return nil, Internal("load vacancy", err)
		}
		job = existing
	}
	// An update that leaves the description out (closing a vacancy, say)
	// keeps the one stored. A new or changed description needs enough words;
	// an older short one is not refused just because the vacancy is edited.
	description := strings.TrimSpace(req.Description)
	if id != 0 && description == "" {
		description = job.Description
	}
	if n := WordCount(description); (id == 0 || description != job.Description) && n < MinJobDescriptionWords {
		return nil, Invalid(fmt.Sprintf("Role description: please write at least %d words (it has %d).", MinJobDescriptionWords, n))
	}
	job.Title = strings.TrimSpace(req.Title)
	job.Description = description
	job.Eligibility = strings.TrimSpace(req.Eligibility)
	job.Location = strings.TrimSpace(req.Location)
	job.EmploymentType = strings.TrimSpace(req.EmploymentType)
	job.Salary = strings.TrimSpace(req.Salary)
	job.DisplayOrder = req.DisplayOrder
	job.Status = models.JobOpen
	if req.Status == models.JobClosed {
		job.Status = models.JobClosed
	}
	if err := s.site.SaveJob(ctx, job); err != nil {
		return nil, Internal("save vacancy", err)
	}
	resp := toJobResponse(job)
	return &resp, nil
}

// DeleteJob removes a vacancy. Its applications are kept.
func (s *SiteService) DeleteJob(ctx context.Context, id uint) error {
	if err := s.site.DeleteJob(ctx, id); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return NotFound("Vacancy not found")
		}
		return Internal("delete vacancy", err)
	}
	return nil
}

// resumeTypes are the accepted resume formats, by sniffed type and extension.
// A Word file sniffs as a zip (.docx) or as generic binary (.doc), so for
// those the extension decides.
func resumeAllowed(mimeType, filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	switch {
	case strings.HasPrefix(mimeType, "application/pdf"):
		return ext == ".pdf"
	case strings.HasPrefix(mimeType, "application/zip"):
		return ext == ".docx"
	case strings.HasPrefix(mimeType, "application/octet-stream"), strings.HasPrefix(mimeType, "application/msword"):
		return ext == ".doc"
	}
	return false
}

// Apply stores a career application and its resume, and tells the
// administrators.
func (s *SiteService) Apply(ctx context.Context, req dto.JobApplicationRequest, resume *Upload, v Visitor) (*dto.JobApplicationResponse, error) {
	app := &models.JobApplication{
		Name:      strings.TrimSpace(req.Name),
		Mobile:    validators.NormalizeMobile(req.Mobile),
		Email:     strings.ToLower(strings.TrimSpace(req.Email)),
		Message:   strings.TrimSpace(req.Message),
		Status:    models.ApplicationNew,
		IPAddress: v.IP,
	}
	jobTitle := "General application"
	if req.JobID != 0 {
		job, err := s.site.GetJob(ctx, req.JobID)
		if err != nil || job.Status != models.JobOpen {
			return nil, Invalid("This vacancy is no longer open")
		}
		id := job.ID
		app.JobID = &id
		jobTitle = job.Title
	}
	if resume == nil {
		return nil, Invalid("Please attach your resume (PDF or Word)")
	}
	if resume.Size > maxResumeSize {
		return nil, Invalid("The resume must be 5 MB or smaller")
	}
	if !resumeAllowed(resume.MimeType, resume.Filename) {
		return nil, Invalid("Upload the resume as a PDF or Word document")
	}
	obj, err := s.store.Save(ctx, resumeFolder, resume.Filename, resume.Reader, resume.Size, resume.MimeType)
	if err != nil {
		return nil, Internal("store resume", err)
	}
	app.ResumeKey, app.ResumeName, app.ResumeMimeType = obj.Key, filepath.Base(resume.Filename), resume.MimeType
	if err := s.site.CreateApplication(ctx, app); err != nil {
		_ = s.store.Delete(ctx, obj.Key)
		return nil, Internal("save application", err)
	}

	title := "New career application: " + app.Name
	body := fmt.Sprintf("%s (%s, %s) applied for %s.", app.Name, app.Mobile, app.Email, jobTitle)
	s.notifyAdmins(ctx, title, body, "/admin/careers?tab=applications")

	resp := toApplicationResponse(app, jobTitle)
	return &resp, nil
}

func toApplicationResponse(a *models.JobApplication, jobTitle string) dto.JobApplicationResponse {
	if jobTitle == "" {
		jobTitle = "General application"
		if a.Job != nil {
			jobTitle = a.Job.Title
		}
	}
	return dto.JobApplicationResponse{
		ID: a.ID, JobID: a.JobID, JobTitle: jobTitle, Name: a.Name, Mobile: a.Mobile,
		Email: a.Email, Message: a.Message, ResumeName: a.ResumeName, HasResume: a.ResumeKey != "",
		Status: a.Status, Remarks: a.Remarks, CreatedAt: formatTime(a.CreatedAt),
	}
}

// ListApplications returns career applications for the console.
func (s *SiteService) ListApplications(ctx context.Context, q dto.ApplicationListQuery) ([]dto.JobApplicationResponse, *dto.Meta, error) {
	page, perPage := normalizePage(q.Page, q.PerPage)
	rows, total, err := s.site.ListApplications(ctx, repositories.ApplicationFilter{
		JobID: q.JobID, Status: strings.ToUpper(strings.TrimSpace(q.Status)),
		Search: strings.TrimSpace(q.Search), Offset: (page - 1) * perPage, Limit: perPage,
	})
	if err != nil {
		return nil, nil, Internal("load applications", err)
	}
	out := make([]dto.JobApplicationResponse, 0, len(rows))
	for i := range rows {
		out = append(out, toApplicationResponse(&rows[i], ""))
	}
	return out, newMeta(page, perPage, total), nil
}

// UpdateApplication records how an application was handled.
func (s *SiteService) UpdateApplication(ctx context.Context, id uint, req dto.UpdateApplicationRequest) error {
	if err := s.site.UpdateApplication(ctx, id, map[string]any{
		"status": req.Status, "remarks": strings.TrimSpace(req.Remarks),
	}); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return NotFound("Application not found")
		}
		return Internal("update application", err)
	}
	return nil
}

// OpenResume streams an applicant's resume to an administrator. Resumes are
// never reachable through the public uploads route.
func (s *SiteService) OpenResume(ctx context.Context, id uint) (io.ReadCloser, *models.JobApplication, error) {
	app, err := s.site.GetApplication(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, nil, NotFound("Application not found")
		}
		return nil, nil, Internal("load application", err)
	}
	if app.ResumeKey == "" {
		return nil, nil, NotFound("This application has no resume")
	}
	r, err := s.store.Open(ctx, app.ResumeKey)
	if err != nil {
		return nil, nil, NotFound("The resume file could not be found")
	}
	return r, app, nil
}

// --- Settings ------------------------------------------------------------------

// Settings returns the central contact details and which features are on.
func (s *SiteService) Settings(ctx context.Context) (*dto.SiteSettingsResponse, error) {
	stored, err := s.site.Settings(ctx)
	if err != nil {
		return nil, Internal("load settings", err)
	}
	get := func(key string) string {
		if v, ok := stored[key]; ok {
			return v
		}
		return settingDefaults[key]
	}
	return &dto.SiteSettingsResponse{
		ContactPhone:     get(models.SettingContactPhone),
		WhatsAppNumber:   get(models.SettingWhatsAppNumber),
		BusinessEmail:    get(models.SettingBusinessEmail),
		Domain:           get(models.SettingDomain),
		GrievanceContact: get(models.SettingGrievance),
		ServiceArea:      get(models.SettingServiceArea),
		AgentRERANumber:  AgentRERANumber,
		Features: dto.SiteFeatures{
			MobileOTP: s.cfg.OTP.MobileEnabled,
			EmailOTP:  true,
		},
		Payments: dto.PaymentSettings{Enabled: false},
	}, nil
}

// UpdateSettings saves the fields that were sent.
func (s *SiteService) UpdateSettings(ctx context.Context, req dto.UpdateSiteSettingsRequest) (*dto.SiteSettingsResponse, error) {
	values := map[string]string{}
	set := func(key string, v *string) {
		if v != nil {
			values[key] = strings.TrimSpace(*v)
		}
	}
	set(models.SettingContactPhone, req.ContactPhone)
	set(models.SettingWhatsAppNumber, req.WhatsAppNumber)
	set(models.SettingBusinessEmail, req.BusinessEmail)
	set(models.SettingDomain, req.Domain)
	set(models.SettingGrievance, req.GrievanceContact)
	set(models.SettingServiceArea, req.ServiceArea)

	if email := values[models.SettingBusinessEmail]; email != "" && !strings.Contains(email, "@") {
		return nil, Invalid("Enter a valid business email address")
	}
	for _, key := range []string{models.SettingContactPhone, models.SettingWhatsAppNumber} {
		if v, ok := values[key]; ok && v != "" && len(digitsOnly(v)) < 10 {
			return nil, Invalid("Enter a full phone number, for example +91 9373238195")
		}
	}
	if len(values) > 0 {
		if err := s.site.SaveSettings(ctx, values); err != nil {
			return nil, Internal("save settings", err)
		}
	}
	return s.Settings(ctx)
}

// CentralWhatsApp is the number every WhatsApp action uses, in the digits-only
// form wa.me expects.
func (s *SiteService) CentralWhatsApp(ctx context.Context) string {
	settings, err := s.Settings(ctx)
	if err != nil {
		return ""
	}
	number := settings.WhatsAppNumber
	if number == "" {
		number = settings.ContactPhone
	}
	return digitsOnly(number)
}

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// --- Dashboard -----------------------------------------------------------------

// LaunchStats gathers the counts the business asked for on the dashboard.
func (s *SiteService) LaunchStats(ctx context.Context) (*dto.LaunchStats, error) {
	out := &dto.LaunchStats{}
	now := time.Now()
	public := []models.PropertyStatus{models.PropertyStatusApproved, models.PropertyStatusPublished}
	counts := []struct {
		dst   *int64
		model any
		where string
		args  []any
	}{
		{&out.ProjectsTotal, &models.Property{}, "is_project = ?", []any{true}},
		{&out.ProjectsActive, &models.Property{}, "is_project = ? AND property_status IN ?", []any{true, public}},
		{&out.ListingsTotal, &models.Property{}, "is_project = ?", []any{false}},
		{&out.ListingsActive, &models.Property{}, "is_project = ? AND property_status IN ? AND availability_status IN ?",
			[]any{false, public, []models.AvailabilityStatus{models.AvailabilityAvailable, models.AvailabilityReserved}}},
		{&out.RentListings, &models.Property{}, "is_project = ? AND purpose = ?", []any{false, models.PurposeRent}},
		{&out.SellListings, &models.Property{}, "is_project = ? AND purpose = ?", []any{false, models.PurposeBuy}},
		{&out.ReportedListings, &models.PropertyReport{}, "status IN ?", []any{[]models.ReportStatus{models.ReportOpen, models.ReportReviewing}}},
		{&out.ExpiringSoon, &models.Property{}, "listing_expiry_date BETWEEN ? AND ? AND availability_status = ? AND property_status = ?",
			[]any{now, now.AddDate(0, 0, 7), models.AvailabilityAvailable, models.PropertyStatusPublished}},
		{&out.Expired, &models.Property{}, "listing_expiry_date < ? AND availability_status = ?", []any{now, models.AvailabilityInactive}},
		{&out.CareerApplications, &models.JobApplication{}, "", nil},
	}
	for _, c := range counts {
		n, err := s.site.CountRows(ctx, c.model, c.where, c.args...)
		if err != nil {
			return nil, Internal("count dashboard figures", err)
		}
		*c.dst = n
	}

	// Enquiries: property enquiries plus general enquiries from the site
	// forms; the broker page's form is counted separately.
	inquiries, err := s.site.CountRows(ctx, &models.Inquiry{}, "")
	if err != nil {
		return nil, Internal("count enquiries", err)
	}
	general, err := s.site.CountRows(ctx, &models.Lead{}, "source <> ?", models.LeadSourceBroker)
	if err != nil {
		return nil, Internal("count enquiries", err)
	}
	broker, err := s.site.CountRows(ctx, &models.Lead{}, "source = ?", models.LeadSourceBroker)
	if err != nil {
		return nil, Internal("count enquiries", err)
	}
	out.CustomerEnquiries, out.BrokerEnquiries = inquiries+general, broker

	if out.BrochureDownloads, err = s.site.CountBrochureDownloads(ctx); err != nil {
		return nil, Internal("count brochure downloads", err)
	}

	// Registrations by kind of account.
	customers, err := s.site.CountRows(ctx, &models.UserRole{},
		"role_id IN (SELECT id FROM roles WHERE code = ?)", "CUSTOMER")
	if err != nil {
		return nil, Internal("count registrations", err)
	}
	out.CustomerRegistrations = customers
	if out.BrokerRegistrations, err = s.site.CountRows(ctx, &models.Client{}, "profile_type = ?", models.ProfileAgent); err != nil {
		return nil, Internal("count registrations", err)
	}
	if out.OwnerRegistrations, err = s.site.CountRows(ctx, &models.Client{}, "profile_type = ?", models.ProfileOwner); err != nil {
		return nil, Internal("count registrations", err)
	}
	return out, nil
}

// --- Poster type -----------------------------------------------------------------

// SetIdentity lets a poster-type change update the account's role and IDs.
func (s *SiteService) SetIdentity(ids repositories.IdentityRepository) { s.ids = ids }

// SetPosterType lets an administrator verify, or correct, whether a listing
// account is an owner or a broker. The public listing label follows it.
func (s *SiteService) SetPosterType(ctx context.Context, clientID, adminID uint, req dto.SetPosterTypeRequest) (*dto.ClientResponse, error) {
	client, err := s.accounts.GetClient(ctx, clientID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, NotFound("Listing account not found")
		}
		return nil, Internal("load listing account", err)
	}
	client.ProfileType = models.ProfileType(req.ProfileType)
	client.PosterTypeVerified = req.Verified
	if err := s.accounts.UpdateClient(ctx, client); err != nil {
		return nil, Internal("update listing account", err)
	}
	// The role follows the type: an owner corrected to broker becomes a
	// Broker account, and gets a broker ID (the owner ID stays on record).
	if s.ids != nil {
		if _, err := s.ids.SyncListerRole(ctx, client.UserID); err != nil {
			return nil, Internal("update role", err)
		}
		if _, err := s.ids.EnsureAccountIDs(ctx, client.UserID); err != nil {
			return nil, Internal("issue NestSpace ID", err)
		}
	}
	logger.Log.Info("poster type set", "client_id", clientID, "admin_id", adminID,
		"profile_type", req.ProfileType, "verified", req.Verified)
	resp := ToClientResponse(client)
	return &resp, nil
}

// notifyAdmins puts a notice in every administrator's list and emails the
// configured lead address.
func (s *SiteService) notifyAdmins(ctx context.Context, title, body, link string) {
	admins, _, err := s.users.List(ctx, repositories.UserFilter{RoleCode: "ADMIN", Limit: 50})
	if err != nil {
		logger.Log.Warn("could not load administrators", "error", err)
	}
	for _, admin := range admins {
		if err := s.accounts.CreateNotification(ctx, &models.Notification{
			UserID: admin.ID, Type: models.NotificationTypeInApp,
			Title: title, Message: body, Link: link,
		}); err != nil {
			logger.Log.Warn("could not create notification", "user_id", admin.ID, "error", err)
		}
	}
	to := strings.TrimSpace(s.cfg.App.LeadEmail)
	if to == "" {
		return
	}
	msg := notification.Message{To: to, Subject: title, Body: body}
	go func() {
		sendCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		if err := s.notifier.Send(sendCtx, notification.ChannelEmail, msg); err != nil {
			logger.Log.Error("administrator email failed", "error", err)
		}
	}()
}
