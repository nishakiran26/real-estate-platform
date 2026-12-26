package server_test

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/rera/property-platform/backend/internal/database"
	"github.com/rera/property-platform/backend/internal/models"
)

// postListing creates an owner listing with the given units and publishes it.
func (env *testEnv) postListing(t *testing.T, owner, admin string, cityID, localityID uint, name string, units []map[string]any) int {
	t.Helper()
	body := propertyPayload(cityID, localityID, name)
	delete(body, "rera")
	body["configurations"] = units
	created := env.do(t, http.MethodPost, "/api/v1/client/properties", owner, body)
	if created.Status != http.StatusCreated {
		t.Fatalf("create %s: status %d (%s)", name, created.Status, created.Message)
	}
	id := int(created.Data["id"].(float64))
	env.publish(t, id, owner, admin)
	return id
}

func searchNames(t *testing.T, env *testEnv, query string) []string {
	t.Helper()
	res := env.do(t, http.MethodGet, "/api/v1/properties?"+query, "", nil)
	if res.Status != http.StatusOK {
		t.Fatalf("search %s: status %d (%s)", query, res.Status, res.Message)
	}
	var names []string
	for _, row := range res.List {
		names = append(names, row.(map[string]any)["name"].(string))
	}
	sort.Strings(names)
	return names
}

// The configuration filter finds exactly the listings of that configuration,
// alongside city, locality and budget, as the homepage search uses it.
func TestConfigurationSearchMatchesExactly(t *testing.T) {
	env := setup(t)
	cityID, localityID := env.seedLocation(t)
	admin := env.newAdmin(t, "config.admin@example.com", "9800000881")
	owner := env.newOwner(t, "config.owner@example.com", "9800000882")

	unit := func(code string, price int) map[string]any {
		return map[string]any{"configuration_type": code, "carpet_area": 900, "price": price}
	}
	env.postListing(t, owner, admin, cityID, localityID, "Two BHK Home", []map[string]any{unit("2-bhk", 7500000)})
	env.postListing(t, owner, admin, cityID, localityID, "Two Half BHK Home", []map[string]any{unit("2.5-bhk", 8500000)})
	env.postListing(t, owner, admin, cityID, localityID, "Green Villa", []map[string]any{unit("villa", 25000000)})
	env.postListing(t, owner, admin, cityID, localityID, "Old Bungalow", []map[string]any{unit("bungalow", 30000000)})
	env.postListing(t, owner, admin, cityID, localityID, "Corner Plot", []map[string]any{unit("residential-plot", 4000000)})

	for _, tc := range []struct {
		query string
		want  []string
	}{
		{"configuration=2-bhk", []string{"TWO BHK HOME"}},
		{"configuration=2.5-bhk", []string{"TWO HALF BHK HOME"}},
		{"configuration=villa", []string{"GREEN VILLA"}},
		{"configuration=bungalow", []string{"OLD BUNGALOW"}},
		{"configuration=residential-plot", []string{"CORNER PLOT"}},
		// A label works as well as a code.
		{"configuration=" + strings.ReplaceAll("2.5 BHK", " ", "%20"), []string{"TWO HALF BHK HOME"}},
		// Nothing on the list matches nothing, never everything.
		{"configuration=castle", nil},
		// With the budget: villas under 2 Cr — none.
		{"configuration=villa&max_price=20000000", nil},
		// Any configuration: every listing within the budget.
		{"max_price=9000000", []string{"CORNER PLOT", "TWO BHK HOME", "TWO HALF BHK HOME"}},
		// The older bedrooms link still works.
		{"bhk=2", []string{"TWO BHK HOME", "TWO HALF BHK HOME"}},
	} {
		got := searchNames(t, env, tc.query)
		if strings.Join(got, ",") != strings.Join(tc.want, ",") {
			t.Errorf("%s: %v, want %v", tc.query, got, tc.want)
		}
	}
}

