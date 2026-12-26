package database

import (
	"fmt"
	"time"

	"github.com/rera/property-platform/backend/internal/config"
	"github.com/rera/property-platform/backend/internal/models"
	"github.com/rera/property-platform/backend/internal/repositories"
	"github.com/rera/property-platform/backend/pkg/auth"
	"github.com/rera/property-platform/backend/pkg/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Seed loads the reference data the platform cannot start without (roles, the
// administrator account, cities, localities, amenities, static pages) plus a
// small demo portfolio so a fresh install has something to browse.
//
// It is idempotent: every insert is keyed on a natural unique column, so
// running it on an existing database changes nothing.
func Seed(db *gorm.DB, cfg *config.Config) error {
	if err := seedRoles(db); err != nil {
		return err
	}
	if err := seedAdmin(db, cfg); err != nil {
		return err
	}
	if err := MigrateListerRoles(db); err != nil {
		return err
	}
	if err := seedAmenities(db); err != nil {
		return err
	}
	if err := RenameHinjewadi(db); err != nil {
		return err
	}
	if err := seedCities(db); err != nil {
		return err
	}
	if err := PuneLocalityPriority(db); err != nil {
		return err
	}
	if err := seedStaticPages(db); err != nil {
		return err
	}
	if err := seedDemoPortfolio(db, cfg); err != nil {
		return err
	}
	// Demo units are written with names only; give them their configuration.
	if err := backfillConfigurationTypes(db); err != nil {
		return err
	}
	return seedBanners(db)
}

// RenameHinjewadi spells Pune's Hinjawadi as NestSpace does, Hinjewadi, in a
// database seeded with the old spelling. The row is renamed in place, so its
// listings, saved searches and preferences keep pointing at it; old links
// with the old spelling still open the page (the frontend matches both).
// It must run before seedCities, which would otherwise add a second row.
func RenameHinjewadi(db *gorm.DB) error {
	return db.Exec(`UPDATE localities l
		JOIN cities c ON c.id = l.city_id AND c.slug = 'pune'
		SET l.name = 'Hinjewadi', l.slug = 'hinjewadi'
		WHERE l.slug = 'hinjawadi' AND l.deleted_at IS NULL
		AND NOT EXISTS (SELECT 1 FROM (SELECT slug, city_id FROM localities) x
			WHERE x.slug = 'hinjewadi' AND x.city_id = l.city_id)`).Error
}

// PuneLocalityPriority puts Kharadi first and Hinjewadi second among Pune's
// localities, once: a marker in site_settings records that it has run, so an
// order the administrator sets afterwards is never overwritten.
func PuneLocalityPriority(db *gorm.DB) error {
	const marker = "migration.pune_locality_priority"
	var done int64
	if err := db.Model(&models.SiteSetting{}).Where("`key` = ?", marker).Count(&done).Error; err != nil {
		return err
	}
	if done > 0 {
		return nil
	}
	order := []string{"kharadi", "hinjewadi", "baner", "wakad", "viman-nagar"}
	for i, slug := range order {
		if err := db.Exec(`UPDATE localities SET display_order = ?, is_popular = TRUE
			WHERE slug = ? AND city_id = (SELECT id FROM cities WHERE slug = 'pune' AND deleted_at IS NULL)`,
			i+1, slug).Error; err != nil {
			return fmt.Errorf("pune locality order: %w", err)
		}
	}
	return db.Create(&models.SiteSetting{Key: marker, Value: "done"}).Error
}

// MigrateListerRoles moves every account that still has the old shared CLIENT
// role to its own Owner, Broker or Builder role, from its listing account's
// profile type. Accounts, listings and leads are untouched; only the role
// link changes. Safe to run on every start.
func MigrateListerRoles(db *gorm.DB) error {
	if err := seedRoles(db); err != nil {
		return err
	}
	var ids []uint
	if err := db.Raw(`SELECT DISTINCT ur.user_id FROM user_roles ur JOIN roles r ON r.id = ur.role_id
		WHERE r.code = 'CLIENT'`).Scan(&ids).Error; err != nil {
		return fmt.Errorf("find old lister accounts: %w", err)
	}
	for _, id := range ids {
		// An old account with no listing record was a builder by default.
		if err := db.Exec(`INSERT IGNORE INTO clients (user_id, company_name, profile_type, created_at, updated_at)
			SELECT u.id, u.full_name, 'BUILDER', NOW(), NOW() FROM users u
			WHERE u.id = ? AND NOT EXISTS (SELECT 1 FROM clients c WHERE c.user_id = u.id)`, id).Error; err != nil {
			return fmt.Errorf("listing account for user %d: %w", id, err)
		}
		if _, err := repositories.SyncListerRole(db, id); err != nil {
			return fmt.Errorf("move user %d to own role: %w", id, err)
		}
	}
	return nil
}

func seedRoles(db *gorm.DB) error {
	roles := []models.Role{
		{Code: "ADMIN", Name: "Administrator", Description: "Full access to the platform"},
		{Code: "OWNER", Name: "Owner", Description: "Property owner; posts and manages their own listings and leads"},
		{Code: "BROKER", Name: "Broker", Description: "Broker or agent; posts and manages listings and leads"},
		{Code: "BUILDER", Name: "Builder", Description: "Builder or developer; posts and manages projects and leads"},
		// The old shared role of owners, brokers and builders. Its accounts
		// are moved to their own role at startup (MigrateListerRoles).
		{Code: "CLIENT", Name: "Owner / Broker / Builder (old)", Description: "No longer assigned: replaced by Owner, Broker and Builder"},
		{Code: "CUSTOMER", Name: "Client", Description: "Searches, shortlists properties and sends enquiries"},
		{Code: "EMPLOYEE", Name: "Employee", Description: "NestSpace team member; uses only the admin modules assigned by an administrator"},
	}
	for i := range roles {
		if err := db.Where("code = ?", roles[i].Code).
			Assign(models.Role{Name: roles[i].Name, Description: roles[i].Description}).FirstOrCreate(&roles[i]).Error; err != nil {
			return fmt.Errorf("seed role %s: %w", roles[i].Code, err)
		}
	}
	return nil
}

// seedAdmin provisions the first administrator from the environment. The
// password is never hard-coded: it comes from ADMIN_PASSWORD.
func seedAdmin(db *gorm.DB, cfg *config.Config) error {
	var count int64
	if err := db.Model(&models.User{}).Where("email = ?", cfg.Seed.AdminEmail).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	hash, err := auth.HashPassword(cfg.Seed.AdminPassword)
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}
	now := time.Now()
	admin := models.User{
		Email:            models.OptionalString(cfg.Seed.AdminEmail),
		Mobile:           cfg.Seed.AdminMobile,
		PasswordHash:     hash,
		FullName:         "Platform Administrator",
		Status:           models.StatusActive,
		EmailVerified:    true,
		MobileVerified:   true,
		ConsentEmail:     true,
		ConsentUpdatedAt: &now,
	}
	if err := db.Create(&admin).Error; err != nil {
		return fmt.Errorf("seed admin user: %w", err)
	}
	return attachRole(db, admin.ID, "ADMIN")
}

