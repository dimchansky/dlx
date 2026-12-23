package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type journalEngineer struct {
	EngineerID int
	Engineer   string
	Progress   string
	Rank       int
}

type journalEvent struct {
	journalEngineer
	fleetEvent
	Event, FID, Name, Commander string
	Timestamp                   time.Time
	Engineers                   []journalEngineer
}

// readEvents checks profile boundaries before combining files in event time.
func readEvents(path string, fleet bool) ([]journalEvent, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	files := []string{path}
	if info.IsDir() {
		entries, err := os.ReadDir(path)
		if err != nil {
			return nil, err
		}
		files = nil
		for _, entry := range entries {
			if ok, _ := filepath.Match("Journal.*.log", entry.Name()); ok && entry.Type().IsRegular() {
				files = append(files, filepath.Join(path, entry.Name()))
			}
		}
	}

	var events []journalEvent
	var fid, name string
	for _, file := range files {
		err := scanJournal(file, fleet, func(e journalEvent) error {
			if e.Event != "Commander" && e.Event != "LoadGame" {
				events = append(events, e)
				return nil
			}
			// Old journals can contain a commander name without a Frontier ID.
			n := e.Name
			if e.Event == "LoadGame" {
				n = e.Commander
			}
			hasIDs := fid != "" && e.FID != ""
			if (hasIDs && fid != e.FID) || (!hasIDs && name != "" && n != "" && n != name) {
				return fmt.Errorf("multiple profiles found. Choose a journal or directory for one commander")
			}
			if e.FID != "" {
				fid = e.FID
			}
			if n != "" {
				name = n
			}
			if fleet && e.Event == "LoadGame" {
				events = append(events, e)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.SliceStable(events, func(i, j int) bool {
		return events[i].Timestamp.Before(events[j].Timestamp)
	})
	return events, nil
}

// readJournal is a rank-only view of the same stream used to rebuild a fleet.
func readJournal(path string) (map[string]journalEngineer, string, error) {
	events, err := readEvents(path, false)
	if err != nil {
		return nil, "", err
	}
	return engineerProgress(events)
}

func engineerProgress(events []journalEvent) (map[string]journalEngineer, string, error) {
	start := len(events) - 1
	for start >= 0 && (events[start].Event != "EngineerProgress" || events[start].Engineers == nil) {
		start--
	}
	if start < 0 {
		return nil, "", fmt.Errorf("no complete EngineerProgress snapshot: include the journal from login")
	}
	ranks := make(map[string]journalEngineer)
	names := make(map[int]string)
	apply := func(e journalEngineer) {
		// Collapse spelling variants in event order, before lookup by name.
		e.Engineer = engineerName(e.Engineer)
		if e.EngineerID != 0 {
			old := names[e.EngineerID]
			if e.Engineer == "" {
				e.Engineer = old
			} else {
				delete(ranks, old)
				names[e.EngineerID] = e.Engineer
			}
		}
		if e.Engineer == "" {
			return
		}
		// Rank-only updates omit Progress. On-foot engineers can have Rank 0.
		if e.Progress != "" && e.Progress != "Unlocked" {
			e.Rank = 0
		}
		if e.Progress == "" && e.Rank > 0 {
			e.Progress = "Unlocked"
		}
		ranks[e.Engineer] = e
	}
	for _, e := range events[start].Engineers {
		apply(e)
	}
	stamp := events[start].Timestamp
	for _, e := range events[start+1:] {
		if e.Event != "EngineerProgress" {
			continue
		}
		stamp = e.Timestamp
		apply(e.journalEngineer)
	}
	return ranks, stamp.UTC().Format(time.RFC3339Nano), nil
}

func scanJournal(file string, fleet bool, visit func(journalEvent) error) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for line := 1; s.Scan(); line++ {
		b := stripBOM(s.Bytes())
		if len(bytes.TrimSpace(b)) == 0 {
			continue
		}
		var header struct{ Event string }
		if json.Unmarshal(b, &header) != nil {
			return fmt.Errorf("invalid JSON in %s at line %d", filepath.Base(file), line)
		}
		switch header.Event {
		case "EngineerProgress", "Commander", "LoadGame":
		default:
			if !fleet || !isFleetEvent(header.Event) {
				continue
			}
		}
		var e journalEvent
		timed := header.Event == "EngineerProgress" || (fleet && header.Event != "Commander")
		if json.Unmarshal(b, &e) != nil || (timed && e.Timestamp.IsZero()) {
			return fmt.Errorf("invalid journal event in %s at line %d", filepath.Base(file), line)
		}
		if err := visit(e); err != nil {
			return err
		}
	}
	return s.Err()
}