// Posting: the configuration chosen is saved, named by the list, sets the
// bedrooms for BHK and clears them for plots, and survives an edit.
func TestPostingSavesTheConfiguration(t *testing.T) {
	env := setup(t)
	cityID, localityID := env.seedLocation(t)
	owner := env.newOwner(t, "post.config@example.com", "9800000883")

	body := propertyPayload(cityID, localityID, "Config Home")
	delete(body, "rera")
	body["configurations"] = []map[string]any{
		{"configuration_type": "3.5-bhk", "carpet_area": 1300, "bedrooms": 9, "price": 12000000},
		{"configuration_type": "residential-plot", "carpet_area": 2000, "bedrooms": 2, "bathrooms": 1, "price": 5000000},
		{"configuration_type": "villa", "carpet_area": 2500, "bedrooms": 4, "price": 30000000},
	}
	created := env.do(t, http.MethodPost, "/api/v1/client/properties", owner, body)
	if created.Status != http.StatusCreated {
		t.Fatalf("create: status %d (%s)", created.Status, created.Message)
	}
	id := int(created.Data["id"].(float64))

	var units []models.PropertyConfiguration
	env.db.Where("property_id = ?", id).Order("id").Find(&units)
	if len(units) != 3 {
		t.Fatalf("%d units saved, want 3", len(units))
	}
	for i, want := range []struct {
		code, name string
		bedrooms   int
	}{{"3.5-bhk", "3.5 BHK", 3}, {"residential-plot", "Residential Plot", 0}, {"villa", "Villa", 4}} {
		u := units[i]
		if u.ConfigType != want.code || u.Name != want.name || u.Bedrooms != want.bedrooms {
			t.Errorf("unit %d = %s %q %d bedrooms; want %s %q %d", i+1, u.ConfigType, u.Name, u.Bedrooms, want.code, want.name, want.bedrooms)
		}
	}

	// Editing: what was chosen comes back, and a change is saved.
	got := env.do(t, http.MethodGet, fmt.Sprintf("/api/v1/client/properties/%d", id), owner, nil)
	configs, _ := got.Data["configurations"].([]any)
	var types []string
	for _, c := range configs {
		types = append(types, c.(map[string]any)["configuration_type"].(string))
	}
	sort.Strings(types)
	if strings.Join(types, ",") != "3.5-bhk,residential-plot,villa" {
		t.Fatalf("edit form gets configurations %v", types)
	}
	update := env.do(t, http.MethodPut, fmt.Sprintf("/api/v1/client/properties/%d", id), owner, map[string]any{
		"configurations": []map[string]any{{"configuration_type": "bungalow", "carpet_area": 3000, "price": 40000000}},
	})
	if update.Status != http.StatusOK {
		t.Fatalf("update: status %d (%s)", update.Status, update.Message)
	}
	env.db.Where("property_id = ?", id).Find(&units)
	if len(units) != 1 || units[0].ConfigType != "bungalow" || units[0].Name != "Bungalow" {
		t.Errorf("after the edit: %+v", units)
	}

	// Something not on the list is refused.
	body["configurations"] = []map[string]any{{"configuration_type": "castle", "carpet_area": 900, "price": 100}}
	if res := env.do(t, http.MethodPost, "/api/v1/client/properties", owner, body); res.Status == http.StatusCreated {
		t.Error("a configuration not on the list was accepted")
	}
}

// The reference data serves the one list, grouped, and the card shows the
// listing's configurations by name.
func TestConfigurationListAndCardLabels(t *testing.T) {
	env := setup(t)
	meta := env.do(t, http.MethodGet, "/api/v1/meta", "", nil)
	options, _ := meta.Data["configurations"].([]any)
	groups, _ := meta.Data["configuration_groups"].([]any)
	if len(options) != 23 || len(groups) != 3 {
		t.Fatalf("%d configurations in %d groups, want 23 in 3", len(options), len(groups))
	}
	first := options[0].(map[string]any)
	if first["value"] != "1-rk" || first["label"] != "1 RK" || first["group"] != "APARTMENTS & BHK" {
		t.Errorf("first option = %v", first)
	}

	cityID, localityID := env.seedLocation(t)
	admin := env.newAdmin(t, "card.admin@example.com", "9800000884")
	owner := env.newOwner(t, "card.owner@example.com", "9800000885")
	env.postListing(t, owner, admin, cityID, localityID, "Mixed Home", []map[string]any{
		{"configuration_type": "villa", "carpet_area": 2000, "price": 20000000},
		{"configuration_type": "2.5-bhk", "carpet_area": 900, "price": 8000000},
	})
	res := env.do(t, http.MethodGet, "/api/v1/properties", "", nil)
	if len(res.List) != 1 {
		t.Fatalf("%d listings", len(res.List))
	}
	labels, _ := res.List[0].(map[string]any)["configuration_labels"].([]any)
	if len(labels) != 2 || labels[0] != "2.5 BHK" || labels[1] != "Villa" {
		t.Errorf("card labels = %v, want [2.5 BHK Villa] in list order", labels)
	}
}

// Listings saved before the master list are given their configuration at
// startup, from their name, bedrooms or property type; nothing else changes.
func TestOlderListingsGetTheirConfiguration(t *testing.T) {
	env := setup(t)
	_, sale := env.publishedSale(t, "76") // units "2 BHK" and "3 BHK"
	_ = sale
	env.db.Exec("UPDATE property_configurations SET config_type = ''")
	env.db.Exec("UPDATE property_configurations SET name = 'Type A' WHERE name = '3 BHK'")

	if err := database.AutoMigrate(env.db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	var units []models.PropertyConfiguration
	env.db.Order("id").Find(&units)
	if len(units) != 2 {
		t.Fatalf("%d units, want 2 (none lost)", len(units))
	}
	if units[0].ConfigType != "2-bhk" || units[0].Name != "2 BHK" {
		t.Errorf("first unit = %s %q", units[0].ConfigType, units[0].Name)
	}
	// From the bedroom count, with the name kept.
	if units[1].ConfigType != "3-bhk" || units[1].Name != "Type A" || units[1].Price != 10500000 {
		t.Errorf("second unit = %s %q %.0f", units[1].ConfigType, units[1].Name, units[1].Price)
	}
}
