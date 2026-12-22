package repositories

import (
	"context"

	"github.com/rera/property-platform/backend/internal/models"
	"gorm.io/gorm"
)

// LeadFilter narrows the administrator's list of general enquiries.
type LeadFilter struct {
	Status string
	Source string
	Search string
	Offset int
	Limit  int
}

// LeadRepository stores general enquiries: the homepage popup, the broker
// form and the contact page.
type LeadRepository interface {
	Create(ctx context.Context, lead *models.Lead) error
	Get(ctx context.Context, id uint) (*models.Lead, error)
	List(ctx context.Context, f LeadFilter) ([]models.Lead, int64, error)
	UpdateFields(ctx context.Context, id uint, fields map[string]any) error
	CountByStatus(ctx context.Context, status string) (int64, error)
}

type leadRepo struct{ db *gorm.DB }

func NewLeadRepository(db *gorm.DB) LeadRepository { return &leadRepo{db: db} }

func (r *leadRepo) Create(ctx context.Context, lead *models.Lead) error {
	return r.db.WithContext(ctx).Create(lead).Error
}

func (r *leadRepo) Get(ctx context.Context, id uint) (*models.Lead, error) {
	var lead models.Lead
	if err := r.db.WithContext(ctx).First(&lead, id).Error; err != nil {
		return nil, translate(err)
	}
	return &lead, nil
}

func (r *leadRepo) List(ctx context.Context, f LeadFilter) ([]models.Lead, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.Lead{})
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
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
	var list []models.Lead
	err := q.Order("created_at DESC").Offset(f.Offset).Limit(f.Limit).Find(&list).Error
	return list, total, err
}

func (r *leadRepo) UpdateFields(ctx context.Context, id uint, fields map[string]any) error {
	res := r.db.WithContext(ctx).Model(&models.Lead{}).Where("id = ?", id).Updates(fields)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *leadRepo) CountByStatus(ctx context.Context, status string) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&models.Lead{}).Where("status = ?", status).Count(&n).Error
	return n, err
}
