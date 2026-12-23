package dto

// CreateLeadRequest is a general requirement from the homepage popup, the
// broker page or the contact page. Name, mobile and budget are required on the
// homepage; the service decides per source what else is needed.
type CreateLeadRequest struct {
	Requirement string `json:"requirement" validate:"omitempty,max=50"`
	Purpose     string `json:"purpose" validate:"omitempty,oneof=BUY RENT SELL"`
	Budget      string `json:"budget" validate:"omitempty,max=100"`
	// Location is the preferred area, as typed on the contact form.
	Location string `json:"location" validate:"omitempty,max=200"`
	Name     string `json:"name" validate:"required,min=2,max=255"`
	Mobile   string `json:"mobile" validate:"required,mobile"`
	Email    string `json:"email" validate:"omitempty,email"`
	Message  string `json:"message" validate:"omitempty,max=2000"`
	Source   string `json:"source" validate:"required,oneof=HOME_POPUP BROKER CONTACT"`
}

// LeadResponse is one general enquiry as the administrator sees it.
type LeadResponse struct {
	ID          uint   `json:"id"`
	Requirement string `json:"requirement"`
	Purpose     string `json:"purpose"`
	Budget      string `json:"budget"`
	Location    string `json:"location"`
	Name        string `json:"name"`
	Mobile      string `json:"mobile"`
	Email       string `json:"email"`
	Message     string `json:"message"`
	Source      string `json:"source"`
	Status      string `json:"status"`
	Remarks     string `json:"remarks"`
	CreatedAt   string `json:"created_at"`
}

// LeadListQuery filters the administrator's list of general enquiries.
type LeadListQuery struct {
	Page    int    `query:"page"`
	PerPage int    `query:"per_page"`
	Status  string `query:"status"`
	Source  string `query:"source"`
	Search  string `query:"q"`
}

// UpdateLeadRequest records the administrator's follow-up.
type UpdateLeadRequest struct {
	Status  string `json:"status" validate:"required,oneof=NEW CONTACTED CLOSED"`
	Remarks string `json:"remarks" validate:"omitempty,max=2000"`
}
