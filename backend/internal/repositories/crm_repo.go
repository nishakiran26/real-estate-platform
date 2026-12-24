package repositories

import (
	"context"
	"time"

	"github.com/rera/property-platform/backend/internal/models"
	"gorm.io/gorm"
)

// CRMLeadFilter narrows the list of customers. Due selects one of the
// dashboard's working lists; From and To bound it.
type CRMLeadFilter struct {
	Stage      string
	Priority   string
	Source     string
	AssignedTo *uint
	Search     string
	// Due is "", "new", "today", "overdue" or "visits".
	Due      string
	From, To time.Time
	Offset   int
	Limit    int
}

// CRMEnquiryFilter narrows the New Enquiries list.
type CRMEnquiryFilter struct {
	UnseenOnly bool
	Source     string
	Search     string
	Offset     int
	Limit      int
}

// CRMCounts are the dashboard figures.
type CRMCounts struct {
	UnseenEnquiries  int64
	NewLeads         int64
	TodaysFollowUps  int64
	OverdueFollowUps int64
	TodaysVisits     int64
	UpcomingVisits   int64
}

// SheetStatus summarises the Google Sheets sync.
type SheetStatus struct {
	Pending      int64
	Failing      int64
	LastError    string
	LastSyncedAt *time.Time
}

// CRMRepository stores the CRM: customers, their enquiries and their notes.
type CRMRepository interface {
	FindLeadByContact(ctx context.Context, mobile, email string) (*models.Lead, error)
	CreateLead(ctx context.Context, lead *models.Lead) error
	GetLead(ctx context.Context, id uint) (*models.Lead, error)
	// UpdateLead changes the given columns and marks the lead as changed for
	// the Google Sheets sync.
	UpdateLead(ctx context.Context, id uint, fields map[string]any) error
	ListLeads(ctx context.Context, f CRMLeadFilter) ([]models.Lead, int64, error)

	CreateEnquiry(ctx context.Context, e *models.LeadEnquiry) error
	ListEnquiries(ctx context.Context, f CRMEnquiryFilter) ([]models.LeadEnquiry, int64, error)
	LeadEnquiries(ctx context.Context, leadID uint) ([]models.LeadEnquiry, error)
	MarkEnquiriesSeen(ctx context.Context, ids []uint, at time.Time) error
	RecentAttempt(ctx context.Context, source, sessionID string, propertyID *uint, since time.Time) (bool, error)

	CreateNote(ctx context.Context, n *models.LeadNote) error
	ListNotes(ctx context.Context, leadID uint) ([]models.LeadNote, error)
	LatestNote(ctx context.Context, leadID uint) (*models.LeadNote, error)

	Counts(ctx context.Context, startOfDay, endOfDay time.Time) (CRMCounts, error)
	DueFollowUps(ctx context.Context, now time.Time, limit int) ([]models.Lead, error)
	SetReminded(ctx context.Context, id uint, at time.Time) error

	PendingSheetLeads(ctx context.Context, now time.Time, limit int) ([]models.Lead, error)
	MarkSheetSynced(ctx context.Context, id uint, version uint, at time.Time) error
	MarkSheetFailed(ctx context.Context, ids []uint, message string, retryAt time.Time) error
	SheetStatus(ctx context.Context) (SheetStatus, error)
	ResyncAll(ctx context.Context) error

	InquiriesNotInCRM(ctx context.Context, limit int) ([]models.Inquiry, error)
	LeadsWithoutEnquiries(ctx context.Context, limit int) ([]models.Lead, error)
}

type crmRepo struct{ db *gorm.DB }

func NewCRMRepository(db *gorm.DB) CRMRepository { return &crmRepo{db: db} }

func (r *crmRepo) FindLeadByContact(ctx context.Context, mobile, email string) (*models.Lead, error) {
	q := r.db.WithContext(ctx).Model(&models.Lead{})
	switch {
	case mobile != "":
		q = q.Where("mobile = ?", mobile)
	case email != "":
		q = q.Where("email = ?", email)
	default:
		return nil, ErrNotFound
	}
	// The oldest profile is the one the team has been working; later
	// duplicates from before the CRM are left as they are.
	var lead models.Lead
	if err := q.Order("id ASC").First(&lead).Error; err != nil {
		return nil, translate(err)
	}
	return &lead, nil
}

