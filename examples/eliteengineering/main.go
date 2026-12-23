// Command eliteengineering plans pinned ship blueprints from local files.
package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type plan struct {
	ShipID                      *int
	Fleet                       bool
	Schema                      string `json:"$schema"`
	Version                     int
	Catalog, Engineers, Journal string
	Targets                     []string
	Goals                       []goal
	KeepPins                    map[string]string
	Grades, AssumeRanks         map[string]int
}

type report struct {
	CatalogOnly                    bool         `json:",omitempty"`
	Fleet                          *fleetReport `json:",omitempty"`
	Snapshot                       string
	Engineers, Accessible, Recipes int
	Assumptions                    map[string]int
	Goals                          []goal
	Effects                        []string
	Current, Potential             result
	Steps                          []string
}

func loadPlan(file string) (plan, error) {
	var p plan
	raw, err := os.ReadFile(file)
	if err != nil {
		return p, err
	}
	return decodePlan(raw, filepath.Dir(file))
}

func decodePlan(raw []byte, dir string) (plan, error) {
	raw = stripBOM(raw)
	var p plan
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&p); err != nil {
		return p, err
	}
	if !json.Valid(raw) || p.Version != 1 {
		return p, fmt.Errorf("expected a single JSON plan with version 1")
	}
	resolve := func(path string) string {
		if path == "" || path == "-" || filepath.IsAbs(path) {
			return path
		}
		return filepath.Join(dir, path)
	}
	p.Catalog = resolve(p.Catalog)
	p.Engineers = resolve(p.Engineers)
	p.Journal = resolve(p.Journal)
	for i, path := range p.Targets {
		p.Targets[i] = resolve(path)
	}
	return p, nil
}

func (p plan) prepare(c catalog, in io.Reader) (report, error) {
	var r report
	r.Engineers = len(c.names)
	r.Recipes = len(c.offers)
	ranks := map[string]int{}
	status := map[string]string{}
	if p.ShipID != nil && (p.Fleet || *p.ShipID < 0) {
		return r, fmt.Errorf("use either fleet or a nonnegative shipID")
	}
	includeShips := p.Fleet || p.ShipID != nil
	if includeShips && p.Journal == "" {
		return r, fmt.Errorf("selecting ships requires a journal directory or file")
	}
	if p.Journal != "" {
		events, err := readEvents(p.Journal, includeShips)
		if err != nil {
			return r, err
		}
		if includeShips {
			r.Fleet = rebuildFleet(events)
			if p.ShipID != nil {
				if err := r.Fleet.selectShip(*p.ShipID); err != nil {
					return r, err
				}
			}
		}
		data, stamp, err := engineerProgress(events)
		if err != nil {
			return r, err
		}
		r.Snapshot = stamp
		for e, n := range data {
			ranks[e] = n.Rank
			status[e] = n.Progress
		}
	} else if len(p.AssumeRanks) == 0 {
		r.CatalogOnly = true
		for _, e := range c.names {
			ranks[e] = 5
		}
	}
	r.Assumptions = p.AssumeRanks
	for e, n := range p.AssumeRanks {
		if _, ok := c.shops[e]; !ok || n < 0 || n > 5 {
			return r, fmt.Errorf("invalid access override %q G%d", e, n)
		}
		ranks[e] = n
		delete(status, e)
	}

	for _, e := range c.names {
		if ranks[e] > 0 {
			r.Accessible++
		}
	}
	for e, key := range p.KeepPins {
		if ranks[e] < 1 || !contains(c.offers[key][1], e) {
			return r, fmt.Errorf("cannot keep %q at %q: check access and blueprint", key, e)
		}
	}
	goals := p.Goals
	for _, file := range p.Targets {
		var raw []byte
		var err error
		if file == "-" {
			raw, err = io.ReadAll(in)
		} else {
			raw, err = os.ReadFile(file)
		}
		if err != nil {
			return r, err
		}
		gs, effects, err := c.importTarget(raw)
		if err != nil {
			return r, fmt.Errorf("%s: %w", file, err)
		}
		goals = append(goals, gs...)
		r.Effects = append(r.Effects, effects...)
	}
	explicit := len(goals)
	if r.Fleet != nil {
		goals = append(goals, r.Fleet.demand(c)...)
	}
	byKey := map[string]int{}
	for pos, g := range goals {
		if g.Grade < 1 || g.Grade > 5 || c.offers[g.Key] == nil {
			return r, fmt.Errorf("invalid goal %q G%d", g.Key, g.Grade)
		}
		if i, ok := byKey[g.Key]; ok {
			if g.Grade > r.Goals[i].Grade {
				if pos >= explicit && p.Grades[g.Key] == 0 {
					r.Fleet.Warnings = append(r.Fleet.Warnings, fmt.Sprintf("Fleet demand raises %s from G%d to G%d. Set grades in the plan to keep a lower grade.", g.Key, r.Goals[i].Grade, g.Grade))
				}
				r.Goals[i].Grade = g.Grade
			}
		} else {
			byKey[g.Key] = len(r.Goals)
			r.Goals = append(r.Goals, g)
		}
	}
	if len(r.Goals) == 0 {
		if r.Fleet == nil {
			return r, fmt.Errorf("no blueprint goals in targets or goals")
		}
		r.Fleet.Warnings = append(r.Fleet.Warnings, "No recognized engineered modules. Include more journals or add explicit targets.")
	}
	for key, n := range p.Grades {
		i, ok := byKey[key]
		if !ok {
			return r, fmt.Errorf("grade override without a matching goal %q", key)
		}
		r.Goals[i].Grade = n
	}
	for _, g := range r.Goals {
		if len(c.offers[g.Key][g.Grade]) == 0 {
			return r, fmt.Errorf("catalog has no providers for %s G%d", g.Key, g.Grade)
		}
	}
	const limit = 10000
	s := planner{catalog: c, ranks: ranks, status: status, keep: p.KeepPins}
	if !r.CatalogOnly {
		r.Current = s.solve(r.Goals, false, limit, nil)
	}
	r.Potential = s.solve(r.Goals, true, limit, r.Current.ByKey)
	if r.Fleet != nil {
		r.Fleet.score(&r.Current)
		r.Fleet.score(&r.Potential)
	}
	for _, n := range r.Potential.Unlock {
		w := c.shops[n]
		via := ""
		if w.Requires != "" {
			via = " · via " + w.Requires
		}
		if status[n] == "Invited" {
			via = " · already invited"
			if w.Donation != "" {
				w.Access = w.Donation
			}
		} else if status[n] == "Known" {
			via = " · already known"
		} else if w.Requires != "" {
			via += " (build reputation to get the referral)"
		}
		r.Steps = append(r.Steps, n+" · "+w.location()+via+" · "+w.Access+" "+w.URL)
	}
	return r, nil
}

