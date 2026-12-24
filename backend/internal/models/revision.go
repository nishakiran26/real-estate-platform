package models

import "time"

// RevisionStatus is where a set of proposed changes to a live listing stands.
type RevisionStatus string

const (
	RevisionPending   RevisionStatus = "PENDING"
	RevisionApproved  RevisionStatus = "APPROVED"
	RevisionRejected  RevisionStatus = "REJECTED"
	RevisionWithdrawn RevisionStatus = "WITHDRAWN"
)

// PropertyRevision holds the changes an owner or broker made to a listing that
// is already live. The live listing keeps showing what was approved; these
// changes replace it only once an administrator approves them. A listing has at
// most one pending revision: later edits update it.
type PropertyRevision struct {
	BaseModel
	PropertyID uint           `gorm:"index;not null" json:"property_id"`
	Status     RevisionStatus `gorm:"size:20;index;not null;default:PENDING" json:"status"`
	// Payload is the merged edit request (dto.UpdatePropertyRequest as JSON).
	Payload string `gorm:"type:longtext" json:"-"`
	// Changes is the field-by-field list shown to the reviewer, as JSON, kept
	// as it stood when the revision was decided.
	Changes string `gorm:"type:text" json:"-"`
	// MediaIDs are photos added with these changes, hidden from the public
	// until the changes are approved. JSON array of ids.
	MediaIDs      string     `gorm:"type:text" json:"-"`
	SubmittedByID uint       `gorm:"index" json:"submitted_by_id"`
	ReviewedByID  *uint      `json:"reviewed_by_id"`
	ReviewedAt    *time.Time `json:"reviewed_at"`
	Remarks       string     `gorm:"type:text" json:"remarks"`
	// NotifiedAt throttles the "changes waiting" notice while someone saves
	// one step after another.
	NotifiedAt *time.Time `json:"-"`

	Property Property `gorm:"foreignKey:PropertyID" json:"-"`
}
