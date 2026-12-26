package models

import (
	"regexp"
	"strconv"
	"strings"
)

// Configuration groups, in the order the dropdown shows them.
const (
	ConfigGroupBHK         = "APARTMENTS & BHK"
	ConfigGroupIndependent = "INDEPENDENT PROPERTIES"
	ConfigGroupPlot        = "PLOTS & LAND"
)

// ConfigurationOption is one entry of the configuration master list: the code
// stored on a unit and used in search links, the label people see, its group,
// and the bedroom count it implies (zero when the configuration has none of
// its own, as for villas and plots).
type ConfigurationOption struct {
	Code     string `json:"value"`
	Label    string `json:"label"`
	Group    string `json:"group"`
	Bedrooms int    `json:"bedrooms"`
}

// IsBHK says whether the bedroom count comes from the configuration itself.
func (o ConfigurationOption) IsBHK() bool { return o.Group == ConfigGroupBHK }

// IsLand says whether the configuration is a plot or land, which has no rooms.
func (o ConfigurationOption) IsLand() bool { return o.Group == ConfigGroupPlot }

// ConfigurationMaster is the one list of configurations used everywhere on the
// site: the search filters, every property form, the enquiry forms and the
// buyer's preferences. To offer a new configuration, add it here; codes must
// never change once used, since they are stored on listings.
var ConfigurationMaster = []ConfigurationOption{
	{"1-rk", "1 RK", ConfigGroupBHK, 1},
	{"1-bhk", "1 BHK", ConfigGroupBHK, 1},
	{"1.5-bhk", "1.5 BHK", ConfigGroupBHK, 1},
	{"2-bhk", "2 BHK", ConfigGroupBHK, 2},
	{"2.5-bhk", "2.5 BHK", ConfigGroupBHK, 2},
	{"3-bhk", "3 BHK", ConfigGroupBHK, 3},
	{"3.5-bhk", "3.5 BHK", ConfigGroupBHK, 3},
	{"4-bhk", "4 BHK", ConfigGroupBHK, 4},
	{"4.5-bhk", "4.5 BHK", ConfigGroupBHK, 4},
	{"5-bhk", "5 BHK", ConfigGroupBHK, 5},
	{"5.5-bhk", "5.5 BHK", ConfigGroupBHK, 5},
	{"6-bhk", "6 BHK", ConfigGroupBHK, 6},
	{"6-plus-bhk", "6+ BHK", ConfigGroupBHK, 7},

	{"studio", "Studio Apartment", ConfigGroupIndependent, 0},
	{"duplex", "Duplex", ConfigGroupIndependent, 0},
	{"penthouse", "Penthouse", ConfigGroupIndependent, 0},
	{"row-house", "Row House", ConfigGroupIndependent, 0},
	{"villa", "Villa", ConfigGroupIndependent, 0},
	{"bungalow", "Bungalow", ConfigGroupIndependent, 0},
	{"farmhouse", "Farmhouse", ConfigGroupIndependent, 0},

	{"residential-plot", "Residential Plot", ConfigGroupPlot, 0},
	{"commercial-plot", "Commercial Plot", ConfigGroupPlot, 0},
	{"agricultural-land", "Agricultural Land", ConfigGroupPlot, 0},
}

// ConfigurationByCode finds an option by its stored code.
func ConfigurationByCode(code string) (ConfigurationOption, bool) {
	code = strings.ToLower(strings.TrimSpace(code))
	for _, o := range ConfigurationMaster {
		if o.Code == code {
			return o, true
		}
	}
	return ConfigurationOption{}, false
}

// ConfigurationByLabel finds an option by its label, ignoring case and spacing
// ("2.5 bhk", "2.5BHK" and "2.5 BHK" are the same).
func ConfigurationByLabel(label string) (ConfigurationOption, bool) {
	key := squash(label)
	if key == "" {
		return ConfigurationOption{}, false
	}
	for _, o := range ConfigurationMaster {
		if squash(o.Label) == key {
			return o, true
		}
	}
	return ConfigurationOption{}, false
}

// ConfigurationFor resolves a code or a label.
func ConfigurationFor(value string) (ConfigurationOption, bool) {
	if o, ok := ConfigurationByCode(value); ok {
		return o, true
	}
	return ConfigurationByLabel(value)
}

// ConfigurationForBedrooms is the BHK option for a bedroom count: 1 to 6
// exactly, anything larger as 6+ BHK.
func ConfigurationForBedrooms(n int) (ConfigurationOption, bool) {
	switch {
	case n <= 0:
		return ConfigurationOption{}, false
	case n > 6:
		return ConfigurationByCode("6-plus-bhk")
	default:
		return ConfigurationByCode(strconv.Itoa(n) + "-bhk")
	}
}

var leadingRooms = regexp.MustCompile(`^(\d+(?:\.5)?)\s*\+?\s*(bhk|rk|bed)`)

// GuessConfiguration works out the configuration of a unit saved before the
// master list existed, from its name ("2 BHK Premium", "Plot"), its bedroom
// count, or the listing's property type. It returns false when nothing fits.
func GuessConfiguration(name string, bedrooms int, propertyType PropertyType) (ConfigurationOption, bool) {
	if o, ok := ConfigurationByLabel(name); ok {
		return o, true
	}
	lower := strings.ToLower(strings.TrimSpace(name))
	if m := leadingRooms.FindStringSubmatch(lower); m != nil {
		if m[2] == "rk" && m[1] == "1" {
			return ConfigurationByCode("1-rk")
		}
		if o, ok := ConfigurationByLabel(m[1] + " BHK"); ok {
			return o, true
		}
		if n, err := strconv.ParseFloat(m[1], 64); err == nil {
			return ConfigurationForBedrooms(int(n))
		}
	}
	for _, word := range []struct{ word, code string }{
		{"studio", "studio"}, {"duplex", "duplex"}, {"penthouse", "penthouse"},
		{"row house", "row-house"}, {"rowhouse", "row-house"}, {"villa", "villa"},
		{"bungalow", "bungalow"}, {"farmhouse", "farmhouse"}, {"farm house", "farmhouse"},
		{"commercial plot", "commercial-plot"}, {"agricultural", "agricultural-land"},
		{"plot", "residential-plot"}, {"land", "residential-plot"},
	} {
		if strings.Contains(lower, word.word) {
			return ConfigurationByCode(word.code)
		}
	}
	if o, ok := ConfigurationForBedrooms(bedrooms); ok {
		return o, true
	}
	switch propertyType {
	case PropertyTypeVilla:
		return ConfigurationByCode("villa")
	case PropertyTypeRowHouse:
		return ConfigurationByCode("row-house")
	case PropertyTypePenthouse:
		return ConfigurationByCode("penthouse")
	case PropertyTypeStudioApartment:
		return ConfigurationByCode("studio")
	case PropertyTypePlot:
		return ConfigurationByCode("residential-plot")
	}
	return ConfigurationOption{}, false
}

func squash(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), "")
}
