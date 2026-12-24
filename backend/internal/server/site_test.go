package server_test

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/rera/property-platform/backend/internal/models"
	"github.com/rera/property-platform/backend/pkg/auth"
)

// plantCode replaces the latest code sent to an address with a known one.
// Codes are stored hashed, so a test cannot read the one that was emailed.
func (env *testEnv) plantCode(t *testing.T, email string, purpose models.OTPPurpose, code string) {
	t.Helper()
	hash, err := auth.HashPassword(code)
	if err != nil {
		t.Fatalf("hash code: %v", err)
	}
	res := env.db.Model(&models.OTPRequest{}).
		Where("email = ? AND purpose = ?", email, purpose).Update("code_hash", hash)
	if res.Error != nil || res.RowsAffected == 0 {
		t.Fatalf("plant code for %s: %v (%d rows)", email, res.Error, res.RowsAffected)
	}
}

// raw performs a request without decoding the envelope.
func (env *testEnv) raw(method, path, token string, body *bytes.Buffer, contentType string) *httptest.ResponseRecorder {
	if body == nil {
		body = &bytes.Buffer{}
	}
	req := httptest.NewRequest(method, path, body)
	if contentType != "" {
		req.Header.Set(echo.HeaderContentType, contentType)
	}
	if token != "" {
		req.Header.Set(echo.HeaderAuthorization, "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	env.e.ServeHTTP(rec, req)
	return rec
}

// A brochure is released only after the visitor verifies an email code. No
// account is needed, and every access is logged.
func TestBrochureNeedsAnEmailCode(t *testing.T) {
	env := setup(t)
	propertyID, _ := env.publishedSale(t, "71")
	doc := models.PropertyDocument{PropertyID: uint(propertyID), DocType: models.DocBrochure,
		Name: "Brochure.pdf", FileURL: "/uploads/properties/brochure.pdf", MimeType: "application/pdf"}
	if err := env.db.Create(&doc).Error; err != nil {
		t.Fatalf("create brochure: %v", err)
	}
	base := fmt.Sprintf("/api/v1/properties/%d/brochure", propertyID)

	// The old direct download no longer hands the brochure out.
	direct := env.raw(http.MethodGet, fmt.Sprintf("/api/v1/properties/%d/documents/%d/download", propertyID, doc.ID), "", nil, "")
	if direct.Code != http.StatusForbidden {
		t.Errorf("direct brochure download: status %d, want 403", direct.Code)
	}
	// Nor does the public property page reveal the file's address.
	page := env.do(t, http.MethodGet, fmt.Sprintf("/api/v1/properties/%d", propertyID), "", nil)
	if strings.Contains(fmt.Sprint(page.Data["documents"]), doc.FileURL) {
		t.Error("the public property response exposes the brochure file URL")
	}

	send := env.do(t, http.MethodPost, base+"/code", "", map[string]any{
		"name": "Brochure Reader", "email": "Reader@Example.com",
	})
	if send.Status != http.StatusOK {
		t.Fatalf("request code: status %d (%s)", send.Status, send.Message)
	}

	wrong := env.do(t, http.MethodPost, base+"/verify", "", map[string]any{
		"email": "reader@example.com", "code": "000000",
	})
	if wrong.Status == http.StatusOK {
		t.Fatal("a wrong code released the brochure")
	}

	env.plantCode(t, "reader@example.com", models.OTPPurposeBrochure, "246810")
	ok := env.do(t, http.MethodPost, base+"/verify", "", map[string]any{
		"email": "reader@example.com", "code": "246810",
	})
	if ok.Status != http.StatusOK {
		t.Fatalf("verify: status %d (%s)", ok.Status, ok.Message)
	}
	link, _ := ok.Data["download_url"].(string)
	if !strings.HasPrefix(link, base+"/download?token=") {
		t.Fatalf("download_url = %q", link)
	}

	got := env.raw(http.MethodGet, link, "", nil, "")
	if got.Code != http.StatusFound || got.Header().Get("Location") != doc.FileURL {
		t.Fatalf("download: status %d, location %q", got.Code, got.Header().Get("Location"))
	}
	if bad := env.raw(http.MethodGet, base+"/download?token=forged", "", nil, ""); bad.Code != http.StatusForbidden {
		t.Errorf("forged token: status %d, want 403", bad.Code)
	}

	var req models.BrochureRequest
	env.db.Where("email = ?", "reader@example.com").First(&req)
	if req.VerifiedAt == nil || req.DownloadCount != 1 || req.Name != "Brochure Reader" {
		t.Errorf("access log: verified %v, downloads %d, name %q", req.VerifiedAt, req.DownloadCount, req.Name)
	}

	// The code is single-use.
	again := env.do(t, http.MethodPost, base+"/verify", "", map[string]any{
		"email": "reader@example.com", "code": "246810",
	})
	if again.Status == http.StatusOK {
		t.Error("a used code was accepted a second time")
	}
}

// The site reads its contact details from settings; undecided details stay
// empty rather than invented.
func TestSiteSettingsDefaultsAndAdminEdits(t *testing.T) {
	env := setup(t)
	got := env.do(t, http.MethodGet, "/api/v1/settings", "", nil)
	if got.Status != http.StatusOK {
		t.Fatalf("settings: status %d (%s)", got.Status, got.Message)
	}
	if got.Data["contact_phone"] != "+91 9373238195" || got.Data["business_email"] != "" || got.Data["domain"] != "" {
		t.Errorf("defaults = %v", got.Data)
	}
	features, _ := got.Data["features"].(map[string]any)
	payments, _ := got.Data["payments"].(map[string]any)
	if features["mobile_otp"] != false || features["email_otp"] != true || payments["enabled"] != false {
		t.Errorf("features %v, payments %v", features, payments)
	}

	admin := env.newAdmin(t, "settings.admin@example.com", "9800000951")
	customer, _ := env.register(t, "customer", "settings.cust@example.com", "9800000952", "Cust")
	if res := env.do(t, http.MethodPut, "/api/v1/admin/settings", customer, map[string]any{"business_email": "x@y.in"}); res.Status != http.StatusForbidden {
		t.Errorf("customer edit: status %d, want 403", res.Status)
	}
	if res := env.do(t, http.MethodPut, "/api/v1/admin/settings", admin, map[string]any{"business_email": "not-an-email"}); res.Status == http.StatusOK {
		t.Error("an invalid business email was saved")
	}
	res := env.do(t, http.MethodPut, "/api/v1/admin/settings", admin, map[string]any{"business_email": "hello@nestspace.example"})
	if res.Status != http.StatusOK || res.Data["business_email"] != "hello@nestspace.example" {
		t.Fatalf("save: status %d (%s) %v", res.Status, res.Message, res.Data)
	}
	if after := env.do(t, http.MethodGet, "/api/v1/settings", "", nil); after.Data["contact_phone"] != "+91 9373238195" {
		t.Error("saving one setting changed another")
	}

	// The launch dashboard counts run against the real tables.
	stats := env.do(t, http.MethodGet, "/api/v1/admin/launch-stats", admin, nil)
	if stats.Status != http.StatusOK || stats.Data["customer_registrations"] != float64(1) {
		t.Errorf("launch stats: status %d (%s) %v", stats.Status, stats.Message, stats.Data)
	}
}

func resumeForm(t *testing.T, fields map[string]string, filename string, content []byte) (*bytes.Buffer, string) {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	for k, v := range fields {
		_ = w.WriteField(k, v)
	}
	if filename != "" {
		part, err := w.CreateFormFile("resume", filename)
		if err != nil {
			t.Fatalf("form file: %v", err)
		}
		_, _ = part.Write(content)
	}
	w.Close()
	return &body, w.FormDataContentType()
}

// Vacancies are managed by the admin, applications reach the admin, and
// resumes are never public files.
func TestCareerApplicationsReachTheAdmin(t *testing.T) {
	env := setup(t)
	admin := env.newAdmin(t, "careers.admin@example.com", "9800000961")

	if jobs := env.do(t, http.MethodGet, "/api/v1/careers", "", nil); len(jobs.List) != 0 {
		t.Fatalf("a fresh site lists %d vacancies; none may be invented", len(jobs.List))
	}
	job := env.do(t, http.MethodPost, "/api/v1/admin/jobs", admin, map[string]any{
		"title": "Sales Executive", "description": "Meet buyers at site visits, explain the projects and their pricing, follow up on every enquiry the same day and keep the CRM up to date for the sales manager.", "location": "Pune",
	})
	if job.Status != http.StatusCreated {
		t.Fatalf("create job: status %d (%s)", job.Status, job.Message)
	}
	jobID := int(job.Data["id"].(float64))
	if jobs := env.do(t, http.MethodGet, "/api/v1/careers", "", nil); len(jobs.List) != 1 {
		t.Fatalf("open vacancies = %d, want 1", len(jobs.List))
	}

	pdf := []byte("%PDF-1.4\n1 0 obj<<>>endobj\ntrailer<<>>\n%%EOF")
	fields := map[string]string{"job_id": fmt.Sprint(jobID), "name": "Asha Patil",
		"mobile": "9812300001", "email": "asha@example.com", "message": "Five years in sales."}

	body, ct := resumeForm(t, fields, "cv.exe", []byte("MZ binary"))
	if rec := env.raw(http.MethodPost, "/api/v1/careers/apply", "", body, ct); rec.Code == http.StatusCreated {
		t.Error("a non-document resume was accepted")
	}
	body, ct = resumeForm(t, fields, "", nil)
	if rec := env.raw(http.MethodPost, "/api/v1/careers/apply", "", body, ct); rec.Code == http.StatusCreated {
		t.Error("an application without a resume was accepted")
	}
	body, ct = resumeForm(t, fields, "Asha CV.pdf", pdf)
	if rec := env.raw(http.MethodPost, "/api/v1/careers/apply", "", body, ct); rec.Code != http.StatusCreated {
		t.Fatalf("apply: status %d (%s)", rec.Code, rec.Body.String())
	}

	apps := env.do(t, http.MethodGet, "/api/v1/admin/job-applications", admin, nil)
	if len(apps.List) != 1 {
		t.Fatalf("admin sees %d applications, want 1", len(apps.List))
	}
	app := apps.List[0].(map[string]any)
	if app["job_title"] != "Sales Executive" || app["has_resume"] != true {
		t.Errorf("application = %v", app)
	}
	appID := int(app["id"].(float64))
	cv := env.raw(http.MethodGet, fmt.Sprintf("/api/v1/admin/job-applications/%d/resume", appID), admin, nil, "")
	if cv.Code != http.StatusOK || !bytes.Equal(cv.Body.Bytes(), pdf) {
		t.Errorf("resume download: status %d, %d bytes", cv.Code, cv.Body.Len())
	}

	// The stored file is not reachable through the public uploads route.
	var stored models.JobApplication
	env.db.First(&stored, appID)
	if !strings.HasPrefix(stored.ResumeKey, "private/") {
		t.Errorf("resume stored at %q, want under private/", stored.ResumeKey)
	}
	if rec := env.raw(http.MethodGet, "/uploads/"+stored.ResumeKey, "", nil, ""); rec.Code != http.StatusNotFound {
		t.Errorf("public resume URL: status %d, want 404", rec.Code)
	}
	if rec := env.raw(http.MethodGet, "/uploads/x/../"+stored.ResumeKey, "", nil, ""); rec.Code != http.StatusNotFound {
		t.Errorf("public resume URL via ..: status %d, want 404", rec.Code)
	}

	// Closing the vacancy takes it off the Career page.
	env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/admin/jobs/%d", jobID), admin, map[string]any{
		"title": "Sales Executive", "status": "CLOSED",
	})
	if jobs := env.do(t, http.MethodGet, "/api/v1/careers", "", nil); len(jobs.List) != 0 {
		t.Errorf("a closed vacancy is still listed")
	}
}

