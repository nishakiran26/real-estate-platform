package services

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/rera/property-platform/backend/internal/dto"
	"github.com/rera/property-platform/backend/internal/models"
	"github.com/rera/property-platform/backend/internal/repositories"
	"github.com/rera/property-platform/backend/internal/validators"
	"github.com/rera/property-platform/backend/pkg/auth"
)

// Audit actions for the NestSpace team.
const (
	AuditEmployeeCreate  = "EMPLOYEE_CREATE"
	AuditEmployeeModules = "EMPLOYEE_MODULES_CHANGE"
)

// SetIdentity gives the admin service the account IDs and employee modules.
func (s *AdminService) SetIdentity(identity *IdentityService, ids repositories.IdentityRepository) {
	s.identity = identity
	s.ids = ids
}

// AdminModules lists the admin areas that can be given to an employee.
func (s *AdminService) AdminModules() []dto.AdminModuleResponse {
	out := make([]dto.AdminModuleResponse, 0, len(models.AdminModules))
	for _, m := range models.AdminModules {
		out = append(out, dto.AdminModuleResponse{Code: m.Code, Label: m.Label})
	}
	return out
}

// ListEmployees returns the NestSpace team accounts with their modules.
func (s *AdminService) ListEmployees(ctx context.Context) ([]dto.UserResponse, error) {
	users, _, err := s.users.List(ctx, repositories.UserFilter{RoleCode: models.RoleCodeEmployee, Limit: 500})
	if err != nil {
		return nil, Internal("load employees", err)
	}
	out := make([]dto.UserResponse, 0, len(users))
	for i := range users {
		resp := ToUserResponse(&users[i])
		resp.CreatedAt = formatTime(users[i].CreatedAt)
		if users[i].LastLoginAt != nil {
			resp.LastLoginAt = formatTime(*users[i].LastLoginAt)
		}
		s.identity.Fill(ctx, &resp)
		out = append(out, resp)
	}
	return out, nil
}

// CreateEmployee opens an employee account with the modules it may use. Only
// an administrator can do this; people cannot sign themselves up as staff.
func (s *AdminService) CreateEmployee(ctx context.Context, adminID uint, req dto.CreateEmployeeRequest, meta RequestMeta) (*dto.UserResponse, error) {
	modules, err := cleanModules(req.Modules)
	if err != nil {
		return nil, err
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, Internal("hash password", err)
	}
	now := time.Now()
	user := &models.User{
		Email:            models.OptionalString(email),
		Mobile:           validators.NormalizeMobile(req.Mobile),
		PasswordHash:     hash,
		FullName:         strings.TrimSpace(req.FullName),
		Status:           models.StatusActive,
		EmailVerified:    true,
		MobileVerified:   true,
		ConsentEmail:     true,
		ConsentUpdatedAt: &now,
	}
	if err := s.users.Create(ctx, user, []string{models.RoleCodeEmployee}); err != nil {
		switch {
		case errors.Is(err, repositories.ErrEmailExists):
			return nil, Conflict("An account with this email already exists")
		case errors.Is(err, repositories.ErrMobileExists):
			return nil, Conflict("An account with this mobile number already exists")
		}
		return nil, Internal("create employee", err)
	}
	if err := s.ids.SetModules(ctx, user.ID, modules); err != nil {
		return nil, Internal("save employee modules", err)
	}
	s.audit(ctx, adminID, AuditEmployeeCreate, "user", user.ID, map[string]any{"modules": modules}, meta)
	created, err := s.users.GetByID(ctx, user.ID)
	if err != nil {
		return nil, Internal("load employee", err)
	}
	resp := ToUserResponse(created)
	s.identity.Fill(ctx, &resp)
	return &resp, nil
}

// SetEmployeeModules replaces the modules an employee may use.
func (s *AdminService) SetEmployeeModules(ctx context.Context, userID, adminID uint, req dto.EmployeeModulesRequest, meta RequestMeta) error {
	modules, err := cleanModules(req.Modules)
	if err != nil {
		return err
	}
	target, err := s.users.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return NotFound("Employee not found")
		}
		return Internal("load user", err)
	}
	if !hasRoleCode(target, models.RoleCodeEmployee) {
		return Invalid("Modules can only be given to employee accounts")
	}
	if err := s.ids.SetModules(ctx, userID, modules); err != nil {
		return Internal("save employee modules", err)
	}
	s.audit(ctx, adminID, AuditEmployeeModules, "user", userID, map[string]any{"modules": modules}, meta)
	return nil
}

func cleanModules(in []string) ([]string, error) {
	seen := map[string]bool{}
	out := []string{}
	for _, m := range in {
		m = strings.ToLower(strings.TrimSpace(m))
		if m == "" || seen[m] {
			continue
		}
		if !models.IsAdminModule(m) {
			return nil, Invalid("Unknown module: " + m)
		}
		seen[m] = true
		out = append(out, m)
	}
	sort.Strings(out)
	return out, nil
}

func hasRoleCode(u *models.User, code string) bool {
	for _, r := range u.Roles {
		if r.Code == code {
			return true
		}
	}
	return false
}
