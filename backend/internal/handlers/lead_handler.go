package handlers

import (
	"github.com/labstack/echo/v4"
	"github.com/rera/property-platform/backend/internal/dto"
	"github.com/rera/property-platform/backend/internal/services"
)

// LeadHandler serves general enquiries: visitors create them, administrators
// list and follow them up.
type LeadHandler struct {
	leads *services.LeadService
}

func NewLeadHandler(leads *services.LeadService) *LeadHandler {
	return &LeadHandler{leads: leads}
}

// Create saves a general enquiry from the homepage, broker or contact page.
func (h *LeadHandler) Create(c echo.Context) error {
	var req dto.CreateLeadRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	lead, err := h.leads.Create(c.Request().Context(), req, visitor(c))
	if err != nil {
		return fail(c, err)
	}
	return created(c, "Thank you. Our team will call you shortly.", lead)
}

// List returns general enquiries for the administrator.
func (h *LeadHandler) List(c echo.Context) error {
	var q dto.LeadListQuery
	if err := c.Bind(&q); err != nil {
		return fail(c, services.Invalid("Invalid filter parameters"))
	}
	items, meta, err := h.leads.List(c.Request().Context(), q)
	if err != nil {
		return fail(c, err)
	}
	return paginated(c, "Enquiries fetched successfully", items, meta)
}

// Update records the administrator's follow-up on one enquiry.
func (h *LeadHandler) Update(c echo.Context) error {
	id, err := uintParam(c, "id")
	if err != nil {
		return fail(c, err)
	}
	var req dto.UpdateLeadRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	lead, err := h.leads.Update(c.Request().Context(), id, req)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, "Enquiry updated", lead)
}
