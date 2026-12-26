package handlers

import (
	"github.com/labstack/echo/v4"

	"github.com/rera/property-platform/backend/internal/dto"
	"github.com/rera/property-platform/backend/internal/middleware"
)

// ListAdminModules returns the admin areas an employee can be given.
func (h *AdminHandler) ListAdminModules(c echo.Context) error {
	return ok(c, "Modules fetched successfully", h.admin.AdminModules())
}

// ListEmployees returns the NestSpace team accounts.
func (h *AdminHandler) ListEmployees(c echo.Context) error {
	list, err := h.admin.ListEmployees(c.Request().Context())
	if err != nil {
		return fail(c, err)
	}
	return ok(c, "Employees fetched successfully", list)
}

// CreateEmployee opens an employee account with its modules.
func (h *AdminHandler) CreateEmployee(c echo.Context) error {
	var req dto.CreateEmployeeRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	user, err := h.admin.CreateEmployee(c.Request().Context(), middleware.UserID(c), req, requestMeta(c))
	if err != nil {
		return fail(c, err)
	}
	return created(c, "Employee account created", user)
}

// SetEmployeeModules replaces the modules an employee may use.
func (h *AdminHandler) SetEmployeeModules(c echo.Context) error {
	id, err := uintParam(c, "id")
	if err != nil {
		return fail(c, err)
	}
	var req dto.EmployeeModulesRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	if err := h.admin.SetEmployeeModules(c.Request().Context(), id, middleware.UserID(c), req, requestMeta(c)); err != nil {
		return fail(c, err)
	}
	return ok(c, "Modules updated", nil)
}
