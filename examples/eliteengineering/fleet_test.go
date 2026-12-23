package main

import (
	"strings"
	"testing"
)

func TestFleetReplay(t *testing.T) {
	dir := t.TempDir()
	writeJournal(t, dir, "Journal.9.log", `{"event":"Loadout","timestamp":"2024-01-01T10:00:00Z","ShipID":0,"Ship":"Sidewinder","Modules":[{"Slot":"Armour"}]}
{"event":"Loadout","timestamp":"2024-01-01T10:00:01Z","ShipID":1,"Ship":"Cutter","Modules":[{"Slot":"Armour"}]}
{"event":"Loadout","timestamp":"2024-01-01T10:00:02Z","ShipID":4,"Ship":"Krait","Modules":[{"Slot":"Armour"}]}
{"event":"Loadout","timestamp":"2024-01-01T10:00:03Z","ShipID":2,"Ship":"Asp","Modules":[{"Slot":"Armour"}]}
{"event":"StoredShips","timestamp":"2024-01-01T10:00:04Z","ShipsHere":[],"ShipsRemote":[]}
`)
	writeJournal(t, dir, "Journal.1.log", `{"event":"StoredShips","timestamp":"2024-01-01T10:00:05Z","ShipsHere":[{"ShipID":1,"ShipType":"cutter"},{"ShipID":4,"ShipType":"Krait"}],"ShipsRemote":[{"ShipID":0,"ShipType":"sidewinder"}]}
{"event":"ShipyardSwap","timestamp":"2024-01-01T10:00:06Z","ShipType":"cutter","ShipID":1,"StoreShipID":2,"StoreOldShip":"Asp"}
{"event":"Loadout","timestamp":"2024-01-01T10:00:07Z","ShipID":1,"Ship":"Cutter","Modules":[{"Slot":"X"},{"Slot":"Y"}]}
{"event":"ShipyardSell","timestamp":"2024-01-01T10:00:08Z","SellShipID":4}
{"event":"EngineerCraft","timestamp":"2024-01-01T10:00:09Z"}
{"event":"LoadGame","timestamp":"2024-01-01T10:00:10Z","ShipID":7,"Ship":"TestBuggy"}
{"event":"Loadout","timestamp":"2024-01-01T10:00:11Z","ShipID":8,"Ship":"adder_taxi","Modules":[{"Slot":"X"}]}
`)
	events, err := readEvents(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	f := rebuildFleet(events)
	if len(f.Ships) != 3 || f.Fitted != 3 || f.Ships[0].ShipID != 0 || f.Ships[2].ShipID != 2 || len(f.Ships[1].fit.Modules) != 2 || !strings.Contains(f.Ships[1].Warning, "EngineerCraft") {
		t.Fatalf("%+v", f)
	}
}

func TestFleetReuse(t *testing.T) {
	file := writeJournal(t, t.TempDir(), "Journal.1.log", `{"event":"Loadout","timestamp":"2024-01-01T10:00:00Z","ShipID":1,"Ship":"Cutter","Modules":[{"Slot":"Armour"}]}
{"event":"ShipyardNew","timestamp":"2024-01-01T10:00:01Z","ShipType":"Cutter","NewShipID":1}
{"event":"StoredShips","timestamp":"2024-01-01T10:00:02Z","ShipsHere":[],"ShipsRemote":[{"ShipID":2,"ShipType":"Asp"}]}
`)
	events, err := readEvents(file, true)
	if err != nil {
		t.Fatal(err)
	}
	f := rebuildFleet(events)
	if len(f.Ships) != 2 || f.Fitted != 0 || f.Ships[0].Warning == "" || f.Ships[1].Warning == "" {
		t.Fatal(f)
	}
}

func TestFleetDemand(t *testing.T) {
	file := writeJournal(t, t.TempDir(), "Journal.1.log", `{"event":"Loadout","timestamp":"2024-01-01T10:00:00Z","ShipID":1,"Ship":"Anaconda","Modules":[{"Item":"gun","Engineering":{"BlueprintName":"weapon_overcharged","Level":5}},{"Item":"gun","Engineering":{"BlueprintName":"weapon_overcharged","Level":5}},{"Item":"shield","Engineering":{"BlueprintName":"test","Level":3}},{"Item":"unknown","Engineering":{"BlueprintName":"unsupported","Level":5}},{"Item":"gun","Engineering":{"BlueprintName":"weapon_overcharged","Level":5,"EngineerID":399999}}]}
{"event":"Loadout","timestamp":"2024-01-01T10:00:01Z","ShipID":2,"Ship":"Asp","Modules":[{"Item":"shield2","Engineering":{"BlueprintName":"test","Level":4}}]}
`)
	events, err := readEvents(file, true)
	if err != nil {
		t.Fatal(err)
	}
	f := rebuildFleet(events)
	c := catalog{
		names:  []string{"A"},
		groups: map[string]string{"gun": "mc", "shield": "bsg", "shield2": "sg"},
		keys:   map[string]string{"mc:mc_overcharged": "gun", "sg:test": "shield"},
		offers: map[string]map[int][]string{"gun": {5: {"A"}}, "shield": {3: {"A"}, 4: {"A"}}},
	}
	if len(f.Warnings) != 1 || !strings.Contains(f.Warnings[0], "provisional") {
		t.Fatalf("missing warning for unverified roster: %+v", f)
	}
	goals := f.demand(c)
	if len(goals) != 2 || goals[0] != (goal{"shield", 4}) || len(f.Warnings) != 3 || f.Matched != 4 || len(f.Usage[1].Ships) != 1 || f.Usage[1].Modules != 2 {
		t.Fatal(f, goals)
	}
	p := planner{catalog: c, ranks: map[string]int{"A": 5}}
	s := p.solve(goals, false, 10, nil)
	f.score(&s, p.prepared(f.work, goals, s, false).Remote, nil)
	if s.CoveredFleetPairs != 2 || s.TotalFleetPairs != 3 || s.CoveredByShip[1] != 1 || s.CoveredByShip[2] != 1 || f.Ships[0].Recipes != 2 {
		t.Fatal(s)
	}
}

func TestFleetIncompleteRoster(t *testing.T) {
	file := writeJournal(t, t.TempDir(), "Journal.1.log", `{"event":"Loadout","timestamp":"2024-01-01T10:00:00Z","ShipID":1,"Ship":"Asp","Modules":[{"Slot":"Armour"}]}
{"event":"StoredShips","timestamp":"2024-01-01T10:00:01Z","ShipsHere":[],"ShipsRemote":[{"ShipID":2,"ShipType":"Python"}]}
{"event":"JoinACrew","timestamp":"2024-01-01T10:00:02Z"}
{"event":"Loadout","timestamp":"2024-01-01T10:00:03Z","ShipID":9,"Ship":"Cutter","Modules":[{"Slot":"Armour"}]}
{"event":"QuitACrew","timestamp":"2024-01-01T10:00:04Z"}
{"event":"StoredShips","timestamp":"2024-01-01T10:00:05Z","ShipsHere":[]}
`)
	events, err := readEvents(file, true)
	if err != nil {
		t.Fatal(err)
	}
	f := rebuildFleet(events)
	if f.InventoryUTC != "2024-01-01T10:00:01Z" || len(f.Warnings) != 1 || len(f.Ships) != 2 || f.Ships[0].ShipID != 1 || f.Ships[1].ShipID != 2 {
		t.Fatalf("incomplete roster discarded an owned ship or kept a crew ship: %+v", f)
	}
}