func formatReport(r report) string {
	var b strings.Builder
	switch {
	case r.CatalogOnly:
		fmt.Fprintln(&b, "Catalog only. Assumes full access to every workshop.")
	case r.Snapshot != "":
		fmt.Fprintf(&b, "Progress at %s · %d/%d engineers accessible\n", r.Snapshot, r.Accessible, r.Engineers)
	default:
		fmt.Fprintln(&b, "Using the ranks in the plan. Unlisted engineers are unavailable.")
	}
	if r.Fleet != nil {
		summary := func(label string, s result) {
			fmt.Fprintf(&b, "%-28s%d/%d blueprints · %d/%d ship and blueprint pairs\n",
				label, len(s.Pins), len(r.Goals), s.CoveredFleetPairs, s.TotalFleetPairs)
		}
		summary("Now", r.Current)
		summary("After unlocks and training", r.Potential)
	}
	if len(r.Assumptions) > 0 {
		var names []string
		for e := range r.Assumptions {
			names = append(names, e)
		}
		sort.Strings(names)
		for _, e := range names {
			fmt.Fprintf(&b, "Assumption · %s — rank %d\n", e, r.Assumptions[e])
		}
	}
	fmt.Fprintln(&b, "Only explicitly protected pins are reserved. Other slots may be reassigned.")
	if f := r.Fleet; f != nil {
		fmt.Fprintf(&b, "\nLast StoredShips %s · %d/%d ships with fits · %d module records · %d/%d engineering records used\n", f.InventoryUTC, f.Fitted, len(f.Ships), f.Modules, f.Matched, f.Engineered)
		fmt.Fprintln(&b, "Blueprints covered by the selected pins")
		fmt.Fprintf(&b, " %-6s %-21s %-21s %7s %9s  %s\n", "ShipID", "Ship name", "Ship type", "Now", "Future", "Last loadout (UTC)")
		for _, ship := range f.Ships {
			coverage := func(s result) string {
				if ship.Recipes == 0 {
					return "—"
				}
				return fmt.Sprintf("%d/%d", s.CoveredByShip[ship.ShipID], ship.Recipes)
			}
			fmt.Fprintf(&b, " #%-5d %-21s %-21s %7s %9s  %s\n", ship.ShipID, ship.Name, ship.Ship, coverage(r.Current), coverage(r.Potential), strings.TrimSpace(ship.LoadoutUTC+" "+ship.Warning))
		}
		for _, warning := range f.Warnings {
			fmt.Fprintln(&b, " !", warning)
		}
		fmt.Fprintln(&b, "\nObserved demand · one vote per ship and recipe, highest observed grade")
		for _, u := range f.Usage {
			fmt.Fprintf(&b, " Ships %2d · Modules %2d · %s G%d · IDs %v\n", len(u.Ships), u.Modules, u.Key, u.Grade, u.Ships)
		}
	}
	show := func(title string, s result) {
		fmt.Fprintf(&b, "\n%s · %d/%d · assignments for selected goals: %d\n", title, len(s.Pins), len(r.Goals), s.Alternatives)
		if r.Fleet != nil {
			covered, total := s.CoveredFleetPairs, s.TotalFleetPairs
			fmt.Fprintf(&b, " Fleet ship/recipe pairs covered at requested grades: %d/%d\n", covered, total)
		}
		if s.Truncated {
			fmt.Fprintln(&b, "Assignment limit reached. The request count is exact. Further assignments may improve the ranking.")
		}
		for _, p := range s.Pins {
			fmt.Fprintln(&b, " +", p)
		}
		for _, p := range s.Missing {
			fmt.Fprintln(&b, " –", p)
		}
	}
	if r.CatalogOnly {
		show("All workshops", r.Potential)
	} else {
		show("Current access", r.Current)
		show("After unlocks and training", r.Potential)
	}
	if len(r.Steps) > 0 {
		fmt.Fprintln(&b, "\nUnlock requirements in dependency order. Plan travel separately.")
	}
	for _, s := range r.Steps {
		fmt.Fprintln(&b, " •", s)
	}
	for _, s := range r.Potential.Train {
		fmt.Fprintln(&b, " Access needed:", s)
	}
	if len(r.Effects) > 0 {
		fmt.Fprintln(&b, "\nExperimental effects on explicit targets (in-person work)")
	}
	for _, s := range r.Effects {
		fmt.Fprintln(&b, " •", s)
	}
	return b.String()
}

