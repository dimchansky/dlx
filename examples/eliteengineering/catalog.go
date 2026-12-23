package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
)

type workshop struct {
	System   string   `json:"system"`
	Requires string   `json:"requires"`
	Access   string   `json:"access"`
	Donation string   `json:"donation,omitempty"`
	URL      string   `json:"url"`
	SolLy    *float64 `json:"solLy,omitempty"`
}

// A custom directory may omit distances. Zero is a valid distance for Sol.
func (w workshop) location() string {
	if w.SolLy == nil {
		return w.System
	}
	return fmt.Sprintf("%s · %.1f ly from Sol", w.System, *w.SolLy)
}

func stripBOM(data []byte) []byte {
	return bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
}

type catalog struct {
	shops  map[string]workshop
	names  []string
	groups map[string]string           // SLEF item symbol -> Coriolis module group
	offers map[string]map[int][]string // module group:blueprint -> grade -> names
	keys   map[string]string
}

// Heat sink and caustic sink launchers share the Ammo Capacity pin.
// Keep their other recipes separate. Older plans may use either key.
const (
	sinkCapacity    = "hs:Misc_HeatSinkCapacity"
	causticCapacity = "csl:Misc_HeatSinkCapacity"
)

func pinKey(key string) string {
	if key == causticCapacity {
		return sinkCapacity
	}
	return key
}

func engineerName(s string) string {
	if s == "Felicty Farseer" {
		return "Felicity Farseer"
	}
	return strings.ReplaceAll(s, "\"", "'")
}

//go:embed data/engineers.json
var defaultWorkshops []byte

//go:embed data/blueprints.json
var defaultBlueprints []byte

func loadCatalog(file, roster string) (catalog, error) {
	c := catalog{groups: map[string]string{}, offers: map[string]map[int][]string{}, keys: map[string]string{}}
	raw := defaultWorkshops
	if roster != "" {
		var err error
		raw, err = os.ReadFile(roster)
		if err != nil {
			return c, err
		}
	}
	if err := json.Unmarshal(stripBOM(raw), &c.shops); err != nil {
		return c, fmt.Errorf("read workshop directory: %w", err)
	}
	for name := range c.shops {
		if d := c.shops[name].SolLy; d != nil && *d < 0 {
			return c, fmt.Errorf("negative distance from Sol for %s", name)
		}
		seen := map[string]bool{}
		for n := name; n != ""; n = c.shops[n].Requires {
			if _, ok := c.shops[n]; !ok {
				return c, fmt.Errorf("unknown prerequisite %q for %s", n, name)
			}
			if seen[n] {
				return c, fmt.Errorf("cycle in prerequisites for %s", name)
			}
			seen[n] = true
		}
		c.names = append(c.names, name)
	}
	sort.Strings(c.names)
	raw = defaultBlueprints
	if file != "" {
		var err error
		raw, err = os.ReadFile(file)
		if err != nil {
			return c, err
		}
	}
	if err := c.readBlueprints(stripBOM(raw)); err != nil {
		return c, err
	}
	for key, grades := range c.offers {
		for grade, es := range grades {
			sort.Strings(es)
			for _, e := range es {
				if _, ok := c.shops[e]; !ok {
					return c, fmt.Errorf("%s G%d: unknown engineer %q", key, grade, e)
				}
			}
		}
	}
	// Older catalogs and Coriolis exports can list the same pin twice.
	// Both lists have been sorted and validated above.
	if alias := c.offers[causticCapacity]; alias != nil {
		if primary := c.offers[sinkCapacity]; primary != nil && !reflect.DeepEqual(primary, alias) {
			return c, fmt.Errorf("conflicting grade limits for shared pin %s and %s", sinkCapacity, causticCapacity)
		}
		c.offers[sinkCapacity] = alias
		delete(c.offers, causticCapacity)
		c.keys[strings.ToLower(sinkCapacity)] = sinkCapacity
	}
	if c.offers[sinkCapacity] != nil {
		c.keys[strings.ToLower(causticCapacity)] = sinkCapacity
	}
	if len(c.offers) == 0 || len(c.groups) == 0 {
		return c, fmt.Errorf("expected a blueprint catalog or Coriolis Data dist/index.json")
	}
	return c, nil
}

func (c catalog) offer(key string, grade int, name string) {
	if c.offers[key] == nil {
		c.offers[key] = map[int][]string{}
		c.keys[strings.ToLower(key)] = key
	}
	if !contains(c.offers[key][grade], name) {
		c.offers[key][grade] = append(c.offers[key][grade], name)
	}
}

// Each rule groups recipes whose engineers and grade limits coincide.
func (c catalog) readBlueprints(raw []byte) error {
	var src struct {
		Symbols map[string][]string
		Rules   []struct {
			Groups, Blueprints []string
			MaxGrade           map[string]int
		}
	}
	if err := json.Unmarshal(raw, &src); err != nil {
		return err
	}
	if src.Rules == nil {
		return c.readCoriolis(raw)
	}
	for group, items := range src.Symbols {
		for _, item := range items {
			if item == "" || c.groups[item] != "" {
				return fmt.Errorf("empty or duplicate module symbol %q", item)
			}
			c.groups[item] = group
		}
	}
	for _, rule := range src.Rules {
		for _, group := range rule.Groups {
			if group != "bh" && len(src.Symbols[group]) == 0 {
				return fmt.Errorf("unknown group %q", group)
			}
			for _, bp := range rule.Blueprints {
				key := group + ":" + bp
				if c.offers[key] != nil {
					return fmt.Errorf("duplicate recipe %s", key)
				}
				for name, maxGrade := range rule.MaxGrade {
					if maxGrade < 1 || maxGrade > 5 {
						return fmt.Errorf("invalid grade for %s at %s", key, name)
					}
					for level := 1; level <= maxGrade; level++ {
						c.offer(key, level, name)
					}
				}
			}
		}
	}
	return nil
}

