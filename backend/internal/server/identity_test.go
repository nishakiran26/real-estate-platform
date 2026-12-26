package server_test

import (
	"fmt"
	"net/http"
	"regexp"
	"testing"
)

// me returns the signed-in account as /auth/me reports it.
func (env *testEnv) me(t *testing.T, token string) map[string]any {
	t.Helper()
	res := env.do(t, http.MethodGet, "/api/v1/auth/me", token, nil)
	if res.Status != http.StatusOK {
		t.Fatalf("me: status %d (%s)", res.Status, res.Message)
	}
	return res.Data
}

// newEmployee has the administrator create an employee with the given
// modules, and signs the employee in.
func (env *testEnv) newEmployee(t *testing.T, adminToken, email, mobile string, modules []string) (string, uint) {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/admin/employees", adminToken, map[string]any{
		"full_name": "Team " + mobile, "email": email, "mobile": mobile,
		"password": "Password@123", "modules": modules,
	})
	if res.Status != http.StatusCreated {
		t.Fatalf("create employee: status %d (%s)", res.Status, res.Message)
	}
	id := uint(res.Data["id"].(float64))
	return env.verifiedLogin(t, email), id
}

func (env *testEnv) newLister(t *testing.T, profileType, email, mobile string) string {
	t.Helper()
	body := baseSignup(email, mobile, profileType+" "+mobile)
	body["profile_type"] = profileType
	body["company_name"] = "Firm " + mobile
	if res := env.registerWith(t, body); res.Status != http.StatusCreated {
		t.Fatalf("register %s: status %d (%s)", profileType, res.Status, res.Message)
	}
	return env.verifiedLogin(t, email)
}

// Every one of the six account types is recognised and given a permanent ID
// in its own series, and no two accounts share an ID.
func TestEveryAccountTypeGetsItsOwnID(t *testing.T) {
	env := setup(t)

	adminToken := env.newAdmin(t, "ids.admin@example.com", "9811200001")
	employeeToken, _ := env.newEmployee(t, adminToken, "ids.employee@example.com", "9811200002", []string{"crm"})
	clientToken, _ := env.register(t, "customer", "ids.client@example.com", "9811200003", "Client Person")

	cases := []struct {
		token, wantType, wantLabel, prefix string
	}{
		{clientToken, "CLIENT", "Client Account", "NS-CLI-"},
		{env.newLister(t, "AGENT", "ids.broker@example.com", "9811200004"), "BROKER", "Broker Account", "NS-BRK-"},
		{env.newLister(t, "OWNER", "ids.owner@example.com", "9811200005"), "OWNER", "Owner Account", "NS-OWN-"},
		{env.newLister(t, "BUILDER", "ids.builder@example.com", "9811200006"), "BUILDER", "Builder Account", "NS-BLD-"},
		{adminToken, "ADMIN", "Admin Account", "NS-ADM-"},
		{employeeToken, "EMPLOYEE", "Employee Account", "NS-EMP-"},
	}
	seen := map[string]bool{}
	for _, c := range cases {
		me := env.me(t, c.token)
		if me["account_type"] != c.wantType || me["account_label"] != c.wantLabel {
			t.Errorf("want %s / %s, got %v / %v", c.wantType, c.wantLabel, me["account_type"], me["account_label"])
		}
		id, _ := me["nestspace_id"].(string)
		if !regexp.MustCompile(`^` + c.prefix + `\d{6}$`).MatchString(id) {
			t.Errorf("%s: ID %q is not in the %s series", c.wantType, id, c.prefix)
		}
		if seen[id] {
			t.Errorf("ID %s issued twice", id)
		}
		seen[id] = true
		// Asking again gives the same ID.
		if again := env.me(t, c.token)["nestspace_id"]; again != id {
			t.Errorf("%s: ID changed from %s to %v between requests", c.wantType, id, again)
		}
	}

	// The series count up independently: the first broker is 000001.
	if me := env.me(t, cases[1].token); me["nestspace_id"] != "NS-BRK-000001" {
		t.Errorf("first broker ID = %v, want NS-BRK-000001", me["nestspace_id"])
	}
	// Only the team sees admin modules.
	if me := env.me(t, clientToken); me["modules"] != nil {
		t.Errorf("a client account was given admin modules: %v", me["modules"])
	}
	if mods, _ := env.me(t, employeeToken)["modules"].([]any); len(mods) != 1 || mods[0] != "crm" {
		t.Errorf("employee modules = %v, want [crm]", mods)
	}
}

// Editing the name, email or mobile never changes the ID.
func TestIDSurvivesProfileChanges(t *testing.T) {
	env := setup(t)
	token := env.newLister(t, "OWNER", "keep.owner@example.com", "9811200011")
	before := env.me(t, token)["nestspace_id"]

	// Owners used to be refused here: the Settings page saved through the buyer API.
	res := env.do(t, http.MethodPut, "/api/v1/auth/profile", token, map[string]any{
		"full_name": "Renamed Owner", "mobile": "9811200012", "email": "keep.owner2@example.com",
	})
	if res.Status != http.StatusOK {
		t.Fatalf("update profile: status %d (%s)", res.Status, res.Message)
	}
	after := env.me(t, token)
	if after["full_name"] != "Renamed Owner" {
		t.Fatalf("profile not updated: %v", after["full_name"])
	}
	if after["nestspace_id"] != before {
		t.Errorf("ID changed from %v to %v after a profile edit", before, after["nestspace_id"])
	}
}

