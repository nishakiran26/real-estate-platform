package models

import "time"

// BrochureRequest records a visitor who asked for a project brochure. Access is
// released only after the visitor proves control of the email address with a
// one-time code; an account is never required. Each row is also the audit
// trail the administrator reports on.
type BrochureRequest struct {
	BaseModel
	PropertyID uint  `gorm:"index;not null" json:"property_id"`
	DocumentID uint  `gorm:"index;not null" json:"document_id"`
	UserID     *uint `gorm:"index" json:"user_id"`

	Name  string `gorm:"size:255;not null" json:"name"`
	Email string `gorm:"size:255;index;not null" json:"email"`

	// VerifiedAt is set once the code is accepted. Until then the brochure is
	// not released.
	VerifiedAt *time.Time `json:"verified_at"`
	// TokenHash is the digest of the short-lived download token handed back
	// after verification; the token itself is never stored.
	TokenHash      string     `gorm:"size:64;index" json:"-"`
	TokenExpiresAt *time.Time `json:"-"`

	DownloadCount  int        `gorm:"default:0" json:"download_count"`
	LastDownloadAt *time.Time `json:"last_download_at"`
	IPAddress      string     `gorm:"size:45" json:"-"`

	Property Property `gorm:"foreignKey:PropertyID" json:"property,omitempty"`
}

// Job is a vacancy shown on the Career page. Salary is shown only when the
// administrator enters one.
type Job struct {
	BaseModel
	Title          string `gorm:"size:200;not null" json:"title"`
	Description    string `gorm:"type:text" json:"description"`
	Eligibility    string `gorm:"type:text" json:"eligibility"`
	Location       string `gorm:"size:200" json:"location"`
	EmploymentType string `gorm:"size:50" json:"employment_type"`
	Salary         string `gorm:"size:100" json:"salary"`
	// Status is OPEN or CLOSED. Only open vacancies are public.
	Status       string `gorm:"size:20;index;default:OPEN;not null" json:"status"`
	DisplayOrder int    `gorm:"default:0" json:"display_order"`
}

// JobApplication is a candidate's application, for a vacancy or (JobID nil) a
// general one. The resume is stored privately and served only to
// administrators.
type JobApplication struct {
	BaseModel
	JobID   *uint  `gorm:"index" json:"job_id"`
	Name    string `gorm:"size:255;not null" json:"name"`
	Mobile  string `gorm:"size:15;not null" json:"mobile"`
	Email   string `gorm:"size:255;not null" json:"email"`
	Message string `gorm:"type:text" json:"message"`

	ResumeKey      string `gorm:"size:512" json:"-"`
	ResumeName     string `gorm:"size:255" json:"resume_name"`
	ResumeMimeType string `gorm:"size:100" json:"resume_mime_type"`

	// Status is NEW, SHORTLISTED, REJECTED or HIRED.
	Status    string `gorm:"size:20;index;default:NEW;not null" json:"status"`
	Remarks   string `gorm:"type:text" json:"remarks"`
	IPAddress string `gorm:"size:45" json:"-"`

	Job *Job `gorm:"foreignKey:JobID" json:"job,omitempty"`
}

// SiteSetting is one administrator-editable setting: the central contact
// number, the business email, the domain. Keeping them in the database means
// they change without a redeploy, and a value that is not yet decided is
// simply empty rather than invented.
type SiteSetting struct {
	BaseModel
	Key   string `gorm:"size:100;uniqueIndex;not null" json:"key"`
	Value string `gorm:"type:text" json:"value"`
}

// Job and application states.
const (
	JobOpen   = "OPEN"
	JobClosed = "CLOSED"

	ApplicationNew         = "NEW"
	ApplicationShortlisted = "SHORTLISTED"
	ApplicationRejected    = "REJECTED"
	ApplicationHired       = "HIRED"
)

// Setting keys. Each has a default in the settings service.
const (
	SettingContactPhone   = "contact_phone"
	SettingWhatsAppNumber = "whatsapp_number"
	SettingBusinessEmail  = "business_email"
	SettingDomain         = "domain"
	SettingGrievance      = "grievance_contact"
	SettingServiceArea    = "service_area"
)
