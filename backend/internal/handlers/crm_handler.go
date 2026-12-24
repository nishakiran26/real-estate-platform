package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/rera/property-platform/backend/internal/dto"
	"github.com/rera/property-platform/backend/internal/middleware"
	"github.com/rera/property-platform/backend/internal/services"
)

// CRMHandler serves the NestSpace CRM to administrators: New Enquiries,
// customer profiles, notes, follow-ups and the Google Sheets sync.
type CRMHandler struct {
	crm *services.CRMService
}

func NewCRMHandler(crm *services.CRMService) *CRMHandler { return &CRMHandler{crm: crm} }

func (h *CRMHandler) actor(c echo.Context) services.Actor {
	return h.crm.ActorFor(c.Request().Context(), middleware.UserID(c))
}

// Summary returns the dashboard figures and follow-up lists.
func (h *CRMHandler) Summary(c echo.Context) error {
	out, err := h.crm.Summary(c.Request().Context())
	if err != nil {
		return fail(c, err)
	}
	return ok(c, "CRM summary", out)
}

// Options returns the profile form's dropdown choices.
func (h *CRMHandler) Options(c echo.Context) error {
	out, err := h.crm.Options(c.Request().Context())
	if err != nil {
		return fail(c, err)
	}
	return ok(c, "CRM options", out)
}

// Enquiries lists New Enquiries.
func (h *CRMHandler) Enquiries(c echo.Context) error {
	var q dto.CRMEnquiryQuery
	if err := c.Bind(&q); err != nil {
		return fail(c, services.Invalid("Invalid filter parameters"))
	}
	items, meta, err := h.crm.ListEnquiries(c.Request().Context(), q)
	if err != nil {
		return fail(c, err)
	}
	return paginated(c, "Enquiries fetched successfully", items, meta)
}

// MarkSeen marks enquiries as seen.
func (h *CRMHandler) MarkSeen(c echo.Context) error {
	var req dto.MarkEnquiriesSeenRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	if err := h.crm.MarkEnquiriesSeen(c.Request().Context(), req); err != nil {
		return fail(c, err)
	}
	return ok(c, "Marked as seen", nil)
}

// Leads lists customer profiles.
func (h *CRMHandler) Leads(c echo.Context) error {
	var q dto.CRMLeadQuery
	if err := c.Bind(&q); err != nil {
		return fail(c, services.Invalid("Invalid filter parameters"))
	}
	items, meta, err := h.crm.ListLeads(c.Request().Context(), q)
	if err != nil {
		return fail(c, err)
	}
	return paginated(c, "Leads fetched successfully", items, meta)
}

// Lead returns one profile with its history.
func (h *CRMHandler) Lead(c echo.Context) error {
	id, err := uintParam(c, "id")
	if err != nil {
		return fail(c, err)
	}
	out, err := h.crm.GetLead(c.Request().Context(), id)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, "Lead fetched successfully", out)
}

// CreateLead adds a customer by hand.
func (h *CRMHandler) CreateLead(c echo.Context) error {
	var req dto.CreateCRMLeadRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	out, existing, err := h.crm.CreateLead(c.Request().Context(), req, h.actor(c))
	if err != nil {
		return fail(c, err)
	}
	if existing {
		return c.JSON(http.StatusOK, dto.Response{Success: true,
			Message: "This mobile number is already in the CRM as " + out.LeadID + ". Opening that customer.", Data: out})
	}
	return created(c, "Customer added as "+out.LeadID, out)
}

// UpdateLead saves the profile form.
func (h *CRMHandler) UpdateLead(c echo.Context) error {
	id, err := uintParam(c, "id")
	if err != nil {
		return fail(c, err)
	}
	var req dto.UpdateCRMLeadRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	out, err := h.crm.UpdateLead(c.Request().Context(), id, req, h.actor(c))
	if err != nil {
		return fail(c, err)
	}
	return ok(c, "Customer saved", out)
}

// AddNote records a note on a profile.
func (h *CRMHandler) AddNote(c echo.Context) error {
	id, err := uintParam(c, "id")
	if err != nil {
		return fail(c, err)
	}
	var req dto.AddCRMNoteRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	out, err := h.crm.AddNote(c.Request().Context(), id, req, h.actor(c))
	if err != nil {
		return fail(c, err)
	}
	return created(c, "Note saved", out)
}

// SheetStatus reports the Google Sheets sync.
func (h *CRMHandler) SheetStatus(c echo.Context) error {
	out, err := h.crm.SheetStatus(c.Request().Context())
	if err != nil {
		return fail(c, err)
	}
	return ok(c, "Sync status", out)
}

// SyncSheets sends pending leads now. ?all=1 sends every lead again.
func (h *CRMHandler) SyncSheets(c echo.Context) error {
	ctx := c.Request().Context()
	if c.QueryParam("all") == "1" {
		if err := h.crm.ResyncAll(ctx); err != nil {
			return fail(c, err)
		}
	}
	res, err := h.crm.SyncSheets(ctx, true)
	if err != nil {
		return fail(c, err)
	}
	if res.Error != "" {
		return c.JSON(http.StatusBadGateway, dto.Response{Success: false, Message: res.Error, Data: res})
	}
	return ok(c, "Google Sheets is up to date", res)
}
