package server_test

import (
	"net/http"
	"testing"

	"github.com/rera/property-platform/backend/internal/database"
	"github.com/rera/property-platform/backend/internal/models"
)

func (env *testEnv) puneLocalitySlugs(t *testing.T) []string {
	t.Helper()
	res := env.do(t, http.MethodGet, "/api/v1/meta", "", nil)
	if res.Status != http.StatusOK {
		t.Fatalf("meta: status %d", res.Status)
	}
	var pune models.City
	env.db.Where("slug = ?", "pune").First(&pune)
	list, _ := res.Data["localities"].([]any)
	var out []string
	for _, raw := range list {
		l := raw.(map[string]any)
		if uint(l["city_id"].(float64)) == pune.ID {
			out = append(out, l["slug"].(string))
		}
	}
	return out
}

// Pune's localities lead with Kharadi, then Hinjewadi; the order is set once,
// so an administrator's own order afterwards is kept.
func TestKharadiThenHinjewadiLeadPune(t *testing.T) {
	env := setup(t)
	slugs := env.puneLocalitySlugs(t)
	if len(slugs) < 2 || slugs[0] != "kharadi" || slugs[1] != "hinjewadi" {
		t.Fatalf("Pune localities start %v, want kharadi then hinjewadi", slugs)
	}

	// An existing database with the old order is moved over once.
	env.db.Exec("DELETE FROM site_settings WHERE `key` = 'migration.pune_locality_priority'")
	env.db.Exec("UPDATE localities SET display_order = 9 WHERE slug = 'kharadi'")
	if err := database.PuneLocalityPriority(env.db); err != nil {
		t.Fatal(err)
	}
	if got := env.puneLocalitySlugs(t); got[0] != "kharadi" {
		t.Fatalf("after migration Pune starts with %v", got[0])
	}

	// A database seeded with the old spelling is renamed in place: no second
	// row, and the listing still belongs to it.
	var row models.Locality
	env.db.Where("slug = ?", "hinjewadi").First(&row)
	env.db.Exec("UPDATE localities SET name = 'Hinjawadi', slug = 'hinjawadi' WHERE id = ?", row.ID)
	if err := database.RenameHinjewadi(env.db); err != nil {
		t.Fatal(err)
	}
	if err := database.Seed(env.db, env.cfg); err != nil {
		t.Fatal(err)
	}
	var renamed []models.Locality
	env.db.Where("slug IN ?", []string{"hinjawadi", "hinjewadi"}).Find(&renamed)
	if len(renamed) != 1 || renamed[0].ID != row.ID || renamed[0].Name != "Hinjewadi" {
		t.Errorf("after rename: %+v, want the same row named Hinjewadi", renamed)
	}

	// The administrator moves Baner to the top; a restart leaves it there.
	env.db.Exec("UPDATE localities SET display_order = 0 WHERE slug = 'baner'")
	if err := database.PuneLocalityPriority(env.db); err != nil {
		t.Fatal(err)
	}
	if got := env.puneLocalitySlugs(t); got[0] != "baner" {
		t.Errorf("administrator's order was overwritten: %v", got)
	}
}