// A broker must state the brokerage before a listing goes in for review, and
// the public label says who posted it.
func TestBrokerAndOwnerListingLabels(t *testing.T) {
	env := setup(t)
	cityID, localityID := env.seedLocation(t)
	admin := env.newAdmin(t, "labels.admin@example.com", "9800000971")

	brokerBody := baseSignup("broker.label@example.com", "9800000972", "Ravi Broker")
	brokerBody["profile_type"] = "AGENT"
	broker := env.registerWith(t, brokerBody).Data["tokens"].(map[string]any)["access_token"].(string)

	payload := rentalPayload(cityID, localityID, "broker flat", 25000)
	created := env.do(t, http.MethodPost, "/api/v1/client/properties", broker, payload)
	if created.Status != http.StatusCreated {
		t.Fatalf("broker create: status %d (%s)", created.Status, created.Message)
	}
	id := int(created.Data["id"].(float64))
	if created.Data["name"] != "BROKER FLAT" {
		t.Errorf("title = %v, want capitals", created.Data["name"])
	}
	env.uploadRoomPhoto(t, id, broker)
	submit := fmt.Sprintf("/api/v1/client/properties/%d/submit", id)
	if res := env.do(t, http.MethodPost, submit, broker, nil); res.Status == http.StatusOK {
		t.Fatal("a broker listing went for review without a brokerage disclosure")
	}
	env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/client/properties/%d", id), broker,
		map[string]any{"brokerage_details": "One month's rent"})
	if res := env.do(t, http.MethodPost, submit, broker, nil); res.Status != http.StatusOK {
		t.Fatalf("submit: status %d (%s)", res.Status, res.Message)
	}
	env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/admin/properties/%d/approve", id), admin, map[string]any{"publish": true})

	public := env.do(t, http.MethodGet, fmt.Sprintf("/api/v1/properties/%d", id), "", nil)
	if public.Data["listing_label"] != "BROKER" || public.Data["brokerage_details"] != "One month's rent" {
		t.Errorf("broker listing: label %v, brokerage %v", public.Data["listing_label"], public.Data["brokerage_details"])
	}

	// An owner's listing carries no label until the admin verifies the
	// account is really an owner.
	owner := env.newOwner(t, "owner.label@example.com", "9800000973")
	oc := env.do(t, http.MethodPost, "/api/v1/client/properties", owner, rentalPayload(cityID, localityID, "Owner Flat", 20000))
	oid := int(oc.Data["id"].(float64))
	env.publish(t, oid, owner, admin)
	path := fmt.Sprintf("/api/v1/properties/%d", oid)
	if got := env.do(t, http.MethodGet, path, "", nil); got.Data["listing_label"] != nil {
		t.Errorf("unverified owner label = %v, want none", got.Data["listing_label"])
	}
	var client models.Client
	env.db.Joins("JOIN users ON users.id = clients.user_id").Where("users.email = ?", "owner.label@example.com").First(&client)
	if res := env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/admin/clients/%d/poster-type", client.ID), admin,
		map[string]any{"profile_type": "OWNER", "verified": true}); res.Status != http.StatusOK {
		t.Fatalf("set poster type: status %d (%s)", res.Status, res.Message)
	}
	if got := env.do(t, http.MethodGet, path, "", nil); got.Data["listing_label"] != "OWNER" {
		t.Errorf("verified owner label = %v, want OWNER", got.Data["listing_label"])
	}
}

