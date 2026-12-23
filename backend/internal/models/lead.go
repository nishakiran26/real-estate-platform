package models

import (
	"fmt"
	"time"
)

// Lead is one customer in the NestSpace CRM: the profile the sales team works
// from the first enquiry to the deal. Every way a customer reaches out — the
// homepage popup, the contact and broker forms, a property enquiry, a visit
// request, a brochure request, a WhatsApp or Call button — is recorded as a
// LeadEnquiry, and enquiries from the same mobile number (or, without one, the
// same email address) land on the same Lead rather than creating duplicates.
//
// It is separate from Inquiry, which belongs to one property and can be passed
// on to that property's lister; a Lead stays with the NestSpace team.
type Lead struct {
	BaseModel

	// Requirement is what the visitor first asked for: 1 BHK, Villa and so on.
	Requirement string `gorm:"size:50" json:"requirement"`
	// Purpose is BUY, RENT or SELL when the visitor said; empty when they did not.
	Purpose string `gorm:"size:10" json:"purpose"`
	// Budget is stored as its label ("₹50 L – ₹1 Cr") because the bands can
	// change and an old lead must still read correctly.
	Budget string `gorm:"size:100" json:"budget"`
	// Location is the preferred area, as typed.
	Location string `gorm:"size:200" json:"location"`
	// PropertyType is what the sales team records the customer wants: a flat,
	// a villa, a plot. It starts as the requirement and is edited freely.
	PropertyType string `gorm:"size:50" json:"property_type"`

	Name   string `gorm:"size:255;not null" json:"name"`
	Mobile string `gorm:"size:15;index;not null" json:"mobile"`
	Email  string `gorm:"size:255;index" json:"email"`
	// Message is what the customer wrote the first time.
	Message string `gorm:"type:text" json:"message"`

	// Source is where the first enquiry came from (see LeadSource*).
	Source string `gorm:"size:30;index;not null" json:"source"`
	// Stage is the lead's place in the sales pipeline (see LeadStage*). The
	// column keeps its original name, status, so existing rows carry over.
	Stage string `gorm:"column:status;size:20;index;default:NEW_LEAD;not null" json:"stage"`
	// SubStatus is the outcome within the stage, in the team's own words:
	// "Budget mismatch", "Revisit planned".
	SubStatus  string `gorm:"size:100" json:"sub_status"`
	CallStatus string `gorm:"size:30" json:"call_status"`
	// Priority is HOT, WARM or COLD; empty until someone decides.
	Priority string `gorm:"size:10;index" json:"priority"`
	// PlannedVisitDay is the day of the week the customer would like to visit.
	PlannedVisitDay string `gorm:"size:20" json:"planned_visit_day"`
	// SiteVisitDate is the date of the next site visit or revisit.
	SiteVisitDate *time.Time `gorm:"type:date;index" json:"site_visit_date"`
	// NextFollowUpAt is when the team should next contact the customer.
	NextFollowUpAt *time.Time `gorm:"index" json:"next_follow_up_at"`
	// FollowUpRemindedAt records the reminder already sent for NextFollowUpAt,
	// so each follow-up is reminded once.
	FollowUpRemindedAt *time.Time `json:"-"`
	// AssignedToID is the sales executive (an administrator account) who owns
	// the lead.
	AssignedToID *uint `gorm:"index" json:"assigned_to_id"`
	// Remarks are the client remarks: the standing summary of what the customer
	// said. The dated history lives in LeadNote.
	Remarks string `gorm:"type:text" json:"remarks"`

	// PropertyID is the listing the customer last enquired about, if any.
	PropertyID    *uint      `gorm:"index" json:"property_id"`
	EnquiryCount  int        `gorm:"default:1;not null" json:"enquiry_count"`
	LastEnquiryAt *time.Time `gorm:"index" json:"last_enquiry_at"`

	// Version goes up on every change and SheetVersion records the version last
	// written to Google Sheets, so a lead edited while a sync is in flight is
	// sent again rather than wrongly marked as synced.
	Version       uint       `gorm:"default:1;not null" json:"-"`
	SheetVersion  uint       `gorm:"default:0;not null" json:"-"`
	SheetSyncedAt *time.Time `json:"-"`
	SheetError    string     `gorm:"size:500" json:"-"`
	SheetAttempts int        `gorm:"default:0;not null" json:"-"`
	SheetRetryAt  *time.Time `json:"-"`

	UserID    *uint  `gorm:"index" json:"user_id"`
	IPAddress string `gorm:"size:45" json:"-"`

	AssignedTo *User     `gorm:"foreignKey:AssignedToID" json:"assigned_to,omitempty"`
	Property   *Property `gorm:"foreignKey:PropertyID" json:"property,omitempty"`
}

// Code is the Lead ID shown to the team and written to Google Sheets. It is
// derived from the database id, so it is unique and never changes.
func (l *Lead) Code() string { return LeadCode(l.ID) }

// LeadCode formats a lead's database id as its Lead ID.
func LeadCode(id uint) string { return fmt.Sprintf("NS-%05d", id) }

