package server_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// The edit form sends the whole listing back, as the browser does.
func liveEdit(cityID, localityID uint, name, description string, price2BHK int) map[string]any {
	p := propertyPayload(cityID, localityID, name)
	p["description"] = description
	p["configurations"] = []map[string]any{
		{"name": "2 BHK", "carpet_area": 850, "bedrooms": 2, "bathrooms": 2, "price": price2BHK},
		{"name": "3 BHK", "carpet_area": 1200, "bedrooms": 3, "bathrooms": 3, "price": 10500000},
	}
	return p
}

const newDescription = "Freshly painted last month. A bright and airy home in a well kept society with covered parking, lift, power backup and round the clock security. Schools, hospitals, shops and the main road are a short walk away."

func (env *testEnv) notificationsTitled(t *testing.T, prefix string) int {
	t.Helper()
	var n int64
	env.db.Raw("SELECT COUNT(*) FROM notifications WHERE title LIKE ?", prefix+"%").Scan(&n)
	return int(n)
}

func (env *testEnv) adminCount(t *testing.T) int {
	t.Helper()
	var n int64
	env.db.Raw("SELECT COUNT(DISTINCT ur.user_id) FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE r.code = ?", "ADMIN").Scan(&n)
	return int(n)
}

func (env *testEnv) historyNotes(t *testing.T, propertyID int, prefix string) int {
	t.Helper()
	var n int64
	env.db.Raw("SELECT COUNT(*) FROM property_status_histories WHERE property_id = ? AND remarks LIKE ?", propertyID, prefix+"%").Scan(&n)
	return int(n)
}

func changeFieldsOf(t *testing.T, rev any) []string {
	t.Helper()
	m, _ := rev.(map[string]any)
	if m == nil {
		t.Fatalf("no pending revision in %v", rev)
	}
	var fields []string
	for _, c := range m["changes"].([]any) {
		fields = append(fields, c.(map[string]any)["field"].(string))
	}
	return fields
}

func publicPrice(t *testing.T, env *testEnv, slug string) (float64, string, int) {
	t.Helper()
	res := env.do(t, http.MethodGet, "/api/v1/properties/"+slug, "", nil)
	if res.Status != http.StatusOK {
		t.Fatalf("public listing: %d (%s)", res.Status, res.Message)
	}
	if _, leaked := res.Data["pending_revision"]; leaked {
		t.Error("the public copy carries the owner's pending changes")
	}
	price := 0.0
	for _, c := range res.Data["configurations"].([]any) {
		if cfg := c.(map[string]any); cfg["name"] == "2 BHK" {
			price = cfg["price"].(float64)
		}
	}
	media, _ := res.Data["media"].([]any)
	return price, res.Data["description"].(string), len(media)
}