func (r *crmRepo) CreateLead(ctx context.Context, lead *models.Lead) error {
	return r.db.WithContext(ctx).Create(lead).Error
}

func (r *crmRepo) GetLead(ctx context.Context, id uint) (*models.Lead, error) {
	var lead models.Lead
	if err := r.db.WithContext(ctx).Preload("AssignedTo").Preload("Property", propertyBrief).First(&lead, id).Error; err != nil {
		return nil, translate(err)
	}
	return &lead, nil
}

func (r *crmRepo) UpdateLead(ctx context.Context, id uint, fields map[string]any) error {
	fields["version"] = gorm.Expr("version + 1")
	res := r.db.WithContext(ctx).Model(&models.Lead{}).Where("id = ?", id).Updates(fields)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *crmRepo) ListLeads(ctx context.Context, f CRMLeadFilter) ([]models.Lead, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.Lead{})
	if f.Stage != "" {
		q = q.Where("status = ?", f.Stage)
	}
	if f.Priority != "" {
		q = q.Where("priority = ?", f.Priority)
	}
	if f.Source != "" {
		q = q.Where("source = ?", f.Source)
	}
	if f.AssignedTo != nil {
		if *f.AssignedTo == 0 {
			q = q.Where("assigned_to_id IS NULL")
		} else {
			q = q.Where("assigned_to_id = ?", *f.AssignedTo)
		}
	}
	if f.Search != "" {
		like := "%" + f.Search + "%"
		q = q.Where("name LIKE ? OR mobile LIKE ? OR email LIKE ? OR location LIKE ?", like, like, like, like)
	}
	open := []string{models.LeadStageClosed, models.LeadStageLost}
	order := "COALESCE(last_enquiry_at, created_at) DESC, id DESC"
	switch f.Due {
	case "new":
		q = q.Where("status = ?", models.LeadStageNew)
	case "today":
		q = q.Where("next_follow_up_at >= ? AND next_follow_up_at < ? AND status NOT IN ?", f.From, f.To, open)
		order = "next_follow_up_at ASC"
	case "overdue":
		q = q.Where("next_follow_up_at < ? AND status NOT IN ?", f.From, open)
		order = "next_follow_up_at ASC"
	case "visits":
		q = q.Where("site_visit_date >= ? AND status NOT IN ?", f.From.Format("2006-01-02"), open)
		order = "site_visit_date ASC"
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []models.Lead
	err := q.Preload("AssignedTo").Preload("Property", propertyBrief).Order(order).Offset(f.Offset).Limit(f.Limit).Find(&list).Error
	return list, total, err
}

func (r *crmRepo) CreateEnquiry(ctx context.Context, e *models.LeadEnquiry) error {
	return r.db.WithContext(ctx).Create(e).Error
}

func propertyBrief(db *gorm.DB) *gorm.DB {
	return db.Unscoped().Select("id", "name", "slug", "is_project", "purpose")
}

func (r *crmRepo) ListEnquiries(ctx context.Context, f CRMEnquiryFilter) ([]models.LeadEnquiry, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.LeadEnquiry{})
	if f.UnseenOnly {
		q = q.Where("seen_at IS NULL")
	}
	if f.Source != "" {
		q = q.Where("source = ?", f.Source)
	}
	if f.Search != "" {
		like := "%" + f.Search + "%"
		q = q.Where("name LIKE ? OR mobile LIKE ? OR email LIKE ?", like, like, like)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []models.LeadEnquiry
	err := q.Preload("Lead").Preload("Property", propertyBrief).
		Order("created_at DESC, id DESC").Offset(f.Offset).Limit(f.Limit).Find(&list).Error
	return list, total, err
}

