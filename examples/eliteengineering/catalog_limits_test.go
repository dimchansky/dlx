package main

import (
	"reflect"
	"testing"
)

func TestCatalogGradeLimits(t *testing.T) {
	c, err := loadCatalog("", "")
	if err != nil {
		t.Fatal(err)
	}
	p := planner{catalog: c}
	standard := []string{"Misc_LightWeight", "Misc_Reinforced", "Misc_Shielded"}
	scanners := append(standard, "Scanner_LongRange", "Scanner_WideAngle", "Sensor_FastScan")
	controllers := []string{"Marsha Hicks", "Ram Tah", "The Sarge", "Tiana Fortune"}
	withoutRamTah := []string{"Marsha Hicks", "The Sarge", "Tiana Fortune"}
	for _, tc := range []struct {
		name       string
		blueprints []string
		limit      int
		through    []string
		above      []string
	}{
		{
			"cs", scanners, 3,
			[]string{"Bill Turner", "Etienne Dorn", "Juri Ishmaak", "Lori Jameson", "Tiana Fortune"},
			[]string{"Etienne Dorn", "Tiana Fortune"},
		},
		{"hb", standard, 3, controllers, withoutRamTah},
		{"cc", standard, 4, controllers, withoutRamTah},
		{"fx", standard, 4, controllers, withoutRamTah},
		{"pc", standard, 4, controllers, withoutRamTah},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, bp := range tc.blueprints {
				key := tc.name + ":" + bp
				for grade := 1; grade <= 5; grade++ {
					want := tc.through
					if grade > tc.limit {
						want = tc.above
					}
					if got := p.providers(key, grade, true); !reflect.DeepEqual(got, want) {
						t.Errorf("%s G%d providers = %v, want %v", key, grade, got, want)
					}
				}
			}
		})
	}
}