// A client who starts listing keeps the client ID and gets one for the new
// type, on the same account.
func TestUpgradedAccountKeepsItsFirstID(t *testing.T) {
	env := setup(t)
	token, _ := env.register(t, "customer", "grow.client@example.com", "9811200021", "Growing Client")
	clientID := env.me(t, token)["nestspace_id"].(string)

	res := env.do(t, http.MethodPost, "/api/v1/customer/listing-account", token, map[string]any{"profile_type": "AGENT"})
	if res.Status != http.StatusOK && res.Status != http.StatusCreated {
		t.Fatalf("enable listing: status %d (%s)", res.Status, res.Message)
	}
	token = env.verifiedLogin(t, "grow.client@example.com")
	me := env.me(t, token)
	if me["account_type"] != "BROKER" {
		t.Errorf("main account type = %v, want BROKER", me["account_type"])
	}
	types, _ := me["account_types"].([]any)
	got := map[string]string{}
	for _, raw := range types {
		m := raw.(map[string]any)
		got[m["type"].(string)] = m["nestspace_id"].(string)
	}
	if got["CLIENT"] != clientID {
		t.Errorf("client ID = %q, want the original %q", got["CLIENT"], clientID)
	}
	if !regexp.MustCompile(`^NS-BRK-\d{6}$`).MatchString(got["BROKER"]) {
		t.Errorf("broker ID = %q", got["BROKER"])
	}
}

// Employees reach only the modules the administrator gave them, a change
// applies without signing in again, and the team settings stay admin-only.
func TestEmployeeSeesOnlyAssignedModules(t *testing.T) {
	env := setup(t)
	adminToken := env.newAdmin(t, "mod.admin@example.com", "9811200031")
	empToken, empID := env.newEmployee(t, adminToken, "mod.employee@example.com", "9811200032", []string{"properties"})

	expect := func(path string, want int) {
		t.Helper()
		if res := env.do(t, http.MethodGet, path, empToken, nil); res.Status != want {
			t.Errorf("GET %s: status %d, want %d (%s)", path, res.Status, want, res.Message)
		}
	}
	expect("/api/v1/admin/properties", http.StatusOK)
	expect("/api/v1/admin/users", http.StatusForbidden)
	expect("/api/v1/admin/employees", http.StatusForbidden)
	expect("/api/v1/admin/roles", http.StatusForbidden)
	expect("/api/v1/admin/audit-logs", http.StatusForbidden)

	// An employee cannot hand themselves more modules.
	if res := env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/admin/employees/%d/modules", empID), empToken,
		map[string]any{"modules": []string{"properties", "users"}}); res.Status != http.StatusForbidden {
		t.Errorf("employee changed own modules: status %d", res.Status)
	}

	if res := env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/admin/employees/%d/modules", empID), adminToken,
		map[string]any{"modules": []string{"users"}}); res.Status != http.StatusOK {
		t.Fatalf("admin set modules: status %d (%s)", res.Status, res.Message)
	}
	expect("/api/v1/admin/users", http.StatusOK)
	expect("/api/v1/admin/properties", http.StatusForbidden)

	// With the users module an employee still cannot suspend another team member.
	_, otherID := env.newEmployee(t, adminToken, "mod.other@example.com", "9811200033", nil)
	if res := env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/admin/users/%d/status", otherID), empToken,
		map[string]any{"status": "SUSPENDED"}); res.Status != http.StatusForbidden {
		t.Errorf("employee suspended an employee: status %d", res.Status)
	}

	if res := env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/admin/employees/%d/modules", empID), adminToken,
		map[string]any{"modules": []string{"no-such-module"}}); res.Status != http.StatusUnprocessableEntity && res.Status != http.StatusBadRequest {
		t.Errorf("unknown module accepted: status %d", res.Status)
	}
}

// Clients, brokers, owners and builders are kept out of the admin console,
// and nobody can change their own role.
func TestOnlyTheTeamReachesTheConsole(t *testing.T) {
	env := setup(t)
	adminToken := env.newAdmin(t, "gate.admin@example.com", "9811200041")
	clientToken, _ := env.register(t, "customer", "gate.client@example.com", "9811200042", "Gate Client")
	outsiders := []string{
		clientToken,
		env.newLister(t, "AGENT", "gate.broker@example.com", "9811200043"),
		env.newLister(t, "OWNER", "gate.owner@example.com", "9811200044"),
		env.newLister(t, "BUILDER", "gate.builder@example.com", "9811200045"),
	}
	for i, tok := range outsiders {
		for _, path := range []string{"/api/v1/admin/dashboard", "/api/v1/admin/properties", "/api/v1/admin/employees"} {
			if res := env.do(t, http.MethodGet, path, tok, nil); res.Status != http.StatusForbidden {
				t.Errorf("outsider %d GET %s: status %d, want 403", i, path, res.Status)
			}
		}
	}

	adminID := uint(env.me(t, adminToken)["id"].(float64))
	roles := env.do(t, http.MethodGet, "/api/v1/admin/roles", adminToken, nil)
	var customerRole float64
	for _, raw := range roles.List {
		if r := raw.(map[string]any); r["code"] == "CUSTOMER" {
			customerRole = r["id"].(float64)
		}
	}
	if res := env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/admin/users/%d/roles", adminID), adminToken,
		map[string]any{"role_ids": []float64{customerRole}}); res.Status != http.StatusForbidden {
		t.Errorf("admin changed own role: status %d", res.Status)
	}
	if me := env.me(t, adminToken); me["account_type"] != "ADMIN" {
		t.Errorf("admin lost the role: %v", me["account_type"])
	}
}
