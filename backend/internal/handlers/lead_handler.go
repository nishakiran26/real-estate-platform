package handlers

import (
	"github.com/labstack/echo/v4"
	"github.com/rera/property-platform/backend/internal/dto"
	"github.com/rera/property-platform/backend/internal/services"
)

// LeadHandler takes general enquiries from visitors. The sales team works
// them in the CRM (CRMHandler).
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
