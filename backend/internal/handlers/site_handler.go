package handlers

import (
	"io"
	"mime"
	"net/http"
	"path/filepath"

	"github.com/labstack/echo/v4"
	"github.com/rera/property-platform/backend/internal/dto"
	"github.com/rera/property-platform/backend/internal/middleware"
	"github.com/rera/property-platform/backend/internal/services"
)

// SiteHandler serves the NestSpace-specific endpoints: brochure access by
// email code, the Career page, the central contact settings, the launch
// dashboard and the administrator's control of enquiries and poster types.
type SiteHandler struct {
	site   *services.SiteService
	props  *services.PropertyService
	engage *services.EngagementService
}

func NewSiteHandler(site *services.SiteService, props *services.PropertyService, engage *services.EngagementService) *SiteHandler {
	return &SiteHandler{site: site, props: props, engage: engage}
}

// propertyID resolves :key (an ID or a slug) to a public property's ID.
func (h *SiteHandler) propertyID(c echo.Context) (uint, error) {
	key := c.Param("key")
	if id, err := uintParam(c, "key"); err == nil {
		return id, nil
	}
	p, err := h.props.GetPublicBySlug(c.Request().Context(), key, nil)
	if err != nil {
		return 0, err
	}
	return p.ID, nil
}

// --- Public ------------------------------------------------------------------

// Settings returns the central contact details and enabled features.
func (h *SiteHandler) Settings(c echo.Context) error {
	s, err := h.site.Settings(c.Request().Context())
	if err != nil {
		return fail(c, err)
	}
	return ok(c, "Settings fetched successfully", s)
}

// BrochureCode emails a code to a visitor who asked for a brochure.
func (h *SiteHandler) BrochureCode(c echo.Context) error {
	id, err := h.propertyID(c)
	if err != nil {
		return fail(c, err)
	}
	var req dto.BrochureCodeRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	res, err := h.site.RequestBrochureCode(c.Request().Context(), id, req, visitor(c), requestMeta(c))
	if err != nil {
		return fail(c, err)
	}
	return ok(c, "We have emailed you a verification code", res)
}

// BrochureVerify checks the code and returns the download link.
func (h *SiteHandler) BrochureVerify(c echo.Context) error {
	id, err := h.propertyID(c)
	if err != nil {
		return fail(c, err)
	}
	var req dto.BrochureVerifyRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	res, err := h.site.VerifyBrochureCode(c.Request().Context(), id, req)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, "Email verified. Your brochure is ready.", res)
}

// BrochureDownload releases the file for a valid token.
func (h *SiteHandler) BrochureDownload(c echo.Context) error {
	id, err := h.propertyID(c)
	if err != nil {
		return fail(c, err)
	}
	doc, err := h.site.DownloadBrochure(c.Request().Context(), id, c.QueryParam("token"), visitor(c))
	if err != nil {
		return fail(c, err)
	}
	return c.Redirect(http.StatusFound, doc.FileURL)
}

// Jobs lists open vacancies for the Career page.
func (h *SiteHandler) Jobs(c echo.Context) error {
	jobs, err := h.site.ListJobs(c.Request().Context(), true)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, "Vacancies fetched successfully", jobs)
}

// Apply receives a career application with its resume.
func (h *SiteHandler) Apply(c echo.Context) error {
	var req dto.JobApplicationRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	var resume *services.Upload
	if _, err := c.FormFile("resume"); err == nil {
		upload, file, err := openUpload(c, "resume")
		if err != nil {
			return fail(c, err)
		}
		defer file.Close()
		resume = &upload
	}
	res, err := h.site.Apply(c.Request().Context(), req, resume, visitor(c))
	if err != nil {
		return fail(c, err)
	}
	return created(c, "Thank you. Your application has been received.", res)
}

// --- Administrator -----------------------------------------------------------

// LaunchStats returns the dashboard counts.
func (h *SiteHandler) LaunchStats(c echo.Context) error {
	stats, err := h.site.LaunchStats(c.Request().Context())
	if err != nil {
		return fail(c, err)
	}
	return ok(c, "Dashboard figures fetched successfully", stats)
}

// UpdateSettings edits the central contact details.
func (h *SiteHandler) UpdateSettings(c echo.Context) error {
	var req dto.UpdateSiteSettingsRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	s, err := h.site.UpdateSettings(c.Request().Context(), req)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, "Settings saved", s)
}

// BrochureRequests is the brochure-access report.
func (h *SiteHandler) BrochureRequests(c echo.Context) error {
	var q dto.BrochureListQuery
	if err := c.Bind(&q); err != nil {
		return fail(c, services.Invalid("Invalid filter parameters"))
	}
	items, meta, err := h.site.ListBrochureRequests(c.Request().Context(), q)
	if err != nil {
		return fail(c, err)
	}
	return paginated(c, "Brochure requests fetched successfully", items, meta)
}

