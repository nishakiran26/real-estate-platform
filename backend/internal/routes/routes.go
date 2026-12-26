// Package routes maps URLs onto handlers and attaches the middleware each
// group needs. It is the single place to see the platform's public surface.
package routes

import (
	"time"

	"github.com/labstack/echo/v4"
	"github.com/rera/property-platform/backend/internal/config"
	"github.com/rera/property-platform/backend/internal/handlers"
	"github.com/rera/property-platform/backend/internal/middleware"
)

// Handlers bundles the controllers the router wires up.
type Handlers struct {
	Auth     *handlers.AuthHandler
	Public   *handlers.PublicHandler
	Customer *handlers.CustomerHandler
	Client   *handlers.ClientHandler
	Admin    *handlers.AdminHandler
	Lead     *handlers.LeadHandler
	CRM      *handlers.CRMHandler
	Site     *handlers.SiteHandler
}

// Deps carries the middleware and configuration the router needs.
type Deps struct {
	Config    *config.Config
	Auth      *middleware.AuthMiddleware
	RateLimit *middleware.RateLimiter
}

// Register mounts every route on e.
func Register(e *echo.Echo, h Handlers, d Deps) {
	minute := time.Minute
	hour := time.Hour

	publicLimit := d.RateLimit.Limit("public", d.Config.RateLimit.PublicPerMinute, minute)
	authLimit := d.RateLimit.Limit("auth", d.Config.RateLimit.AuthPerMinute, minute)
	otpLimit := d.RateLimit.Limit("otp", d.Config.RateLimit.OTPPerHour, hour)
	leadLimit := d.RateLimit.Limit("lead", 10, hour)

	e.GET("/health", h.Public.Health)
	e.GET("/sitemap.xml", h.Public.Sitemap)
	e.GET("/robots.txt", h.Public.Robots)

	v1 := e.Group("/api/v1")

	registerAuth(v1, h, d, authLimit, otpLimit)
	registerPublic(v1, h, d, publicLimit, leadLimit, otpLimit)
	registerCustomer(v1, h, d)
	registerClient(v1, h, d)
	registerAdmin(v1, h, d)
}

// registerAuth mounts the authentication endpoints. Credential and OTP routes
// are rate limited because they are the ones worth brute-forcing.
func registerAuth(v1 *echo.Group, h Handlers, d Deps, authLimit, otpLimit echo.MiddlewareFunc) {
	g := v1.Group("/auth")

	g.POST("/register", h.Auth.Register, authLimit)
	g.POST("/login", h.Auth.Login, authLimit)
	g.POST("/login-otp", h.Auth.LoginWithOTP, authLimit)
	g.POST("/send-otp", h.Auth.SendOTP, otpLimit)
	g.POST("/resend-otp", h.Auth.SendOTP, otpLimit)
	g.POST("/verify-otp", h.Auth.VerifyOTP, authLimit)
	g.POST("/forgot-password", h.Auth.ForgotPassword, otpLimit)
	g.POST("/reset-password", h.Auth.ResetPassword, authLimit)
	g.POST("/refresh-token", h.Auth.Refresh, authLimit)

	// Endpoints that require a valid access token.
	secured := v1.Group("/auth", d.Auth.Require)
	secured.POST("/logout", h.Auth.Logout)
	secured.POST("/change-password", h.Auth.ChangePassword)
	secured.GET("/me", h.Auth.Me)
	// Name and contact details, for every kind of account.
	secured.PUT("/profile", h.Customer.UpdateProfile)
	secured.GET("/login-history", h.Auth.LoginHistory)
}