func attachRole(db *gorm.DB, userID uint, roleCode string) error {
	var role models.Role
	if err := db.Where("code = ?", roleCode).First(&role).Error; err != nil {
		return fmt.Errorf("lookup role %s: %w", roleCode, err)
	}
	return db.Clauses(clause.OnConflict{DoNothing: true}).
		Create(&models.UserRole{UserID: userID, RoleID: role.ID}).Error
}

func seedAmenities(db *gorm.DB) error {
	amenities := []models.Amenity{
		{Name: "Swimming Pool", Icon: "pool", Category: "LEISURE", DisplayOrder: 1},
		{Name: "Gymnasium", Icon: "gym", Category: "SPORTS", DisplayOrder: 2},
		{Name: "Clubhouse", Icon: "clubhouse", Category: "LEISURE", DisplayOrder: 3},
		{Name: "Landscaped Garden", Icon: "garden", Category: "ENVIRONMENT", DisplayOrder: 4},
		{Name: "Children Play Area", Icon: "play", Category: "LEISURE", DisplayOrder: 5},
		{Name: "24x7 Security", Icon: "security", Category: "SAFETY", DisplayOrder: 6},
		{Name: "CCTV Surveillance", Icon: "cctv", Category: "SAFETY", DisplayOrder: 7},
		{Name: "Covered Parking", Icon: "parking", Category: "CONVENIENCE", DisplayOrder: 8},
		{Name: "Lift", Icon: "lift", Category: "CONVENIENCE", DisplayOrder: 9},
		{Name: "Power Backup", Icon: "power", Category: "CONVENIENCE", DisplayOrder: 10},
		{Name: "Jogging Track", Icon: "jogging", Category: "SPORTS", DisplayOrder: 11},
		{Name: "Indoor Games", Icon: "indoor-games", Category: "LEISURE", DisplayOrder: 12},
		{Name: "Rainwater Harvesting", Icon: "rainwater", Category: "ENVIRONMENT", DisplayOrder: 13},
		{Name: "Sewage Treatment Plant", Icon: "stp", Category: "ENVIRONMENT", DisplayOrder: 14},
		{Name: "Fire Fighting System", Icon: "fire", Category: "SAFETY", DisplayOrder: 15},
		{Name: "Multipurpose Hall", Icon: "hall", Category: "GENERAL", DisplayOrder: 16},
	}
	for i := range amenities {
		amenities[i].Slug = utils.Slugify(amenities[i].Name)
		if err := db.Where("slug = ?", amenities[i].Slug).
			Attrs(amenities[i]).FirstOrCreate(&amenities[i]).Error; err != nil {
			return fmt.Errorf("seed amenity %s: %w", amenities[i].Name, err)
		}
	}
	return nil
}

