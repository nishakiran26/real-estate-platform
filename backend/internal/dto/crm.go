package dto

// CRMLeadResponse is one customer profile as the sales team sees it.
type CRMLeadResponse struct {
	ID     uint   `json:"id"`
	LeadID string `json:"lead_id"`
	// LeadDate is when the customer first got in touch.
	LeadDate      string `json:"lead_date"`
	LastEnquiryAt string `json:"last_enquiry_at"`
	EnquiryCount  int    `json:"enquiry_count"`

	Name         string `json:"name"`
	Mobile       string `json:"mobile"`
	Email        string `json:"email"`
	Source       string `json:"source"`
	Requirement  string `json:"requirement"`
	Purpose      string `json:"purpose"`
	PropertyType string `json:"property_type"`
	Location     string `json:"location"`
	Budget       string `json:"budget"`
	Message      string `json:"message"`

	CallStatus      string `json:"call_status"`
	Stage           string `json:"stage"`
	SubStatus       string `json:"sub_status"`
	Priority        string `json:"priority"`
	PlannedVisitDay string `json:"planned_visit_day"`
	// SiteVisitDate is YYYY-MM-DD; NextFollowUpAt is YYYY-MM-DDTHH:MM in
	// Indian time, the form a date-time input takes.
	SiteVisitDate  string `json:"site_visit_date"`
	NextFollowUpAt string `json:"next_follow_up_at"`
	// FollowUpState is "", "today", "overdue" or "upcoming".
	FollowUpState string `json:"follow_up_state"`
	AssignedToID  *uint  `json:"assigned_to_id"`
	AssignedTo    string `json:"assigned_to"`
	Remarks       string `json:"remarks"`

	Property  *CRMPropertyRef `json:"property,omitempty"`
	CreatedAt string          `json:"created_at"`
	UpdatedAt string          `json:"updated_at"`
}

// CRMPropertyRef names the listing an enquiry was about.
type CRMPropertyRef struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	IsProject bool   `json:"is_project"`
}

// CRMLeadDetail is a profile with its full history.
type CRMLeadDetail struct {
	CRMLeadResponse
	Notes     []CRMNoteResponse    `json:"notes"`
	Enquiries []CRMEnquiryResponse `json:"enquiries"`
}

// CRMNoteResponse is one dated history entry.
type CRMNoteResponse struct {
	ID         uint   `json:"id"`
	Kind       string `json:"kind"`
	Body       string `json:"body"`
	AuthorName string `json:"author_name"`
	CreatedAt  string `json:"created_at"`
}

// CRMEnquiryResponse is one enquiry or contact attempt.
type CRMEnquiryResponse struct {
	ID          uint            `json:"id"`
	Source      string          `json:"source"`
	Name        string          `json:"name"`
	Mobile      string          `json:"mobile"`
	Email       string          `json:"email"`
	Requirement string          `json:"requirement"`
	Budget      string          `json:"budget"`
	Location    string          `json:"location"`
	Message     string          `json:"message"`
	Page        string          `json:"page"`
	Property    *CRMPropertyRef `json:"property,omitempty"`
	// LeadID and LeadCode link to the customer profile; both are empty for a
	// visitor who left no contact details.
	LeadID    *uint  `json:"lead_id"`
	LeadCode  string `json:"lead_code"`
	LeadStage string `json:"lead_stage"`
	Seen      bool   `json:"seen"`
	CreatedAt string `json:"created_at"`
}

// CRMLeadQuery filters the customer list.
type CRMLeadQuery struct {
	Page     int    `query:"page"`
	PerPage  int    `query:"per_page"`
	Stage    string `query:"stage"`
	Priority string `query:"priority"`
	Source   string `query:"source"`
	// Assigned is an administrator's id, "none" for unassigned, or empty.
	Assigned string `query:"assigned"`
	// Due is new, today, overdue or visits.
	Due    string `query:"due"`
	Search string `query:"q"`
}

// CRMEnquiryQuery filters New Enquiries.
type CRMEnquiryQuery struct {
	Page    int    `query:"page"`
	PerPage int    `query:"per_page"`
	Unseen  bool   `query:"unseen"`
	Source  string `query:"source"`
	Search  string `query:"q"`
}

