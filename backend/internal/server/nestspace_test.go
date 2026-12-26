package server_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/rera/property-platform/backend/internal/models"
)

// Tests for the NestSpace requirements: projects are admin-only, owners and
// brokers post individual properties, only live cities take listings, email is
// optional at registration, locality search works by name, and general
// enquiries reach the administrators.

// newAdmin registers an account and promotes it, returning an admin token.
func (env *testEnv) newAdmin(t *testing.T, email, mobile string) string {
	t.Helper()
	env.register(t, "customer", email, mobile, "Site Admin")
	return env.promoteToAdmin(t, email)
}

// seedUpcomingCity adds a city that is not live yet, with one locality.
func (env *testEnv) seedUpcomingCity(t *testing.T) (uint, uint) {
	t.Helper()
	city := models.City{Name: "Mumbai", Slug: "mumbai", State: "Maharashtra"}
	if err := env.db.Where("slug = ?", "mumbai").FirstOrCreate(&city).Error; err != nil {
		t.Fatalf("seed city: %v", err)
	}
	if err := env.db.Model(&city).Update("is_live", false).Error; err != nil {
		t.Fatalf("mark city upcoming: %v", err)
	}
	locality := models.Locality{CityID: city.ID, Name: "Powai", Slug: "powai"}
	if err := env.db.Where("city_id = ? AND slug = ?", city.ID, "powai").
		FirstOrCreate(&locality).Error; err != nil {
		t.Fatalf("seed locality: %v", err)
	}
	return city.ID, locality.ID
}

func TestOnlyAnAdminCanCreateAProject(t *testing.T) {
	env := setup(t)
	cityID, localityID := env.seedLocation(t)
	builderToken, _ := env.register(t, "client", "notproject@example.com", "9800000501", "Not A Project")

	// A builder account asking for a project still gets an individual listing.
	payload := propertyPayload(cityID, localityID, "Wishful Towers")
	payload["is_project"] = true
	created := env.do(t, http.MethodPost, "/api/v1/client/properties", builderToken, payload)
	if created.Status != http.StatusCreated {
		t.Fatalf("create: status %d (%s)", created.Status, created.Message)
	}
	if created.Data["is_project"] != false {
		t.Errorf("a non-admin listing was flagged as a project: %v", created.Data["is_project"])
	}

	// The administrator's listing is a project when they say so.
	adminToken := env.newAdmin(t, "projadmin@example.com", "9800000502")
	project := env.do(t, http.MethodPost, "/api/v1/client/properties", adminToken,
		map[string]any{
			"name": "Skyline Heights", "is_project": true, "property_type": "APARTMENT",
			"construction_status": "UNDER_CONSTRUCTION", "city_id": cityID, "locality_id": localityID,
			"address": "Baner Road", "description": "A new launch. A bright and airy home in a well kept society with covered parking, lift, power backup and round the clock security. Schools, hospitals, shops and the main road are within a short walk of the gate.",
			"configurations": []map[string]any{{"name": "2 BHK", "bedrooms": 2, "price": 8000000}},
			"rera":           map[string]any{"registration_number": "P52100000777", "authority": "MahaRERA"},
		})
	if project.Status != http.StatusCreated {
		t.Fatalf("admin create project: status %d (%s)", project.Status, project.Message)
	}
	if project.Data["is_project"] != true {
		t.Fatalf("the admin's project was not flagged as one")
	}
	projectID := int(project.Data["id"].(float64))
	env.uploadImage(t, projectID, adminToken)

	// The administrator's own listing needs no review: "submit" publishes it.
	published := env.do(t, http.MethodPost,
		fmt.Sprintf("/api/v1/client/properties/%d/submit", projectID), adminToken, nil)
	if published.Status != http.StatusOK {
		t.Fatalf("admin publish: status %d (%s)", published.Status, published.Message)
	}
	if published.Data["property_status"] != "PUBLISHED" {
		t.Errorf("status = %v, want PUBLISHED", published.Data["property_status"])
	}

	// The Projects page lists it, and only projects.
	projects := env.do(t, http.MethodGet, "/api/v1/properties?project=true", "", nil)
	if projects.Status != http.StatusOK || len(projects.List) != 1 {
		t.Fatalf("project search: status %d, %d results, want 1", projects.Status, len(projects.List))
	}
	if first := projects.List[0].(map[string]any); first["name"] != "Skyline Heights" {
		t.Errorf("project search returned %v", first["name"])
	}
}