// registerPublic mounts everything a visitor can reach without an account.
// Optional auth is applied so responses can be personalised (favourite flags)
// when a token happens to be present.
func registerPublic(v1 *echo.Group, h Handlers, d Deps, publicLimit, leadLimit, otpLimit echo.MiddlewareFunc) {
	g := v1.Group("", d.Auth.Optional, publicLimit)

	g.GET("/homepage", h.Public.Homepage)
	g.GET("/meta", h.Public.Meta)

	// A property is addressable by numeric ID or by SEO slug through the same
	// route; static segments below take priority over the :key parameter.
	g.GET("/properties", h.Public.ListProperties)
	// Comparing is for signed-in users only.
	g.GET("/properties/compare", h.Public.CompareProperties, d.Auth.Require)
	g.GET("/properties/recently-viewed", h.Public.RecentlyViewed)
	g.GET("/properties/recommended", h.Public.Recommendations)
	g.GET("/properties/:key", h.Public.GetProperty)
	g.GET("/properties/:key/similar", h.Public.SimilarProperties)
	g.GET("/properties/:key/whatsapp", h.Public.WhatsAppLink)
	g.GET("/properties/:key/documents/:doc_id/download", h.Public.DownloadDocument)

	g.GET("/cities", h.Public.Cities)
	g.GET("/cities/:slug", h.Public.City)
	g.GET("/localities", h.Public.Localities)
	g.GET("/cities/:slug/localities/:locality_slug", h.Public.Locality)
	g.GET("/amenities", h.Public.Amenities)
	// What a flat here actually goes for, from live listings only.
	g.GET("/rent-guide", h.Public.RentGuide)
	g.GET("/builders/:id", h.Public.Builder)

	g.GET("/pages", h.Public.Pages)
	g.GET("/pages/:slug", h.Public.Page)

	g.POST("/events", h.Public.TrackEvent)
	// Lead submission is limited separately: it is open to anonymous visitors.
	g.POST("/inquiries", h.Public.CreateInquiry, leadLimit)
	// A viewing request is the same kind of action, so it shares the limit.
	g.POST("/properties/:key/visits", h.Public.RequestVisit, leadLimit)
	// Reporting a listing is open to anonymous visitors for the same reason a
	// lead is: the person who notices a flat is already let is the one searching
	// for it, and they will not create an account to say so.
	g.POST("/properties/:key/report", h.Public.ReportProperty, leadLimit)
	// A general requirement (homepage popup, broker and contact forms) goes to
	// the administrators. Open to anonymous visitors, so it shares the limit.
	g.POST("/leads", h.Lead.Create, leadLimit)

	// Central contact details and which journeys are switched on.
	g.GET("/settings", h.Site.Settings)

	// A brochure is released only after the visitor verifies their email with
	// a one-time code. No account is needed. Sending a code shares the OTP
	// limit; the per-address throttle in the auth service applies as well.
	g.POST("/properties/:key/brochure/code", h.Site.BrochureCode, otpLimit)
	g.POST("/properties/:key/brochure/verify", h.Site.BrochureVerify, leadLimit)
	g.GET("/properties/:key/brochure/download", h.Site.BrochureDownload)

	// Career page.
	g.GET("/careers", h.Site.Jobs)
	g.POST("/careers/apply", h.Site.Apply, leadLimit)
}

// registerCustomer mounts the buyer account area.
func registerCustomer(v1 *echo.Group, h Handlers, d Deps) {
	g := v1.Group("/customer", d.Auth.Require,
		d.Auth.RequireRole(middleware.RoleCustomer, middleware.RoleAdmin))

	g.GET("/dashboard", h.Customer.Dashboard)
	g.PUT("/profile", h.Customer.UpdateProfile)

	g.GET("/preferences", h.Customer.GetPreferences)
	g.PUT("/preferences", h.Customer.SavePreferences)

	g.PUT("/consent", h.Customer.UpdateConsent)
	g.POST("/unsubscribe", h.Customer.Unsubscribe)

	// One account, many intents: a buyer who wants to rent out a flat upgrades
	// here rather than registering again.
	g.POST("/listing-account", h.Customer.EnableListingAccount)

	g.GET("/favorites", h.Customer.ListFavorites)
	g.POST("/favorites/:property_id", h.Customer.AddFavorite)
	g.DELETE("/favorites/:property_id", h.Customer.RemoveFavorite)

	g.GET("/recently-viewed", h.Customer.RecentlyViewed)
	g.GET("/visits", h.Customer.ListVisits)

	// Saved searches: a renter who has not found the flat yet should not have to
	// check the site every day.
	g.GET("/rental-alerts", h.Customer.ListRentalAlerts)
	g.POST("/rental-alerts", h.Customer.CreateRentalAlert)
	g.PUT("/rental-alerts/:id", h.Customer.UpdateRentalAlert)
	g.DELETE("/rental-alerts/:id", h.Customer.DeleteRentalAlert)
	g.GET("/recommendations", h.Customer.Recommendations)
	g.GET("/inquiries", h.Customer.ListInquiries)

	g.GET("/notifications", h.Customer.ListNotifications)
	g.PUT("/notifications/:id/read", h.Customer.MarkNotificationRead)
	g.PUT("/notifications/read-all", h.Customer.MarkAllNotificationsRead)

	g.GET("/notification-preferences", h.Customer.GetNotificationPreferences)
	g.PUT("/notification-preferences", h.Customer.SaveNotificationPreferences)
}

