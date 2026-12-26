package repositories

import (
	"context"
	"errors"
	"sort"

	"github.com/rera/property-platform/backend/internal/models"
	"gorm.io/gorm"
)

// IdentityRepository keeps every account's permanent NestSpace IDs and each
// employee's admin modules.
type IdentityRepository interface {
	// EnsureAccountIDs issues an ID for every account type the user holds and
	// does not have one for yet, and returns all of the user's IDs. It is safe
	// to call any number of times.
	EnsureAccountIDs(ctx context.Context, userID uint) ([]models.AccountID, error)
	// AccountTypes lists the account types the user holds now, main one first.
	AccountTypes(ctx context.Context, userID uint) ([]models.AccountType, error)
	AccountIDs(ctx context.Context, userIDs []uint) (map[uint][]models.AccountID, error)
	UsersWithoutAccountID(ctx context.Context) ([]uint, error)
	FindByCode(ctx context.Context, code string) (*models.AccountID, error)

	// SyncListerRole: see the function of the same name.
	SyncListerRole(ctx context.Context, userID uint) (bool, error)

	Modules(ctx context.Context, userID uint) ([]string, error)
	SetModules(ctx context.Context, userID uint, modules []string) error
}

type identityRepo struct{ db *gorm.DB }

func NewIdentityRepository(db *gorm.DB) IdentityRepository { return &identityRepo{db: db} }

// SyncListerRole gives a user who posts property the one lister role that
// matches their listing account's profile type (owner, broker or builder),
// replacing the old shared CLIENT role and any other lister role. A user with
// no lister role, or no listing account, is left as they are. It returns
// whether anything changed.
func SyncListerRole(db *gorm.DB, userID uint) (bool, error) {
	var profile models.ProfileType
	if err := db.Raw("SELECT profile_type FROM clients WHERE user_id = ? AND deleted_at IS NULL LIMIT 1", userID).
		Scan(&profile).Error; err != nil {
		return false, err
	}
	if profile == "" {
		return false, nil
	}
	var held []models.Role
	if err := db.Raw("SELECT r.* FROM roles r JOIN user_roles ur ON ur.role_id = r.id WHERE ur.user_id = ? AND r.deleted_at IS NULL", userID).Scan(&held).Error; err != nil {
		return false, err
	}
	want := models.ListerRoleFor(profile)
	var drop []uint
	isLister, hasWant := false, false
	for _, r := range held {
		if !models.IsListerRole(r.Code) {
			continue
		}
		isLister = true
		if r.Code == want {
			hasWant = true
		} else {
			drop = append(drop, r.ID)
		}
	}
	if !isLister || (hasWant && len(drop) == 0) {
		return false, nil
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		if !hasWant {
			var role models.Role
			if err := tx.Where("code = ?", want).First(&role).Error; err != nil {
				return err
			}
			if err := tx.Exec("INSERT IGNORE INTO user_roles (user_id, role_id) VALUES (?, ?)", userID, role.ID).Error; err != nil {
				return err
			}
		}
		if len(drop) > 0 {
			return tx.Exec("DELETE FROM user_roles WHERE user_id = ? AND role_id IN ?", userID, drop).Error
		}
		return nil
	})
	return err == nil, err
}

// AccountTypesOf works out a user's account types from the database.
func AccountTypesOf(db *gorm.DB, userID uint) ([]models.AccountType, error) {
	var roles []string
	if err := db.Raw(`SELECT r.code FROM roles r JOIN user_roles ur ON ur.role_id = r.id
		WHERE ur.user_id = ? AND r.deleted_at IS NULL`, userID).Scan(&roles).Error; err != nil {
		return nil, err
	}
	var profile models.ProfileType
	if err := db.Raw("SELECT profile_type FROM clients WHERE user_id = ? AND deleted_at IS NULL LIMIT 1", userID).
		Scan(&profile).Error; err != nil {
		return nil, err
	}
	return models.AccountTypesFor(roles, profile), nil
}