// A live listing that its owner edits stays on the website as approved; the
// changes, listed field by field, wait for an administrator.
func TestLiveListingChangesWaitForApproval(t *testing.T) {
	env := setup(t)
	id, owner := env.publishedSale(t, "41")
	admin := env.newAdmin(t, "rev.admin@example.com", "9811100795")
	cityID, localityID := env.seedLocation(t)
	path := fmt.Sprintf("/api/v1/client/properties/%d", id)

	live := env.do(t, http.MethodGet, path, owner, nil)
	slug := live.Data["slug"].(string)
	name := live.Data["name"].(string)
	oldPrice, oldDescription, oldPhotos := publicPrice(t, env, slug)

	// A warning-free save: the server keeps the edit aside.
	res := env.do(t, http.MethodPut, path, owner, liveEdit(cityID, localityID, name, newDescription, 7900000))
	if res.Status != http.StatusOK {
		t.Fatalf("edit a live listing: %d (%s)", res.Status, res.Message)
	}
	if res.Data["property_status"] != "PUBLISHED" {
		t.Errorf("an edited live listing left the website: status %v", res.Data["property_status"])
	}
	fields := changeFieldsOf(t, res.Data["pending_revision"])
	if strings.Join(fields, ",") != "Description,Unit 1" {
		t.Errorf("changed fields = %v, want Description and Unit 1", fields)
	}
	if !strings.Contains(fmt.Sprint(res.Data["pending_revision"]), "₹79,00,000") {
		t.Errorf("the change list does not show the new price: %v", res.Data["pending_revision"])
	}

	// The owner sees their changes; the public still sees the approved listing.
	if got := res.Data["description"]; got != newDescription {
		t.Errorf("the owner's copy shows %q, not their change", got)
	}
	if price, desc, _ := publicPrice(t, env, slug); price != oldPrice || desc != oldDescription {
		t.Errorf("the public copy changed before approval: price %v, description %q", price, desc)
	}

	// A photo added now waits with the changes.
	env.uploadImage(t, id, owner)
	if _, _, photos := publicPrice(t, env, slug); photos != oldPhotos {
		t.Errorf("a photo added to a live listing went public before approval: %d photos, was %d", photos, oldPhotos)
	}

	// The administrators were told once, and see the same list.
	if n, want := env.notificationsTitled(t, "Changes to review: "), env.adminCount(t); n != want {
		t.Errorf("'changes to review' notices = %d, want one per administrator (%d)", n, want)
	}
	if n := env.historyNotes(t, id, "Changes sent for review"); n != 1 {
		t.Errorf("history notes for the changes = %d, want 1", n)
	}
	adminView := env.do(t, http.MethodGet, fmt.Sprintf("/api/v1/admin/properties/%d", id), admin, nil)
	fields = changeFieldsOf(t, adminView.Data["pending_revision"])
	if strings.Join(fields, ",") != "Description,Unit 1,New photos" {
		t.Errorf("the reviewer sees changes %v", fields)
	}
	if adminView.Data["description"] != oldDescription {
		t.Error("the reviewer's copy is not the live listing")
	}
	queue := env.do(t, http.MethodGet, "/api/v1/admin/property-revisions", admin, nil)
	if len(queue.List) != 1 {
		t.Fatalf("changes in the review queue = %d, want 1", len(queue.List))
	}
	mine := env.do(t, http.MethodGet, "/api/v1/client/properties", owner, nil)
	if row := mine.List[0].(map[string]any); row["has_pending_changes"] != true {
		t.Error("the owner's list does not flag the pending changes")
	}

	// Approval puts it all live and tells the owner.
	ok := env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/admin/properties/%d/revision/approve", id), admin, nil)
	if ok.Status != http.StatusOK {
		t.Fatalf("approve changes: %d (%s)", ok.Status, ok.Message)
	}
	price, desc, photos := publicPrice(t, env, slug)
	if price != 7900000 || desc != newDescription || photos != oldPhotos+1 {
		t.Errorf("after approval the public sees price %v, photos %d, description %q", price, photos, desc)
	}
	if ok.Data["property_status"] != "PUBLISHED" {
		t.Errorf("approved changes left the listing %v", ok.Data["property_status"])
	}
	if n := env.notificationsTitled(t, "Your changes are live: "); n != 1 {
		t.Errorf("owner notices of approval = %d, want 1", n)
	}
	if again := env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/admin/properties/%d/revision/approve", id), admin, nil); again.Status != http.StatusNotFound {
		t.Errorf("approving twice: %d, want 404", again.Status)
	}
}

// Rejected changes leave the live listing untouched, remove the photos that
// came with them, and tell the owner why.
func TestRejectedChangesLeaveTheLiveListing(t *testing.T) {
	env := setup(t)
	id, owner := env.publishedSale(t, "42")
	admin := env.newAdmin(t, "rej.admin@example.com", "9811100794")
	cityID, localityID := env.seedLocation(t)
	path := fmt.Sprintf("/api/v1/client/properties/%d", id)
	live := env.do(t, http.MethodGet, path, owner, nil)
	slug, name := live.Data["slug"].(string), live.Data["name"].(string)
	oldPrice, _, oldPhotos := publicPrice(t, env, slug)

	env.do(t, http.MethodPut, path, owner, liveEdit(cityID, localityID, name, newDescription, 100))
	env.uploadImage(t, id, owner)

	if res := env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/admin/properties/%d/revision/reject", id), admin,
		map[string]any{"reason": "A 2 BHK in Baner is not ₹100."}); res.Status != http.StatusOK {
		t.Fatalf("reject changes: %d (%s)", res.Status, res.Message)
	}
	if price, _, photos := publicPrice(t, env, slug); price != oldPrice || photos != oldPhotos {
		t.Errorf("rejected changes reached the website: price %v, photos %d", price, photos)
	}
	var stored int64
	env.db.Raw("SELECT COUNT(*) FROM property_media WHERE property_id = ? AND pending_review = ?", id, true).Scan(&stored)
	if stored != 0 {
		t.Errorf("%d photos of rejected changes are still stored", stored)
	}
	var msg string
	env.db.Raw("SELECT message FROM notifications WHERE title LIKE ? ORDER BY id DESC LIMIT 1", "Changes not approved: %").Scan(&msg)
	if !strings.Contains(msg, "is not ₹100") || !strings.Contains(msg, "still shows the approved version") {
		t.Errorf("the owner's notice does not explain the decision: %q", msg)
	}
	if n := env.historyNotes(t, id, "Changes not approved"); n != 1 {
		t.Errorf("history notes for the rejection = %d, want 1", n)
	}
	if got := env.do(t, http.MethodGet, path, owner, nil); got.Data["pending_revision"] != nil {
		t.Error("rejected changes are still shown to the owner as pending")
	}
}

