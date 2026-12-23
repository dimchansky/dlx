package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// A zero ship ID is valid. Pointers distinguish it from an absent ID.
type storedShip struct {
	ShipID         *int
	ShipType, Name string
}

type fleetEvent struct {
	loadout
	ShipID, NewShipID, StoreShipID, SellShipID     *int
	ShipType, StoreOldShip, ShipName, UserShipName string
	ShipsHere, ShipsRemote                         []storedShip
	Taxi, Multicrew                                bool
}

func isFleetEvent(name string) bool {
	switch name {
	case "Loadout", "StoredShips", "ShipyardBuy", "ShipyardNew", "ShipyardSwap",
		"ShipyardSell", "SellShipOnRebuy", "SetUserShipName", "ModuleBuy", "ModuleStore",
		"ModuleRetrieve", "ModuleSwap", "ModuleSell", "MassModuleStore", "EngineerCraft",
		"EngineerApply", "JoinACrew", "QuitACrew", "EndCrewSession":
		return true
	}
	return false
}

func playerShip(symbol string) bool {
	s := strings.ToLower(symbol)
	return s != "" && s != "testbuggy" && s != "combat_multicrew_srv_01" &&
		!strings.Contains(s, "suit") && !strings.Contains(s, "fighter") &&
		!strings.HasSuffix(s, "_taxi") && !strings.HasPrefix(s, "multicrew_")
}

type vessel struct {
	ShipID                                int
	Ship, Name, LoadoutUTC                string
	Modules, Engineered, Matched, Recipes int
	Warning                               string `json:",omitempty"`
	fit                                   loadout
	changed                               string
}

func (s *vessel) label() string {
	name := s.Name
	if name == "" {
		name = s.Ship
	}
	return fmt.Sprintf("#%d %s", s.ShipID, name)
}

type fleetReport struct {
	InventoryUTC                         string
	Ships                                []*vessel
	Fitted, Modules, Engineered, Matched int
	Warnings                             []string
	Usage                                []usage
	work                                 []workItem
}

type usage struct {
	Key            string
	Grade, Modules int
	Ships          []int
}

// StoredShips describes parked ships only. Retain the active ship at that
// instant, then replay purchases, swaps and sales after the snapshot.
func rebuildFleet(events []journalEvent) *fleetReport {
	r := &fleetReport{}
	ships := map[int]*vessel{}
	// A roster can temporarily omit a ship. Keep its fit until a sale,
	// replacement, or a new type with the same ID invalidates it.
	history := map[int]*vessel{}
	var active *vessel
	ensure := func(id *int, kind, name string) *vessel {
		if id == nil || !playerShip(kind) {
			return nil
		}
		s := history[*id]
		if s == nil || !strings.EqualFold(kind, s.Ship) {
			s = &vessel{ShipID: *id, Ship: strings.ToLower(kind)}
			history[*id] = s
		}
		ships[*id] = s
		if strings.TrimSpace(name) != "" {
			s.Name = strings.TrimSpace(name)
		}
		return s
	}
	foreign, incomplete := false, false
	for _, e := range events {
		stamp := e.Timestamp.UTC().Format(time.RFC3339Nano)
		switch e.Event {
		case "JoinACrew":
			foreign = true
			continue
		case "QuitACrew", "EndCrewSession":
			foreign = false
			continue
		case "LoadGame":
			foreign = e.Multicrew
			if !foreign && !e.Taxi && playerShip(e.Ship) && e.ShipID != nil {
				active = ensure(e.ShipID, e.Ship, e.ShipName)
			}
			continue
		}
		if foreign {
			continue
		}
		if e.Event == "SellShipOnRebuy" && e.SellShipID == nil {
			e.SellShipID = e.ShipID
		}
		if e.SellShipID != nil {
			delete(history, *e.SellShipID)
			delete(ships, *e.SellShipID)
			if active != nil && active.ShipID == *e.SellShipID {
				active = nil
			}
		}
		if e.StoreShipID != nil {
			ensure(e.StoreShipID, e.StoreOldShip, "")
		}
		switch e.Event {
		case "StoredShips":
			if e.ShipsHere == nil || e.ShipsRemote == nil {
				incomplete = true
				continue
			}
			incomplete = false
			keep := map[int]*vessel{}
			if active != nil {
				keep[active.ShipID] = active
			}
			for _, list := range [][]storedShip{e.ShipsHere, e.ShipsRemote} {
				for _, item := range list {
					if s := ensure(item.ShipID, item.ShipType, item.Name); s != nil {
						s.Name = strings.TrimSpace(item.Name)
						keep[s.ShipID] = s
					}
				}
			}
			ships = keep
			r.InventoryUTC = stamp
		case "ShipyardNew":
			if e.NewShipID != nil {
				delete(ships, *e.NewShipID)
				delete(history, *e.NewShipID)
			}
			active = ensure(e.NewShipID, e.ShipType, "")
		case "ShipyardSwap":
			active = ensure(e.ShipID, e.ShipType, "")
		case "SetUserShipName":
			if e.ShipID != nil && ships[*e.ShipID] != nil {
				ships[*e.ShipID].Name = strings.TrimSpace(e.UserShipName)
			}
		case "Loadout":
			if s := ensure(e.ShipID, e.Ship, e.ShipName); s != nil {
				active = s
				if len(e.Modules) == 0 {
					s.changed = "incomplete Loadout at " + stamp
					continue
				}
				s.fit = e.loadout
				s.LoadoutUTC = stamp
				s.changed = ""
			}
		case "ModuleBuy", "ModuleStore", "ModuleRetrieve", "ModuleSwap", "ModuleSell", "MassModuleStore", "EngineerApply", "EngineerCraft":
			s := active
			if e.ShipID != nil {
				s = history[*e.ShipID]
			}
			if s != nil {
				s.changed = e.Event + " at " + stamp
			}
		}
	}
	if r.InventoryUTC == "" {
		r.InventoryUTC = "unknown"
		r.Warnings = append(r.Warnings, "No complete StoredShips event. Membership is provisional and may include former ships.")
	} else if incomplete {
		r.Warnings = append(r.Warnings, "The latest StoredShips record was incomplete. Using the preceding roster.")
	}
	for _, s := range ships {
		if s.LoadoutUTC == "" {
			s.Warning = "No recorded Loadout. Excluded from pin demand."
		} else {
			r.Fitted++
			if s.changed != "" {
				s.Warning = "Using last known fit despite later " + s.changed
			}
		}
		r.Ships = append(r.Ships, s)
	}
	sort.Slice(r.Ships, func(i, j int) bool { return r.Ships[i].ShipID < r.Ships[j].ShipID })
	return r
}

