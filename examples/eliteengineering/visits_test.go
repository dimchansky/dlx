package main

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestRebuildExamples(t *testing.T) {
	type counts struct{ setup, work, combined, remote, independent int }
	for _, tc := range []struct {
		name                              string
		args                              []string
		modules, effects, atGoal, unlocks int
		want                              [4]counts
	}{
		{"fleet", []string{"-journal", "testdata/fleet.jsonl"}, 155, 95, 38, 0, [4]counts{
			{0, 14, 14, 0, 86}, {0, 5, 5, 0, 37}, {17, 12, 17, 103, 49}, {21, 5, 21, 125, 32},
		}},
		{"caspian", []string{"-journal", "testdata/fleet.jsonl", "-target", "testdata/caspian.slef.json"}, 8, 4, 6, 2, [4]counts{
			{0, 5, 5, 0, 5}, {0, 4, 4, 0, 4}, {6, 3, 7, 6, 3}, {8, 2, 8, 8, 2},
		}},
		{"fleet pins on Caspian", []string{"testdata/caspian-fleet-pins.json"}, 8, 4, 6, 2, [4]counts{
			{0, 3, 3, 5, 3}, {0, 3, 3, 4, 3}, {2, 3, 3, 7, 3}, {4, 2, 4, 8, 2},
		}},
		{"fleet and Caspian", []string{"-journal", "testdata/fleet.jsonl", "-target", "testdata/caspian.slef.json", "-fleet"}, 163, 99, 38, 2, [4]counts{
			{0, 14, 14, 0, 91}, {0, 5, 5, 0, 41}, {18, 12, 18, 102, 53}, {22, 5, 22, 126, 34},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := invoke(t, "", tc.args...).Build
			if b.Modules != tc.modules || b.Effects != tc.effects || b.AtGoal != tc.atGoal || len(b.Access.Unlock) != tc.unlocks {
				t.Fatalf("modules %d, effects %d, at goal %d, unlock %v", b.Modules, b.Effects, b.AtGoal, b.Access.Unlock)
			}
			for i, p := range []visitPlan{b.Now, b.Full, b.PreparedNow, b.PreparedFull} {
				got := counts{len(p.Setup), len(p.Workshops), len(p.Workshops), len(p.Remote), 0}
				for _, names := range p.ByShip {
					got.independent += len(names)
				}
				if p.Combined != nil {
					got.combined = len(p.Combined.Workshops)
					if len(p.Combined.OnSite) != len(p.OnSite) || i == 3 && (len(p.Combined.Unlock) < tc.unlocks || len(p.Combined.Train) < tc.unlocks) {
						t.Fatalf("case %d lost work or training in the combined plan", i)
					}
					for _, e := range p.Setup {
						if !contains(p.Combined.Workshops, e) {
							t.Fatalf("combined plan lost %s", e)
						}
					}
				}
				if got != tc.want[i] {
					t.Fatalf("case %d got %+v want %+v", i, got, tc.want[i])
				}
				if len(p.Blocked) > 0 || len(p.OnSite)+len(p.Remote) != b.Modules+b.Effects {
					t.Fatal("missing actions")
				}
				effects := 0
				for _, a := range p.OnSite {
					if !contains(p.Workshops, a.Engineer) {
						t.Fatal(a)
					}
					if a.Effect != "" {
						effects++
					}
				}
				if effects != b.Effects {
					t.Fatalf("lost effects: %d", effects)
				}
			}
		})
	}
}

func TestCaspianFleetPinsMatchRecommendations(t *testing.T) {
	r := invoke(t, "", "-journal", "testdata/fleet.jsonl")
	p, err := loadPlan("testdata/caspian-fleet-pins.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.CurrentPins) != len(r.Current.ByKey) {
		t.Fatal("pin count changed")
	}
	for key, e := range r.Current.ByKey {
		if p.CurrentPins[e] != key {
			t.Fatalf("expected %s at %s", key, e)
		}
	}
	b := invoke(t, "", "testdata/caspian-fleet-pins.json").Build
	if !reflect.DeepEqual(b.Full.Workshops, []string{"Etienne Dorn", "Marsha Hicks", "Professor Palin"}) ||
		!reflect.DeepEqual(b.Access.Train, map[string]int{"Etienne Dorn": 5, "Marsha Hicks": 5}) {
		t.Fatal(b.Full.Workshops, b.Access)
	}
}

