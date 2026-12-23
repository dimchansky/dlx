package main

import "testing"

func TestFleetRetainedPin(t *testing.T) {
	// Caspian needs G5 life support, but Lori's retained G4 pin still
	// covers the corresponding request on MAVERICK SCO.
	r := invoke(t, "", "-ship", "37", "testdata/caspian-fleet-pins.json")
	ship := r.Fleet.Ships[0]
	if r.Current.ByKey["ls:LifeSupport_LightWeight"] != "" {
		t.Fatal("expected the joint G5 request to be unavailable")
	}
	if got := r.Current.CoveredByShip[ship.ShipID]; got != ship.Recipes || got == 0 {
		t.Fatalf("ship %d: covered %d of %d recipes", ship.ShipID, got, ship.Recipes)
	}
}

func TestFleetCoverageRequiresEveryCopyAtItsRequestedGrade(t *testing.T) {
	const key = "sb:ShieldBooster_HeavyDuty"
	file := writeJournal(t, t.TempDir(), "fleet.log", `{"event":"EngineerProgress","timestamp":"2024-01-01T10:00:00Z","Engineers":[{"Engineer":"Didi Vatermann","Rank":4}]}
{"event":"Loadout","timestamp":"2024-01-01T10:00:01Z","ShipID":0,"Ship":"Asp","Modules":[{"Slot":"A","Item":"hpt_shieldbooster","Engineering":{"BlueprintName":"ShieldBooster_HeavyDuty","Level":4}}]}
{"event":"Loadout","timestamp":"2024-01-01T10:00:02Z","ShipID":1,"Ship":"Cutter","Modules":[{"Slot":"A","Item":"hpt_shieldbooster","Engineering":{"BlueprintName":"ShieldBooster_HeavyDuty","Level":4}},{"Slot":"B","Item":"hpt_shieldbooster","Engineering":{"BlueprintName":"ShieldBooster_HeavyDuty","Level":5}}]}`)
	c, err := loadCatalog("", "")
	if err != nil {
		t.Fatal(err)
	}
	p := plan{Fleet: true, Journal: file, KeepPins: map[string]string{"Didi Vatermann": key}}
	r, err := p.prepare(c, nil)
	if err != nil {
		t.Fatal(err)
	}
	// All three jobs run remotely, but the second ship gets only G4 on B.
	s := r.Current
	if len(r.Build.PreparedNow.Remote) != 3 || s.TotalFleetPairs != 2 || s.CoveredFleetPairs != 1 ||
		s.CoveredByShip[0] != 1 || s.CoveredByShip[1] != 0 || r.Potential.CoveredFleetPairs != 2 {
		t.Fatalf("coverage now %v, after training %v", s.CoveredByShip, r.Potential.CoveredByShip)
	}
	p.Grades = map[string]int{key: 4}
	r, err = p.prepare(c, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Current.CoveredFleetPairs != 2 {
		t.Fatalf("expected both ships to reach the revised G4 target, got %v", r.Current.CoveredByShip)
	}
}
