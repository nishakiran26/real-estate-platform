package models

// Lead is a general property requirement left by a visitor, not tied to any
// one listing: the homepage enquiry popup, the broker enquiry form and the
// contact page all create one. It is separate from Inquiry, which always
// belongs to a property and is routed to that property's owner; a Lead goes to
// the administrators, who follow it up themselves.
type Lead struct {
	BaseModel

	// Requirement is what the visitor is looking for: 1 BHK, Villa and so on.
	Requirement string `gorm:"size:50" json:"requirement"`
	// Purpose is BUY or RENT when the visitor said; empty when they did not.
	Purpose string `gorm:"size:10" json:"purpose"`
	// Budget is the band the visitor picked, stored as its label ("₹50 L – ₹1 Cr")
	// because the bands can change and an old lead must still read correctly.
	Budget string `gorm:"size:100" json:"budget"`
	// Location is the area the visitor would like, as typed.
	Location string `gorm:"size:200" json:"location"`

	Name    string `gorm:"size:255;not null" json:"name"`
	Mobile  string `gorm:"size:15;index;not null" json:"mobile"`
	Email   string `gorm:"size:255" json:"email"`
	Message string `gorm:"type:text" json:"message"`

	// Source says which form it came from: HOME_POPUP, BROKER or CONTACT.
	Source string `gorm:"size:30;index;not null" json:"source"`
	// Status follows the administrator's progress: NEW, CONTACTED, CLOSED.
	Status  string `gorm:"size:20;index;default:NEW;not null" json:"status"`
	Remarks string `gorm:"type:text" json:"remarks"`

	UserID    *uint  `gorm:"index" json:"user_id"`
	IPAddress string `gorm:"size:45" json:"-"`
}

// Lead sources and statuses.
const (
	LeadSourceHomePopup = "HOME_POPUP"
	LeadSourceBroker    = "BROKER"
	LeadSourceContact   = "CONTACT"

	LeadStatusNew       = "NEW"
	LeadStatusContacted = "CONTACTED"
	LeadStatusClosed    = "CLOSED"
)