func TestAProjectStillNeedsItsRERANumber(t *testing.T) {
	env := setup(t)
	cityID, localityID := env.seedLocation(t)
	adminToken := env.newAdmin(t, "reraadmin@example.com", "9800000503")

	payload := propertyPayload(cityID, localityID, "Unregistered Heights")
	payload["is_project"] = true
	delete(payload, "rera")
	created := env.do(t, http.MethodPost, "/api/v1/client/properties", adminToken, payload)
	if created.Status != http.StatusCreated {
		t.Fatalf("create: status %d (%s)", created.Status, created.Message)
	}
	propertyID := int(created.Data["id"].(float64))
	env.uploadImage(t, propertyID, adminToken)

	res := env.do(t, http.MethodPost,
		fmt.Sprintf("/api/v1/client/properties/%d/submit", propertyID), adminToken, nil)
	if res.Status == http.StatusOK {
		t.Error("a project without a RERA number was published")
	}
}

func TestAnOwnersPostWaitsForTheAdmin(t *testing.T) {
	env := setup(t)
	cityID, localityID := env.seedLocation(t)
	ownerToken := env.registerOwner(t, "waiting@example.com", "9800000504", "Waiting Owner")

	payload := propertyPayload(cityID, localityID, "Owner Resale Flat")
	delete(payload, "rera")
	created := env.do(t, http.MethodPost, "/api/v1/client/properties", ownerToken, payload)
	propertyID := int(created.Data["id"].(float64))
	env.uploadImage(t, propertyID, ownerToken)
	submitted := env.do(t, http.MethodPost,
		fmt.Sprintf("/api/v1/client/properties/%d/submit", propertyID), ownerToken, nil)
	if submitted.Data["property_status"] != "SUBMITTED" {
		t.Fatalf("owner submit: status %v, want SUBMITTED", submitted.Data["property_status"])
	}

	// Not visible to the public until an administrator approves it.
	before := env.do(t, http.MethodGet, "/api/v1/properties", "", nil)
	if len(before.List) != 0 {
		t.Fatalf("an unapproved post is public: %d results", len(before.List))
	}

	adminToken := env.newAdmin(t, "approver@example.com", "9800000505")
	approve := env.do(t, http.MethodPut,
		fmt.Sprintf("/api/v1/admin/properties/%d/approve", propertyID), adminToken,
		map[string]any{"publish": true})
	if approve.Status != http.StatusOK {
		t.Fatalf("approve: status %d (%s)", approve.Status, approve.Message)
	}
	after := env.do(t, http.MethodGet, "/api/v1/properties?project=false", "", nil)
	if len(after.List) != 1 {
		t.Errorf("the approved post is not public: %d results", len(after.List))
	}
}

func TestAnAdminCanEditAndDeleteAnyListing(t *testing.T) {
	env := setup(t)
	cityID, localityID := env.seedLocation(t)
	ownerToken := env.registerOwner(t, "editme@example.com", "9800000506", "Edit Me")
	created := env.do(t, http.MethodPost, "/api/v1/client/properties", ownerToken,
		propertyPayload(cityID, localityID, "Original Name"))
	propertyID := int(created.Data["id"].(float64))

	adminToken := env.newAdmin(t, "editor@example.com", "9800000507")
	path := fmt.Sprintf("/api/v1/client/properties/%d", propertyID)

	loaded := env.do(t, http.MethodGet, path, adminToken, nil)
	if loaded.Status != http.StatusOK {
		t.Fatalf("admin load: status %d (%s)", loaded.Status, loaded.Message)
	}
	updated := env.do(t, http.MethodPut, path, adminToken, map[string]any{"name": "Corrected Name"})
	if updated.Status != http.StatusOK || updated.Data["name"] != "CORRECTED NAME" { // listing titles are stored in capitals
		t.Fatalf("admin edit: status %d (%s), name %v", updated.Status, updated.Message, updated.Data["name"])
	}

	// Another owner still cannot touch it.
	otherToken := env.registerOwner(t, "other@example.com", "9800000508", "Other Owner")
	if res := env.do(t, http.MethodDelete, path, otherToken, nil); res.Status == http.StatusOK {
		t.Fatal("an owner deleted someone else's listing")
	}

	deleted := env.do(t, http.MethodDelete, path, adminToken, nil)
	if deleted.Status != http.StatusOK {
		t.Fatalf("admin delete: status %d (%s)", deleted.Status, deleted.Message)
	}
	if res := env.do(t, http.MethodGet, path, adminToken, nil); res.Status != http.StatusNotFound {
		t.Errorf("deleted listing still loads: status %d", res.Status)
	}
}

func TestListingsAreRefusedInAnUpcomingCity(t *testing.T) {
	env := setup(t)
	cityID, localityID := env.seedUpcomingCity(t)
	ownerToken := env.registerOwner(t, "toosoon@example.com", "9800000509", "Too Soon")

	res := env.do(t, http.MethodPost, "/api/v1/client/properties", ownerToken,
		propertyPayload(cityID, localityID, "Powai Flat"))
	if res.Status != http.StatusBadRequest && res.Status != http.StatusUnprocessableEntity {
		t.Fatalf("a listing in an upcoming city was accepted: status %d", res.Status)
	}

	// Even a published listing there stays out of the public search.
	adminToken := env.newAdmin(t, "prelaunch@example.com", "9800000510")
	created := env.do(t, http.MethodPost, "/api/v1/client/properties", adminToken,
		propertyPayload(cityID, localityID, "Prelaunch Towers"))
	if created.Status != http.StatusCreated {
		t.Fatalf("admin create in upcoming city: status %d (%s)", created.Status, created.Message)
	}
	propertyID := int(created.Data["id"].(float64))
	env.uploadImage(t, propertyID, adminToken)
	env.do(t, http.MethodPost, fmt.Sprintf("/api/v1/client/properties/%d/submit", propertyID), adminToken, nil)

	search := env.do(t, http.MethodGet, "/api/v1/properties?city=mumbai", "", nil)
	if len(search.List) != 0 {
		t.Errorf("a listing in an upcoming city appeared in search: %d results", len(search.List))
	}

	meta := env.do(t, http.MethodGet, "/api/v1/meta", "", nil)
	cities, _ := meta.Data["cities"].([]any)
	live := map[string]bool{}
	for _, c := range cities {
		city := c.(map[string]any)
		live[city["slug"].(string)] = city["is_live"] == true
	}
	if live["mumbai"] {
		t.Error("/meta reports the upcoming city as live")
	}
}

// Email is optional. When it is given a code is sent to verify it, but the
// account works straight away and logs in with email or mobile and password
// whether or not the email is verified. Mobile numbers are not sent codes
// while mobile OTP is switched off.
func TestRegistrationEmailIsOptional(t *testing.T) {
	env := setup(t)

	// Two people without an email must both be able to register: an empty
	// value is stored as NULL, which the unique index allows more than once.
	for i, mobile := range []string{"9800000511", "9800000510"} {
		res := env.do(t, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
			"full_name": fmt.Sprintf("Mobile Only %d", i), "mobile": mobile,
			"password": "Password@123", "profile_type": "BUYER",
		})
		if res.Status != http.StatusCreated || res.Data["tokens"] == nil {
			t.Fatalf("register without email (%s): status %d (%s), tokens %v", mobile, res.Status, res.Message, res.Data["tokens"])
		}
		if res.Data["verification"] != nil {
			t.Errorf("a code was reported for an account with no email: %v", res.Data["verification"])
		}
	}

	res := env.do(t, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"full_name": "Email Buyer", "email": "emailbuyer@example.com", "mobile": "9800000512",
		"password": "Password@123", "profile_type": "BUYER",
	})
	if res.Status != http.StatusCreated || res.Data["tokens"] == nil {
		t.Fatalf("register with email: status %d (%s)", res.Status, res.Message)
	}
	if res.Data["verification"] == nil {
		t.Error("no verification code was reported for the email")
	}

	// Only an email code was issued; nothing went to any mobile.
	var emailCodes, mobileCodes int64
	env.db.Model(&models.OTPRequest{}).
		Where("email = ? AND purpose = ?", "emailbuyer@example.com", models.OTPPurposeEmailVerify).Count(&emailCodes)
	env.db.Model(&models.OTPRequest{}).Where("mobile <> ''").Count(&mobileCodes)
	if emailCodes != 1 || mobileCodes != 0 {
		t.Errorf("codes issued: email %d (want 1), mobile %d (want 0)", emailCodes, mobileCodes)
	}

	// The unverified email does not stop either kind of password login.
	for _, id := range []map[string]any{
		{"email": "emailbuyer@example.com"}, {"mobile": "9800000512"}, {"mobile": "9800000511"},
	} {
		id["password"] = "Password@123"
		if login := env.do(t, http.MethodPost, "/api/v1/auth/login", "", id); login.Status != http.StatusOK {
			t.Errorf("login %v: status %d (%s)", id, login.Status, login.Message)
		}
	}

	// Mobile OTP login is refused until the feature is switched on.
	if otp := env.do(t, http.MethodPost, "/api/v1/auth/login-otp", "", map[string]any{
		"mobile": "9800000512", "code": "123456",
	}); otp.Status == http.StatusOK {
		t.Error("mobile OTP login worked while it is switched off")
	}

	// An email, when given, must still be valid.
	bad := env.do(t, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"full_name": "Bad Email", "email": "not-an-email", "mobile": "9800000513",
		"password": "Password@123", "profile_type": "BUYER",
	})
	if bad.Status == http.StatusCreated {
		t.Error("an invalid email was accepted")
	}
}

func TestKeywordSearchMatchesTheLocalityName(t *testing.T) {
	env := setup(t)
	cityID, localityID := env.seedLocation(t)
	adminToken := env.newAdmin(t, "searcher@example.com", "9800000514")

	// Neither the name nor the address mentions Baner; only the locality does.
	payload := propertyPayload(cityID, localityID, "Green Meadows")
	payload["address"] = "Survey 12, Near the Highway"
	created := env.do(t, http.MethodPost, "/api/v1/client/properties", adminToken, payload)
	propertyID := int(created.Data["id"].(float64))
	env.uploadImage(t, propertyID, adminToken)
	env.do(t, http.MethodPost, fmt.Sprintf("/api/v1/client/properties/%d/submit", propertyID), adminToken, nil)

	res := env.do(t, http.MethodGet, "/api/v1/properties?q=Baner", "", nil)
	if len(res.List) != 1 {
		t.Errorf("searching by locality name found %d listings, want 1", len(res.List))
	}
}

func TestLocalitiesArePopularFirstThenAlphabetical(t *testing.T) {
	env := setup(t)
	cityID, _ := env.seedLocation(t)
	for _, name := range []string{"Wakad", "Aundh", "Kharadi"} {
		env.db.Create(&models.Locality{CityID: cityID, Name: name, Slug: "x-" + name, DisplayOrder: 1})
	}
	res := env.do(t, http.MethodGet, fmt.Sprintf("/api/v1/localities?city_id=%d", cityID), "", nil)
	// The popular localities lead (Kharadi, then Hinjewadi, in Pune); every
	// other locality follows in A–Z order.
	var names []string
	popularDone := false
	for _, item := range res.List {
		m := item.(map[string]any)
		if m["is_popular"] == true {
			if popularDone {
				t.Fatalf("a popular locality came after the A–Z list: %v", m["name"])
			}
			continue
		}
		popularDone = true
		names = append(names, m["name"].(string))
	}
	for i := 1; i < len(names); i++ {
		if strings.ToLower(names[i-1]) > strings.ToLower(names[i]) {
			t.Fatalf("localities are not in A–Z order: %v", names)
		}
	}
}

func TestAGeneralEnquiryReachesTheAdministrators(t *testing.T) {
	env := setup(t)
	adminToken := env.newAdmin(t, "leads@example.com", "9800000515")

	// The homepage popup needs a budget.
	noBudget := env.do(t, http.MethodPost, "/api/v1/leads", "", map[string]any{
		"name": "Asha", "mobile": "9800000516", "requirement": "2 BHK", "source": "HOME_POPUP",
	})
	if noBudget.Status == http.StatusCreated {
		t.Error("a homepage enquiry without a budget was accepted")
	}

	created := env.do(t, http.MethodPost, "/api/v1/leads", "", map[string]any{
		"name": "Asha", "mobile": "9800000516", "requirement": "2 BHK",
		"budget": "₹50 – 75 Lakh", "source": "HOME_POPUP",
	})
	if created.Status != http.StatusCreated {
		t.Fatalf("create lead: status %d (%s)", created.Status, created.Message)
	}
	leadID := int(created.Data["id"].(float64))

	// Only an administrator can read the list.
	customerToken, _ := env.register(t, "customer", "nosy@example.com", "9800000517", "Nosy")
	if res := env.do(t, http.MethodGet, "/api/v1/admin/crm/leads", customerToken, nil); res.Status != http.StatusForbidden {
		t.Errorf("a customer listed enquiries: status %d", res.Status)
	}

	list := env.do(t, http.MethodGet, "/api/v1/admin/crm/leads", adminToken, nil)
	if list.Status != http.StatusOK || len(list.List) != 1 {
		t.Fatalf("admin list: status %d, %d leads", list.Status, len(list.List))
	}

	var notified int64
	env.db.Model(&models.Notification{}).Where("title LIKE ?", "New enquiry:%").Count(&notified)
	if notified == 0 {
		t.Error("no administrator was notified of the enquiry")
	}

	updated := env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/admin/crm/leads/%d", leadID), adminToken,
		map[string]any{"name": "Asha", "mobile": "9800000516", "stage": "CONTACTED", "remarks": "Called, wants Baner"})
	if updated.Status != http.StatusOK || updated.Data["stage"] != "CONTACTED" {
		t.Errorf("update lead: status %d (%s), %v", updated.Status, updated.Message, updated.Data["stage"])
	}
}