// Lead sources: where an enquiry or contact attempt came from.
const (
	LeadSourceHomePopup = "HOME_POPUP"
	LeadSourceBroker    = "BROKER"
	LeadSourceContact   = "CONTACT"
	LeadSourceProperty  = "PROPERTY_ENQUIRY"
	LeadSourceVisit     = "VISIT_REQUEST"
	LeadSourceBrochure  = "BROCHURE"
	LeadSourceWhatsApp  = "WHATSAPP"
	LeadSourceCall      = "CALL"
	LeadSourceEmail     = "EMAIL"
	// LeadSourceManual is a lead the team added by hand: a walk-in, a call
	// to the office, a referral.
	LeadSourceManual = "MANUAL"
)

// Lead stages, in pipeline order. DEAL_CLOSED and LOST end the pipeline.
const (
	LeadStageNew         = "NEW_LEAD"
	LeadStageContacted   = "CONTACTED"
	LeadStageInterested  = "INTERESTED"
	LeadStageSiteVisit   = "SITE_VISIT"
	LeadStageNegotiation = "NEGOTIATION"
	LeadStageBooking     = "BOOKING"
	LeadStageClosed      = "DEAL_CLOSED"
	LeadStageLost        = "LOST"
)

// LeadStages lists the stages in pipeline order.
var LeadStages = []string{
	LeadStageNew, LeadStageContacted, LeadStageInterested, LeadStageSiteVisit,
	LeadStageNegotiation, LeadStageBooking, LeadStageClosed, LeadStageLost,
}

// LeadIsOpen reports whether a lead in this stage still needs following up.
func LeadIsOpen(stage string) bool {
	return stage != LeadStageClosed && stage != LeadStageLost
}

// Call statuses: the result of the last call to the customer.
var LeadCallStatuses = []string{
	"NOT_CALLED", "CONNECTED", "NOT_ANSWERED", "BUSY", "SWITCHED_OFF",
	"NOT_REACHABLE", "CALL_BACK_LATER", "WRONG_NUMBER",
}

// Priorities.
var LeadPriorities = []string{"HOT", "WARM", "COLD"}

// LeadEnquiry is one enquiry or contact attempt: a form sent, a WhatsApp or
// Call button pressed. It keeps whatever the customer gave at that moment.
// An attempt from a visitor who left no contact details has no Lead.
type LeadEnquiry struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`

	LeadID *uint  `gorm:"index" json:"lead_id"`
	Source string `gorm:"size:30;index;not null" json:"source"`

	PropertyID *uint `gorm:"index" json:"property_id"`
	// InquiryID links a property enquiry; it is unique so the one-time copy of
	// older enquiries into the CRM can be run safely more than once.
	InquiryID *uint `gorm:"uniqueIndex" json:"inquiry_id"`

	Name        string `gorm:"size:255" json:"name"`
	Mobile      string `gorm:"size:15;index" json:"mobile"`
	Email       string `gorm:"size:255" json:"email"`
	Requirement string `gorm:"size:50" json:"requirement"`
	Budget      string `gorm:"size:100" json:"budget"`
	Location    string `gorm:"size:200" json:"location"`
	Message     string `gorm:"type:text" json:"message"`
	// Page is where on the site a button was pressed.
	Page string `gorm:"size:255" json:"page"`

	UserID    *uint  `gorm:"index" json:"user_id"`
	SessionID string `gorm:"size:64;index" json:"-"`
	IPAddress string `gorm:"size:45" json:"-"`
	// SeenAt is when an administrator marked it seen in New Enquiries.
	SeenAt *time.Time `gorm:"index" json:"seen_at"`

	Lead     *Lead     `gorm:"foreignKey:LeadID" json:"lead,omitempty"`
	Property *Property `gorm:"foreignKey:PropertyID" json:"property,omitempty"`
}

// LeadNote is one dated entry in a lead's history: a call, a meeting, a
// requirement, or a change the system recorded. Notes are never edited or
// deleted, so the history stays complete.
type LeadNote struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
	LeadID    uint      `gorm:"index;not null" json:"lead_id"`
	// Kind is NOTE, CALL, MEETING, REQUIREMENT, SITE_VISIT or SYSTEM.
	Kind     string `gorm:"size:20;not null" json:"kind"`
	Body     string `gorm:"type:text;not null" json:"body"`
	AuthorID *uint  `json:"author_id"`
	// AuthorName is kept with the note so the history still reads correctly
	// if the account is later renamed or removed.
	AuthorName string `gorm:"size:255" json:"author_name"`
}

// Note kinds.
const (
	LeadNoteNote        = "NOTE"
	LeadNoteCall        = "CALL"
	LeadNoteMeeting     = "MEETING"
	LeadNoteRequirement = "REQUIREMENT"
	LeadNoteSiteVisit   = "SITE_VISIT"
	LeadNoteSystem      = "SYSTEM"
)

// LeadNoteKinds are the kinds a person can choose; SYSTEM is written by the
// platform only.
var LeadNoteKinds = []string{LeadNoteNote, LeadNoteCall, LeadNoteMeeting, LeadNoteRequirement, LeadNoteSiteVisit}
