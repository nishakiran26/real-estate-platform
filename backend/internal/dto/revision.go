package dto

// FieldChange is one difference between the live listing and the changes
// waiting for approval.
type FieldChange struct {
	Field string `json:"field"`
	From  string `json:"from"`
	To    string `json:"to"`
}

// RevisionResponse describes changes to a live listing that wait for approval.
type RevisionResponse struct {
	ID          uint          `json:"id"`
	PropertyID  uint          `json:"property_id"`
	Status      string        `json:"status"`
	Changes     []FieldChange `json:"changes"`
	NewPhotos   int           `json:"new_photos"`
	Remarks     string        `json:"remarks,omitempty"`
	SubmittedAt string        `json:"submitted_at"`
	UpdatedAt   string        `json:"updated_at"`
}

// RevisionSummary is one row in the administrator's "changes to review" list.
type RevisionSummary struct {
	RevisionResponse
	PropertyName string `json:"property_name"`
	PropertySlug string `json:"property_slug"`
	Purpose      string `json:"purpose"`
	Locality     string `json:"locality"`
	City         string `json:"city"`
	PostedBy     string `json:"posted_by"`
	PostedByType string `json:"posted_by_type"`
}

type RejectRevisionRequest struct {
	Reason string `json:"reason" validate:"required,min=5,max=1000"`
}