// AllJobs lists every vacancy, open or closed.
func (h *SiteHandler) AllJobs(c echo.Context) error {
	jobs, err := h.site.ListJobs(c.Request().Context(), false)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, "Vacancies fetched successfully", jobs)
}

// CreateJob adds a vacancy.
func (h *SiteHandler) CreateJob(c echo.Context) error {
	var req dto.JobRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	job, err := h.site.SaveJob(c.Request().Context(), 0, req)
	if err != nil {
		return fail(c, err)
	}
	return created(c, "Vacancy added", job)
}

// UpdateJob edits or closes a vacancy.
func (h *SiteHandler) UpdateJob(c echo.Context) error {
	id, err := uintParam(c, "id")
	if err != nil {
		return fail(c, err)
	}
	var req dto.JobRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	job, err := h.site.SaveJob(c.Request().Context(), id, req)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, "Vacancy saved", job)
}

// DeleteJob removes a vacancy.
func (h *SiteHandler) DeleteJob(c echo.Context) error {
	id, err := uintParam(c, "id")
	if err != nil {
		return fail(c, err)
	}
	if err := h.site.DeleteJob(c.Request().Context(), id); err != nil {
		return fail(c, err)
	}
	return ok(c, "Vacancy deleted", nil)
}

// Applications lists career applications.
func (h *SiteHandler) Applications(c echo.Context) error {
	var q dto.ApplicationListQuery
	if err := c.Bind(&q); err != nil {
		return fail(c, services.Invalid("Invalid filter parameters"))
	}
	items, meta, err := h.site.ListApplications(c.Request().Context(), q)
	if err != nil {
		return fail(c, err)
	}
	return paginated(c, "Applications fetched successfully", items, meta)
}

// UpdateApplication records how an application was handled.
func (h *SiteHandler) UpdateApplication(c echo.Context) error {
	id, err := uintParam(c, "id")
	if err != nil {
		return fail(c, err)
	}
	var req dto.UpdateApplicationRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	if err := h.site.UpdateApplication(c.Request().Context(), id, req); err != nil {
		return fail(c, err)
	}
	return ok(c, "Application updated", nil)
}

// Resume streams an applicant's resume to the administrator.
func (h *SiteHandler) Resume(c echo.Context) error {
	id, err := uintParam(c, "id")
	if err != nil {
		return fail(c, err)
	}
	r, app, err := h.site.OpenResume(c.Request().Context(), id)
	if err != nil {
		return fail(c, err)
	}
	defer r.Close()
	contentType := mime.TypeByExtension(filepath.Ext(app.ResumeName))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	c.Response().Header().Set(echo.HeaderContentDisposition,
		mime.FormatMediaType("attachment", map[string]string{"filename": app.ResumeName}))
	c.Response().Header().Set(echo.HeaderContentType, contentType)
	c.Response().WriteHeader(http.StatusOK)
	_, err = io.Copy(c.Response(), r)
	return err
}

// ShareInquiry passes a property enquiry on to the listing account.
func (h *SiteHandler) ShareInquiry(c echo.Context) error {
	id, err := uintParam(c, "id")
	if err != nil {
		return fail(c, err)
	}
	var req dto.ShareInquiryRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	res, err := h.engage.ShareInquiry(c.Request().Context(), id, req.Shared)
	if err != nil {
		return fail(c, err)
	}
	msg := "Enquiry kept with the NestSpace team"
	if req.Shared {
		msg = "Enquiry passed on to the lister"
	}
	return ok(c, msg, res)
}

// UpdateInquiryStatus records the administrator's follow-up on a property
// enquiry.
func (h *SiteHandler) UpdateInquiryStatus(c echo.Context) error {
	id, err := uintParam(c, "id")
	if err != nil {
		return fail(c, err)
	}
	var req dto.UpdateInquiryStatusRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	if err := h.engage.UpdateInquiryStatus(c.Request().Context(), id, 0, middleware.UserID(c), req); err != nil {
		return fail(c, err)
	}
	return ok(c, "Enquiry updated", nil)
}

// SetPosterType verifies or corrects a listing account's owner/broker type.
func (h *SiteHandler) SetPosterType(c echo.Context) error {
	id, err := uintParam(c, "id")
	if err != nil {
		return fail(c, err)
	}
	var req dto.SetPosterTypeRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	res, err := h.site.SetPosterType(c.Request().Context(), id, middleware.UserID(c), req)
	if err != nil {
		return fail(c, err)
	}
	h.props.InvalidateSearchCache(c.Request().Context())
	return ok(c, "Poster type updated", res)
}