// seedCity is one city plus its localities.
type seedCity struct {
	city       models.City
	localities []models.Locality
}

func seedCities(db *gorm.DB) error {
	data := []seedCity{
		{
			city: models.City{
				Name: "Pune", State: "Maharashtra", StateCode: "MH", PincodePrefix: "411",
				Latitude: 18.5204, Longitude: 73.8567, IsPopular: true, DisplayOrder: 1,
				IsLive: true, // the launch city; the others show as "Upcoming soon"
			},
			localities: []models.Locality{
				// NestSpace's focus: Kharadi first, then Hinjewadi.
				{Name: "Kharadi", Pincode: "411014", Latitude: 18.5515, Longitude: 73.9430, AvgPricePerSqft: 12200, IsPopular: true, DisplayOrder: 1},
				{Name: "Hinjewadi", Pincode: "411057", Latitude: 18.5913, Longitude: 73.7389, AvgPricePerSqft: 8900, IsPopular: true, DisplayOrder: 2},
				{Name: "Baner", Pincode: "411045", Latitude: 18.5590, Longitude: 73.7868, AvgPricePerSqft: 11500, IsPopular: true, DisplayOrder: 3},
				{Name: "Wakad", Pincode: "411057", Latitude: 18.5975, Longitude: 73.7628, AvgPricePerSqft: 9800, IsPopular: true, DisplayOrder: 4},
				{Name: "Viman Nagar", Pincode: "411014", Latitude: 18.5679, Longitude: 73.9143, AvgPricePerSqft: 13000, IsPopular: true, DisplayOrder: 5},
				{Name: "Kothrud", Pincode: "411038", Latitude: 18.5074, Longitude: 73.8077, AvgPricePerSqft: 12800, IsPopular: false, DisplayOrder: 6},
				{Name: "Hadapsar", Pincode: "411028", Latitude: 18.5089, Longitude: 73.9260, AvgPricePerSqft: 9200, IsPopular: false, DisplayOrder: 7},
			},
		},
		{
			city: models.City{
				Name: "Mumbai", State: "Maharashtra", StateCode: "MH", PincodePrefix: "400",
				Latitude: 19.0760, Longitude: 72.8777, IsPopular: true, DisplayOrder: 2,
			},
			localities: []models.Locality{
				{Name: "Andheri West", Pincode: "400053", Latitude: 19.1364, Longitude: 72.8296, AvgPricePerSqft: 28000, IsPopular: true, DisplayOrder: 1},
				{Name: "Powai", Pincode: "400076", Latitude: 19.1176, Longitude: 72.9060, AvgPricePerSqft: 26500, IsPopular: true, DisplayOrder: 2},
				{Name: "Thane West", Pincode: "400601", Latitude: 19.2183, Longitude: 72.9781, AvgPricePerSqft: 16500, IsPopular: false, DisplayOrder: 3},
			},
		},
		{
			city: models.City{
				Name: "Bengaluru", State: "Karnataka", StateCode: "KA", PincodePrefix: "560",
				Latitude: 12.9716, Longitude: 77.5946, IsPopular: true, DisplayOrder: 3,
			},
			localities: []models.Locality{
				{Name: "Whitefield", Pincode: "560066", Latitude: 12.9698, Longitude: 77.7500, AvgPricePerSqft: 8600, IsPopular: true, DisplayOrder: 1},
				{Name: "Sarjapur Road", Pincode: "560035", Latitude: 12.9010, Longitude: 77.6874, AvgPricePerSqft: 9100, IsPopular: true, DisplayOrder: 2},
			},
		},
	}

	// The rest of Pune and Pimpri-Chinchwad, so an owner anywhere in the city can
	// pick their area. Coordinates are approximate area centres; no price per
	// square foot is claimed for them.
	data[0].localities = append(data[0].localities, puneAreas()...)

	for _, entry := range data {
		city := entry.city
		city.Slug = utils.Slugify(city.Name)
		if err := db.Where("slug = ?", city.Slug).Attrs(city).FirstOrCreate(&city).Error; err != nil {
			return fmt.Errorf("seed city %s: %w", city.Name, err)
		}
		for _, locality := range entry.localities {
			locality.CityID = city.ID
			locality.Slug = utils.Slugify(locality.Name)
			if err := db.Where("city_id = ? AND slug = ?", city.ID, locality.Slug).
				Attrs(locality).FirstOrCreate(&locality).Error; err != nil {
				return fmt.Errorf("seed locality %s: %w", locality.Name, err)
			}
		}
	}
	return nil
}

