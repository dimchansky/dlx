package main

import "sort"

// minimumCover finds the fewest workshops that can handle every job.
// One visit can handle many jobs and two visits may cover the same job.
// This is a minimum hitting set, so the exact-once pin matrix does not apply.
// Ties go to the lexicographically first sorted list. An empty row is
// impossible (nil), while zero jobs require zero visits (an empty list).
func minimumCover(choices [][]string) []string {
	return minimumClosedCover(choices, nil)
}

// minimumClosedCover also counts every prerequisite of a chosen workshop.
// The caller supplies the remaining referrals, omitting completed steps.
func minimumClosedCover(choices [][]string, requires map[string]string) []string {
	return chooseCover(choices, requires, betterCover)
}

func chooseCover(choices [][]string, requires map[string]string, better func([]string, []string) bool) []string {
	const (
		open = iota
		visit
		skip
	)
	// All jobs and referrals share one decision for each workshop.
	type option struct {
		name   string
		parent *option
		state  int
	}
	options := map[string]*option{}
	lookup := func(name string) *option {
		if options[name] == nil {
			options[name] = &option{name: name}
		}
		return options[name]
	}
	for name, parent := range requires {
		if parent != "" {
			lookup(name).parent = lookup(parent)
		}
	}
	jobs := make([][]*option, len(choices))
	for i, row := range choices {
		if len(row) == 0 {
			return nil
		}
		seen := map[string]bool{}
		for _, name := range row {
			if !seen[name] {
				jobs[i] = append(jobs[i], lookup(name))
				seen[name] = true
			}
		}
	}

	var chosen []*option
	var best []string
	var search func()
	search = func() {
		if best != nil && len(chosen) > len(best) {
			return
		}
		// Branch on the job with the fewest remaining options.
		var pivot *option
		fewest := len(options) + 1
	jobsLoop:
		for _, row := range jobs {
			free := 0
			var candidate *option
			for _, item := range row {
				switch item.state {
				case visit:
					continue jobsLoop
				case open:
					free++
					candidate = item
				}
			}
			if free == 0 {
				return
			}
			if free < fewest {
				pivot, fewest = candidate, free
			}
		}
		if pivot == nil {
			answer := make([]string, len(chosen))
			for i, item := range chosen {
				answer[i] = item.name
			}
			sort.Strings(answer)
			if best == nil || better(answer, best) {
				best = answer
			}
			return
		}
		if best != nil && len(chosen) >= len(best) {
			return // At least one more visit is required.
		}

		// Taking the pivot forces its referral chain. Stop at a shared
		// ancestor, and reject the branch if a previous decision forbids it.
		start := len(chosen)
		p := pivot
		for p != nil && p.state == open {
			p.state = visit
			chosen = append(chosen, p)
			p = p.parent
		}
		if p == nil || p.state == visit {
			search()
		}
		for _, item := range chosen[start:] {
			item.state = open
		}
		chosen = chosen[:start]
		if fewest > 1 {
			pivot.state = skip
			search()
			pivot.state = open
		}
	}
	search()
	return best
}

func betterCover(a, b []string) bool {
	if len(a) != len(b) {
		return len(a) < len(b)
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}