// The deposit is entered as months of rent and the total is worked out.
func TestDepositIsMonthsOfRent(t *testing.T) {
	env := setup(t)
	cityID, localityID := env.seedLocation(t)
	owner := env.newOwner(t, "deposit@example.com", "9800000981")
	payload := rentalPayload(cityID, localityID, "Deposit Flat", 25000)
	payload["rental"].(map[string]any)["deposit_months"] = 3
	res := env.do(t, http.MethodPost, "/api/v1/client/properties", owner, payload)
	if res.Status != http.StatusCreated {
		t.Fatalf("create: status %d (%s)", res.Status, res.Message)
	}
	rental, _ := res.Data["rental_details"].(map[string]any)
	if rental["security_deposit"] != float64(75000) || rental["deposit_months"] != float64(3) {
		t.Errorf("rental = %v, want 3 months = 75000", rental)
	}
}

// Only the admin posts projects; contradictory statuses need an explicit
// override; and the configuration list is fixed for ordinary listings.
func TestProjectStatusTagsAndConfigurations(t *testing.T) {
	env := setup(t)
	cityID, localityID := env.seedLocation(t)
	admin := env.newAdmin(t, "tags.admin@example.com", "9800000991")

	project := propertyPayload(cityID, localityID, "Skyline Towers")
	project["is_project"] = true
	project["construction_status"] = "UPCOMING"
	project["construction_tags"] = []string{"READY_TO_MOVE"}
	if res := env.do(t, http.MethodPost, "/api/v1/client/properties", admin, project); res.Status == http.StatusCreated {
		t.Error("Coming Soon together with Ready to Move was accepted without an override")
	}
	project["construction_tags_override"] = true
	res := env.do(t, http.MethodPost, "/api/v1/client/properties", admin, project)
	if res.Status != http.StatusCreated {
		t.Fatalf("create with override: status %d (%s)", res.Status, res.Message)
	}
	if res.Data["is_project"] != true || res.Data["name"] != "Skyline Towers" {
		t.Errorf("project = is_project %v, name %v (project names keep their case)", res.Data["is_project"], res.Data["name"])
	}

	owner := env.newOwner(t, "tags.owner@example.com", "9800000992")
	flat := propertyPayload(cityID, localityID, "Owner Resale")
	delete(flat, "rera")
	flat["is_project"] = true
	flat["configurations"] = []map[string]any{{"name": "Penthouse", "carpet_area": 900, "bedrooms": 3, "bathrooms": 2, "price": 9000000}}
	if res := env.do(t, http.MethodPost, "/api/v1/client/properties", owner, flat); res.Status == http.StatusCreated {
		t.Error("a configuration outside the fixed list was accepted")
	}
	flat["configurations"] = []map[string]any{{"name": "2.5 BHK", "carpet_area": 900, "bedrooms": 2, "bathrooms": 2, "price": 9000000}}
	own := env.do(t, http.MethodPost, "/api/v1/client/properties", owner, flat)
	if own.Status != http.StatusCreated {
		t.Fatalf("owner create: status %d (%s)", own.Status, own.Message)
	}
	if own.Data["is_project"] == true {
		t.Error("an owner was able to post a project")
	}
}