func listEngineers(c catalog, out io.Writer, machine bool) error {
	if machine {
		return json.NewEncoder(out).Encode(c.shops)
	}
	names := append([]string(nil), c.names...)
	sort.SliceStable(names, func(i, j int) bool {
		a, b := c.shops[names[i]].SolLy, c.shops[names[j]].SolLy
		return a != nil && (b == nil || *a < *b)
	})
	for _, name := range names {
		if _, err := fmt.Fprintf(out, "%-26s %s\n", name, c.shops[name].location()); err != nil {
			return err
		}
	}
	return nil
}

func run(args []string, in io.Reader, out, errOut io.Writer) int {
	f := flag.NewFlagSet("eliteengineering", flag.ContinueOnError)
	f.SetOutput(errOut)
	f.Usage = func() {
		_, _ = fmt.Fprintln(errOut, "Usage: eliteengineering [options] [plan.json]")
		_, _ = fmt.Fprintln(errOut, "With no arguments, compare two plans for a pair of competing pins.")
		f.PrintDefaults()
	}
	var ship *int
	f.Func("ship", "select one decimal `ShipID` from the journal roster", func(value string) error {
		id, err := strconv.Atoi(value)
		if err != nil || id < 0 {
			return fmt.Errorf("expected a nonnegative decimal ship ID")
		}
		ship = &id
		return nil
	})
	fleet := f.Bool("fleet", false, "merge journal fits with targets using the highest grade per blueprint")
	var targets []string
	f.Func("target", "use a SLEF or Loadout `file`, or - for standard input (repeatable)", func(value string) error {
		if value == "" {
			return fmt.Errorf("expected a file or -")
		}
		targets = append(targets, value)
		return nil
	})
	log := f.String("journal", "", "read one journal file or a directory (defaults to the whole fleet)")
	catalogFile := f.String("catalog", "", "override Coriolis Data dist/index.json path")
	dump := f.Bool("list", false, "list supported goal keys and grades")
	directory := f.Bool("engineers", false, "list workshop systems by straight-line distance from Sol")
	machine := f.Bool("json", false, "write plan results as JSON")
	if err := f.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if f.NArg() > 1 || (*dump && (*machine || *directory)) {
		f.Usage()
		return 2
	}
	fail := func(err error) int { _, _ = fmt.Fprintln(errOut, "eliteengineering:", err); return 1 }
	var p plan
	if f.NArg() == 1 {
		var err error
		p, err = loadPlan(f.Arg(0))
		if err != nil {
			return fail(err)
		}
	}
	fleetSet := false
	f.Visit(func(option *flag.Flag) {
		if option.Name == "fleet" {
			fleetSet = true
		}
	})
	if fleetSet {
		p.Fleet = *fleet
		if *fleet {
			p.ShipID = nil
		}
	} else if f.NArg() == 0 && *log != "" && len(targets) == 0 {
		p.Fleet = true
	}
	if ship != nil {
		if *fleet {
			return fail(fmt.Errorf("choose either -ship or -fleet"))
		}
		p.ShipID = ship
		p.Fleet = false
	}
	if len(targets) > 0 {
		p.Targets = targets
	}
	if *log != "" {
		p.Journal = *log
	}
	if *catalogFile != "" {
		p.Catalog = *catalogFile
	}
	c, err := loadCatalog(p.Catalog, p.Engineers)
	if err != nil {
		return fail(err)
	}
	if *directory {
		if err := listEngineers(c, out, *machine); err != nil {
			return fail(err)
		}
		return 0
	}
	if *dump {
		var lines []string
		for key, byGrade := range c.offers {
			var grades []string
			for i := 1; i <= 5; i++ {
				if len(byGrade[i]) > 0 {
					grades = append(grades, fmt.Sprintf("G%d", i))
				}
			}
			lines = append(lines, key+" "+strings.Join(grades, ","))
		}
		sort.Strings(lines)
		for _, line := range lines {
			if _, err := fmt.Fprintln(out, line); err != nil {
				return fail(err)
			}
		}
		return 0
	}
	if f.NArg() == 0 && p.Journal == "" && !p.Fleet && p.ShipID == nil && len(p.Targets) == 0 {
		if err := demo(c, out, *machine); err != nil {
			return fail(err)
		}
		return 0
	}
	r, err := p.prepare(c, in)
	if err != nil {
		return fail(err)
	}
	if *machine {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		if err := enc.Encode(r); err != nil {
			return fail(err)
		}
	} else {
		if _, err := io.WriteString(out, formatReport(r)); err != nil {
			return fail(err)
		}
	}
	return 0
}