// The owner can take back changes that wait for approval, and undoing an edit
// leaves nothing to review.
func TestOwnerWithdrawsPendingChanges(t *testing.T) {
	env := setup(t)
	id, owner := env.publishedSale(t, "43")
	cityID, localityID := env.seedLocation(t)
	path := fmt.Sprintf("/api/v1/client/properties/%d", id)
	live := env.do(t, http.MethodGet, path, owner, nil)
	name, description := live.Data["name"].(string), live.Data["description"].(string)

	env.do(t, http.MethodPut, path, owner, liveEdit(cityID, localityID, name, newDescription, 7500000))
	res := env.do(t, http.MethodDelete, path+"/revision", owner, nil)
	if res.Status != http.StatusOK || res.Data["pending_revision"] != nil {
		t.Fatalf("withdraw: %d (%s) %v", res.Status, res.Message, res.Data["pending_revision"])
	}
	if res.Data["description"] != description {
		t.Error("after withdrawing, the owner does not see the live listing")
	}

	// Saving the live values again is not a change.
	env.do(t, http.MethodPut, path, owner, liveEdit(cityID, localityID, name, newDescription, 7500000))
	same := env.do(t, http.MethodPut, path, owner, liveEdit(cityID, localityID, name, description, 7500000))
	if same.Data["pending_revision"] != nil {
		t.Errorf("an edit undone still waits for review: %v", same.Data["pending_revision"])
	}
}

// A listing not yet approved is edited directly, and the reviewers are told
// what changed.
func TestEditWhileWaitingForReviewIsNoted(t *testing.T) {
	env := setup(t)
	cityID, localityID := env.seedLocation(t)
	owner := env.registerOwner(t, "inreview@example.com", "9811100793", "In Review")
	env.newAdmin(t, "inreview.admin@example.com", "9811100792")

	payload := propertyPayload(cityID, localityID, "Review Towers")
	delete(payload, "rera")
	created := env.do(t, http.MethodPost, "/api/v1/client/properties", owner, payload)
	id := int(created.Data["id"].(float64))
	env.uploadImage(t, id, owner)
	if s := env.do(t, http.MethodPost, fmt.Sprintf("/api/v1/client/properties/%d/submit", id), owner, nil); s.Status != http.StatusOK {
		t.Fatalf("submit: %d (%s)", s.Status, s.Message)
	}

	edit := liveEdit(cityID, localityID, "Review Towers", newDescription, 7700000)
	delete(edit, "rera")
	res := env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/client/properties/%d", id), owner, edit)
	if res.Status != http.StatusOK || res.Data["description"] != newDescription {
		t.Fatalf("edit in review: %d (%s)", res.Status, res.Message)
	}
	if res.Data["property_status"] != "SUBMITTED" || res.Data["pending_revision"] != nil {
		t.Errorf("an edit in review changed its state: %v %v", res.Data["property_status"], res.Data["pending_revision"])
	}
	var remarks string
	env.db.Raw("SELECT remarks FROM property_status_histories WHERE property_id = ? AND remarks LIKE ?", id, "Edited while waiting for review%").Scan(&remarks)
	if !strings.Contains(remarks, "description") || !strings.Contains(remarks, "unit 1") {
		t.Errorf("history note = %q, want the changed fields", remarks)
	}
	admins := env.adminCount(t)
	if n := env.notificationsTitled(t, "Listing edited while in review: "); n != admins {
		t.Errorf("reviewer notices = %d, want %d", n, admins)
	}
	// Another change saved straight after does not repeat the notice.
	again := liveEdit(cityID, localityID, "Review Towers", newDescription, 7800000)
	delete(again, "rera")
	env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/client/properties/%d", id), owner, again)
	if n := env.notificationsTitled(t, "Listing edited while in review: "); n != admins {
		t.Errorf("reviewer notices after a second save = %d, want %d", n, admins)
	}
}
