package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/rera/property-platform/backend/internal/models"
	"github.com/rera/property-platform/backend/internal/repositories"
	"github.com/rera/property-platform/backend/internal/services"
)

// Tests for the CRM: one profile per customer whatever route they came in by,
// the dated history, follow-ups, and the Google Sheets copy.

var ist = time.FixedZone("IST", 5*3600+30*60)

// click reports a WhatsApp or Call button press from a browser session.
func (env *testEnv) click(t *testing.T, token, session, eventType string, propertyID *int) {
	t.Helper()
	body := map[string]any{"event_type": eventType, "metadata": `{"page":"/contact"}`}
	if propertyID != nil {
		body["property_id"] = *propertyID
	}
	payload, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewReader(payload))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.Header.Set("X-Session-Id", session)
	if token != "" {
		req.Header.Set(echo.HeaderAuthorization, "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	env.e.ServeHTTP(rec, req)
	if rec.Code >= 300 {
		t.Fatalf("track %s: status %d (%s)", eventType, rec.Code, rec.Body.String())
	}
}

func (env *testEnv) crmSummary(t *testing.T, adminToken string) map[string]any {
	t.Helper()
	res := env.do(t, http.MethodGet, "/api/v1/admin/crm/summary", adminToken, nil)
	if res.Status != http.StatusOK {
		t.Fatalf("CRM summary: status %d (%s)", res.Status, res.Message)
	}
	return res.Data
}

func count(env *testEnv, model any, where string, args ...any) int64 {
	var n int64
	env.db.Model(model).Where(where, args...).Count(&n)
	return n
}

func TestCRMFilesEveryEnquiryOnOneCustomer(t *testing.T) {
	env := setup(t)
	propertyID, _ := env.publishedSale(t, "61")
	adminToken := env.newAdmin(t, "crm@example.com", "9800000611")

	// The homepage popup, then a property enquiry from the same mobile.
	lead := env.do(t, http.MethodPost, "/api/v1/leads", "", map[string]any{
		"name": "Asha Patil", "mobile": "9811100001", "requirement": "2 BHK",
		"budget": "₹50 – 75 Lakh", "source": "HOME_POPUP",
	})
	if lead.Status != http.StatusCreated {
		t.Fatalf("homepage enquiry: status %d (%s)", lead.Status, lead.Message)
	}
	code, _ := lead.Data["lead_id"].(string)
	if !strings.HasPrefix(code, "NS-") {
		t.Errorf("lead_id = %q, want an NS- Lead ID", code)
	}
	inquiry := env.do(t, http.MethodPost, "/api/v1/inquiries", "", map[string]any{
		"property_id": propertyID, "name": "Asha", "mobile": "+919811100001",
		"message": "Price list please", "consent_contact": true,
	})
	if inquiry.Status != http.StatusCreated {
		t.Fatalf("property enquiry: status %d (%s)", inquiry.Status, inquiry.Message)
	}

	leads := env.do(t, http.MethodGet, "/api/v1/admin/crm/leads", adminToken, nil)
	if leads.Status != http.StatusOK || len(leads.List) != 1 {
		t.Fatalf("leads: status %d, %d leads, want one customer", leads.Status, len(leads.List))
	}
	profile := leads.List[0].(map[string]any)
	if profile["enquiry_count"].(float64) != 2 || profile["stage"] != "NEW_LEAD" {
		t.Errorf("profile: %d enquiries, stage %v; want 2 and NEW_LEAD", int(profile["enquiry_count"].(float64)), profile["stage"])
	}
	if p, _ := profile["property"].(map[string]any); p == nil || int(p["id"].(float64)) != propertyID {
		t.Errorf("profile does not name the property enquired about: %v", profile["property"])
	}

	// A visitor who is not signed in presses WhatsApp: recorded, no profile.
	// Pressing it again straight away is the same attempt.
	env.click(t, "", "visitor-session", "WHATSAPP_CLICK", nil)
	env.click(t, "", "visitor-session", "WHATSAPP_CLICK", nil)
	// A signed-in customer presses Call on the property: a profile from
	// their account details.
	customerToken, _ := env.register(t, "customer", "ravi@example.com", "9811100002", "Ravi Kale")
	env.click(t, customerToken, "ravi-session", "PHONE_CLICK", &propertyID)

	enquiries := env.do(t, http.MethodGet, "/api/v1/admin/crm/enquiries?unseen=true", adminToken, nil)
	if len(enquiries.List) != 4 {
		t.Fatalf("New Enquiries has %d entries, want 4 (popup, property, WhatsApp, Call)", len(enquiries.List))
	}
	var whatsapp, call map[string]any
	for _, item := range enquiries.List {
		e := item.(map[string]any)
		switch e["source"] {
		case "WHATSAPP":
			whatsapp = e
		case "CALL":
			call = e
		}
	}
	if whatsapp == nil || whatsapp["lead_id"] != nil || whatsapp["page"] != "/contact" {
		t.Errorf("anonymous WhatsApp press: %v; want no profile and the page", whatsapp)
	}
	if call == nil || call["lead_id"] == nil || call["name"] != "Ravi Kale" {
		t.Errorf("signed-in Call press: %v; want Ravi's profile", call)
	}

	summary := env.crmSummary(t, adminToken)
	if summary["unseen_enquiries"].(float64) != 4 || summary["new_leads"].(float64) != 2 {
		t.Errorf("summary: %v unseen, %v new leads; want 4 and 2", summary["unseen_enquiries"], summary["new_leads"])
	}
	if count(env, &models.Notification{}, "title LIKE ?", "New enquiry: Asha%") == 0 {
		t.Error("no administrator was told about the new enquiry")
	}
	if count(env, &models.Notification{}, "title LIKE ?", "Returning customer: %") == 0 {
		t.Error("no administrator was told the customer came back")
	}

	if res := env.do(t, http.MethodPut, "/api/v1/admin/crm/enquiries/seen", adminToken, map[string]any{"all": true}); res.Status != http.StatusOK {
		t.Fatalf("mark seen: status %d (%s)", res.Status, res.Message)
	}
	if got := env.crmSummary(t, adminToken)["unseen_enquiries"].(float64); got != 0 {
		t.Errorf("after marking all seen, %v remain unseen", got)
	}

	if res := env.do(t, http.MethodGet, "/api/v1/admin/crm/leads", customerToken, nil); res.Status != http.StatusForbidden {
		t.Errorf("a customer read the CRM: status %d", res.Status)
	}
}

func TestCRMProfileHistoryAndFollowUps(t *testing.T) {
	env := setup(t)
	adminToken := env.newAdmin(t, "sales@example.com", "9800000621")

	created := env.do(t, http.MethodPost, "/api/v1/admin/crm/leads", adminToken, map[string]any{
		"name": "Walk-in Buyer", "mobile": "9811100021", "location": "Baner", "budget": "₹1 – 1.5 Cr",
	})
	if created.Status != http.StatusCreated {
		t.Fatalf("add customer: status %d (%s)", created.Status, created.Message)
	}
	id := int(created.Data["id"].(float64))
	again := env.do(t, http.MethodPost, "/api/v1/admin/crm/leads", adminToken, map[string]any{
		"name": "Walk-in Buyer", "mobile": "9811100021",
	})
	if again.Status != http.StatusOK || int(again.Data["id"].(float64)) != id {
		t.Errorf("adding the same mobile again: status %d, id %v; want the existing customer", again.Status, again.Data["id"])
	}

	options := env.do(t, http.MethodGet, "/api/v1/admin/crm/options", adminToken, nil)
	execs, _ := options.Data["executives"].([]any)
	if len(execs) == 0 {
		t.Fatal("no sales executives offered")
	}
	execID := execs[0].(map[string]any)["value"].(string)

	now := time.Now().In(ist)
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02") + "T10:00"
	path := fmt.Sprintf("/api/v1/admin/crm/leads/%d", id)
	form := map[string]any{
		"name": "Walk-in Buyer", "mobile": "9811100021", "stage": "INTERESTED", "call_status": "CONNECTED",
		"priority": "HOT", "planned_visit_day": "Saturday", "site_visit_date": now.Format("2006-01-02"),
		"next_follow_up_at": yesterday, "assigned_to_id": mustUint(t, execID), "sub_status": "Visit scheduled",
		"remarks": "Wants east-facing 3 BHK",
	}
	updated := env.do(t, http.MethodPut, path, adminToken, form)
	if updated.Status != http.StatusOK {
		t.Fatalf("save profile: status %d (%s)", updated.Status, updated.Message)
	}
	if updated.Data["follow_up_state"] != "overdue" || updated.Data["next_follow_up_at"] != yesterday {
		t.Errorf("follow-up: %v, state %v; want %s overdue", updated.Data["next_follow_up_at"], updated.Data["follow_up_state"], yesterday)
	}
	history := fmt.Sprint(updated.Data["notes"])
	for _, want := range []string{"Stage: New Lead → Interested", "Priority: Hot", "Assigned to"} {
		if !strings.Contains(history, want) {
			t.Errorf("history does not record %q: %s", want, history)
		}
	}

	summary := env.crmSummary(t, adminToken)
	if summary["overdue_follow_ups"].(float64) != 1 || summary["todays_visits"].(float64) != 1 {
		t.Errorf("summary: %v overdue, %v visits today; want 1 and 1", summary["overdue_follow_ups"], summary["todays_visits"])
	}
	if overdue, _ := summary["overdue"].([]any); len(overdue) != 1 {
		t.Errorf("overdue list has %d leads, want 1", len(overdue))
	}

	bad := map[string]any{}
	for k, v := range form {
		bad[k] = v
	}
	bad["stage"] = "MAYBE"
	if res := env.do(t, http.MethodPut, path, adminToken, bad); res.Status != http.StatusBadRequest {
		t.Errorf("an unknown stage was accepted: status %d", res.Status)
	}
	customerToken, _ := env.register(t, "customer", "notstaff@example.com", "9811100022", "Not Staff")
	_ = customerToken
	var customer models.User
	env.db.Where("email = ?", "notstaff@example.com").First(&customer)
	bad["stage"] = "INTERESTED"
	bad["assigned_to_id"] = customer.ID
	if res := env.do(t, http.MethodPut, path, adminToken, bad); res.Status != http.StatusBadRequest {
		t.Errorf("a lead was assigned to a customer account: status %d", res.Status)
	}

	// A note is dated, kept, and can set the next follow-up.
	tomorrow := now.AddDate(0, 0, 1).Format("2006-01-02") + "T11:30"
	note := env.do(t, http.MethodPost, path+"/notes", adminToken, map[string]any{
		"kind": "CALL", "body": "Spoke to wife, visit confirmed", "next_follow_up_at": tomorrow,
	})
	if note.Status != http.StatusCreated {
		t.Fatalf("add note: status %d (%s)", note.Status, note.Message)
	}
	if note.Data["next_follow_up_at"] != tomorrow || note.Data["follow_up_state"] != "upcoming" {
		t.Errorf("note did not set the follow-up: %v %v", note.Data["next_follow_up_at"], note.Data["follow_up_state"])
	}
	notes, _ := note.Data["notes"].([]any)
	if len(notes) < 3 || notes[0].(map[string]any)["created_at"] == "" {
		t.Errorf("history has %d entries, want the note and the system entries, each dated", len(notes))
	}

	// Reminders: one for a follow-up that has come due, never twice.
	crm := services.NewCRMService(repositories.NewCRMRepository(env.db), repositories.NewUserRepository(env.db),
		repositories.NewAccountRepository(env.db), repositories.NewPropertyRepository(env.db), env.cfg)
	env.db.Model(&models.Lead{}).Where("id = ?", id).Update("next_follow_up_at", time.Now().Add(-time.Minute))
	ctx := context.Background()
	if n, err := crm.SendFollowUpReminders(ctx); err != nil || n != 1 {
		t.Fatalf("reminders sent = %d (%v), want 1", n, err)
	}
	if n, _ := crm.SendFollowUpReminders(ctx); n != 0 {
		t.Errorf("the same follow-up was reminded again: %d", n)
	}
	if count(env, &models.Notification{}, "title LIKE ? AND user_id = ?", "Follow-up due:%", mustUint(t, execID)) != 1 {
		t.Error("the assigned sales executive was not reminded")
	}
}

func mustUint(t *testing.T, s string) uint {
	t.Helper()
	var v uint
	if _, err := fmt.Sscan(s, &v); err != nil {
		t.Fatalf("parse id %q: %v", s, err)
	}
	return v
}

// fakeSheet stands in for the Apps Script web app: it keeps one row per Lead
// ID, as the real script does.
type fakeSheet struct {
	mu      sync.Mutex
	rows    map[string][]string
	headers []string
	calls   int
	fail    bool
}

func (f *fakeSheet) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.fail {
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		return
	}
	var body struct {
		Secret  string     `json:"secret"`
		Headers []string   `json:"headers"`
		Rows    [][]string `json:"rows"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if body.Secret != "sheet-secret" {
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "wrong secret"})
		return
	}
	f.headers = body.Headers
	for _, row := range body.Rows {
		f.rows[row[0]] = row
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "written": len(body.Rows)})
}

func TestCRMSyncsLeadsToGoogleSheets(t *testing.T) {
	sheet := &fakeSheet{rows: map[string][]string{}}
	srv := httptest.NewServer(sheet)
	defer srv.Close()
	t.Setenv("GOOGLE_SHEETS_WEBHOOK_URL", srv.URL)
	t.Setenv("GOOGLE_SHEETS_SECRET", "sheet-secret")

	env := setup(t)
	adminToken := env.newAdmin(t, "sheets@example.com", "9800000631")
	runSync := func() response {
		return env.do(t, http.MethodPost, "/api/v1/admin/crm/sheets/sync", adminToken, nil)
	}

	for i, name := range []string{"Meera", "Kunal"} {
		res := env.do(t, http.MethodPost, "/api/v1/leads", "", map[string]any{
			"name": name, "mobile": fmt.Sprintf("981110003%d", i), "source": "CONTACT", "location": "Wakad",
		})
		if res.Status != http.StatusCreated {
			t.Fatalf("enquiry: status %d (%s)", res.Status, res.Message)
		}
	}
	first := runSync()
	if first.Status != http.StatusOK || first.Data["synced"].(float64) != 2 {
		t.Fatalf("first sync: status %d (%s), %v", first.Status, first.Message, first.Data)
	}
	if len(sheet.rows) != 2 || len(sheet.headers) == 0 || sheet.headers[0] != "Lead ID" {
		t.Fatalf("sheet has %d rows, headers %v", len(sheet.rows), sheet.headers)
	}
	if again := runSync(); again.Data["synced"].(float64) != 0 {
		t.Errorf("an unchanged lead was sent again: %v", again.Data)
	}

	// An edit is sent once and replaces the row rather than adding one. A
	// remark that looks like a formula is kept as text.
	var lead models.Lead
	env.db.Where("mobile = ?", "9811100030").First(&lead)
	res := env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/admin/crm/leads/%d", lead.ID), adminToken, map[string]any{
		"name": "Meera", "mobile": "9811100030", "stage": "SITE_VISIT", "remarks": "=IMPORTXML(\"x\")",
	})
	if res.Status != http.StatusOK {
		t.Fatalf("update: status %d (%s)", res.Status, res.Message)
	}
	if second := runSync(); second.Data["synced"].(float64) != 1 {
		t.Errorf("edited lead synced %v times, want 1", second.Data["synced"])
	}
	row := sheet.rows[lead.Code()]
	if len(sheet.rows) != 2 || row == nil {
		t.Fatalf("sheet has %d rows after an edit, want 2 with %s", len(sheet.rows), lead.Code())
	}
	stageCol, remarksCol := indexOf(sheet.headers, "Lead Stage"), indexOf(sheet.headers, "Client Remarks")
	if row[stageCol] != "Site Visit" || !strings.HasPrefix(row[remarksCol], "'=") {
		t.Errorf("row: stage %q, remarks %q", row[stageCol], row[remarksCol])
	}

	// When the sheet cannot be reached the administrators hear about it and
	// the lead waits; once it is back the lead goes through.
	sheet.setFail(true)
	env.do(t, http.MethodPost, fmt.Sprintf("/api/v1/admin/crm/leads/%d/notes", lead.ID), adminToken,
		map[string]any{"kind": "NOTE", "body": "Asked for floor plan"})
	failed := runSync()
	if failed.Status != http.StatusBadGateway {
		t.Errorf("failed sync answered %d, want 502", failed.Status)
	}
	if count(env, &models.Notification{}, "title = ?", "Google Sheets sync failed") == 0 {
		t.Error("no administrator was told the sync failed")
	}
	status := env.do(t, http.MethodGet, "/api/v1/admin/crm/sheets", adminToken, nil)
	if status.Data["failing"].(float64) != 1 || status.Data["last_error"] == "" {
		t.Errorf("sync status: %v", status.Data)
	}
	sheet.setFail(false)
	if ok := runSync(); ok.Status != http.StatusOK || ok.Data["synced"].(float64) != 1 {
		t.Errorf("sync after recovery: status %d, %v", ok.Status, ok.Data)
	}
	if latest := sheet.rows[lead.Code()][indexOf(sheet.headers, "Latest Note")]; !strings.Contains(latest, "Asked for floor plan") {
		t.Errorf("latest note column = %q", latest)
	}
}

func indexOf(list []string, v string) int {
	for i, item := range list {
		if item == v {
			return i
		}
	}
	return 0
}

// Enquiries saved before the CRM are copied in: each one appears in the
// history, already seen, with no notification.
func TestCRMBackfillsOlderEnquiries(t *testing.T) {
	env := setup(t)
	propertyID, _ := env.publishedSale(t, "64")
	adminToken := env.newAdmin(t, "backfill@example.com", "9800000641")

	res := env.do(t, http.MethodPost, "/api/v1/inquiries", "", map[string]any{
		"property_id": propertyID, "name": "Old Buyer", "mobile": "9811100041", "consent_contact": true,
	})
	if res.Status != http.StatusCreated {
		t.Fatalf("enquiry: status %d (%s)", res.Status, res.Message)
	}
	// As it was before the CRM: the enquiry exists, the CRM knows nothing.
	env.db.Exec("DELETE FROM lead_enquiries")
	env.db.Exec("DELETE FROM lead_notes")
	env.db.Exec("DELETE FROM leads")
	env.db.Exec("DELETE FROM notifications")
	env.db.Create(&models.Lead{Name: "Popup Lead", Mobile: "9811100042", Source: "HOME_POPUP", Stage: models.LeadStageNew, Version: 1})

	crm := services.NewCRMService(repositories.NewCRMRepository(env.db), repositories.NewUserRepository(env.db),
		repositories.NewAccountRepository(env.db), repositories.NewPropertyRepository(env.db), env.cfg)
	for i := 0; i < 2; i++ { // the second run must change nothing
		if err := crm.Backfill(context.Background()); err != nil {
			t.Fatalf("backfill: %v", err)
		}
	}
	if n := count(env, &models.Lead{}, "1 = 1"); n != 2 {
		t.Errorf("%d leads after backfill, want 2", n)
	}
	if n := count(env, &models.LeadEnquiry{}, "seen_at IS NOT NULL"); n != 2 {
		t.Errorf("%d seen enquiries after backfill, want 2", n)
	}
	if n := count(env, &models.Notification{}, "1 = 1"); n != 0 {
		t.Errorf("backfill sent %d notifications", n)
	}
	leads := env.do(t, http.MethodGet, "/api/v1/admin/crm/leads?q=Old", adminToken, nil)
	if len(leads.List) != 1 || leads.List[0].(map[string]any)["source"] != "PROPERTY_ENQUIRY" {
		t.Errorf("backfilled property enquiry: %v", leads.List)
	}
}

func (f *fakeSheet) setFail(v bool) {
	f.mu.Lock()
	f.fail = v
	f.mu.Unlock()
}

// The budget dropdown on the property enquiry form: the team sees the option
// as it was picked, and the searches offer the same options.
func TestEnquiryBudgetOptionReachesTheCRM(t *testing.T) {
	env := setup(t)
	propertyID, _ := env.publishedSale(t, "75")

	meta := env.do(t, http.MethodGet, "/api/v1/meta", "", nil)
	bands, _ := meta.Data["budget_ranges"].([]any)
	if len(bands) != 9 {
		t.Fatalf("%d budget options, want 9", len(bands))
	}
	first, last := bands[0].(map[string]any), bands[8].(map[string]any)
	if first["label"] != "Below 60 Lakh" || last["label"] != "3 Cr and above" {
		t.Errorf("budget options run %v to %v", first["label"], last["label"])
	}

	res := env.do(t, http.MethodPost, "/api/v1/inquiries", "", map[string]any{
		"property_id": propertyID, "name": "Budget Buyer", "mobile": "9811100075",
		"budget": 15000000, "budget_label": "1.5 Cr", "consent_contact": true,
	})
	if res.Status != http.StatusCreated {
		t.Fatalf("enquiry: status %d (%s)", res.Status, res.Message)
	}
	var budget string
	env.db.Raw("SELECT budget FROM lead_enquiries ORDER BY id DESC LIMIT 1").Scan(&budget)
	if budget != "1.5 Cr" {
		t.Errorf("CRM enquiry budget = %q, want the option picked, 1.5 Cr", budget)
	}
}