// An optional Coriolis export supplies per-grade lists instead of ceilings.
func (c catalog) readCoriolis(raw []byte) error {
	var src struct {
		Modules       map[string]map[string][]struct{ Symbol string }
		Modifications struct {
			Modules map[string]struct {
				Blueprints map[string]struct {
					Grades map[int]struct{ Engineers []string }
				}
			}
		}
	}
	if err := json.Unmarshal(raw, &src); err != nil {
		return err
	}
	for _, category := range src.Modules {
		for grp, items := range category {
			for _, item := range items {
				if item.Symbol != "" {
					c.groups[strings.ToLower(item.Symbol)] = grp
				}
			}
		}
	}
	for group, v := range src.Modifications.Modules {
		if group == "bsg" || group == "psg" {
			continue
		}
		for bp, recipe := range v.Blueprints {
			for level, grade := range recipe.Grades {
				for _, name := range grade.Engineers {
					c.offer(group+":"+bp, level, engineerName(name))
				}
			}
		}
	}
	return nil
}

// Match exact symbols first, then strip suffixes such as size and class.
// For example, int_lifesupport_size5_class2 belongs to int_lifesupport.
func (c catalog) group(symbol string) string {
	for s := strings.ToLower(symbol); ; {
		if g := c.groups[s]; g != "" {
			return g
		}
		i := strings.LastIndexByte(s, '_')
		if i < 0 {
			return ""
		}
		s = s[:i]
	}
}

func contains(list []string, name string) bool {
	for _, n := range list {
		if n == name {
			return true
		}
	}
	return false
}

type goal struct {
	Key   string
	Grade int
}

// A workItem preserves one module slot. Experimental effects matter only
// when reproducing a build and never consume a blueprint pin.
type workItem struct {
	goal
	ship, slot, effect string
}

type loadout struct {
	Ship    string
	Modules []module
}

type module struct {
	Slot, Item  string
	Engineering *struct {
		EngineerID                        int
		BlueprintName, ExperimentalEffect string
		Level                             int
		PreEngineeredBlueprints           json.RawMessage
	}
}

// Journal spellings differ between older game versions and Coriolis. Match
// by family too: Weapon_Overcharged is still canonical for other weapons.
var journalAliases = map[string]string{
	"mc:weapon_overcharged":                 "mc:mc_overcharged",
	"advmc:weapon_overcharged":              "advmc:mc_overcharged",
	"ls:misc_lightweight":                   "ls:lifesupport_lightweight",
	"ls:misc_reinforced":                    "ls:lifesupport_reinforced",
	"ls:misc_shielded":                      "ls:lifesupport_shielded",
	"fs:misc_shielded":                      "fs:fuelscoop_shielded",
	"kw:sensor_killwarrantscanner_fastscan": "kw:sensor_fastscan",
	"s:sensor_sensor_longrange":             "s:sensor_longrange",
	"ws:sensor_wakescanner_longrange":       "ws:scanner_longrange",
	"ws:sensor_longrange":                   "ws:scanner_longrange",
}

func (c catalog) moduleGoal(mod module) (goal, error) {
	e := mod.Engineering
	var special []json.RawMessage
	pre := e.PreEngineeredBlueprints
	if e.EngineerID == 399999 || e.EngineerID == 300001 ||
		len(pre) > 0 && (json.Unmarshal(pre, &special) != nil || len(special) > 0) {
		return goal{}, fmt.Errorf("excluded special module %s (EngineerID %d)", mod.Item, e.EngineerID)
	}
	group := c.group(mod.Item)
	if strings.EqualFold(mod.Slot, "Armour") {
		group = "bh"
	}
	// Bi-weave and prismatic shields use shield generator pins.
	if group == "bsg" || group == "psg" {
		group = "sg"
	}
	raw := group + ":" + strings.ToLower(e.BlueprintName)
	key := c.keys[raw]
	if key == "" {
		key = c.keys[journalAliases[raw]]
	}
	if key == "" || e.Level < 1 || e.Level > 5 || len(c.offers[key][e.Level]) == 0 {
		return goal{}, fmt.Errorf("unsupported %s / %s G%d", mod.Item, e.BlueprintName, e.Level)
	}
	return goal{key, e.Level}, nil
}

func (c catalog) importTarget(data []byte) ([]goal, []workItem, error) {
	data = stripBOM(data)
	var ships []struct{ Data loadout }
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte("[")) {
		if err := json.Unmarshal(data, &ships); err != nil {
			return nil, nil, err
		}
	} else {
		var single loadout
		if err := json.Unmarshal(data, &single); err != nil {
			return nil, nil, err
		}
		ships = append(ships, struct{ Data loadout }{single})
	}
	var goals []goal
	var work []workItem
	if len(ships) == 0 {
		return nil, nil, fmt.Errorf("empty SLEF")
	}
	for i, entry := range ships {
		ship := entry.Data
		if ship.Ship == "" || len(ship.Modules) == 0 {
			return nil, nil, fmt.Errorf("expected SLEF array or Loadout with Ship and Modules, use Export → SLEF")
		}
		label := fmt.Sprintf("%d · %s", i+1, ship.Ship)
		for _, mod := range ship.Modules {
			e := mod.Engineering
			if e == nil {
				continue
			}
			g, err := c.moduleGoal(mod)
			if err != nil {
				return nil, nil, fmt.Errorf("%s %s: %w", ship.Ship, mod.Slot, err)
			}
			goals = append(goals, g)
			work = append(work, workItem{goal: g, ship: label, slot: mod.Slot, effect: e.ExperimentalEffect})
		}
	}
	return goals, work, nil
}