// RERA review has its own states. An exemption needs evidence, and Restricted
// takes a listing off the site and keeps it off.
func TestRERAReviewStates(t *testing.T) {
	env := setup(t)
	propertyID, _ := env.publishedSale(t, "72")
	admin := env.promoteToAdmin(t, "saleadmin72@example.com")
	path := fmt.Sprintf("/api/v1/admin/properties/%d/rera", propertyID)

	if res := env.do(t, http.MethodPut, path, admin, map[string]any{"status": "VERIFIED_EXEMPTION"}); res.Status == http.StatusOK {
		t.Error("an exemption was recorded without evidence")
	}
	if res := env.do(t, http.MethodPut, path, admin, map[string]any{"status": "VERIFIED_EXEMPTION",
		"note": "Checked the MahaRERA order dated 01/12/2026"}); res.Status != http.StatusOK {
		t.Fatalf("exemption with evidence: status %d (%s)", res.Status, res.Message)
	}
	public := env.do(t, http.MethodGet, fmt.Sprintf("/api/v1/properties/%d", propertyID), "", nil)
	if strings.Contains(fmt.Sprint(public.Data["rera"]), "MahaRERA order") {
		t.Error("the admin's review note is shown publicly")
	}

	if res := env.do(t, http.MethodPut, path, admin, map[string]any{"status": "RESTRICTED"}); res.Status != http.StatusOK {
		t.Fatalf("restrict: status %d (%s)", res.Status, res.Message)
	}
	var p models.Property
	env.db.First(&p, propertyID)
	if p.IsPublic() {
		t.Fatalf("a restricted listing is still public (%s)", p.PropertyStatus)
	}
	approve := env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/admin/properties/%d/approve", propertyID), admin,
		map[string]any{"publish": true})
	if approve.Status == http.StatusOK {
		t.Error("a restricted listing was published again")
	}
}

