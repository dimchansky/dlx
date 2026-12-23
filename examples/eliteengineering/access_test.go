package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestGradeLimit(t *testing.T) {
	// A offers only G3. B can offer G4 after training. C goes up to G5.
	for _, tt := range []struct {
		ranks map[string]int
		want  gradeLimit
	}{
		{nil, gradeLimit{Key: "one", Requested: 5}},
		{map[string]int{"A": 5, "B": 2}, gradeLimit{"one", 5, 3, 3, []string{"A"}}},
		{map[string]int{"B": 4, "C": 3}, gradeLimit{"one", 5, 4, 4, []string{"B"}}},
		{map[string]int{"B": 4, "C": 5}, gradeLimit{"one", 3, 5, 3, []string{"B", "C"}}},
	} {
		p := planner{catalog: testCatalog(), ranks: tt.ranks}
		if got := p.limit(goal{"one", tt.want.Requested}); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("ranks %v: got %+v, want %+v", tt.ranks, got, tt.want)
		}
	}
}

func TestAccessWithReservedPin(t *testing.T) {
	p := planner{catalog: testCatalog(), ranks: map[string]int{"B": 1}, keep: map[string]string{"B": "other"}}
	goals := []goal{{"one", 4}, {"two", 3}}
	// Training B once handles both jobs without replacing the reserved pin.
	a := p.access(goals)
	if len(a.Unlock)+len(a.Referrals) != 0 || !reflect.DeepEqual(a.Train, map[string]int{"B": 4}) {
		t.Fatal(a)
	}
	p.ranks["B"] = 4
	for _, g := range goals {
		if p.limit(g).Achievable != g.Grade || len(p.options(g, false)) != 0 {
			t.Fatalf("expected in-person work only for %v", g)
		}
	}
	if a := p.access(goals); len(a.Unlock)+len(a.Train) != 0 {
		t.Fatal(a)
	}
}

func TestAccessSharesReferralChain(t *testing.T) {
	// The chain Root -> B branches to C and D. Root sorts last, but must
	// be unlocked first. Both referrals from B need one reputation stop.
	c := testCatalog()
	c.names = append(c.names, "Root")
	c.shops["Root"] = workshop{}
	c.shops["B"] = workshop{Requires: "Root"}
	p := planner{catalog: c}
	a := p.access([]goal{{"one", 5}, {"two", 5}})
	if !reflect.DeepEqual(a.Unlock, []string{"Root", "B", "C", "D"}) ||
		!reflect.DeepEqual(a.Referrals, []string{"Root", "B"}) ||
		!reflect.DeepEqual(a.Train, map[string]int{"C": 5, "D": 5}) {
		t.Fatal(a)
	}
}

func TestReferralsFromOpenParent(t *testing.T) {
	for _, rank := range []int{3, 4, 5} {
		p := planner{catalog: testCatalog(), ranks: map[string]int{"B": rank}}
		if len(p.referrals(false)) != 0 {
			t.Errorf("rank %d: open parent counted as an unlock", rank)
		}
		stops := p.referrals(true)
		if rank == 3 && !reflect.DeepEqual(stops, map[string]string{"C": "B", "D": "B"}) ||
			rank >= 4 && len(stops) != 0 {
			t.Errorf("rank %d: unexpected reputation stops %v", rank, stops)
		}
		for _, step := range p.steps([]string{"C", "D"}) {
			if !strings.Contains(step, "via B") || strings.Contains(step, "build reputation") != (rank < 4) {
				t.Errorf("rank %d: inconsistent referral advice %q", rank, step)
			}
		}
	}
}

func TestAccessAfterReferral(t *testing.T) {
	c := testCatalog()
	c.shops["B"] = workshop{Requires: "A", Access: "Reach rank and donate", Donation: "Donate only"}
	for _, tt := range []struct{ progress, instruction string }{
		{"Known", "Reach rank and donate"},
		{"Invited", "Donate only"},
	} {
		p := planner{catalog: c, status: map[string]string{"B": tt.progress}}
		a := p.access([]goal{{"one", 5}})
		if !reflect.DeepEqual(a.Unlock, []string{"B", "C"}) || !reflect.DeepEqual(a.Referrals, []string{"B"}) ||
			len(a.Steps) != 2 || !strings.Contains(a.Steps[0], tt.instruction) || !strings.Contains(a.Steps[1], "via B") {
			t.Errorf("%s: %+v", tt.progress, a)
		}
	}
}