func seedBanners(db *gorm.DB) error {
	banners := []models.HomeBanner{
		{
			Title: "Find your RERA-registered home in Pune", Position: 1, IsActive: true,
			Subtitle: "Verified projects from trusted builders across Baner, Wakad, Hinjewadi and Kharadi",
			ImageURL: imgBannerCity,
			CTAText:  "Explore projects", CTALink: "/properties?city=pune",
		},
		{
			Title: "Ready to move flats", Position: 2, IsActive: true,
			Subtitle: "Move in now, no waiting for possession",
			ImageURL: imgBannerReady,
			CTAText:  "See ready homes", CTALink: "/properties?status=READY_TO_MOVE",
		},
	}
	for i := range banners {
		if err := db.Where("title = ?", banners[i].Title).
			Attrs(banners[i]).FirstOrCreate(&banners[i]).Error; err != nil {
			return fmt.Errorf("seed banner: %w", err)
		}
	}
	return nil
}

// Banner artwork for the seeded homepage. Administrators replace these through
// the content manager; they exist so a fresh install is not visually empty.
const (
	imgBannerCity  = "https://images.unsplash.com/photo-1570168007204-dfb528c6958f?w=1600&q=80&auto=format&fit=crop"
	imgBannerReady = "https://images.unsplash.com/photo-1600585154340-be6161a56a0c?w=1600&q=80&auto=format&fit=crop"
)

