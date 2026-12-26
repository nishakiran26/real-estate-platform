package services

import (
	"context"

	"github.com/rera/property-platform/backend/internal/dto"
	"github.com/rera/property-platform/backend/internal/models"
	"github.com/rera/property-platform/backend/internal/repositories"
	"github.com/rera/property-platform/backend/pkg/logger"
)

// IdentityService gives every account its account type and its permanent
// NestSpace IDs, and knows which admin modules an employee may use.
type IdentityService struct {
	ids repositories.IdentityRepository
}

func NewIdentityService(ids repositories.IdentityRepository) *IdentityService {
	return &IdentityService{ids: ids}
}

// Fill adds the account type, NestSpace IDs and admin modules to a user
// response, issuing any ID the account is owed. An ID problem never stops a
// login: it is logged and the response goes out without it.
func (s *IdentityService) Fill(ctx context.Context, resp *dto.UserResponse) {
	if s == nil || resp == nil {
		return
	}
	types, err := s.ids.AccountTypes(ctx, resp.ID)
	if err != nil {
		logger.Log.Warn("could not work out account type", "user_id", resp.ID, "error", err)
		return
	}
	ids, err := s.ids.EnsureAccountIDs(ctx, resp.ID)
	if err != nil {
		logger.Log.Error("could not issue NestSpace ID", "user_id", resp.ID, "error", err)
	}
	byType := map[models.AccountType]string{}
	for _, id := range ids {
		byType[id.AccountType] = id.Code
	}
	resp.AccountTypes = []dto.AccountTypeResponse{}
	for _, t := range types {
		resp.AccountTypes = append(resp.AccountTypes, dto.AccountTypeResponse{
			Type: string(t), Label: t.Label(), NestSpaceID: byType[t],
		})
	}
	if len(types) > 0 {
		resp.AccountType = string(types[0])
		resp.AccountLabel = types[0].Label()
		resp.NestSpaceID = byType[types[0]]
	}
	resp.Modules = s.modulesFor(ctx, resp.ID, types)
}

func (s *IdentityService) modulesFor(ctx context.Context, userID uint, types []models.AccountType) []string {
	for _, t := range types {
		if t == models.AccountAdmin {
			all := make([]string, 0, len(models.AdminModules))
			for _, m := range models.AdminModules {
				all = append(all, m.Code)
			}
			return all
		}
	}
	for _, t := range types {
		if t == models.AccountEmployee {
			modules, err := s.ids.Modules(ctx, userID)
			if err != nil {
				logger.Log.Warn("could not load employee modules", "user_id", userID, "error", err)
			}
			if modules == nil {
				modules = []string{}
			}
			return modules
		}
	}
	return nil
}

// Modules is the middleware's source for an employee's assigned modules.
func (s *IdentityService) Modules(ctx context.Context, userID uint) ([]string, error) {
	return s.ids.Modules(ctx, userID)
}

// Backfill issues IDs to every account that has none, as on the first start
// after IDs were introduced. Accounts are numbered in the order they joined.
func (s *IdentityService) Backfill(ctx context.Context) error {
	users, err := s.ids.UsersWithoutAccountID(ctx)
	if err != nil {
		return err
	}
	for _, id := range users {
		if _, err := s.ids.EnsureAccountIDs(ctx, id); err != nil {
			return err
		}
	}
	return nil
}
