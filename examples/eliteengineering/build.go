package main

// A blueprint needs a single pin, but it can occur on many modules.
// Keep each module's own grade and effect until the work has been allocated.
type buildReport struct {
	Modules, Effects, AtGoal  int
	Grades                    []gradeLimit
	Access                    accessPlan
	Now, Full                 visitPlan
	PreparedNow, PreparedFull visitPlan
}

type gradeLimit struct {
	Key                            string
	Requested, Ceiling, Achievable int
	Providers                      []string
}

type accessPlan struct {
	Unlock, Steps, Referrals []string
	Train                    map[string]int
}

// providers ignores pin reservations. Visiting an engineer leaves their
// existing pin intact, even if the work uses a different blueprint.
func (p planner) providers(key string, grade int, future bool) []string {
	var names []string
	for _, e := range p.catalog.offers[key][grade] {
		if future || p.ranks[e] >= grade {
			names = append(names, e)
		}
	}
	return names
}

func (p planner) limit(g goal) gradeLimit {
	x := gradeLimit{Key: g.Key, Requested: g.Grade}
	for grade := 5; grade > 0; grade-- {
		if es := p.providers(g.Key, grade, false); len(es) > 0 {
			if x.Ceiling == 0 {
				x.Ceiling = grade
			}
			if grade <= g.Grade {
				x.Achievable = grade
				x.Providers = es
				break
			}
		}
	}
	return x
}

// A known engineer already has a referral. With only integer ranks, count
// a stop for an outstanding referral from an open parent below rank 4.
// Such a parent needs reputation, but does not need another unlock.
func (p planner) referrals(countOpen bool) map[string]string {
	edges := map[string]string{}
	for e, w := range p.catalog.shops {
		if w.Requires == "" || p.ranks[e] > 0 || p.status[e] == "Known" || p.status[e] == "Invited" {
			continue
		}
		if n := p.ranks[w.Requires]; n == 0 || countOpen && n < 4 {
			edges[e] = w.Requires
		}
	}
	return edges
}

// For access alone, an unlocked supplier can be trained without another
// unlock. Minimize new engineers across all requests, sharing ancestors.
// Within the selected unlock set, batch training for the remaining grades.
func (p planner) access(goals []goal) accessPlan {
	var needs [][]string
	for _, g := range goals {
		options := p.catalog.offers[g.Key][g.Grade]
		open := false
		for _, e := range options {
			if p.ranks[e] > 0 {
				open = true
				break
			}
		}
		if !open {
			needs = append(needs, options)
		}
	}
	selected := minimumClosedCover(needs, p.referrals(false))
	a := accessPlan{Unlock: p.prerequisites(selected)}
	a.Steps = p.steps(a.Unlock)
	a.Referrals = p.referralStops(a.Unlock)
	available := append([]string(nil), selected...)
	for name, rank := range p.ranks {
		if rank > 0 {
			available = append(available, name)
		}
	}
	a.Train = p.training(goals, available)
	return a
}

// Batch training at the fewest workshops within an already chosen set.
// Unlocking alone supplies G1.
func (p planner) training(goals []goal, available []string) map[string]int {
	var training [][]string
	var pending []goal
jobs:
	for _, g := range goals {
		if g.Grade <= 1 {
			continue
		}
		var options []string
		for _, e := range p.catalog.offers[g.Key][g.Grade] {
			if !contains(available, e) {
				continue
			}
			if p.ranks[e] >= g.Grade {
				continue jobs
			}
			options = append(options, e)
		}
		training = append(training, options)
		pending = append(pending, g)
	}
	names := minimumCover(training)
	train := map[string]int{}
	for i, g := range pending {
		for _, e := range names {
			if contains(training[i], e) {
				if g.Grade > train[e] {
					train[e] = g.Grade
				}
				break
			}
		}
	}
	return train
}

func (p planner) referralStops(unlock []string) []string {
	var stops []string
	edges := p.referrals(true)
	for _, e := range unlock {
		if parent := edges[e]; parent != "" && !contains(stops, parent) {
			stops = append(stops, parent)
		}
	}
	return stops
}

func (p planner) analyze(work []workItem, goals []goal, current, potential result) buildReport {
	b := buildReport{Modules: len(work), Access: p.access(goals)}
	for _, g := range goals {
		x := p.limit(g)
		b.Grades = append(b.Grades, x)
		if x.Achievable == g.Grade {
			b.AtGoal++
		}
	}
	for _, item := range work {
		if item.effect != "" {
			b.Effects++
		}
	}
	// The first two cases start from declared pins only. The other two
	// are conditional on actually preparing the suggested pin sets.
	b.Now = p.visits(work, false, nil)
	b.Full = p.visits(work, true, nil)
	b.PreparedNow = p.prepared(work, goals, current, false)
	b.PreparedFull = p.prepared(work, goals, potential, true)
	return b
}
