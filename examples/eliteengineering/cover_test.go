package main

import (
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

func TestMinimumCover(t *testing.T) {
	for _, tt := range []struct {
		name string
		jobs [][]string
		want []string
	}{
		{"no jobs", nil, []string{}},
		{"impossible", [][]string{{"A"}, {}}, nil},
		{"one visit", [][]string{{"A", "B"}, {"B", "C"}, {"B", "B"}, {"B"}}, []string{"B"}},
		{"overlap required", [][]string{{"B"}, {"A"}, {"A", "B"}}, []string{"A", "B"}},
		{"tie", [][]string{{"A", "B"}, {"B", "C"}, {"C", "A"}}, []string{"A", "B"}},
		{"blocks", [][]string{{"C", "B"}, {"A", "D"}, {"D", "A"}}, []string{"A", "B"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := minimumCover(tt.jobs); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestMinimumClosedCover(t *testing.T) {
	// B and C share a two-step referral chain. Y also handles a job.
	requires := map[string]string{"A": "X", "B": "Y", "C": "Y", "Y": "Z"}
	got := minimumClosedCover([][]string{{"B", "A"}, {"C"}, {"D", "Y"}}, requires)
	if want := []string{"B", "C", "Y", "Z"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestMinimumCoverLargeCatalog(t *testing.T) {
	var jobs [][]string
	var want []string
	for i := 0; i < 80; i++ {
		name := fmt.Sprintf("engineer%02d", i)
		jobs = append(jobs, []string{name})
		want = append(want, name)
	}
	if got := minimumCover(jobs); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestMinimumCoverAgainstEnumeration(t *testing.T) {
	names := []string{"A", "B", "C", "D", "E", "F", "G"}
	rng := rand.New(rand.NewSource(42))
	for trial := 0; trial < 500; trial++ {
		jobs := make([][]string, rng.Intn(10))
		for i := range jobs {
			for _, name := range names {
				if rng.Intn(3) == 0 {
					jobs[i] = append(jobs[i], name)
				}
			}
		}
		requires := map[string]string{}
		for i := 1; i < len(names); i++ {
			if rng.Intn(2) == 0 {
				requires[names[i]] = names[rng.Intn(i)]
			}
		}
		for _, deps := range []map[string]string{nil, requires} {
			want := enumerateVisits(names, jobs, deps)
			if got := minimumClosedCover(jobs, deps); !reflect.DeepEqual(got, want) {
				t.Fatalf("jobs %v, referrals %v: got %#v, want %#v", jobs, deps, got, want)
			}
		}
	}
}

// Independently check every subset, including all possible prerequisites.
func enumerateVisits(names []string, jobs [][]string, requires map[string]string) []string {
	var best []string
subsets:
	for mask := 0; mask < 1<<len(names); mask++ {
		have := map[string]bool{}
		chosen := []string{}
		for i, name := range names {
			if mask&(1<<i) != 0 {
				have[name] = true
				chosen = append(chosen, name)
			}
		}
		for name, parent := range requires {
			if have[name] && !have[parent] {
				continue subsets
			}
		}
		for _, row := range jobs {
			hit := false
			for _, name := range row {
				hit = hit || have[name]
			}
			if !hit {
				continue subsets
			}
		}
		if best == nil || len(chosen) < len(best) || len(chosen) == len(best) && strings.Join(chosen, "") < strings.Join(best, "") {
			best = chosen
		}
	}
	return best
}
