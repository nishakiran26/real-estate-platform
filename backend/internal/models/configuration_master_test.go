package models

import "testing"

func TestConfigurationMasterIsTheAgreedList(t *testing.T) {
	want := map[string][]string{
		ConfigGroupBHK: {"1 RK", "1 BHK", "1.5 BHK", "2 BHK", "2.5 BHK", "3 BHK", "3.5 BHK",
			"4 BHK", "4.5 BHK", "5 BHK", "5.5 BHK", "6 BHK", "6+ BHK"},
		ConfigGroupIndependent: {"Studio Apartment", "Duplex", "Penthouse", "Row House", "Villa", "Bungalow", "Farmhouse"},
		ConfigGroupPlot:        {"Residential Plot", "Commercial Plot", "Agricultural Land"},
	}
	got := map[string][]string{}
	codes := map[string]bool{}
	for _, o := range ConfigurationMaster {
		got[o.Group] = append(got[o.Group], o.Label)
		if codes[o.Code] {
			t.Errorf("code %q is used twice", o.Code)
		}
		codes[o.Code] = true
	}
	for group, labels := range want {
		if len(got[group]) != len(labels) {
			t.Fatalf("%s: %v, want %v", group, got[group], labels)
		}
		for i := range labels {
			if got[group][i] != labels[i] {
				t.Errorf("%s option %d = %q, want %q", group, i+1, got[group][i], labels[i])
			}
		}
	}
}

func TestConfigurationLookups(t *testing.T) {
	for _, tc := range []struct{ in, code string }{
		{"2.5 BHK", "2.5-bhk"}, {"2.5bhk", "2.5-bhk"}, {"2.5-bhk", "2.5-bhk"},
		{"villa", "villa"}, {"Residential Plot", "residential-plot"}, {"6+ BHK", "6-plus-bhk"},
	} {
		o, ok := ConfigurationFor(tc.in)
		if !ok || o.Code != tc.code {
			t.Errorf("ConfigurationFor(%q) = %q, %v; want %q", tc.in, o.Code, ok, tc.code)
		}
	}
	if _, ok := ConfigurationFor("Castle"); ok {
		t.Error("Castle should not be on the list")
	}
}

// Units saved before the master list are given their configuration from
// whatever they carry.
func TestGuessConfigurationForOlderUnits(t *testing.T) {
	for _, tc := range []struct {
		name     string
		bedrooms int
		ptype    PropertyType
		want     string
	}{
		{"2 BHK", 2, PropertyTypeApartment, "2-bhk"},
		{"3 BHK Premium", 3, PropertyTypeApartment, "3-bhk"},
		{"2.5 BHK", 2, PropertyTypeFlat, "2.5-bhk"},
		{"1 RK", 1, PropertyTypeFlat, "1-rk"},
		{"Plot", 0, PropertyTypeApartment, "residential-plot"},
		{"Villa", 0, PropertyTypeApartment, "villa"},
		{"Type A", 4, PropertyTypeApartment, "4-bhk"},
		{"Type A", 9, PropertyTypeApartment, "6-plus-bhk"},
		{"Unit", 0, PropertyTypeVilla, "villa"},
		{"Unit", 0, PropertyTypePlot, "residential-plot"},
	} {
		o, ok := GuessConfiguration(tc.name, tc.bedrooms, tc.ptype)
		if !ok || o.Code != tc.want {
			t.Errorf("GuessConfiguration(%q, %d, %s) = %q, %v; want %q", tc.name, tc.bedrooms, tc.ptype, o.Code, ok, tc.want)
		}
	}
	if _, ok := GuessConfiguration("Shop", 0, PropertyTypeCommercialShop); ok {
		t.Error("a shop has no configuration on the list")
	}
}