// Approving twice (a double click, or two admins) gives a clear answer instead
// of "Only a submitted property can be approved".
func TestApprovingAnApprovedListingExplainsItself(t *testing.T) {
	env := setup(t)
	propertyID, _ := env.publishedSale(t, "73")
	admin := env.promoteToAdmin(t, "saleadmin73@example.com")
	res := env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/admin/properties/%d/approve", propertyID), admin,
		map[string]any{"publish": true})
	if res.Status == http.StatusOK || !strings.Contains(res.Message, "already approved") {
		t.Errorf("second approval: status %d, message %q", res.Status, res.Message)
	}
}

// An enquiry records the configuration picked from the fixed list.
func TestEnquiryConfigurationComesFromTheList(t *testing.T) {
	env := setup(t)
	propertyID, _ := env.publishedSale(t, "74")
	body := map[string]any{"property_id": propertyID, "name": "Meera", "mobile": "9812300011",
		"consent_contact": true, "configuration": "Penthouse"}
	if res := env.do(t, http.MethodPost, "/api/v1/inquiries", "", body); res.Status == http.StatusCreated {
		t.Error("an enquiry with an unknown configuration was accepted")
	}
	body["configuration"] = "3.5 BHK"
	if res := env.do(t, http.MethodPost, "/api/v1/inquiries", "", body); res.Status != http.StatusCreated {
		t.Fatalf("enquiry: status %d (%s)", res.Status, res.Message)
	}
	var inq models.Inquiry
	env.db.Last(&inq)
	if inq.ConfigurationLabel != "3.5 BHK" || inq.SharedWithClient {
		t.Errorf("enquiry: configuration %q, shared %v (must stay with the admin)", inq.ConfigurationLabel, inq.SharedWithClient)
	}
}
