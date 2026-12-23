package main

import (
	"fmt"
	"sort"
	"strings"
)

func reportView(r report, view string) string {
	if view == "summary" {
		return formatReport(r)
	}
	var b strings.Builder
	if view == "all" {
		b.WriteString(formatReport(r))
	} else {
		switch {
		case r.CatalogOnly:
			fmt.Fprintln(&b, "Catalog only. Assumes full access to every workshop.")
		case r.Snapshot != "":
			fmt.Fprintln(&b, "Engineer progress at", r.Snapshot)
		default:
			fmt.Fprintln(&b, "Using ranks from the plan. Unlisted engineers are unavailable.")
		}
		for _, name := range sortedNames(r.Assumptions) {
			fmt.Fprintf(&b, "Assumption · %s — rank %d\n", name, r.Assumptions[name])
		}
		if f := r.Fleet; f != nil {
			for _, warning := range f.Warnings {
				fmt.Fprintln(&b, " !", warning)
			}
			for _, ship := range f.Ships {
				if ship.Warning != "" {
					fmt.Fprintf(&b, " ! Ship #%d · %s\n", ship.ShipID, ship.Warning)
				}
			}
		}
	}
	switch view {
	case "pins":
		fmt.Fprintln(&b, "Only protected pins are reserved. Other slots may be reassigned.")
		writePins(&b, r)
	case "grades":
		writeGrades(&b, r.Build)
	case "unlocks":
		writeUnlocks(&b, r.Build.Access)
		writePinAccess(&b, r)
	case "visits":
		writeBuildSummary(&b, r)
		writeVisits(&b, r)
	case "all":
		writeGrades(&b, r.Build)
		writeUnlocks(&b, r.Build.Access)
		writeVisits(&b, r)
	}
	return b.String()
}

func writePins(b *strings.Builder, r report) {
	if r.Fleet != nil {
		fmt.Fprintln(b, "Fleet coverage includes retained pins and checks each ship's own requested grades.")
	}
	show := func(title string, s result) {
		fmt.Fprintf(b, "\n%s · %d/%d · assignments for selected goals: %d\n", title, len(s.Pins), len(r.Goals), s.Alternatives)
		if r.Fleet != nil {
			covered, total := s.CoveredFleetPairs, s.TotalFleetPairs
			fmt.Fprintf(b, " Fleet ship/recipe pairs covered at requested grades: %d/%d\n", covered, total)
		}
		if s.Truncated {
			fmt.Fprintln(b, "Assignment limit reached. The request count is exact. Further assignments may improve the ranking.")
		}
		for _, p := range s.Pins {
			fmt.Fprintln(b, " +", p)
		}
		for _, p := range s.Missing {
			fmt.Fprintln(b, " –", p)
		}
	}
	if r.CatalogOnly {
		show("All workshops", r.Potential)
	} else {
		show("Current access", r.Current)
		show("After unlocks and training", r.Potential)
	}
}

type visitCase struct {
	label string
	plan  visitPlan
}

func visitCases(r report) []visitCase {
	x := r.Build
	if r.CatalogOnly {
		return []visitCase{{"Declared pins", x.Full}, {"Proposed pins", x.PreparedFull}}
	}
	return []visitCase{
		{"Declared pins · current ranks", x.Now},
		{"Declared pins · allow unlocks", x.Full},
		{"Proposed pins · current ranks", x.PreparedNow},
		{"Proposed pins · allow unlocks", x.PreparedFull},
	}
}

func writeBuildSummary(b *strings.Builder, r report) {
	x := r.Build
	if x.Modules == 0 {
		return
	}
	fmt.Fprintf(b, "\nRebuild from stock · modules %d · experimental effects %d\n", x.Modules, x.Effects)
	fmt.Fprintf(b, "Target grades available %d/%d · minimum unlocks for all targets %d\n", x.AtGoal, len(x.Grades), len(x.Access.Unlock))
	if x.AtGoal < len(x.Grades) {
		fmt.Fprintln(b, "Current ranks use lower grades where possible. See -view grades for gaps.")
	}
	fmt.Fprintf(b, "%-34s %6s %5s %9s %7s %8s\n", "Scenario", "Setup", "Work", "Combined", "Remote", "Blocked")
	for _, v := range visitCases(r) {
		p := v.plan
		n := len(p.Workshops)
		if p.Combined != nil {
			n = len(p.Combined.Workshops)
		}
		fmt.Fprintf(b, "%-34s %6d %5d %9d %7d %8d\n", v.label, len(p.Setup), len(p.Workshops), n, len(p.Remote), len(p.Blocked))
	}
	fmt.Fprintln(b, "Only currentPins and keepPins count as declared. Otherwise the rebuild starts with no pins.")
	fmt.Fprintln(b, "Setup counts pin preparation sites. Work counts workshops once pins are in place.")
	fmt.Fprintln(b, "Combined minimizes distinct workshops for both jobs together. The two sets can overlap.")
	fmt.Fprintln(b, "Remote counts blueprint jobs. Blocked slots have no available grade.")
}

func writeGrades(b *strings.Builder, x buildReport) {
	grade := func(n int) string {
		if n == 0 {
			return "—"
		}
		return fmt.Sprintf("G%d", n)
	}
	fmt.Fprintf(b, "\nWorkshop access · %d/%d blueprint targets available without changing ranks\n", x.AtGoal, len(x.Grades))
	fmt.Fprintln(b, "Best is capped at the requested grade. A dash means no access. Pin slots do not limit workshop use.")
	for _, g := range x.Grades {
		fmt.Fprintf(b, " %-40s target G%d · ceiling %-2s · best %-2s  %s\n", g.Key, g.Requested, grade(g.Ceiling), grade(g.Achievable), strings.Join(g.Providers, ", "))
	}
}

func sortedNames[T any](m map[string]T) []string {
	names := make([]string, 0, len(m))
	for name := range m {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func writeTraining(b *strings.Builder, referrals []string, train map[string]int) {
	if len(referrals) > 0 {
		fmt.Fprintln(b, " Build reputation for referrals at", strings.Join(referrals, ", "))
	}
	for _, name := range sortedNames(train) {
		fmt.Fprintf(b, " Train %s to G%d\n", name, train[name])
	}
}

func writeUnlocks(b *strings.Builder, a accessPlan) {
	fmt.Fprintf(b, "\nMinimum new unlocks for all requested grades · %d\n", len(a.Unlock))
	fmt.Fprintln(b, "This plan allows multiple blueprints per workshop. A remote pin plan may require other engineers.")
	for i, step := range a.Steps {
		fmt.Fprintf(b, " %d. %s\n", i+1, step)
	}
	writeTraining(b, a.Referrals, a.Train)
}

func writePinAccess(b *strings.Builder, r report) {
	fmt.Fprintf(b, "\nUnlocks for the proposed pin assignment · %d\n", len(r.Potential.Unlock))
	for _, step := range r.Steps {
		fmt.Fprintln(b, " •", step)
	}
	writeTraining(b, nil, r.Build.PreparedFull.SetupTrain)
}

func writeVisits(b *strings.Builder, r report) {
	if r.Build.Modules == 0 {
		return
	}
	fmt.Fprintln(b, "\nWorkshop plans to reproduce these fits. Existing modules need no repeat work.")
	fmt.Fprintln(b, "See -view pins for the proposed changes. Each ship can use several blueprints at one workshop.")
	fmt.Fprintln(b, "Apply each effect in person after starting its blueprint. Workshop lists do not specify flight order.")
	if len(r.Build.Now.ByShip) == 1 {
		for ship := range r.Build.Now.ByShip {
			fmt.Fprintln(b, "Ship or target ·", ship)
		}
	}
	for _, v := range visitCases(r) {
		p := v.plan
		fmt.Fprintln(b, "\n"+v.label)
		for _, name := range p.Setup {
			fmt.Fprintf(b, " Setup · %s · %s\n", name, p.Locations[name])
		}
		writeTraining(b, nil, p.SetupTrain)
		if c := p.Combined; c != nil {
			fmt.Fprintln(b, " Combined workshops ·", strings.Join(c.Workshops, ", "))
			if len(c.Unlock) > 0 {
				fmt.Fprintln(b, " Combined unlocks ·", strings.Join(c.Unlock, ", "))
			}
			writeTraining(b, c.Referrals, c.Train)
			if len(p.ByShip) == 1 {
				writeActions(b, " Combined", c.OnSite)
			}
			fmt.Fprintln(b, " Separate rebuild after pin setup")
		}
		if len(p.Unlock) > 0 {
			fmt.Fprintln(b, " Remaining unlocks ·", strings.Join(p.Unlock, ", "))
		}
		writeTraining(b, p.Referrals, p.Train)
		counts := map[string]int{}
		for _, a := range p.OnSite {
			counts[a.Engineer]++
		}
		for _, name := range p.Workshops {
			fmt.Fprintf(b, " Workshop · %s · %s · on-site actions %d\n", name, p.Locations[name], counts[name])
		}
		if len(p.ByShip) > 1 {
			fmt.Fprintln(b, " Independent workshop minima by ship for available work. See -json for slot assignments.")
			for _, ship := range sortedNames(p.ByShip) {
				names := p.ByShip[ship]
				fmt.Fprintf(b, "  %-26s %2d  %s\n", ship, len(names), strings.Join(names, ", "))
			}
			continue
		}
		writeActions(b, "Remote", p.Remote)
		writeActions(b, "On site", p.OnSite)
		writeActions(b, "Blocked", p.Blocked)
	}
}

func writeActions(b *strings.Builder, mode string, actions []action) {
	for _, a := range actions {
		task := "Effect · " + a.Effect
		if a.Grade > 0 {
			task = fmt.Sprintf("%s G%d", a.Key, a.Grade)
			if a.Effect != "" {
				task += " + " + a.Effect
			}
		}
		fmt.Fprintf(b, " %-8s %-19s %-25s %s\n", mode, a.Slot, a.Engineer, task)
	}
}