//go:embed testdata/conflict.json
var demoInput []byte

// Both runs use the real solver. The only change is the requested grade.
func demo(c catalog, out io.Writer, machine bool) error {
	p, err := decodePlan(demoInput, ".")
	if err != nil {
		return err
	}
	var runs []report
	for _, grade := range []int{4, 3} {
		p.Grades = map[string]int{"ls:LifeSupport_LightWeight": grade}
		r, err := p.prepare(c, nil)
		if err != nil {
			return err
		}
		runs = append(runs, r)
	}
	if machine {
		return json.NewEncoder(out).Encode(runs)
	}
	var b strings.Builder
	fmt.Fprintln(&b, "One pin per engineer. Colonia workshops are locked.")
	for _, r := range runs {
		fmt.Fprintf(&b, "\nLife support G%d + fuel scoop G4    %d of 2 pinned\n", r.Goals[0].Grade, len(r.Current.Pins))
		for _, g := range r.Goals {
			name := r.Current.ByKey[g.Key]
			where := ""
			if name == "" {
				name = "No free slot"
			} else {
				where = " · " + c.shops[name].location()
			}
			fmt.Fprintf(&b, "  %-19s %s G%d%s\n", name, g.Key, g.Grade, where)
		}
	}
	fmt.Fprintln(&b, "\nTo keep both G4 targets, reach G4 with either of these engineers.")
	for _, name := range []string{"Marsha Hicks", "Etienne Dorn"} {
		fmt.Fprintf(&b, "  %-19s %s\n", name, c.shops[name].location())
	}
	_, err = io.WriteString(out, b.String())
	return err
}

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }
