package database

import (
	"fmt"
	"strings"

	"github.com/rera/property-platform/backend/internal/models"
	"gorm.io/gorm"
)

// AllModels is the authoritative list of tables managed by the ORM. The SQL
// files under migrations/ describe the same schema for teams that prefer to
// apply migrations manually.
func AllModels() []any {
	return []any{
		&models.Role{},
		&models.AccountID{},
		&models.AccountIDCounter{},
		&models.EmployeePermission{},
		&models.User{},
		&models.UserRole{},
		&models.RefreshToken{},
		&models.LoginHistory{},
		&models.OTPRequest{},
		&models.Client{},
		&models.CustomerProfile{},
		&models.City{},
		&models.Locality{},
		&models.Amenity{},
		&models.Property{},
		&models.PropertyConfiguration{},
		&models.PropertyMedia{},
		&models.PropertyDocument{},
		&models.RERADetails{},
		&models.RentalDetails{},
		&models.PropertyStatusHistory{},
		&models.PropertyRevision{},
		&models.PropertyVisit{},
		&models.PropertyReport{},
		&models.RentalAlert{},
		&models.Inquiry{},
		&models.Favorite{},
		&models.UserPropertyEvent{},
		&models.PropertyView{},
		&models.Notification{},
		&models.NotificationPreference{},
		&models.AuditLog{},
		&models.FeaturedProperty{},
		&models.HomeBanner{},
		&models.StaticPage{},
		&models.Lead{},
		&models.LeadEnquiry{},
		&models.LeadNote{},
		&models.BrochureRequest{},
		&models.Job{},
		&models.JobApplication{},
		&models.SiteSetting{},
	}
}

// AutoMigrate creates or updates every table, then adds the composite indexes
// that the struct tags cannot express.
func AutoMigrate(db *gorm.DB) error {
	// Read before migrating: a column that does not exist yet means this is the
	// first start since the feature arrived, which is when its backfill runs.
	m := db.Migrator()
	firstLiveCities := m.HasTable(&models.City{}) && !m.HasColumn(&models.City{}, "IsLive")
	firstProjects := m.HasTable(&models.Property{}) && !m.HasColumn(&models.Property{}, "IsProject")
	firstLeadRouting := m.HasTable(&models.Inquiry{}) && !m.HasColumn(&models.Inquiry{}, "SharedWithClient")
	firstCRM := m.HasTable(&models.Lead{}) && !m.HasColumn(&models.Lead{}, "Version")

	if err := db.AutoMigrate(AllModels()...); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}
	if err := makeEmailOptional(db); err != nil {
		return err
	}
	if firstLiveCities {
		// Pune is the launch city; every other city starts as "Upcoming soon".
		if err := db.Exec("UPDATE cities SET is_live = 1 WHERE slug = ?", "pune").Error; err != nil {
			return fmt.Errorf("mark launch city live: %w", err)
		}
	}
	if firstProjects {
		// Before this flag, every sale listing from a builder account was a
		// project. Owner and broker listings stay individual properties.
		if err := db.Exec(`UPDATE properties SET is_project = 1
			WHERE purpose = 'BUY' AND posted_by_type IN ('CLIENT', 'ADMIN')
			AND client_id IN (SELECT id FROM clients WHERE profile_type = 'BUILDER')`).Error; err != nil {
			return fmt.Errorf("flag existing projects: %w", err)
		}
	}

	if firstLeadRouting {
		// Enquiries now reach the administrators first and are passed on by
		// choice. Ones a lister has already seen stay visible to them.
		if err := db.Exec("UPDATE inquiries SET shared_with_client = 1").Error; err != nil {
			return fmt.Errorf("keep existing enquiries visible: %w", err)
		}
	}

	if firstCRM {
		if err := moveLeadsIntoCRM(db); err != nil {
			return err
		}
	}

	// Owner and broker listing titles are shown in capitals. Saving does this
	// for new listings; this brings older ones into line. Harmless once done.
	if err := db.Exec(`UPDATE properties SET name = UPPER(name)
		WHERE is_project = 0 AND BINARY name <> BINARY UPPER(name)`).Error; err != nil {
		return fmt.Errorf("capitalise listing titles: %w", err)
	}

	if err := backfillConfigurationTypes(db); err != nil {
		return err
	}

	// The site was renamed to NestSpace; page titles seeded under the old name
	// are stored rows, so they are renamed in place. Harmless once done.
	if err := db.Exec(`UPDATE static_pages SET meta_title = REPLACE(meta_title, 'RERA Property Platform', 'NestSpace')
		WHERE meta_title LIKE '%RERA Property Platform%'`).Error; err != nil {
		return fmt.Errorf("rename page titles: %w", err)
	}
	return createCompositeIndexes(db)
}

// backfillConfigurationTypes gives units saved before the configuration master
// list their configuration, worked out from the unit's name, its bedroom count
// or the listing's property type. Names, prices and every other detail are
// left as they are. Only units without a configuration are read, so once done
// it costs one empty query; a unit nothing fits stays as it is.
func backfillConfigurationTypes(db *gorm.DB) error {
	type unit struct {
		ID           uint
		Name         string
		Bedrooms     int
		PropertyType models.PropertyType
	}
	var units []unit
	if err := db.Raw(`SELECT pc.id, pc.name, pc.bedrooms, p.property_type
		FROM property_configurations pc JOIN properties p ON p.id = pc.property_id
		WHERE (pc.config_type IS NULL OR pc.config_type = '') AND pc.deleted_at IS NULL`).Scan(&units).Error; err != nil {
		return fmt.Errorf("read units without a configuration: %w", err)
	}
	for _, u := range units {
		option, ok := models.GuessConfiguration(u.Name, u.Bedrooms, u.PropertyType)
		if !ok {
			continue
		}
		if err := db.Exec("UPDATE property_configurations SET config_type = ? WHERE id = ?", option.Code, u.ID).Error; err != nil {
			return fmt.Errorf("set configuration of unit %d: %w", u.ID, err)
		}
	}
	return nil
}

// moveLeadsIntoCRM brings general enquiries saved before the CRM onto its
// pipeline: NEW becomes New Lead, CLOSED becomes Deal Closed with a note of
// why, and each lead's first enquiry date and property type are filled in.
// Their enquiry records and the property enquiries are copied in by the CRM
// job when the server starts.
func moveLeadsIntoCRM(db *gorm.DB) error {
	steps := []string{
		"UPDATE leads SET status = 'NEW_LEAD' WHERE status = 'NEW'",
		"UPDATE leads SET status = 'DEAL_CLOSED', sub_status = 'Closed before the CRM' WHERE status = 'CLOSED'",
		"UPDATE leads SET property_type = requirement WHERE property_type = '' OR property_type IS NULL",
		"UPDATE leads SET last_enquiry_at = created_at WHERE last_enquiry_at IS NULL",
	}
	for _, statement := range steps {
		if err := db.Exec(statement).Error; err != nil {
			return fmt.Errorf("move leads into the CRM: %w", err)
		}
	}
	return nil
}

// makeEmailOptional lets users.email hold NULL. AutoMigrate does not reliably
// relax NOT NULL on an existing column, and registering without an email
// stores NULL (several NULLs are allowed under the unique index; several empty
// strings are not). It does nothing once the column already allows NULL.
func makeEmailOptional(db *gorm.DB) error {
	columns, err := db.Migrator().ColumnTypes(&models.User{})
	if err != nil {
		return fmt.Errorf("read users columns: %w", err)
	}
	for _, column := range columns {
		if column.Name() == "email" {
			if nullable, ok := column.Nullable(); ok && nullable {
				return nil
			}
		}
	}
	if err := db.Exec("ALTER TABLE users MODIFY email VARCHAR(255) NULL").Error; err != nil {
		return fmt.Errorf("make users.email optional: %w", err)
	}
	if err := db.Exec("UPDATE users SET email = NULL WHERE email = ''").Error; err != nil {
		return fmt.Errorf("clear empty emails: %w", err)
	}
	return nil
}