// Count each recipe once per ship, even for multiple copies of a weapon.
// Ties go to the most installed copies, then the stable catalog key.
func (r *fleetReport) demand(c catalog) []goal {
	usageByKey := map[string]*usage{}
	for _, ship := range r.Ships {
		ship.Modules = len(ship.fit.Modules)
		r.Modules += ship.Modules
		label := ship.label()
		for _, mod := range ship.fit.Modules {
			if mod.Engineering == nil {
				continue
			}
			ship.Engineered++
			r.Engineered++
			g, err := c.moduleGoal(mod)
			if err != nil {
				r.Warnings = append(r.Warnings, fmt.Sprintf("Ship %d / %s: %v", ship.ShipID, mod.Slot, err))
				continue
			}
			r.Matched++
			ship.Matched++
			r.work = append(r.work, workItem{goal: g, ship: label, slot: mod.Slot, effect: mod.Engineering.ExperimentalEffect})
			u := usageByKey[g.Key]
			if u == nil {
				u = &usage{Key: g.Key}
				usageByKey[g.Key] = u
			}
			u.Modules++
			if g.Grade > u.Grade {
				u.Grade = g.Grade
			}
			if len(u.Ships) == 0 || u.Ships[len(u.Ships)-1] != ship.ShipID {
				u.Ships = append(u.Ships, ship.ShipID)
				ship.Recipes++
			}
		}
	}
	for _, u := range usageByKey {
		r.Usage = append(r.Usage, *u)
	}
	sort.Slice(r.Usage, func(i, j int) bool {
		a, b := r.Usage[i], r.Usage[j]
		if len(a.Ships) != len(b.Ships) {
			return len(a.Ships) > len(b.Ships)
		}
		if a.Modules != b.Modules {
			return a.Modules > b.Modules
		}
		return a.Key < b.Key
	})
	var goals []goal
	for _, u := range r.Usage {
		goals = append(goals, goal{u.Key, u.Grade})
	}
	return goals
}

// A retained pin can cover a ship even when the joint goal needs a higher
// grade. Count the pair only if every copy gets its requested grade remotely.
func (r *fleetReport) score(plan *result, remote []action, grades map[string]int) {
	type job struct {
		ship, slot string
		goal
	}
	served := make(map[job]int, len(remote))
	for _, a := range remote {
		served[job{a.Ship, a.Slot, goal{a.Key, a.Grade}}]++
	}
	missing := map[string]map[string]bool{}
	for _, item := range r.work {
		if grade := grades[item.Key]; grade > 0 {
			item.Grade = grade
		}
		want := job{item.ship, item.slot, item.goal}
		if served[want] > 0 {
			served[want]--
			continue
		}
		if missing[item.ship] == nil {
			missing[item.ship] = map[string]bool{}
		}
		missing[item.ship][item.Key] = true
	}
	plan.CoveredByShip = make(map[int]int, len(r.Ships))
	plan.TotalFleetPairs, plan.CoveredFleetPairs = 0, 0
	for _, s := range r.Ships {
		covered := s.Recipes - len(missing[s.label()])
		plan.CoveredByShip[s.ShipID] = covered
		plan.TotalFleetPairs += s.Recipes
		plan.CoveredFleetPairs += covered
	}
}

// selectShip runs before demand, so omitted ships cannot contribute votes.
func (r *fleetReport) selectShip(id int) error {
	for _, s := range r.Ships {
		if s.ShipID == id {
			if s.LoadoutUTC == "" {
				return fmt.Errorf("no Loadout for ShipID %d: include older journal files", id)
			}
			r.Ships = []*vessel{s}
			r.Fitted = 1
			return nil
		}
	}
	return fmt.Errorf("ShipID %d is absent from the roster: use -journal without -ship to list IDs", id)
}
