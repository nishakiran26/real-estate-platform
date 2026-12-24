package server_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// formPayload is what the Post a property form sends for an owner or broker:
// every field, with the blanks the form leaves when nothing is typed.
func formPayload(cityID, localityID uint, purpose string) map[string]any {
	p := map[string]any{
		"name": "2 BHK flat in Baner", "brokerage_details": "1% of the deal value",
		"project_name": "", "builder_name": "", "property_type": "APARTMENT",
		"construction_status": "READY_TO_MOVE", "city_id": cityID, "locality_id": localityID,
		"address": "", "pincode": "", "description": "", "possession_date": "",
		"meta_title": "", "meta_description": "", "construction_tags": []string{},
		"construction_tags_override": false, "amenity_ids": []uint{}, "rera": nil,
		"purpose": purpose, "is_project": false,
		"configurations": []map[string]any{{
			"name": "2 BHK", "carpet_area": 0, "built_up_area": 0, "super_built_up_area": 0,
			"bedrooms": 2, "bathrooms": 1, "balconies": 1, "price": 0, "min_price": 0, "max_price": 0,
			"availability": "AVAILABLE", "number_of_units": 0,
		}},
		"rental": nil,
	}
	if purpose == "BUY" {
		p["configurations"].([]map[string]any)[0]["price"] = 6500000
	} else {
		p["rental"] = map[string]any{
			"monthly_rent": 25000, "security_deposit": 75000, "deposit_months": 3, "maintenance_amount": 0,
			"maintenance_included": false, "available_from": "", "furnishing_type": "UNFURNISHED",
			"tenant_preference": "ANYONE", "pet_allowed": false, "min_lease_months": 11,
			"max_lease_months": 0, "notice_period_days": 30,
		}
	}
	return p
}

func TestABrokerCanPostStraightAfterRegistering(t *testing.T) {
	env := setup(t)
	cityID, localityID := env.seedLocation(t)

	for i, purpose := range []string{"BUY", "RENT"} {
		// The session the registration page hands back, with no second login.
		reg := env.do(t, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
			"full_name": "Broker", "mobile": fmt.Sprintf("981110070%d", i), "password": "Password@123",
			"profile_type": "AGENT", "company_name": "Prime Realty",
		})
		if reg.Status != http.StatusCreated {
			t.Fatalf("register broker: status %d (%s)", reg.Status, reg.Message)
		}
		tokens, _ := reg.Data["tokens"].(map[string]any)
		if tokens == nil {
			session, _ := reg.Data["session"].(map[string]any)
			tokens, _ = session["tokens"].(map[string]any)
		}
		token, _ := tokens["access_token"].(string)
		if token == "" {
			t.Fatalf("registration gave no token: %v", reg.Data)
		}

		res := env.do(t, http.MethodPost, "/api/v1/client/properties", token, formPayload(cityID, localityID, purpose))
		if res.Status != http.StatusCreated {
			t.Fatalf("%s: broker could not save the listing: status %d (%s) %v", purpose, res.Status, res.Message, res.Data)
		}
	}
}

// A draft is saved one step at a time: the first step alone is enough. On
// submission every missing item is listed, each with the step to fix it in.
func TestADraftSavesStepByStepAndSubmissionListsWhatIsMissing(t *testing.T) {
	env := setup(t)
	cityID, localityID := env.seedLocation(t)
	reg := env.do(t, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"full_name": "Broker", "mobile": "9811100710", "password": "Password@123", "profile_type": "AGENT",
	})
	token := reg.Data["tokens"].(map[string]any)["access_token"].(string)

	// Only the basics: no configuration, no price, no brokerage yet.
	basics := formPayload(cityID, localityID, "BUY")
	basics["brokerage_details"] = ""
	basics["configurations"] = nil
	created := env.do(t, http.MethodPost, "/api/v1/client/properties", token, basics)
	if created.Status != http.StatusCreated {
		t.Fatalf("saving the first step: status %d (%s)", created.Status, created.Message)
	}
	id := int(created.Data["id"].(float64))

	// The units step, still without a price.
	units := env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/client/properties/%d", id), token, map[string]any{
		"configurations": []map[string]any{{"name": "2 BHK", "carpet_area": 650, "price": 0}},
	})
	if units.Status != http.StatusOK {
		t.Fatalf("saving the units step: status %d (%s)", units.Status, units.Message)
	}

	submit := env.do(t, http.MethodPost, fmt.Sprintf("/api/v1/client/properties/%d/submit", id), token, nil)
	if submit.Status != http.StatusBadRequest {
		t.Fatalf("incomplete listing submitted: status %d", submit.Status)
	}
	missing, _ := submit.Data["missing"].([]any)
	steps := map[string]bool{}
	for _, m := range missing {
		steps[m.(map[string]any)["field"].(string)] = true
	}
	for _, field := range []string{"brokerage_details", "address", "description", "configurations[0].price", "media"} {
		if !steps[field] {
			t.Errorf("submission did not report %s missing: %v", field, missing)
		}
	}
	if !strings.Contains(submit.Message, "the property address") || strings.Contains(submit.Message, "project") {
		t.Errorf("message speaks of a project to a broker: %q", submit.Message)
	}

	// A bad value names the field.
	bad := env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/client/properties/%d", id), token, map[string]any{"pincode": "4110"})
	if bad.Status != http.StatusUnprocessableEntity || !strings.Contains(bad.Message, "Pincode: must be exactly 6 digits") {
		t.Errorf("bad pincode: status %d, %q", bad.Status, bad.Message)
	}

	// A buyer account is told what to do, not just "no permission".
	buyer, _ := env.register(t, "customer", "buyer.post@example.com", "9811100711", "Buyer")
	denied := env.do(t, http.MethodPost, "/api/v1/client/properties", buyer, formPayload(cityID, localityID, "BUY"))
	if denied.Status != http.StatusForbidden || !strings.Contains(denied.Message, "turn on posting") {
		t.Errorf("buyer posting: status %d, %q", denied.Status, denied.Message)
	}
}

// After the first step the form is on the edit page, and every later step
// sends the whole form again with its blank optional fields as "". A blank
// possession date or pincode is "not given", not an invalid date or pincode.
func TestLaterStepsSaveWithBlankOptionalFields(t *testing.T) {
	env := setup(t)
	cityID, localityID := env.seedLocation(t)
	token := env.registerOwner(t, "steps@example.com", "9811100799", "Step Saver")

	for _, purpose := range []string{"RENT", "BUY"} {
		created := env.do(t, http.MethodPost, "/api/v1/client/properties", token, formPayload(cityID, localityID, purpose))
		if created.Status != http.StatusCreated {
			t.Fatalf("%s: first step not saved: %d (%s)", purpose, created.Status, created.Message)
		}
		id := int(created.Data["id"].(float64))

		update := formPayload(cityID, localityID, purpose)
		delete(update, "purpose")
		res := env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/client/properties/%d", id), token, update)
		if res.Status != http.StatusOK {
			t.Errorf("%s: the next step was refused: %d (%s)", purpose, res.Status, res.Message)
		}
	}
}

// Descriptions have a minimum length, and the refusal says how many words are
// needed and how many there are.
func TestDescriptionsNeedEnoughWords(t *testing.T) {
	env := setup(t)
	cityID, localityID := env.seedLocation(t)
	owner := env.registerOwner(t, "short@example.com", "9811100798", "Short Writer")

	payload := propertyPayload(cityID, localityID, "Short Words Towers")
	delete(payload, "rera")
	payload["description"] = "Nice flat."
	created := env.do(t, http.MethodPost, "/api/v1/client/properties", owner, payload)
	if created.Status != http.StatusCreated {
		t.Fatalf("a draft with a short description was not saved: %d (%s)", created.Status, created.Message)
	}
	id := int(created.Data["id"].(float64))
	env.uploadImage(t, id, owner)
	res := env.do(t, http.MethodPost, fmt.Sprintf("/api/v1/client/properties/%d/submit", id), owner, nil)
	if res.Status != http.StatusBadRequest || !strings.Contains(res.Message, "at least 30 words (it has 2)") {
		t.Errorf("a two-word description was submitted or not explained: %d (%s)", res.Status, res.Message)
	}

	admin := env.newAdmin(t, "words.admin@example.com", "9811100797")
	job := env.do(t, http.MethodPost, "/api/v1/admin/jobs", admin, map[string]any{
		"title": "Sales Executive", "description": "Sell flats.", "location": "Pune",
	})
	if job.Status == http.StatusCreated || !strings.Contains(job.Message, "at least 20 words (it has 2)") {
		t.Errorf("a two-word role description was accepted or not explained: %d (%s)", job.Status, job.Message)
	}
}

func TestANewVacancyNeedsARoleDescription(t *testing.T) {
	env := setup(t)
	admin := env.newAdmin(t, "nodesc.admin@example.com", "9811100796")
	job := env.do(t, http.MethodPost, "/api/v1/admin/jobs", admin, map[string]any{"title": "Sales Executive", "location": "Pune"})
	if job.Status == http.StatusCreated || !strings.Contains(job.Message, "at least 20 words (it has 0)") {
		t.Errorf("a vacancy with no role description was accepted or not explained: %d (%s)", job.Status, job.Message)
	}
}