func (r *crmRepo) LeadEnquiries(ctx context.Context, leadID uint) ([]models.LeadEnquiry, error) {
	var list []models.LeadEnquiry
	err := r.db.WithContext(ctx).Preload("Property", propertyBrief).
		Where("lead_id = ?", leadID).Order("created_at DESC, id DESC").Find(&list).Error
	return list, err
}

func (r *crmRepo) MarkEnquiriesSeen(ctx context.Context, ids []uint, at time.Time) error {
	q := r.db.WithContext(ctx).Model(&models.LeadEnquiry{}).Where("seen_at IS NULL")
	if ids != nil {
		if len(ids) == 0 {
			return nil
		}
		q = q.Where("id IN ?", ids)
	}
	return q.UpdateColumn("seen_at", at).Error
}

func (r *crmRepo) RecentAttempt(ctx context.Context, source, sessionID string, propertyID *uint, since time.Time) (bool, error) {
	q := r.db.WithContext(ctx).Model(&models.LeadEnquiry{}).
		Where("source = ? AND session_id = ? AND created_at >= ?", source, sessionID, since)
	if propertyID == nil {
		q = q.Where("property_id IS NULL")
	} else {
		q = q.Where("property_id = ?", *propertyID)
	}
	var n int64
	err := q.Count(&n).Error
	return n > 0, err
}

func (r *crmRepo) CreateNote(ctx context.Context, n *models.LeadNote) error {
	return r.db.WithContext(ctx).Create(n).Error
}

func (r *crmRepo) ListNotes(ctx context.Context, leadID uint) ([]models.LeadNote, error) {
	var list []models.LeadNote
	err := r.db.WithContext(ctx).Where("lead_id = ?", leadID).Order("created_at DESC, id DESC").Find(&list).Error
	return list, err
}

func (r *crmRepo) LatestNote(ctx context.Context, leadID uint) (*models.LeadNote, error) {
	var n models.LeadNote
	err := r.db.WithContext(ctx).Where("lead_id = ? AND kind <> ?", leadID, models.LeadNoteSystem).
		Order("created_at DESC, id DESC").First(&n).Error
	if err != nil {
		return nil, translate(err)
	}
	return &n, nil
}

func (r *crmRepo) Counts(ctx context.Context, startOfDay, endOfDay time.Time) (CRMCounts, error) {
	var c CRMCounts
	db := r.db.WithContext(ctx)
	closed := []string{models.LeadStageClosed, models.LeadStageLost}
	today := startOfDay.Format("2006-01-02")
	steps := []struct {
		dst   *int64
		query *gorm.DB
	}{
		{&c.UnseenEnquiries, db.Model(&models.LeadEnquiry{}).Where("seen_at IS NULL")},
		{&c.NewLeads, db.Model(&models.Lead{}).Where("status = ?", models.LeadStageNew)},
		{&c.TodaysFollowUps, db.Model(&models.Lead{}).Where("next_follow_up_at >= ? AND next_follow_up_at < ? AND status NOT IN ?", startOfDay, endOfDay, closed)},
		{&c.OverdueFollowUps, db.Model(&models.Lead{}).Where("next_follow_up_at < ? AND status NOT IN ?", startOfDay, closed)},
		{&c.TodaysVisits, db.Model(&models.Lead{}).Where("site_visit_date = ? AND status NOT IN ?", today, closed)},
		{&c.UpcomingVisits, db.Model(&models.Lead{}).Where("site_visit_date >= ? AND status NOT IN ?", today, closed)},
	}
	for _, s := range steps {
		if err := s.query.Count(s.dst).Error; err != nil {
			return c, err
		}
	}
	return c, nil
}

func (r *crmRepo) DueFollowUps(ctx context.Context, now time.Time, limit int) ([]models.Lead, error) {
	var list []models.Lead
	err := r.db.WithContext(ctx).
		Where("next_follow_up_at <= ? AND status NOT IN ?", now, []string{models.LeadStageClosed, models.LeadStageLost}).
		Where("follow_up_reminded_at IS NULL OR follow_up_reminded_at < next_follow_up_at").
		Order("next_follow_up_at ASC").Limit(limit).Find(&list).Error
	return list, err
}