// registerClient mounts the builder portal. Ownership is enforced inside the
// services, not by the route, so an administrator can use the same endpoints.
func registerClient(v1 *echo.Group, h Handlers, d Deps) {
	g := v1.Group("/client", d.Auth.Require,
		d.Auth.RequireRole(middleware.RoleOwner, middleware.RoleBroker, middleware.RoleBuilder,
			middleware.RoleClient, middleware.RoleAdmin))

	g.GET("/dashboard", h.Client.Dashboard)
	g.GET("/profile", h.Client.GetProfile)
	g.PUT("/profile", h.Client.UpdateProfile)
	g.POST("/logo", h.Client.UploadLogo)

	g.GET("/properties", h.Client.ListProperties)
	g.POST("/properties", h.Client.CreateProperty)
	g.GET("/properties/:id", h.Client.GetProperty)
	g.PUT("/properties/:id", h.Client.UpdateProperty)
	g.DELETE("/properties/:id", h.Client.DeleteProperty)
	g.POST("/properties/:id/submit", h.Client.SubmitProperty)
	g.DELETE("/properties/:id/revision", h.Client.WithdrawRevision)
	g.GET("/properties/:id/status-history", h.Client.StatusHistory)
	g.GET("/properties/:id/analytics", h.Client.PropertyAnalytics)

	g.GET("/properties/:id/media", h.Client.ListMedia)
	g.POST("/properties/:id/media", h.Client.UploadMedia)
	g.DELETE("/properties/:id/media/:media_id", h.Client.DeleteMedia)
	g.PUT("/properties/:id/media/cover", h.Client.SetCoverImage)
	g.PUT("/properties/:id/media/reorder", h.Client.ReorderMedia)

	g.GET("/properties/:id/documents", h.Client.ListDocuments)
	g.POST("/properties/:id/documents", h.Client.UploadDocument)
	g.DELETE("/properties/:id/documents/:doc_id", h.Client.DeleteDocument)

	// Availability and renewal are separate from the approval workflow: letting
	// a flat, or confirming it is still free, must not send the listing back for
	// review.
	g.PUT("/properties/:id/availability", h.Client.SetAvailability)
	g.POST("/properties/:id/renew", h.Client.RenewListing)
	g.GET("/expiring-listings", h.Client.ExpiringListings)

	g.GET("/visits", h.Client.ListVisits)
	g.PUT("/visits/:id", h.Client.RespondToVisit)

	g.GET("/inquiries", h.Client.ListInquiries)
	g.GET("/inquiries/:id", h.Client.GetInquiry)
	g.PUT("/inquiries/:id/status", h.Client.UpdateInquiryStatus)
}

