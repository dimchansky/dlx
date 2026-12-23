package main

import (
	"reflect"
	"testing"
)

func TestCatalogOnlyKeepsDeclaredPins(t *testing.T) {
	c, err := loadCatalog("", "")
	if err != nil {
		t.Fatal(err)
	}
	p, err := loadPlan("testdata/caspian-fleet-pins.json")
	if err != nil {
		t.Fatal(err)
	}
	// The installed G1 pins already solve this case, even though the
	// search hits its limit before enumerating that assignment.
	p.Journal, p.Targets = "", nil
	for _, e := range sortedNames(p.CurrentPins) {
		p.Goals = append(p.Goals, request{goal: goal{p.CurrentPins[e], 1}})
	}
	r, err := p.prepare(c, nil)
	if err != nil {
		t.Fatal(err)
	}
	v := r.Build.PreparedFull
	if !r.Potential.Truncated || len(v.Setup) != 0 || len(v.Remote) != len(p.Goals) {
		t.Fatalf("truncated %v, setup %v, remote %d", r.Potential.Truncated, v.Setup, len(v.Remote))
	}
}

func TestPinSeeds(t *testing.T) {
	p := planner{
		catalog: testCatalog(),
		ranks:   map[string]int{"A": 5, "B": 5, "D": 5},
		pins:    map[string]string{"A": "one", "B": "one", "D": "two"},
		keep:    map[string]string{"B": "one"},
	}
	// A also has "one", but only B is an eligible protected assignment.
	goals := []goal{{"one", 3}, {"two", 3}}
	for _, future := range []bool{false, true} {
		got := p.solve(goals, future, 1, nil)
		if !got.Truncated || got.ByKey["one"] != "B" || got.ByKey["two"] != "D" {
			t.Errorf("future %v: %+v", future, got)
		}
	}
	// Continuity outranks reuse, even if the earlier plan was partial.
	want := map[string]string{"one": "B", "two": "A"}
	for _, old := range []map[string]string{want, {"two": "A"}} {
		if got := p.solve(goals, true, 1, old); !reflect.DeepEqual(got.ByKey, want) {
			t.Errorf("previous %v, got %v", old, got.ByKey)
		}
	}
}

func TestUnlockSuppliesGradeOne(t *testing.T) {
	c, err := loadCatalog("", "")
	if err != nil {
		t.Fatal(err)
	}
	p := planner{catalog: c, ranks: map[string]int{"Elvira Martuuk": 5}}
	goals := []goal{{"t:Engine_Tuned", 1}, {"fsd:FSD_LongRange", 5}}
	current := p.solve(goals, false, 100, nil)
	// Both assignments need one unlock. Moving G1 off Elvira saves
	// training a second engineer to G5.
	got := p.solve(goals, true, 100, current.ByKey)
	if len(got.Unlock) != 1 || len(got.Train) != 0 ||
		got.ByKey[goals[1].Key] != "Elvira Martuuk" || got.ByKey[goals[0].Key] != got.Unlock[0] {
		t.Fatalf("unexpected pin assignment: %+v", got)
	}
}

func TestCombinedReferralTraining(t *testing.T) {
	p := planner{catalog: testCatalog(), ranks: map[string]int{"B": 3}}
	// Unlocking C requires a referral from B. It does not guarantee
	// that B reaches G4 for the second blueprint.
	pins := result{ByKey: map[string]string{"one": "C"}, Unlock: []string{"C"}}
	for _, grade := range []int{3, 4} {
		goals := []goal{{"one", 5}, {"two", grade}}
		work := []workItem{{goal: goals[0]}, {goal: goals[1]}}
		want := map[string]int{"C": 5}
		if grade == 4 {
			want["B"] = 4
		}
		for _, declared := range []map[string]string{nil, {"B": "two"}} {
			p.pins = declared
			v := p.prepared(work, goals, pins, true)
			if v.Combined == nil || !reflect.DeepEqual(v.Combined.Train, want) {
				t.Errorf("G%d, pins %v: combined %+v, want training %v", grade, declared, v.Combined, want)
			}
			if v.SetupTrain["C"] != 5 {
				t.Fatal("missing training for pin owner", v.SetupTrain)
			}
			var setup, rebuild int
			if grade == 4 {
				if declared != nil {
					setup = 4
				} else {
					rebuild = 4
				}
			}
			if v.SetupTrain["B"] != setup || v.Train["B"] != rebuild {
				t.Errorf("G%d, pins %v: setup %v, rebuild %v", grade, declared, v.SetupTrain, v.Train)
			}
		}
	}
}

func TestReferralDoesNotDisplaceTrainedWorkshop(t *testing.T) {
	c, err := loadCatalog("", "")
	if err != nil {
		t.Fatal(err)
	}
	p := plan{
		AssumeRanks: map[string]int{"Elvira Martuuk": 3, "Felicity Farseer": 5, "Lei Cheung": 5},
		KeepPins:    map[string]string{"Elvira Martuuk": "fsd:FSD_FastBoot", "Felicity Farseer": "fsd:FSD_FastBoot", "Lei Cheung": "sg:ShieldGenerator_Kinetic"},
		Goals:       []request{{goal: goal{"sg:ShieldGenerator_Reinforced", 5}}, {goal: goal{"fsd:FSD_LongRange", 4}}},
	}
	r, err := p.prepare(c, nil)
	if err != nil {
		t.Fatal(err)
	}
	v := r.Build.PreparedFull.Combined
	// Elvira supplies the referral. Mel's G5 access already covers the G4 FSD.
	if v == nil || !reflect.DeepEqual(v.Train, map[string]int{"Mel Brandon": 5}) || len(v.OnSite) != 1 || v.OnSite[0].Engineer != "Mel Brandon" {
		t.Fatalf("unexpected combined plan %+v", v)
	}
}