// compositeIndexes back the hot query paths: the public search filters on
// status plus location and price, and the analytics queries aggregate events by
// property and date.
var compositeIndexes = []struct{ name, statement string }{
	{"idx_properties_status_city", "CREATE INDEX idx_properties_status_city ON properties (property_status, city_id, locality_id)"},
	{"idx_properties_status_price", "CREATE INDEX idx_properties_status_price ON properties (property_status, min_price, max_price)"},
	{"idx_properties_status_created", "CREATE INDEX idx_properties_status_created ON properties (property_status, created_at)"},
	{"idx_properties_client_status", "CREATE INDEX idx_properties_client_status ON properties (client_id, property_status)"},
	{"idx_configs_property_bedrooms", "CREATE INDEX idx_configs_property_bedrooms ON property_configurations (property_id, bedrooms)"},
	{"idx_events_property_type_date", "CREATE INDEX idx_events_property_type_date ON user_property_events (property_id, event_type, created_at)"},
	{"idx_views_property_date", "CREATE INDEX idx_views_property_date ON property_views (property_id, created_at)"},
	{"idx_inquiries_client_status", "CREATE INDEX idx_inquiries_client_status ON inquiries (client_id, status, created_at)"},
	{"idx_localities_city_slug", "CREATE UNIQUE INDEX idx_localities_city_slug ON localities (city_id, slug)"},

	// Rental search adds purpose as a second discriminator after status, so the
	// hot search paths need purpose-aware siblings rather than relying on the
	// sale indexes above.
	{"idx_properties_purpose_city", "CREATE INDEX idx_properties_purpose_city ON properties (property_status, purpose, city_id, locality_id)"},
	{"idx_properties_purpose_avail", "CREATE INDEX idx_properties_purpose_avail ON properties (property_status, purpose, availability_status)"},
	{"idx_properties_expiry", "CREATE INDEX idx_properties_expiry ON properties (purpose, listing_expiry_date)"},
	{"idx_rental_rent", "CREATE INDEX idx_rental_rent ON rental_details (monthly_rent)"},
	{"idx_rental_available", "CREATE INDEX idx_rental_available ON rental_details (available_from)"},
	{"idx_rental_furnishing", "CREATE INDEX idx_rental_furnishing ON rental_details (furnishing_type, tenant_preference)"},
	{"idx_visits_property_status", "CREATE INDEX idx_visits_property_status ON property_visits (property_id, status, scheduled_at)"},
	{"idx_visits_client_status", "CREATE INDEX idx_visits_client_status ON property_visits (client_id, status, requested_at)"},
	{"idx_reports_status", "CREATE INDEX idx_reports_status ON property_reports (status, created_at)"},
	{"idx_inquiries_lead_type", "CREATE INDEX idx_inquiries_lead_type ON inquiries (client_id, lead_type, created_at)"},
	{"idx_lead_enquiries_click", "CREATE INDEX idx_lead_enquiries_click ON lead_enquiries (session_id, source, created_at)"},
	{"idx_lead_notes_lead", "CREATE INDEX idx_lead_notes_lead ON lead_notes (lead_id, created_at)"},
}

// createCompositeIndexes adds each index if it is missing. Creating an index
// that already exists is not an error worth failing startup over.
func createCompositeIndexes(db *gorm.DB) error {
	for _, idx := range compositeIndexes {
		if db.Migrator().HasIndex(tableOf(idx.statement), idx.name) {
			continue
		}
		if err := db.Exec(idx.statement).Error; err != nil {
			return fmt.Errorf("create index %s: %w", idx.name, err)
		}
	}
	return nil
}

// tableOf extracts the table name from a CREATE INDEX statement so the migrator
// can be asked whether the index already exists.
func tableOf(statement string) string {
	const marker = " ON "
	start := strings.Index(statement, marker)
	if start < 0 {
		return ""
	}
	rest := statement[start+len(marker):]
	end := strings.Index(rest, " ")
	if end < 0 {
		return rest
	}
	return rest[:end]
}