// puneAreas lists the Pune localities beyond the original seven, A to Z.
// Seeding is idempotent, so they are added to an existing database on the next
// start without touching the localities already there.
func puneAreas() []models.Locality {
	areas := []struct {
		name, pincode string
		lat, lng      float64
	}{
		{"Akurdi", "411035", 18.6480, 73.7650},
		{"Ambegaon", "411046", 18.4520, 73.8460},
		{"Aundh", "411007", 18.5580, 73.8075},
		{"Balewadi", "411045", 18.5760, 73.7790},
		{"Bavdhan", "411021", 18.5150, 73.7820},
		{"Bhosari", "411026", 18.6290, 73.8480},
		{"Bhugaon", "412115", 18.5050, 73.7500},
		{"Bibwewadi", "411037", 18.4730, 73.8640},
		{"Bopodi", "411020", 18.5700, 73.8350},
		{"Camp", "411001", 18.5150, 73.8780},
		{"Chakan", "410501", 18.7600, 73.8630},
		{"Charholi", "412105", 18.6300, 73.9000},
		{"Chikhali", "412114", 18.6800, 73.8000},
		{"Chinchwad", "411033", 18.6440, 73.7920},
		{"Deccan Gymkhana", "411004", 18.5170, 73.8410},
		{"Dhankawadi", "411043", 18.4600, 73.8500},
		{"Dhanori", "411015", 18.5930, 73.9050},
		{"Dhayari", "411041", 18.4450, 73.8100},
		{"Dighi", "411015", 18.6150, 73.8700},
		{"Erandwane", "411004", 18.5080, 73.8300},
		{"Fursungi", "412308", 18.4750, 73.9800},
		{"Ghorpadi", "411001", 18.5300, 73.9000},
		{"Kalewadi", "411017", 18.6100, 73.7900},
		{"Kalyani Nagar", "411006", 18.5480, 73.9030},
		{"Karve Nagar", "411052", 18.4900, 73.8190},
		{"Katraj", "411046", 18.4530, 73.8600},
		{"Keshav Nagar", "411036", 18.5370, 73.9480},
		{"Khadki", "411003", 18.5630, 73.8520},
		{"Kiwale", "412101", 18.6600, 73.7300},
		{"Kondhwa", "411048", 18.4670, 73.8900},
		{"Koregaon Park", "411001", 18.5360, 73.8930},
		{"Lohegaon", "411047", 18.6000, 73.9250},
		{"Magarpatta", "411013", 18.5150, 73.9270},
		{"Mahalunge", "411045", 18.5700, 73.7600},
		{"Manjri", "412307", 18.5180, 73.9750},
		{"Marunji", "411057", 18.6050, 73.7300},
		{"Model Colony", "411016", 18.5300, 73.8350},
		{"Mohammed Wadi", "411060", 18.4600, 73.9200},
		{"Moshi", "412105", 18.6700, 73.8500},
		{"Mundhwa", "411036", 18.5330, 73.9330},
		{"Narhe", "411041", 18.4480, 73.8250},
		{"NIBM Road", "411048", 18.4800, 73.9000},
		{"Nigdi", "411044", 18.6510, 73.7700},
		{"Pashan", "411021", 18.5400, 73.7930},
		{"Pimple Gurav", "411061", 18.5900, 73.8150},
		{"Pimple Nilakh", "411027", 18.5770, 73.7890},
		{"Pimple Saudagar", "411027", 18.5990, 73.8000},
		{"Pimpri", "411018", 18.6270, 73.8000},
		{"Punawale", "411033", 18.6260, 73.7400},
		{"Ravet", "412101", 18.6470, 73.7400},
		{"Sadashiv Peth", "411030", 18.5100, 73.8500},
		{"Sangvi", "411027", 18.5800, 73.8200},
		{"Shivajinagar", "411005", 18.5310, 73.8470},
		{"Sinhagad Road", "411030", 18.4800, 73.8250},
		{"Sus", "411021", 18.5450, 73.7550},
		{"Swargate", "411042", 18.5000, 73.8580},
		{"Talegaon Dabhade", "410506", 18.7350, 73.6750},
		{"Tathawade", "411033", 18.6220, 73.7480},
		{"Undri", "411060", 18.4550, 73.9080},
		{"Vishrantwadi", "411015", 18.5720, 73.8780},
		{"Wagholi", "412207", 18.5800, 73.9800},
		{"Wanowrie", "411040", 18.4850, 73.8980},
		{"Warje", "411058", 18.4850, 73.7950},
		{"Yerawada", "411006", 18.5530, 73.8850},
	}
	out := make([]models.Locality, 0, len(areas))
	for i, a := range areas {
		out = append(out, models.Locality{
			Name: a.name, Pincode: a.pincode, Latitude: a.lat, Longitude: a.lng,
			DisplayOrder: 100 + i,
		})
	}
	return out
}
