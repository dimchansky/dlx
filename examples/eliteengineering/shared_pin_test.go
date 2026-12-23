package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestSharedAmmoCapacity(t *testing.T) {
	const target = `{"Ship":"test","Modules":[
 {"Slot":"TinyHardpoint1","Item":"hpt_heatsinklauncher","Engineering":{"BlueprintName":"Misc_HeatSinkCapacity","Level":1}},
 {"Slot":"TinyHardpoint2","Item":"hpt_causticsinklauncher","Engineering":{"BlueprintName":"Misc_HeatSinkCapacity","Level":1}}
 ]}`
	c, err := loadCatalog("", "")
	if err != nil {
		t.Fatal(err)
	}
	p := plan{Targets: []string{"-"}, AssumeRanks: map[string]int{"Ram Tah": 1}}
	r, err := p.prepare(c, strings.NewReader(target))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.Goals, []goal{{sinkCapacity, 1}}) || len(r.Current.Pins) != 1 || len(r.Build.Now.Workshops) != 1 || len(r.Build.PreparedNow.Workshops) != 0 || len(r.Build.PreparedNow.Remote) != 2 {
		t.Fatal("two modules should share one pin", r.Goals, r.Build.Now.Workshops)
	}
	// The old key is valid in plans, both as a pin and as an explicit request.
	p.CurrentPins = map[string]string{"Ram Tah": sinkCapacity}
	p.KeepPins = map[string]string{"Ram Tah": causticCapacity}
	p.Goals = []request{{goal: goal{causticCapacity, 1}}}
	p.Grades = map[string]int{causticCapacity: 1}
	r, err = p.prepare(c, strings.NewReader(target))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Goals) != 1 || r.Current.ByKey[sinkCapacity] != "Ram Tah" || len(r.Build.Now.Remote) != 3 || len(r.Build.Now.Workshops)+len(r.Build.PreparedNow.Setup) != 0 {
		t.Fatal("existing pin should require no visits", r.Build.Now)
	}
	p.Grades[sinkCapacity] = 2
	if _, err := p.prepare(c, strings.NewReader(target)); err == nil || !strings.Contains(err.Error(), "conflicting grade overrides") {
		t.Fatalf("expected conflicting overrides, got %v", err)
	}
}

func TestSharedPinFromOlderCatalog(t *testing.T) {
	const config = `{"symbols":{"hs":["hpt_heatsinklauncher"],"csl":["hpt_causticsinklauncher"]},
 "rules":[{"groups":["csl","hs"],"blueprints":["Misc_HeatSinkCapacity","Misc_LightWeight"],"maxGrade":{"Ram Tah":1}}]}`
	file := writeJournal(t, t.TempDir(), "catalog.json", config)
	c, err := loadCatalog(file, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.offers) != 3 || c.offers[causticCapacity] != nil || !reflect.DeepEqual(c.offers[sinkCapacity][1], []string{"Ram Tah"}) {
		t.Fatal(c.offers)
	}
}

func TestFleetAmmoCapacity(t *testing.T) {
	r := invoke(t, "", "-journal", "testdata/fleet.jsonl")
	var ships []int
	var modules int
	for _, u := range r.Fleet.Usage {
		if u.Key == sinkCapacity {
			ships = u.Ships
			modules = u.Modules
		}
	}
	v := r.Build.PreparedNow
	if modules != 9 || !reflect.DeepEqual(ships, []int{8, 26, 30, 33}) || r.Current.ByKey[sinkCapacity] != "Ram Tah" {
		t.Fatal("unexpected shared pin", modules, ships)
	}
	if sites := v.ByShip["#30 AXI TUZIK"]; len(sites) != 3 || contains(sites, "Ram Tah") {
		t.Fatal(sites)
	}
}