// UpdateCRMLeadRequest saves the whole profile form at once.
type UpdateCRMLeadRequest struct {
	Name            string `json:"name" validate:"required,min=2,max=255"`
	Mobile          string `json:"mobile" validate:"omitempty,mobile"`
	Email           string `json:"email" validate:"omitempty,email,max=255"`
	PropertyType    string `json:"property_type" validate:"omitempty,max=50"`
	Location        string `json:"location" validate:"omitempty,max=200"`
	Budget          string `json:"budget" validate:"omitempty,max=100"`
	CallStatus      string `json:"call_status" validate:"omitempty,max=30"`
	Stage           string `json:"stage" validate:"required,max=20"`
	SubStatus       string `json:"sub_status" validate:"omitempty,max=100"`
	Priority        string `json:"priority" validate:"omitempty,oneof=HOT WARM COLD"`
	PlannedVisitDay string `json:"planned_visit_day" validate:"omitempty,max=20"`
	SiteVisitDate   string `json:"site_visit_date" validate:"omitempty,datetime=2006-01-02"`
	NextFollowUpAt  string `json:"next_follow_up_at" validate:"omitempty,max=25"`
	// AssignedToID 0 or absent leaves the lead unassigned.
	AssignedToID *uint  `json:"assigned_to_id"`
	Remarks      string `json:"remarks" validate:"omitempty,max=5000"`
}

// CreateCRMLeadRequest adds a customer by hand: a walk-in or a phone call.
type CreateCRMLeadRequest struct {
	Name         string `json:"name" validate:"required,min=2,max=255"`
	Mobile       string `json:"mobile" validate:"required,mobile"`
	Email        string `json:"email" validate:"omitempty,email,max=255"`
	PropertyType string `json:"property_type" validate:"omitempty,max=50"`
	Location     string `json:"location" validate:"omitempty,max=200"`
	Budget       string `json:"budget" validate:"omitempty,max=100"`
	Remarks      string `json:"remarks" validate:"omitempty,max=5000"`
}

// AddCRMNoteRequest records a call, meeting or requirement. A follow-up
// date, if given, becomes the lead's next follow-up.
type AddCRMNoteRequest struct {
	Kind           string `json:"kind" validate:"required,max=20"`
	Body           string `json:"body" validate:"required,min=1,max=5000"`
	NextFollowUpAt string `json:"next_follow_up_at" validate:"omitempty,max=25"`
}

// MarkEnquiriesSeenRequest marks some enquiries, or all of them, as seen.
type MarkEnquiriesSeenRequest struct {
	IDs []uint `json:"ids"`
	All bool   `json:"all"`
}

// CRMSummary feeds the dashboard and the menu badge.
type CRMSummary struct {
	UnseenEnquiries  int64             `json:"unseen_enquiries"`
	NewLeads         int64             `json:"new_leads"`
	TodaysFollowUps  int64             `json:"todays_follow_ups"`
	OverdueFollowUps int64             `json:"overdue_follow_ups"`
	TodaysVisits     int64             `json:"todays_visits"`
	UpcomingVisits   int64             `json:"upcoming_visits"`
	Today            []CRMLeadResponse `json:"today"`
	Overdue          []CRMLeadResponse `json:"overdue"`
	Visits           []CRMLeadResponse `json:"visits"`
	Sheets           SheetSyncStatus   `json:"sheets"`
}

// SheetSyncStatus reports the Google Sheets sync.
type SheetSyncStatus struct {
	Enabled      bool   `json:"enabled"`
	Pending      int64  `json:"pending"`
	Failing      int64  `json:"failing"`
	LastError    string `json:"last_error"`
	LastSyncedAt string `json:"last_synced_at"`
}

// SheetSyncResult is what one sync run did.
type SheetSyncResult struct {
	Synced int    `json:"synced"`
	Failed int    `json:"failed"`
	Error  string `json:"error,omitempty"`
}

// CRMOption is one choice in a CRM dropdown.
type CRMOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// CRMOptions are the dropdown choices the profile form uses.
type CRMOptions struct {
	Stages      []CRMOption `json:"stages"`
	CallStatus  []CRMOption `json:"call_statuses"`
	Priorities  []CRMOption `json:"priorities"`
	NoteKinds   []CRMOption `json:"note_kinds"`
	Sources     []CRMOption `json:"sources"`
	VisitDays   []string    `json:"visit_days"`
	SubStatuses []string    `json:"sub_statuses"`
	Executives  []CRMOption `json:"executives"`
}
