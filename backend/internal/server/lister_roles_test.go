package server_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/rera/property-platform/backend/internal/database"
	"github.com/rera/property-platform/backend/internal/models"
)

// roleCodes lists the roles a user holds in the database.
func (env *testEnv) roleCodes(t *testing.T, email string) map[string]bool {
	t.Helper()
	var user models.User
	if err := env.db.Preload("Roles").Where("email = ?", email).First(&user).Error; err != nil {
		t.Fatalf("load %s: %v", email, err)
	}
	out := map[string]bool{}
	for _, r := range user.Roles {
		out[r.Code] = true
	}
	return out
}

func (env *testEnv) clientIDOf(t *testing.T, email string) uint {
	t.Helper()
	var client models.Client
	if err := env.db.Joins("JOIN users ON users.id = clients.user_id").Where("users.email = ?", email).
		First(&client).Error; err != nil {
		t.Fatalf("listing account of %s: %v", email, err)
	}
	return client.ID
}

// Accounts made before the split hold the shared CLIENT role. On start they
// move to Owner, Broker or Builder by their profile type, keep their listing
// account and still reach the posting area.
func TestOldListerAccountsMoveToTheirOwnRole(t *testing.T) {
	env := setup(t)
	cases := [][2]string{{"AGENT", "BROKER"}, {"OWNER", "OWNER"}, {"BUILDER", "BUILDER"}}
	var clientRole models.Role
	if err := env.db.Where("code = ?", "CLIENT").First(&clientRole).Error; err != nil {
		t.Fatalf("old role missing: %v", err)
	}
	for i, c := range cases {
		profile := c[0]
		email := fmt.Sprintf("old.%d@example.com", i)
		env.newLister(t, profile, email, fmt.Sprintf("98113000%02d", i))
		// Put the account back the way it was before the split.
		var user models.User
		env.db.Where("email = ?", email).First(&user)
		env.db.Exec("DELETE FROM user_roles WHERE user_id = ?", user.ID)
		env.db.Create(&models.UserRole{UserID: user.ID, RoleID: clientRole.ID})
	}

	if err := database.MigrateListerRoles(env.db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	// Running it again changes nothing.
	if err := database.MigrateListerRoles(env.db); err != nil {
		t.Fatalf("migrate again: %v", err)
	}

	for i, c := range cases {
		profile, want := c[0], c[1]
		email := fmt.Sprintf("old.%d@example.com", i)
		roles := env.roleCodes(t, email)
		if !roles[want] || roles["CLIENT"] || len(roles) != 1 {
			t.Errorf("%s account roles = %v, want only %s", profile, roles, want)
		}
		token := env.verifiedLogin(t, email)
		if res := env.do(t, http.MethodGet, "/api/v1/client/dashboard", token, nil); res.Status != http.StatusOK {
			t.Errorf("%s account lost the posting area: status %d", profile, res.Status)
		}
	}
}

// Correcting a poster's type changes their role and gives them the new ID;
// the old ID stays on record.
func TestPosterTypeChangeSwitchesTheRole(t *testing.T) {
	env := setup(t)
	admin := env.newAdmin(t, "switch.admin@example.com", "9811300101")
	token := env.newLister(t, "OWNER", "switch.owner@example.com", "9811300102")
	ownerID := env.me(t, token)["nestspace_id"]

	if res := env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/admin/clients/%d/poster-type", env.clientIDOf(t, "switch.owner@example.com")),
		admin, map[string]any{"profile_type": "AGENT", "verified": true}); res.Status != http.StatusOK {
		t.Fatalf("set poster type: status %d (%s)", res.Status, res.Message)
	}
	if roles := env.roleCodes(t, "switch.owner@example.com"); !roles["BROKER"] || roles["OWNER"] {
		t.Errorf("roles = %v, want BROKER instead of OWNER", roles)
	}
	me := env.me(t, env.verifiedLogin(t, "switch.owner@example.com"))
	if me["account_type"] != "BROKER" {
		t.Errorf("account type = %v, want BROKER", me["account_type"])
	}
	var ids []models.AccountID
	env.db.Where("code = ?", ownerID).Find(&ids)
	if len(ids) != 1 {
		t.Errorf("the owner ID %v was not kept", ownerID)
	}
}

// The role list offers Owner, Broker and Builder separately; giving one sets
// the listing account's type to match, and two at once are refused.
func TestAdminAssignsOwnerBrokerOrBuilder(t *testing.T) {
	env := setup(t)
	admin := env.newAdmin(t, "assign.admin@example.com", "9811300201")
	env.register(t, "customer", "assign.user@example.com", "9811300202", "Assign User")
	userID := uint(env.me(t, env.verifiedLogin(t, "assign.user@example.com"))["id"].(float64))

	roles := env.do(t, http.MethodGet, "/api/v1/admin/roles", admin, nil)
	idOf := map[string]float64{}
	for _, raw := range roles.List {
		r := raw.(map[string]any)
		idOf[r["code"].(string)] = r["id"].(float64)
	}
	for _, code := range []string{"OWNER", "BROKER", "BUILDER"} {
		if idOf[code] == 0 {
			t.Errorf("role %s is not offered", code)
		}
	}
	if _, ok := idOf["CLIENT"]; ok {
		t.Error("the old shared role is still offered")
	}

	path := fmt.Sprintf("/api/v1/admin/users/%d/roles", userID)
	if res := env.do(t, http.MethodPut, path, admin, map[string]any{"role_ids": []float64{idOf["OWNER"], idOf["BROKER"]}}); res.Status == http.StatusOK {
		t.Error("two lister roles at once were accepted")
	}
	if res := env.do(t, http.MethodPut, path, admin, map[string]any{"role_ids": []float64{idOf["CUSTOMER"], idOf["BUILDER"]}}); res.Status != http.StatusOK {
		t.Fatalf("assign builder: status %d (%s)", res.Status, res.Message)
	}
	var client models.Client
	if err := env.db.Where("user_id = ?", userID).First(&client).Error; err != nil || client.ProfileType != models.ProfileBuilder {
		t.Errorf("listing account = %+v (%v), want a builder one", client.ProfileType, err)
	}
	if me := env.me(t, env.verifiedLogin(t, "assign.user@example.com")); me["account_type"] != "BUILDER" {
		t.Errorf("account type = %v, want BUILDER", me["account_type"])
	}
}
