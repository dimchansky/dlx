package main

import (
	"math"
	"strings"
)

// Setup is a separate, optional trip to install the chosen pins. Workshops
// and ByShip measure the remaining work with those pins already available.
type visitPlan struct {
	workshopPlan
	Setup           []string
	SetupTrain      map[string]int `json:",omitempty"`
	Combined        *workshopPlan  `json:",omitempty"`
	Locations       map[string]string
	Remote, Blocked []action
	ByShip          map[string][]string
}

type workshopPlan struct {
	Workshops, Unlock, Referrals []string
	Train                        map[string]int
	OnSite                       []action
}

type action struct {
	Ship, Slot, Key, Engineer string
	Grade                     int    `json:",omitempty"`
	Effect                    string `json:",omitempty"`
}

// Among equally small sets prefer fewer new unlocks, then workshops
// closer to Sol. Distance here is only a tie-breaker, never a route.
func (p planner) preferVisits(a, b []string) bool {
	if len(a) != len(b) {
		return len(a) < len(b)
	}
	cost := func(names []string) (int, float64) {
		var locked int
		var distance float64
		for _, name := range names {
			if p.ranks[name] == 0 {
				locked++
			}
			if d := p.catalog.shops[name].SolLy; d != nil {
				distance += *d
			} else {
				distance = math.Inf(1)
			}
		}
		return locked, distance
	}
	al, ad := cost(a)
	bl, bd := cost(b)
	if al != bl {
		return al < bl
	}
	if ad != bd {
		return ad < bd
	}
	return betterCover(a, b)
}

func (p planner) remoteProvider(g goal) string {
	// An eligible protected copy takes precedence over a replaceable one.
	for _, name := range p.options(g, false) {
		if p.pins[name] == g.Key {
			return name
		}
	}
	return ""
}

// An effect needs a workshop that handles this module type, even if it
// cannot supply the requested grade of the blueprint.
func (p planner) effectProviders(key string, future bool) []string {
	group, _, _ := strings.Cut(key, ":")
	providers := map[string]bool{}
	for other, levels := range p.catalog.offers {
		if other != key && !strings.HasPrefix(other, group+":") {
			continue
		}
		for grade := range levels {
			for _, name := range p.providers(other, grade, future) {
				providers[name] = true
			}
		}
	}
	var names []string
	for _, name := range p.catalog.names {
		if providers[name] {
			names = append(names, name)
		}
	}
	return names
}

// A declared pin may eliminate a blueprint job. It never eliminates an
// effect. If a desired pin has to be set or trained first, visiting its
// owner already buys the same blueprint on site.
func (p planner) visits(work []workItem, future bool, setup []string) visitPlan {
	v := visitPlan{Locations: map[string]string{}, Setup: setup, ByShip: map[string][]string{}}
	var jobs [][]string
	var actions []action
	effects := map[string][]string{}
	perShip := map[string][][]string{}
	add := func(a action, options []string) {
		actions = append(actions, a)
		jobs = append(jobs, options)
		perShip[a.Ship] = append(perShip[a.Ship], options)
	}
	for _, item := range work {
		if _, ok := perShip[item.ship]; !ok {
			perShip[item.ship] = nil
		}
		a := action{Ship: item.ship, Slot: item.slot, Key: item.Key, Grade: item.Grade}
		if !future {
			now := p.limit(item.goal).Achievable
			if now == 0 {
				a.Effect = item.effect
				v.Blocked = append(v.Blocked, a)
				continue
			}
			a.Grade = now
		}
		if e := p.remoteProvider(goal{a.Key, a.Grade}); e != "" {
			a.Engineer = e
			v.Remote = append(v.Remote, a)
		} else {
			add(a, p.providers(a.Key, a.Grade, future))
		}
		if item.effect != "" {
			a.Engineer = ""
			a.Effect = item.effect
			a.Grade = 0
			if effects[item.Key] == nil {
				effects[item.Key] = p.effectProviders(item.Key, future)
			}
			add(a, effects[item.Key])
		}
	}
	var edges map[string]string
	if future {
		edges = p.referrals(true)
	}
	for ship, rows := range perShip {
		v.ByShip[ship] = chooseCover(rows, edges, p.preferVisits)
	}
	allocate := func(rows [][]string) workshopPlan {
		names := chooseCover(rows, edges, p.preferVisits)
		for _, e := range names {
			v.Locations[e] = p.catalog.shops[e].location()
		}
		return p.assign(names, jobs, actions)
	}
	v.workshopPlan = allocate(jobs)
	if len(setup) > 0 {
		// Optimizing the two phases independently can miss a workshop
		// already on the setup trip. Force those stops and solve again.
		all := jobs
		for _, e := range setup {
			all = append(all, []string{e})
		}
		combined := allocate(all)
		v.Combined = &combined
	}
	return v
}

func (p planner) assign(names []string, jobs [][]string, actions []action) workshopPlan {
	var goals []goal
	for _, a := range actions {
		if a.Grade > 0 {
			goals = append(goals, goal{a.Key, a.Grade})
		}
	}
	v := workshopPlan{Workshops: names, Train: p.training(goals, names), OnSite: append([]action(nil), actions...)}
	v.Unlock = p.prerequisites(names)
	v.Referrals = p.referralStops(v.Unlock)
	for i, options := range jobs {
		a := &v.OnSite[i]
		// Prefer a workshop already doing this module's blueprint. A
		// separate effect job follows its blueprint in the on-site list.
		if a.Effect != "" && i > 0 {
			prev := v.OnSite[i-1]
			if prev.Ship == a.Ship && prev.Slot == a.Slot && prev.Key == a.Key && contains(options, prev.Engineer) {
				a.Engineer = prev.Engineer
				continue
			}
		}
		for _, e := range v.Workshops {
			if !contains(options, e) {
				continue
			}
			if a.Grade <= 1 || p.ranks[e] >= a.Grade || v.Train[e] >= a.Grade {
				a.Engineer = e
				break
			}
		}
	}
	return v
}

// Simulate only the selected pin changes and the access they require.
// Unused slots retain any declared pins. The original state is immutable.
func (p planner) prepared(work []workItem, goals []goal, desired result, future bool) visitPlan {
	active := map[string]string{}
	for e, key := range p.pins {
		active[e] = key
	}
	after := p
	after.ranks = map[string]int{}
	for e, rank := range p.ranks {
		after.ranks[e] = rank
	}
	setup := map[string]bool{}
	for _, g := range goals {
		e := desired.ByKey[g.Key]
		if e == "" {
			continue
		}
		if p.pins[e] != g.Key || p.ranks[e] < g.Grade {
			setup[e] = true
		}
		active[e] = g.Key
		if after.ranks[e] < g.Grade {
			after.ranks[e] = g.Grade
		}
	}
	for _, e := range desired.Unlock {
		setup[e] = true
		if after.ranks[e] == 0 {
			after.ranks[e] = 1
		}
	}
	after.pins = active
	// Earning referrals and reaching G4 are separate events. Avoid
	// counting the same referral stop again during the later rebuild.
	parents := p.referralStops(desired.Unlock)
	if len(parents) > 0 {
		after.status = map[string]string{}
		for e, status := range p.status {
			after.status[e] = status
		}
		for child, parent := range p.referrals(true) {
			if contains(parents, parent) {
				after.status[child] = "Known"
			}
		}
	}
	for _, e := range parents {
		setup[e] = true
		// If we need a retained pin, finish its rank while visiting.
		// Otherwise let the on-site solver use an already trained supplier.
		for _, item := range work {
			if active[e] == item.Key && item.Grade > after.ranks[e] &&
				contains(p.catalog.offers[item.Key][item.Grade], e) && after.remoteProvider(item.goal) == "" {
				after.ranks[e] = item.Grade
			}
		}
	}
	v := after.visits(work, future, sortedNames(setup))
	if c := v.Combined; c != nil {
		// Combined starts at the original ranks, unlike the separate rebuild.
		c.Unlock = p.prerequisites(c.Workshops)
		c.Referrals = p.referralStops(c.Unlock)
		v.SetupTrain = map[string]int{}
		for e := range setup {
			grade := after.ranks[e]
			if p.needsTraining(e, grade) {
				v.SetupTrain[e] = grade
				if grade > c.Train[e] {
					c.Train[e] = grade
				}
			}
		}
	}
	return v
}