// registerAdmin mounts the administrator console.
func registerAdmin(v1 *echo.Group, h Handlers, d Deps) {
	// Administrators and employees enter; each route then names the module it
	// belongs to. An administrator has every module, an employee only the ones
	// an administrator assigned, checked against the database on each request.
	// Employees, roles, settings and the audit log are for administrators only.
	g := v1.Group("/admin", d.Auth.Require, d.Auth.RequireRole(middleware.RoleAdmin, middleware.RoleEmployee))
	adminOnly := d.Auth.RequireRole(middleware.RoleAdmin)
	mod := d.Auth.RequireModule

	g.GET("/dashboard", h.Admin.Dashboard, mod("dashboard"))
	g.GET("/analytics", h.Admin.Analytics, mod("dashboard"))
	g.GET("/audit-logs", h.Admin.ListAuditLogs, adminOnly)

	g.GET("/properties", h.Admin.ListProperties, mod("properties"))
	g.GET("/properties/:id", h.Admin.GetProperty, mod("properties"))
	g.GET("/properties/:id/status-history", h.Admin.PropertyStatusHistory, mod("properties"))
	g.PUT("/properties/:id/review", h.Admin.StartReview, mod("properties"))
	g.PUT("/properties/:id/approve", h.Admin.ApproveProperty, mod("properties"))
	g.PUT("/properties/:id/reject", h.Admin.RejectProperty, mod("properties"))
	g.GET("/property-revisions", h.Admin.ListPendingRevisions, mod("properties"))
	g.PUT("/properties/:id/revision/approve", h.Admin.ApproveRevision, mod("properties"))
	g.PUT("/properties/:id/revision/reject", h.Admin.RejectRevision, mod("properties"))
	g.PUT("/properties/:id/rera", h.Admin.VerifyRERA, mod("properties"))
	g.PUT("/properties/:id/featured", h.Admin.SetFeatured, mod("properties"))

	g.GET("/users", h.Admin.ListUsers, mod("users"))
	g.GET("/customers", h.Admin.ListCustomers, mod("users"))
	g.GET("/clients", h.Admin.ListClients, mod("users"))
	g.PUT("/users/:id/status", h.Admin.UpdateUserStatus, mod("users"))
	g.PUT("/users/:id/roles", h.Admin.AssignRoles, adminOnly)
	g.GET("/roles", h.Admin.ListRoles, adminOnly)
	// The NestSpace team: only an administrator creates employees and decides
	// which modules each may use.
	g.GET("/modules", h.Admin.ListAdminModules, adminOnly)
	g.GET("/employees", h.Admin.ListEmployees, adminOnly)
	g.POST("/employees", h.Admin.CreateEmployee, adminOnly)
	g.PUT("/employees/:id/modules", h.Admin.SetEmployeeModules, adminOnly)

	g.GET("/inquiries", h.Admin.ListInquiries, mod("enquiries"))
	// Every enquiry reaches the administrators first; they follow it up and
	// decide whether to pass it on to the lister.
	g.PUT("/inquiries/:id/status", h.Site.UpdateInquiryStatus, mod("enquiries"))
	g.PUT("/inquiries/:id/share", h.Site.ShareInquiry, mod("enquiries"))

	g.GET("/launch-stats", h.Site.LaunchStats, mod("dashboard"))
	g.PUT("/settings", h.Site.UpdateSettings, adminOnly)
	g.GET("/brochure-requests", h.Site.BrochureRequests, mod("enquiries"))
	g.GET("/jobs", h.Site.AllJobs, mod("careers"))
	g.POST("/jobs", h.Site.CreateJob, mod("careers"))
	g.PUT("/jobs/:id", h.Site.UpdateJob, mod("careers"))
	g.DELETE("/jobs/:id", h.Site.DeleteJob, mod("careers"))
	g.GET("/job-applications", h.Site.Applications, mod("careers"))
	g.PUT("/job-applications/:id", h.Site.UpdateApplication, mod("careers"))
	g.GET("/job-applications/:id/resume", h.Site.Resume, mod("careers"))
	g.PUT("/clients/:id/poster-type", h.Site.SetPosterType, mod("users"))

	// The CRM: every enquiry and contact attempt, one profile per customer.
	crm := g.Group("/crm")
	crm.GET("/summary", h.CRM.Summary, mod("crm"))
	crm.GET("/options", h.CRM.Options, mod("crm"))
	crm.GET("/enquiries", h.CRM.Enquiries, mod("crm"))
	crm.PUT("/enquiries/seen", h.CRM.MarkSeen, mod("crm"))
	crm.GET("/leads", h.CRM.Leads, mod("crm"))
	crm.POST("/leads", h.CRM.CreateLead, mod("crm"))
	crm.GET("/leads/:id", h.CRM.Lead, mod("crm"))
	crm.PUT("/leads/:id", h.CRM.UpdateLead, mod("crm"))
	crm.POST("/leads/:id/notes", h.CRM.AddNote, mod("crm"))
	crm.GET("/sheets", h.CRM.SheetStatus, mod("crm"))
	crm.POST("/sheets/sync", h.CRM.SyncSheets, mod("crm"))

	// Moderation: once anyone can post a flat, some listings are wrong or
	// dishonest, and someone has to answer for them.
	g.GET("/reports", h.Admin.ListReports, mod("moderation"))
	g.PUT("/reports/:id", h.Admin.ResolveReport, mod("moderation"))
	// The sweep also runs on a timer; this is how an administrator runs it now
	// and sees what it did.
	g.POST("/listings/sweep-expiry", h.Admin.SweepExpiredListings, mod("moderation"))

	// Trust and coverage: an administrator records the outcome of a check made
	// elsewhere, and can post for an owner who is not at a keyboard.
	g.PUT("/clients/:id/verification", h.Admin.SetClientVerification, mod("users"))
	g.POST("/clients/:id/properties", h.Admin.CreatePropertyForClient, mod("properties"))

	g.POST("/cities", h.Admin.CreateCity, mod("locations"))
	g.PUT("/cities/:id", h.Admin.UpdateCity, mod("locations"))
	g.DELETE("/cities/:id", h.Admin.DeleteCity, mod("locations"))

	g.POST("/localities", h.Admin.CreateLocality, mod("locations"))
	g.PUT("/localities/:id", h.Admin.UpdateLocality, mod("locations"))
	g.DELETE("/localities/:id", h.Admin.DeleteLocality, mod("locations"))

	g.POST("/amenities", h.Admin.CreateAmenity, mod("locations"))
	g.PUT("/amenities/:id", h.Admin.UpdateAmenity, mod("locations"))
	g.DELETE("/amenities/:id", h.Admin.DeleteAmenity, mod("locations"))

	g.GET("/banners", h.Admin.ListBanners, mod("content"))
	g.POST("/banners", h.Admin.CreateBanner, mod("content"))
	g.PUT("/banners/:id", h.Admin.UpdateBanner, mod("content"))
	g.DELETE("/banners/:id", h.Admin.DeleteBanner, mod("content"))

	g.GET("/featured", h.Admin.ListFeatured, mod("content"))
	g.POST("/featured", h.Admin.AddFeatured, mod("content"))
	g.DELETE("/featured/:id", h.Admin.RemoveFeatured, mod("content"))

	g.GET("/pages", h.Admin.ListPages, mod("content"))
	g.POST("/pages", h.Admin.SavePage, mod("content"))
	g.DELETE("/pages/:id", h.Admin.DeletePage, mod("content"))

	g.POST("/uploads", h.Admin.UploadAsset, mod("content"))
}
