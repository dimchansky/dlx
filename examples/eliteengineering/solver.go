package main

import (
	"fmt"
	"sort"

	"github.com/dimchansky/dlx"
)

type result struct {
	CoveredFleetPairs int         `json:",omitempty"`
	TotalFleetPairs   int         `json:",omitempty"`
	CoveredByShip     map[int]int `json:",omitempty"`
	ByKey             map[string]string
	Pins              []string
	Missing           []string
	Unlock            []string
	Train             []string
	Alternatives      int
	Truncated         bool
}

type planner struct {
	catalog            catalog
	ranks              map[string]int
	status, keep, pins map[string]string
}

// An existing pin occupies the engineer's only slot, including when its
// blueprint is outside this fleet. A matching pin can satisfy a goal.
func (p planner) options(g goal, future bool) []string {
	var out, fixed []string
	for _, e := range p.catalog.offers[g.Key][g.Grade] {
		if key := p.keep[e]; key != "" && key != g.Key {
			continue
		}
		if !future && p.ranks[e] < g.Grade {
			continue
		}
		// A lower-rank pin stays reserved, but another engineer might
		// already provide the requested grade without further training.
		if p.keep[e] == g.Key && p.ranks[e] >= g.Grade {
			fixed = append(fixed, e)
		} else {
			out = append(out, e)
		}
	}
	if len(fixed) > 0 {
		return fixed
	}
	return out
}

// A row pairs a request with an engineer. The singleton row for each
// engineer allows its slot to remain unused. No singleton skips a request.
func covers(c catalog, opts [][]string, visit func([]string) bool) {
	m := dlx.NewMatrix(len(opts) + len(c.names))
	for i, es := range opts {
		for _, e := range es {
			m.AddRow(i, len(opts)+sort.SearchStrings(c.names, e))
		}
	}
	for i := range c.names {
		m.AddRow(len(opts) + i)
	}
	m.Solve(dlx.SolutionAccepterFunc(func(rows [][]int) bool {
		chosen := make([]string, len(opts))
		for _, r := range rows {
			if len(r) == 2 {
				chosen[r[0]] = c.names[r[1]-len(opts)]
			}
		}
		return visit(chosen)
	}))
}

// Starting with a matching of the accepted goals, a new goal is feasible
// exactly when it can reach a free slot via an alternating path. This
// filters infeasible requests before constructing a DLX matrix. Matchable
// subsets form a transversal matroid: greedy admission maximizes cardinality,
// breaking ties in input order.
func admit(opts [][]string, owner map[string]int, i int, seen map[string]bool) bool {
	for _, e := range opts[i] {
		if seen[e] {
			continue
		}
		seen[e] = true
		previous, busy := owner[e]
		if !busy || admit(opts, owner, previous, seen) {
			owner[e] = i
			return true
		}
	}
	return false
}

// Ancestors shared by several candidates count only once. The result is a
// referral order, not a flight itinerary or a claim that donations are paid.
func (p planner) prerequisites(chosen []string) []string {
	var order []string
	seen := map[string]bool{}
	var add func(string)
	add = func(e string) {
		if e == "" || seen[e] || p.ranks[e] > 0 {
			return
		}
		seen[e] = true
		// A referral already recorded in the journal needs no repeat.
		if p.status[e] != "Invited" && p.status[e] != "Known" {
			add(p.catalog.shops[e].Requires)
		}
		order = append(order, e)
	}
	for _, e := range chosen {
		add(e)
	}
	return order
}

func (p planner) explain(g goal, future bool, eligible []string) string {
	if len(eligible) > 0 {
		return fmt.Sprintf("eligible pin slots already needed by earlier goals %v", eligible)
	}
	reason := "all eligible pins are protected"
	if !future {
		if es := p.options(g, true); len(es) > 0 {
			reason = fmt.Sprintf("need G%d access at %v", g.Grade, es)
		}
		for level := g.Grade - 1; level > 0; level-- {
			if es := p.options(goal{g.Key, level}, false); len(es) > 0 {
				return fmt.Sprintf("%s. Best individual alternative now: G%d at %v", reason, level, es)
			}
		}
	}
	return reason
}

// Unlocking an engineer already supplies G1.
func (p planner) needsTraining(e string, grade int) bool {
	return grade > 1 && p.ranks[e] < grade
}

func (p planner) solve(goals []goal, future bool, limit int, previous map[string]string) result {
	var selected []goal
	var opts [][]string
	var res result
	owner := map[string]int{}
	for _, g := range goals {
		es := p.options(g, future)
		candidate := append(opts, es)
		if !admit(candidate, owner, len(opts), map[string]bool{}) {
			why := p.explain(g, future, es)
			res.Missing = append(res.Missing, fmt.Sprintf("%s G%d — %s", g.Key, g.Grade, why))
			continue
		}
		selected = append(selected, g)
		opts = candidate
	}
	var best []string
	// Keep a usable recommendation even when DLX hits the limit first.
	// With no such recommendation, try the installed pins in either mode.
	if len(previous) == len(selected) {
		for i, g := range selected {
			e := previous[g.Key]
			if !contains(opts[i], e) || p.ranks[e] < g.Grade {
				best = nil
				break
			}
			best = append(best, e)
		}
	}
	if best == nil && len(p.pins) > 0 {
		for _, g := range selected {
			e := p.remoteProvider(g)
			if e == "" {
				best = nil
				break
			}
			best = append(best, e)
		}
	}
	score := func(names []string) (trains, changes, reused int) {
		for i, e := range names {
			g := selected[i]
			if p.needsTraining(e, g.Grade) {
				trains++
			}
			if old := previous[g.Key]; old != "" && old != e {
				changes++
			}
			if p.pins[e] == g.Key {
				reused++
			}
		}
		return trains, changes, reused
	}
	bestTrains, bestChanges, bestReused := score(best)
	covers(p.catalog, opts, func(chosen []string) bool {
		if res.Alternatives >= limit {
			res.Truncated = true
			return true
		}
		res.Alternatives++
		unlock := p.prerequisites(chosen)
		trains, changes, reused := score(chosen)
		sameCost := len(unlock) == len(res.Unlock) && trains == bestTrains && changes == bestChanges
		if best == nil || len(unlock) < len(res.Unlock) ||
			len(unlock) == len(res.Unlock) && (trains < bestTrains || trains == bestTrains && changes < bestChanges) ||
			sameCost && reused > bestReused {
			best = chosen
			res.Unlock = unlock
			bestTrains = trains
			bestChanges = changes
			bestReused = reused
		}
		return false
	})
	res.ByKey = map[string]string{}
	for i, e := range best {
		res.ByKey[selected[i].Key] = e
		g := selected[i]
		marker := ""
		if p.keep[e] == g.Key {
			marker = " (keep)"
		}
		if where := p.catalog.shops[e].location(); where != "" {
			marker += " · " + where
		}
		res.Pins = append(res.Pins, fmt.Sprintf("%s G%d → %s%s", g.Key, g.Grade, e, marker))
		if p.needsTraining(e, g.Grade) {
			res.Train = append(res.Train, fmt.Sprintf("%s → G%d", e, g.Grade))
		}
	}
	return res
}
