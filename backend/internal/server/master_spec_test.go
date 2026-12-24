package server_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/rera/property-platform/backend/internal/models"
)

// A request that fails validation must stop there. Before the fix the error
// was written and the handler carried on, so the visitor got two JSON bodies
// back (which the site shows as "Something went wrong") and the listing was
// saved anyway.
func TestInvalidRequestIsRejectedAndNotSaved(t *testing.T) {
	env := setup(t)
	cityID, localityID := env.seedLocation(t)
	owner := env.newOwner(t, "bad.pincode@example.com", "9800000901")

	payload := propertyPayload(cityID, localityID, "Flat with a short pincode")
	delete(payload, "rera")
	payload["pincode"] = "4110" // must be six digits

	res := env.do(t, http.MethodPost, "/api/v1/client/properties", owner, payload)
	if res.Status != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d (%s), want 422", res.Status, res.Message)
	}
	if !strings.Contains(res.Message, "Pincode: must be exactly 6 digits") {
		t.Errorf("message = %q; the body must be one readable JSON envelope", res.Message)
	}
	var count int64
	env.db.Model(&models.Property{}).Where("name LIKE ?", "%SHORT PINCODE%").Count(&count)
	if count != 0 {
		t.Errorf("%d listing(s) were saved from an invalid request", count)
	}
}

// newOwner registers an owner listing account and returns its token.
func (env *testEnv) newOwner(t *testing.T, email, mobile string) string {
	t.Helper()
	body := baseSignup(email, mobile, "Owner "+mobile)
	body["profile_type"] = "OWNER"
	if res := env.registerWith(t, body); res.Status != http.StatusCreated {
		t.Fatalf("register owner: status %d (%s)", res.Status, res.Message)
	}
	return env.verifiedLogin(t, email)
}
