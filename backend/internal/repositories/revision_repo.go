package repositories

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/rera/property-platform/backend/internal/models"
)

// RevisionRepository stores changes to live listings that wait for approval.
type RevisionRepository interface {
	// Pending returns the listing's pending revision, or ErrNotFound.
	Pending(ctx context.Context, propertyID uint) (*models.PropertyRevision, error)
	Save(ctx context.Context, r *models.PropertyRevision) error
	// PendingFor returns the pending revisions of the given listings, by id.
	PendingFor(ctx context.Context, propertyIDs []uint) (map[uint]*models.PropertyRevision, error)
	ListPending(ctx context.Context, offset, limit int) ([]models.PropertyRevision, int64, error)
	CountPending(ctx context.Context) (int64, error)
	// SetMediaPending flags photos as waiting for review, or clears the flag.
	SetMediaPending(ctx context.Context, mediaIDs []uint, pending bool) error
	// DeleteMedia removes photos added with rejected changes and returns
	// their storage keys.
	DeleteMedia(ctx context.Context, propertyID uint, mediaIDs []uint) ([]string, error)
	// AddHistory records a note in the listing's approval history.
	AddHistory(ctx context.Context, h *models.PropertyStatusHistory) error
	// LastEditNote is when the actor last recorded an edit note on the listing.
	LastEditNote(ctx context.Context, propertyID, actorID uint, prefix string) (*time.Time, error)
}

type revisionRepo struct{ db *gorm.DB }

func NewRevisionRepository(db *gorm.DB) RevisionRepository { return &revisionRepo{db: db} }

func (r *revisionRepo) Pending(ctx context.Context, propertyID uint) (*models.PropertyRevision, error) {
	var rev models.PropertyRevision
	err := r.db.WithContext(ctx).
		Where("property_id = ? AND status = ?", propertyID, models.RevisionPending).
		Order("id DESC").First(&rev).Error
	if err != nil {
		return nil, translate(err)
	}
	return &rev, nil
}

func (r *revisionRepo) Save(ctx context.Context, rev *models.PropertyRevision) error {
	return r.db.WithContext(ctx).Omit("Property").Save(rev).Error
}

func (r *revisionRepo) PendingFor(ctx context.Context, propertyIDs []uint) (map[uint]*models.PropertyRevision, error) {
	out := map[uint]*models.PropertyRevision{}
	if len(propertyIDs) == 0 {
		return out, nil
	}
	var list []models.PropertyRevision
	if err := r.db.WithContext(ctx).
		Where("property_id IN ? AND status = ?", propertyIDs, models.RevisionPending).
		Find(&list).Error; err != nil {
		return nil, err
	}
	for i := range list {
		out[list[i].PropertyID] = &list[i]
	}
	return out, nil
}

func (r *revisionRepo) ListPending(ctx context.Context, offset, limit int) ([]models.PropertyRevision, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.PropertyRevision{}).Where("status = ?", models.RevisionPending)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []models.PropertyRevision
	err := q.Preload("Property").Preload("Property.Client").Preload("Property.City").Preload("Property.Locality").
		Order("updated_at ASC").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

func (r *revisionRepo) CountPending(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&models.PropertyRevision{}).Where("status = ?", models.RevisionPending).Count(&n).Error
	return n, err
}

func (r *revisionRepo) SetMediaPending(ctx context.Context, mediaIDs []uint, pending bool) error {
	if len(mediaIDs) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Model(&models.PropertyMedia{}).Where("id IN ?", mediaIDs).
		Update("pending_review", pending).Error
}

func (r *revisionRepo) DeleteMedia(ctx context.Context, propertyID uint, mediaIDs []uint) ([]string, error) {
	if len(mediaIDs) == 0 {
		return nil, nil
	}
	var list []models.PropertyMedia
	q := r.db.WithContext(ctx).Where("property_id = ? AND id IN ? AND pending_review = ?", propertyID, mediaIDs, true)
	if err := q.Find(&list).Error; err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(list))
	ids := make([]uint, 0, len(list))
	for _, m := range list {
		keys = append(keys, m.StorageKey)
		ids = append(ids, m.ID)
	}
	if len(ids) == 0 {
		return nil, nil
	}
	// The files go too, so the rows are removed for good.
	return keys, r.db.WithContext(ctx).Unscoped().Delete(&models.PropertyMedia{}, ids).Error
}

func (r *revisionRepo) AddHistory(ctx context.Context, h *models.PropertyStatusHistory) error {
	return r.db.WithContext(ctx).Create(h).Error
}

func (r *revisionRepo) LastEditNote(ctx context.Context, propertyID, actorID uint, prefix string) (*time.Time, error) {
	var h models.PropertyStatusHistory
	err := r.db.WithContext(ctx).
		Where("property_id = ? AND actor_id = ? AND remarks LIKE ?", propertyID, actorID, prefix+"%").
		Order("id DESC").First(&h).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &h.CreatedAt, nil
}