func (r *crmRepo) SetReminded(ctx context.Context, id uint, at time.Time) error {
	return r.db.WithContext(ctx).Model(&models.Lead{}).Where("id = ?", id).
		UpdateColumn("follow_up_reminded_at", at).Error
}

func (r *crmRepo) PendingSheetLeads(ctx context.Context, now time.Time, limit int) ([]models.Lead, error) {
	var list []models.Lead
	err := r.db.WithContext(ctx).Preload("AssignedTo").Preload("Property", propertyBrief).
		Where("version <> sheet_version").
		Where("sheet_retry_at IS NULL OR sheet_retry_at <= ?", now).
		Order("id ASC").Limit(limit).Find(&list).Error
	return list, err
}

func (r *crmRepo) MarkSheetSynced(ctx context.Context, id uint, version uint, at time.Time) error {
	return r.db.WithContext(ctx).Model(&models.Lead{}).Where("id = ?", id).UpdateColumns(map[string]any{
		"sheet_version": version, "sheet_synced_at": at, "sheet_error": "",
		"sheet_attempts": 0, "sheet_retry_at": nil,
	}).Error
}

func (r *crmRepo) MarkSheetFailed(ctx context.Context, ids []uint, message string, retryAt time.Time) error {
	if len(ids) == 0 {
		return nil
	}
	if len(message) > 500 {
		message = message[:500]
	}
	return r.db.WithContext(ctx).Model(&models.Lead{}).Where("id IN ?", ids).UpdateColumns(map[string]any{
		"sheet_error": message, "sheet_attempts": gorm.Expr("sheet_attempts + 1"), "sheet_retry_at": retryAt,
	}).Error
}

func (r *crmRepo) SheetStatus(ctx context.Context) (SheetStatus, error) {
	var s SheetStatus
	db := r.db.WithContext(ctx).Model(&models.Lead{})
	if err := db.Where("version <> sheet_version").Count(&s.Pending).Error; err != nil {
		return s, err
	}
	if err := r.db.WithContext(ctx).Model(&models.Lead{}).Where("version <> sheet_version AND sheet_error <> ''").
		Count(&s.Failing).Error; err != nil {
		return s, err
	}
	var failed models.Lead
	if err := r.db.WithContext(ctx).Where("version <> sheet_version AND sheet_error <> ''").
		Order("updated_at DESC").Limit(1).Find(&failed).Error; err == nil && failed.ID != 0 {
		s.LastError = failed.SheetError
	}
	var synced models.Lead
	if err := r.db.WithContext(ctx).Where("sheet_synced_at IS NOT NULL").
		Order("sheet_synced_at DESC").Limit(1).Find(&synced).Error; err == nil && synced.ID != 0 {
		s.LastSyncedAt = synced.SheetSyncedAt
	}
	return s, nil
}

func (r *crmRepo) ResyncAll(ctx context.Context) error {
	return r.db.WithContext(ctx).Model(&models.Lead{}).Where("1 = 1").UpdateColumns(map[string]any{
		"sheet_version": 0, "sheet_retry_at": nil, "sheet_attempts": 0, "sheet_error": "",
	}).Error
}

func (r *crmRepo) InquiriesNotInCRM(ctx context.Context, limit int) ([]models.Inquiry, error) {
	var list []models.Inquiry
	err := r.db.WithContext(ctx).
		Where("id NOT IN (SELECT inquiry_id FROM lead_enquiries WHERE inquiry_id IS NOT NULL)").
		Order("id ASC").Limit(limit).Find(&list).Error
	return list, err
}

func (r *crmRepo) LeadsWithoutEnquiries(ctx context.Context, limit int) ([]models.Lead, error) {
	var list []models.Lead
	err := r.db.WithContext(ctx).
		Where("id NOT IN (SELECT lead_id FROM lead_enquiries WHERE lead_id IS NOT NULL)").
		Order("id ASC").Limit(limit).Find(&list).Error
	return list, err
}