func (r *identityRepo) SyncListerRole(ctx context.Context, userID uint) (bool, error) {
	return SyncListerRole(r.db.WithContext(ctx), userID)
}

func (r *identityRepo) AccountTypes(ctx context.Context, userID uint) ([]models.AccountType, error) {
	return AccountTypesOf(r.db.WithContext(ctx), userID)
}

func (r *identityRepo) EnsureAccountIDs(ctx context.Context, userID uint) ([]models.AccountID, error) {
	db := r.db.WithContext(ctx)
	types, err := AccountTypesOf(db, userID)
	if err != nil {
		return nil, err
	}
	var have []models.AccountID
	if err := db.Where("user_id = ?", userID).Find(&have).Error; err != nil {
		return nil, err
	}
	held := map[models.AccountType]bool{}
	for _, id := range have {
		held[id.AccountType] = true
	}
	for _, t := range types {
		if held[t] {
			continue
		}
		issued, err := r.issue(ctx, userID, t)
		if err != nil {
			return nil, err
		}
		if issued != nil {
			have = append(have, *issued)
		}
	}
	sort.Slice(have, func(i, j int) bool { return have[i].ID < have[j].ID })
	return have, nil
}

// issue takes the next number for the type and records the ID, in one
// transaction. The counter is bumped with LAST_INSERT_ID, which MySQL applies
// atomically, so concurrent sign-ups always get different numbers; the unique
// indexes are the last line of defence.
func (r *identityRepo) issue(ctx context.Context, userID uint, t models.AccountType) (*models.AccountID, error) {
	var out *models.AccountID
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing models.AccountID
		err := tx.Where("user_id = ? AND account_type = ?", userID, t).First(&existing).Error
		if err == nil {
			out = &existing
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := tx.Exec(`INSERT INTO account_id_counters (account_type, last_number) VALUES (?, LAST_INSERT_ID(1))
			ON DUPLICATE KEY UPDATE last_number = LAST_INSERT_ID(last_number + 1)`, t).Error; err != nil {
			return err
		}
		var seq uint
		if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&seq).Error; err != nil {
			return err
		}
		id := models.AccountID{UserID: userID, AccountType: t, Sequence: seq, Code: t.IDFor(seq)}
		if err := tx.Create(&id).Error; err != nil {
			return err
		}
		out = &id
		return nil
	})
	return out, err
}

func (r *identityRepo) AccountIDs(ctx context.Context, userIDs []uint) (map[uint][]models.AccountID, error) {
	out := map[uint][]models.AccountID{}
	if len(userIDs) == 0 {
		return out, nil
	}
	var rows []models.AccountID
	if err := r.db.WithContext(ctx).Where("user_id IN ?", userIDs).Order("id").Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.UserID] = append(out[row.UserID], row)
	}
	return out, nil
}

func (r *identityRepo) UsersWithoutAccountID(ctx context.Context) ([]uint, error) {
	var ids []uint
	err := r.db.WithContext(ctx).Raw(`SELECT u.id FROM users u WHERE u.deleted_at IS NULL
		AND NOT EXISTS (SELECT 1 FROM account_ids a WHERE a.user_id = u.id AND a.deleted_at IS NULL)
		ORDER BY u.id`).Scan(&ids).Error
	return ids, err
}

func (r *identityRepo) FindByCode(ctx context.Context, code string) (*models.AccountID, error) {
	var id models.AccountID
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &id, err
}

func (r *identityRepo) Modules(ctx context.Context, userID uint) ([]string, error) {
	var modules []string
	err := r.db.WithContext(ctx).Model(&models.EmployeePermission{}).
		Where("user_id = ?", userID).Order("module").Pluck("module", &modules).Error
	return modules, err
}

func (r *identityRepo) SetModules(ctx context.Context, userID uint, modules []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&models.EmployeePermission{}).Error; err != nil {
			return err
		}
		for _, m := range modules {
			if err := tx.Create(&models.EmployeePermission{UserID: userID, Module: m}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