func TestDeclaredPinGradesAndEffects(t *testing.T) {
	c, err := loadCatalog("", "")
	if err != nil {
		t.Fatal(err)
	}
	const key = "fsd:FSD_LongRange"
	const pin = "Elvira Martuuk"
	p := plan{
		AssumeRanks: map[string]int{pin: 3, "Professor Palin": 1},
		CurrentPins: map[string]string{pin: key},
		Goals:       []request{{goal{key, 3}, "Mass Manager"}, {goal{key, 5}, ""}},
	}
	r, err := p.prepare(c, nil)
	if err != nil {
		t.Fatal(err)
	}
	b := r.Build
	// Both slots can reach G3 remotely. The single effect may go to
	// a different workshop with only G1 access to the module family.
	if b.AtGoal != 0 || len(b.Now.Remote) != 2 || len(b.Now.OnSite) != 1 ||
		b.Now.OnSite[0].Engineer != "Professor Palin" || b.Now.OnSite[0].Effect != "Mass Manager" {
		t.Fatal(b.Now)
	}
	// G5 needs training in person. The first slot still wants only G3.
	if len(b.Full.Remote) != 1 || b.Full.Remote[0].Grade != 3 || len(b.Full.Workshops) != 1 ||
		b.Full.Train[pin] != 5 || len(b.Access.Unlock) != 0 {
		t.Fatal(b.Full)
	}
	if len(b.PreparedFull.Setup) != 1 || len(b.PreparedFull.Remote) != 2 ||
		b.PreparedFull.Remote[0].Grade != 3 || b.PreparedFull.Remote[1].Grade != 5 ||
		b.PreparedFull.Combined.OnSite[0].Engineer != pin {
		t.Fatal(b.PreparedFull)
	}
	p.Grades = map[string]int{key: 2}
	r, err = p.prepare(c, nil)
	if err != nil || len(r.Build.Now.Remote) != 2 || r.Build.Now.Remote[1].Grade != 2 {
		t.Fatal(err, r.Build.Now)
	}
}

func TestInvalidPinsAndUnavailableEffects(t *testing.T) {
	c, err := loadCatalog("", "")
	if err != nil {
		t.Fatal(err)
	}
	const e = "Felicity Farseer"
	const key = "fsd:FSD_LongRange"
	p := plan{AssumeRanks: map[string]int{e: 0}, Goals: []request{{goal{key, 5}, "Mass Manager"}}}
	r, err := p.prepare(c, nil)
	if err != nil || len(r.Build.Now.Workshops) != 0 || len(r.Build.Now.Blocked) != 1 ||
		r.Build.Now.Blocked[0].Effect == "" || len(r.Build.Full.OnSite) != 2 {
		t.Fatal(err, r.Build.Now)
	}
	p.CurrentPins = map[string]string{e: key}
	if _, err := p.prepare(c, nil); err == nil {
		t.Fatal("accepted a pin at a locked workshop")
	}
	p.AssumeRanks[e] = 5
	p.KeepPins = map[string]string{e: "t:Engine_Tuned"}
	if _, err := p.prepare(c, nil); err == nil {
		t.Fatal("accepted conflicting pins")
	}
	p.KeepPins[e] = key
	r, err = p.prepare(c, nil)
	if err != nil || len(r.Build.PreparedNow.Setup) != 0 || len(r.Build.Now.Remote) != 1 {
		t.Fatal(err, r.Build)
	}
}

func TestVisitReferralsAndTieBreaks(t *testing.T) {
	p := planner{catalog: testCatalog(), ranks: map[string]int{"A": 3}}
	items := []workItem{{goal: goal{"one", 5}}, {goal: goal{"two", 5}}}
	v := p.visits(items, true, nil)
	if !reflect.DeepEqual(v.Workshops, []string{"A", "B", "C", "D"}) || !reflect.DeepEqual(v.Unlock, []string{"B", "C", "D"}) {
		t.Fatal(v)
	}
	p.status = map[string]string{"B": "Known"}
	if len(p.visits(items, true, nil).Workshops) != 3 {
		t.Fatal("counted an existing referral")
	}
	p.ranks = map[string]int{"C": 5}
	// Partial catalog with no distances. An open workshop wins the tie.
	if p.preferVisits([]string{"A"}, []string{"C"}) {
		t.Fatal("unnecessary unlock")
	}
}

func TestReportViews(t *testing.T) {
	for view, want := range map[string]string{
		"summary": "Combined", "visits": "special_fsd_heavy", "pins": "Current access",
		"grades": "ceiling G4", "unlocks": "25 Occupied Escape Pods", "all": "Combined workshops",
	} {
		var out, diag bytes.Buffer
		if run([]string{"-view", view, "testdata/caspian-fleet-pins.json"}, nil, &out, &diag) != 0 || !strings.Contains(out.String(), want) {
			t.Errorf("%s: expected %q, diagnostics %s", view, want, diag.String())
		}
	}
	var out, diag bytes.Buffer
	if run([]string{"-view", "unknown"}, nil, &out, &diag) == 0 {
		t.Fatal("accepted unknown view")
	}
}

func TestReusePinsAtAssignmentLimit(t *testing.T) {
	p := planner{catalog: testCatalog(), ranks: map[string]int{"A": 5, "B": 5}, pins: map[string]string{"B": "one"}}
	got := p.solve([]goal{{"one", 3}}, false, 1, nil)
	if !got.Truncated || got.ByKey["one"] != "B" {
		t.Fatal(got)
	}
}

func TestTrainingAtSelectedWorkshops(t *testing.T) {
	p := planner{catalog: testCatalog(), ranks: map[string]int{"A": 1}}
	// G1 comes with unlocking, and one rank increase covers both requests.
	a := p.access([]goal{{"other", 1}})
	if len(a.Train) > 0 || !reflect.DeepEqual(a.Unlock, []string{"B"}) {
		t.Fatal(a)
	}
	p.catalog.offers["two"][3] = []string{"A", "D"}
	training := p.training([]goal{{"one", 3}, {"two", 3}}, []string{"A", "B"})
	if !reflect.DeepEqual(training, map[string]int{"A": 3}) {
		t.Fatal(training)
	}
}
