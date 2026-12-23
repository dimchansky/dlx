package main

import (
	"reflect"
	"strings"
	"testing"
)

func testCatalog() catalog {
	return catalog{
		names: []string{"A", "B", "C", "D"},
		shops: map[string]workshop{"A": {}, "B": {Requires: "A"}, "C": {Requires: "B"}, "D": {Requires: "B"}},
		offers: map[string]map[int][]string{
			"one":   {3: {"A", "B", "C"}, 4: {"B", "C"}, 5: {"C"}},
			"two":   {3: {"A", "B", "D"}, 4: {"B", "D"}, 5: {"D"}},
			"other": {1: {"B"}},
		},
	}
}

func TestGradesAndSlotConflict(t *testing.T) {
	c := testCatalog()
	for _, tc := range []struct {
		a, b, rank, count int
		keep              bool
	}{
		{5, 5, 5, 0, false},
		{4, 4, 5, 1, false},
		{3, 4, 5, 2, false},
		{4, 3, 5, 2, false},
		{4, 4, 3, 0, false},
		{3, 4, 5, 1, true},
	} {
		locked := map[string]string{}
		if tc.keep {
			locked["B"] = "other"
		}
		goals := []goal{{"one", tc.a}, {"two", tc.b}}
		p := planner{catalog: c, ranks: map[string]int{"A": 5, "B": tc.rank}, keep: locked}
		s := p.solve(goals, false, 100, nil)
		if len(s.Pins) != tc.count || len(s.Missing) != 2-tc.count {
			t.Fatalf("%+v => %+v", tc, s)
		}
	}
}

func TestSharedPrerequisites(t *testing.T) {
	p := planner{catalog: testCatalog()}
	s := p.solve([]goal{{"one", 5}, {"two", 5}}, true, 100, nil)
	if !reflect.DeepEqual(s.Unlock, []string{"A", "B", "C", "D"}) {
		t.Fatal(s)
	}
}

func TestRankSharedUnlocks(t *testing.T) {
	// A and B have different referrals. B and C both need Y. Although
	// the cover using A is visited first, using B saves an unlock.
	c := catalog{
		names:  []string{"A", "B", "C", "X", "Y"},
		shops:  map[string]workshop{"A": {Requires: "X"}, "B": {Requires: "Y"}, "C": {Requires: "Y"}, "X": {}, "Y": {}},
		offers: map[string]map[int][]string{"one": {5: {"A", "B"}}, "two": {5: {"C"}}},
	}
	p := planner{catalog: c}
	s := p.solve([]goal{{"one", 5}, {"two", 5}}, true, 10, nil)
	if s.Alternatives != 2 || s.ByKey["one"] != "B" || !reflect.DeepEqual(s.Unlock, []string{"Y", "B", "C"}) {
		t.Fatal(s)
	}
}

func TestFutureKeepsFeasiblePlan(t *testing.T) {
	c := testCatalog()
	old := map[string]string{"one": "B"}
	for _, tc := range []struct {
		ranks map[string]int
		keep  map[string]string
		limit int
	}{
		{map[string]int{"B": 5}, nil, 1},
		{map[string]int{"A": 1, "B": 5}, map[string]string{"A": "one"}, 100},
	} {
		p := planner{catalog: c, ranks: tc.ranks, keep: tc.keep}
		s := p.solve([]goal{{"one", 3}}, true, tc.limit, old)
		if !reflect.DeepEqual(s.ByKey, old) || len(s.Train)+len(s.Unlock) != 0 || s.Truncated != (tc.limit == 1) {
			t.Errorf("limit %d, keep %v: %+v", tc.limit, tc.keep, s)
		}
	}
}

func TestPriorityAndLimit(t *testing.T) {
	p := planner{catalog: testCatalog(), ranks: map[string]int{"B": 5}}
	s := p.solve([]goal{{"two", 4}, {"one", 4}}, false, 1, nil)
	if len(s.Pins) != 1 || !strings.Contains(s.Pins[0], "two") || s.Truncated {
		t.Fatal(s)
	}
	s = p.solve([]goal{{"one", 3}}, true, 1, nil)
	if s.Alternatives != 1 || !s.Truncated {
		t.Fatal(s)
	}
}

func TestImport(t *testing.T) {
	c := testCatalog()
	c.groups = map[string]string{"x": "s"}
	c.keys = map[string]string{"s:sensor_lightweight": "s:Sensor_LightWeight"}
	c.offers["s:Sensor_LightWeight"] = map[int][]string{5: {"A"}}
	data := `{"Ship":"test","Modules":[{"Slot":"Radar","Item":"X","Engineering":{"BlueprintName":"Sensor_LightWeight","Level":5,"ExperimentalEffect":"example"}}]}`
	plain := `{"Ship":"test","Modules":[{"Slot":"Radar","Item":"X","Engineering":{"BlueprintName":"Sensor_LightWeight","Level":5}}]}`
	g := goal{"s:Sensor_LightWeight", 5}
	first := workItem{goal: g, ship: "1 · test", slot: "Radar", effect: "example"}
	second := workItem{goal: g, ship: "2 · test", slot: "Radar"}
	gs, work, err := c.importTarget([]byte(data))
	if err != nil || !reflect.DeepEqual(gs, []goal{g}) || !reflect.DeepEqual(work, []workItem{first}) {
		t.Fatal(gs, work, err)
	}
	gs, work, err = c.importTarget([]byte(`[{"data":` + data + `},{"data":` + plain + `}]`))
	if err != nil || !reflect.DeepEqual(gs, []goal{g, g}) || !reflect.DeepEqual(work, []workItem{first, second}) {
		t.Fatal(gs, work, err)
	}
	if _, _, err := c.importTarget([]byte(`{"other":true}`)); err == nil {
		t.Fatal("unexpected format accepted")
	}
}
