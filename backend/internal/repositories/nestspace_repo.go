package repositories

import (
	"context"
	"time"

	"github.com/rera/property-platform/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// BrochureFilter narrows the administrator's brochure-access report.
type BrochureFilter struct {
	PropertyID uint
	Search     string
	Verified   *bool
	Offset     int
	Limit      int
}

// ApplicationFilter narrows the list of career applications.
type ApplicationFilter struct {
	JobID  uint
	Status string
	Search string
	Offset int
	Limit  int
}

// SiteRepository stores the NestSpace-specific records: brochure requests,
// career vacancies and applications, and the administrator-editable settings.
type SiteRepository interface {
	CreateBrochureRequest(ctx context.Context, r *models.BrochureRequest) error
	LatestPendingBrochureRequest(ctx context.Context, propertyID uint, email string) (*models.BrochureRequest, error)
	UpdateBrochureRequest(ctx context.Context, id uint, fields map[string]any) error
	BrochureRequestByToken(ctx context.Context, tokenHash string) (*models.BrochureRequest, error)
	ListBrochureRequests(ctx context.Context, f BrochureFilter) ([]models.BrochureRequest, int64, error)
	CountBrochureDownloads(ctx context.Context) (int64, error)

	ListJobs(ctx context.Context, openOnly bool) ([]models.Job, error)
	GetJob(ctx context.Context, id uint) (*models.Job, error)
	SaveJob(ctx context.Context, j *models.Job) error
	DeleteJob(ctx context.Context, id uint) error

	CreateApplication(ctx context.Context, a *models.JobApplication) error
	GetApplication(ctx context.Context, id uint) (*models.JobApplication, error)
	ListApplications(ctx context.Context, f ApplicationFilter) ([]models.JobApplication, int64, error)
	UpdateApplication(ctx context.Context, id uint, fields map[string]any) error

	Settings(ctx context.Context) (map[string]string, error)
	SaveSettings(ctx context.Context, values map[string]string) error

	// Counts for the administrator's dashboard.
	CountRows(ctx context.Context, model any, where string, args ...any) (int64, error)
}

type siteRepo struct{ db *gorm.DB }

func NewSiteRepository(db *gorm.DB) SiteRepository { return &siteRepo{db: db} }

func (r *siteRepo) CreateBrochureRequest(ctx context.Context, req *models.BrochureRequest) error {
	return r.db.WithContext(ctx).Create(req).Error
}

func (r *siteRepo) LatestPendingBrochureRequest(ctx context.Context, propertyID uint, email string) (*models.BrochureRequest, error) {
	var req models.BrochureRequest
	err := r.db.WithContext(ctx).
		Where("property_id = ? AND email = ? AND verified_at IS NULL", propertyID, email).
		Order("id DESC").First(&req).Error
	if err != nil {
		return nil, translate(err)
	}
	return &req, nil
}

func (r *siteRepo) UpdateBrochureRequest(ctx context.Context, id uint, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&models.BrochureRequest{}).Where("id = ?", id).Updates(fields).Error
}

func (r *siteRepo) BrochureRequestByToken(ctx context.Context, tokenHash string) (*models.BrochureRequest, error) {
	var req models.BrochureRequest
	if err := r.db.WithContext(ctx).Where("token_hash = ?", tokenHash).First(&req).Error; err != nil {
		return nil, translate(err)
	}
	return &req, nil
}

func (r *siteRepo) ListBrochureRequests(ctx context.Context, f BrochureFilter) ([]models.BrochureRequest, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.BrochureRequest{})
	if f.PropertyID > 0 {
		q = q.Where("property_id = ?", f.PropertyID)
	}
	if f.Verified != nil {
		if *f.Verified {
			q = q.Where("verified_at IS NOT NULL")
		} else {
			q = q.Where("verified_at IS NULL")
		}
	}
	if f.Search != "" {
		like := "%" + f.Search + "%"
		q = q.Where("name LIKE ? OR email LIKE ?", like, like)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []models.BrochureRequest
	err := q.Preload("Property").Order("id DESC").Offset(f.Offset).Limit(f.Limit).Find(&list).Error
	return list, total, err
}

func (r *siteRepo) CountBrochureDownloads(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&models.BrochureRequest{}).
		Select("COALESCE(SUM(download_count), 0)").Scan(&n).Error
	return n, err
}

func (r *siteRepo) ListJobs(ctx context.Context, openOnly bool) ([]models.Job, error) {
	q := r.db.WithContext(ctx).Model(&models.Job{})
	if openOnly {
		q = q.Where("status = ?", models.JobOpen)
	}
	var list []models.Job
	err := q.Order("display_order ASC, id DESC").Find(&list).Error
	return list, err
}

func (r *siteRepo) GetJob(ctx context.Context, id uint) (*models.Job, error) {
	var j models.Job
	if err := r.db.WithContext(ctx).First(&j, id).Error; err != nil {
		return nil, translate(err)
	}
	return &j, nil
}

func (r *siteRepo) SaveJob(ctx context.Context, j *models.Job) error {
	return r.db.WithContext(ctx).Save(j).Error
}

func (r *siteRepo) DeleteJob(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Delete(&models.Job{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *siteRepo) CreateApplication(ctx context.Context, a *models.JobApplication) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *siteRepo) GetApplication(ctx context.Context, id uint) (*models.JobApplication, error) {
	var a models.JobApplication
	if err := r.db.WithContext(ctx).Preload("Job").First(&a, id).Error; err != nil {
		return nil, translate(err)
	}
	return &a, nil
}

func (r *siteRepo) ListApplications(ctx context.Context, f ApplicationFilter) ([]models.JobApplication, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.JobApplication{})
	if f.JobID > 0 {
		q = q.Where("job_id = ?", f.JobID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.Search != "" {
		like := "%" + f.Search + "%"
		q = q.Where("name LIKE ? OR mobile LIKE ? OR email LIKE ?", like, like, like)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []models.JobApplication
	err := q.Preload("Job").Order("id DESC").Offset(f.Offset).Limit(f.Limit).Find(&list).Error
	return list, total, err
}

func (r *siteRepo) UpdateApplication(ctx context.Context, id uint, fields map[string]any) error {
	res := r.db.WithContext(ctx).Model(&models.JobApplication{}).Where("id = ?", id).Updates(fields)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *siteRepo) Settings(ctx context.Context) (map[string]string, error) {
	var rows []models.SiteSetting
	if err := r.db.WithContext(ctx).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[string]string, len(rows))
	for _, row := range rows {
		out[row.Key] = row.Value
	}
	return out, nil
}

func (r *siteRepo) SaveSettings(ctx context.Context, values map[string]string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		for key, value := range values {
			row := models.SiteSetting{Key: key, Value: value}
			row.CreatedAt, row.UpdatedAt = now, now
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "key"}},
				DoUpdates: clause.Assignments(map[string]any{"value": value, "updated_at": now, "deleted_at": nil}),
			}).Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *siteRepo) CountRows(ctx context.Context, model any, where string, args ...any) (int64, error) {
	var n int64
	q := r.db.WithContext(ctx).Model(model)
	if where != "" {
		q = q.Where(where, args...)
	}
	err := q.Count(&n).Error
	return n, err
}
