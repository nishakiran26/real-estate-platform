package dto

// --- Brochure access ---------------------------------------------------------

// BrochureCodeRequest starts brochure access: a name and an email address,
// which receives a one-time code. No account is needed.
type BrochureCodeRequest struct {
	Name       string `json:"name" validate:"required,min=2,max=255"`
	Email      string `json:"email" validate:"required,email"`
	DocumentID uint   `json:"document_id"`
}

// BrochureVerifyRequest completes it with the emailed code.
type BrochureVerifyRequest struct {
	Email string `json:"email" validate:"required,email"`
	Code  string `json:"code" validate:"required,len=6"`
}

// BrochureAccessResponse carries the short-lived download link released once
// the code is verified.
type BrochureAccessResponse struct {
	DownloadURL string `json:"download_url"`
	ExpiresIn   int    `json:"expires_in"`
	FileName    string `json:"file_name"`
}

// BrochureRequestResponse is one row of the administrator's brochure report.
type BrochureRequestResponse struct {
	ID             uint   `json:"id"`
	PropertyID     uint   `json:"property_id"`
	PropertyName   string `json:"property_name"`
	Name           string `json:"name"`
	Email          string `json:"email"`
	Verified       bool   `json:"verified"`
	VerifiedAt     string `json:"verified_at,omitempty"`
	DownloadCount  int    `json:"download_count"`
	LastDownloadAt string `json:"last_download_at,omitempty"`
	CreatedAt      string `json:"created_at"`
}

// BrochureListQuery filters that report.
type BrochureListQuery struct {
	Page       int    `query:"page"`
	PerPage    int    `query:"per_page"`
	PropertyID uint   `query:"property_id"`
	Search     string `query:"q"`
	Verified   string `query:"verified"`
}

// --- Careers -----------------------------------------------------------------

// JobRequest creates or edits a vacancy. Salary is optional and shown only
// when entered.
type JobRequest struct {
	Title          string `json:"title" validate:"required,min=2,max=200"`
	Description    string `json:"description" validate:"omitempty,max=10000"`
	Eligibility    string `json:"eligibility" validate:"omitempty,max=5000"`
	Location       string `json:"location" validate:"omitempty,max=200"`
	EmploymentType string `json:"employment_type" validate:"omitempty,max=50"`
	Salary         string `json:"salary" validate:"omitempty,max=100"`
	Status         string `json:"status" validate:"omitempty,oneof=OPEN CLOSED"`
	DisplayOrder   int    `json:"display_order"`
}

// JobResponse is a vacancy as shown on the Career page and in the console.
type JobResponse struct {
	ID             uint   `json:"id"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	Eligibility    string `json:"eligibility"`
	Location       string `json:"location"`
	EmploymentType string `json:"employment_type"`
	Salary         string `json:"salary,omitempty"`
	Status         string `json:"status"`
	DisplayOrder   int    `json:"display_order"`
	CreatedAt      string `json:"created_at"`
}

// JobApplicationRequest is the text part of a career application; the resume
// arrives as a file in the same multipart form.
type JobApplicationRequest struct {
	JobID   uint   `form:"job_id"`
	Name    string `form:"name" validate:"required,min=2,max=255"`
	Mobile  string `form:"mobile" validate:"required,mobile"`
	Email   string `form:"email" validate:"required,email"`
	Message string `form:"message" validate:"omitempty,max=3000"`
}

// JobApplicationResponse is one application as the administrator sees it.
type JobApplicationResponse struct {
	ID         uint   `json:"id"`
	JobID      *uint  `json:"job_id"`
	JobTitle   string `json:"job_title"`
	Name       string `json:"name"`
	Mobile     string `json:"mobile"`
	Email      string `json:"email"`
	Message    string `json:"message"`
	ResumeName string `json:"resume_name"`
	HasResume  bool   `json:"has_resume"`
	Status     string `json:"status"`
	Remarks    string `json:"remarks"`
	CreatedAt  string `json:"created_at"`
}

// ApplicationListQuery filters applications.
type ApplicationListQuery struct {
	Page    int    `query:"page"`
	PerPage int    `query:"per_page"`
	JobID   uint   `query:"job_id"`
	Status  string `query:"status"`
	Search  string `query:"q"`
}

// UpdateApplicationRequest records how an application was handled.
type UpdateApplicationRequest struct {
	Status  string `json:"status" validate:"required,oneof=NEW SHORTLISTED REJECTED HIRED"`
	Remarks string `json:"remarks" validate:"omitempty,max=2000"`
}

// --- Settings ----------------------------------------------------------------

// SiteSettingsResponse is what the site needs to show the central contact
// details. Empty values are not decided yet and are simply not shown.
type SiteSettingsResponse struct {
	ContactPhone     string          `json:"contact_phone"`
	WhatsAppNumber   string          `json:"whatsapp_number"`
	BusinessEmail    string          `json:"business_email"`
	Domain           string          `json:"domain"`
	GrievanceContact string          `json:"grievance_contact"`
	ServiceArea      string          `json:"service_area"`
	AgentRERANumber  string          `json:"agent_rera_number"`
	Features         SiteFeatures    `json:"features"`
	Payments         PaymentSettings `json:"payments"`
}

// SiteFeatures tells the site which optional journeys are switched on.
type SiteFeatures struct {
	MobileOTP bool `json:"mobile_otp"`
	EmailOTP  bool `json:"email_otp"`
}

// PaymentSettings is always disabled at launch: paid features exist only as a
// future option and need explicit approval and configuration.
type PaymentSettings struct {
	Enabled bool `json:"enabled"`
}

// UpdateSiteSettingsRequest edits the central contact details. Pointers keep
// an omitted field unchanged.
type UpdateSiteSettingsRequest struct {
	ContactPhone     *string `json:"contact_phone" validate:"omitempty,max=30"`
	WhatsAppNumber   *string `json:"whatsapp_number" validate:"omitempty,max=30"`
	BusinessEmail    *string `json:"business_email" validate:"omitempty,max=255"`
	Domain           *string `json:"domain" validate:"omitempty,max=255"`
	GrievanceContact *string `json:"grievance_contact" validate:"omitempty,max=500"`
	ServiceArea      *string `json:"service_area" validate:"omitempty,max=200"`
}

// --- Dashboard ---------------------------------------------------------------

// LaunchStats are the counts the business asked to see on the dashboard.
type LaunchStats struct {
	ProjectsTotal         int64 `json:"projects_total"`
	ProjectsActive        int64 `json:"projects_active"`
	ListingsTotal         int64 `json:"listings_total"`
	ListingsActive        int64 `json:"listings_active"`
	RentListings          int64 `json:"rent_listings"`
	SellListings          int64 `json:"sell_listings"`
	CustomerEnquiries     int64 `json:"customer_enquiries"`
	BrokerEnquiries       int64 `json:"broker_enquiries"`
	BrochureDownloads     int64 `json:"brochure_downloads"`
	CustomerRegistrations int64 `json:"customer_registrations"`
	BrokerRegistrations   int64 `json:"broker_registrations"`
	OwnerRegistrations    int64 `json:"owner_registrations"`
	ReportedListings      int64 `json:"reported_listings"`
	ExpiringSoon          int64 `json:"expiring_soon"`
	Expired               int64 `json:"expired"`
	CareerApplications    int64 `json:"career_applications"`
}

// SetPosterTypeRequest lets an administrator verify or correct whether a
// listing account is an owner or a broker.
type SetPosterTypeRequest struct {
	ProfileType string `json:"profile_type" validate:"required,oneof=OWNER AGENT BUILDER"`
	Verified    bool   `json:"verified"`
}
