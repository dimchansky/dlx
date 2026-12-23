package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeJournal(t *testing.T, dir, file, text string) string {
	t.Helper()
	path := filepath.Join(dir, file)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func rankMap(m map[string]journalEngineer) map[string]int {
	r := map[string]int{}
	for k, v := range m {
		r[k] = v.Rank
	}
	return r
}

func TestJournalOrder(t *testing.T) {
	dir := t.TempDir()
	writeJournal(t, dir, "Journal.2.log", `{"event":"LoadGame","Commander":"CMDR","FID":"F1"}
{"timestamp":"2024-01-01T10:00:00Z","event":"EngineerProgress","Engineers":[{"Engineer":"Obsolete","Rank":5}]}
{"timestamp":"2024-01-02T10:00:00Z","event":"EngineerProgress","Engineers":[{"EngineerID":1,"Engineer":"A","Rank":2,"Progress":"Unlocked"},{"Engineer":"B","Progress":"Invited"},{"Engineer":"C","Progress":"Known"},{"Engineer":"D","Progress":"Unlocked","Rank":0}]}
`)
	writeJournal(t, dir, "Journal.1.log", "\ufeff"+`{"event":"Commander","Name":"CMDR","FID":"F1"}
{"timestamp":"2024-01-02T12:05:00+02:00","event":"EngineerProgress","EngineerID":1,"Rank":4}
{"timestamp":"2024-01-02T10:06:00Z","event":"EngineerProgress","Engineer":"B","Rank":1,"Progress":"Unlocked"}
{"timestamp":"2024-01-02T10:06:00Z","event":"EngineerProgress","Engineer":"B","Rank":2}
{"timestamp":"2024-01-02T10:07:00Z","event":"Shutdown"}
`)
	got, when, err := readJournal(dir)
	if err != nil || !reflect.DeepEqual(rankMap(got), map[string]int{"A": 4, "B": 2, "C": 0, "D": 0}) || when != "2024-01-02T10:06:00Z" {
		t.Fatalf("got %v at %s, error %v", got, when, err)
	}
}

func TestJournalProfiles(t *testing.T) {
	dir := t.TempDir()
	a := writeJournal(t, dir, "Journal.a.log", `{"event":"Commander","FID":"F1","Name":"Private"}
{"event":"EngineerProgress","timestamp":"2024-01-01T01:00:00+01:00","Engineers":[{"Engineer":"A","Progress":"Invited","Rank":2}]}`)
	writeJournal(t, dir, "Journal.b.log", `{"event":"LoadGame","FID":"F2","Commander":"Private"}`)
	if _, _, err := readJournal(dir); err == nil || !strings.Contains(err.Error(), "multiple profiles") || strings.Contains(err.Error(), "Private") {
		t.Fatalf("expected anonymous profile conflict, got %v", err)
	}
	if got, when, err := readJournal(a); err != nil || got["A"].Progress != "Invited" || !reflect.DeepEqual(rankMap(got), map[string]int{"A": 0}) || when != "2024-01-01T00:00:00Z" {
		t.Fatalf("got %v at %s, error %v", got, when, err)
	}
}

func TestJournalRequiresSnapshot(t *testing.T) {
	p := writeJournal(t, t.TempDir(), "partial.log", `{"event":"EngineerProgress","timestamp":"2024-01-01T10:00:00Z","Engineer":"A","Rank":1}`)
	if _, _, err := readJournal(p); err == nil {
		t.Fatal("accepted a partial profile")
	}
}

func TestEngineerSpellingChange(t *testing.T) {
	path := writeJournal(t, t.TempDir(), "history.log", `{"event":"EngineerProgress","timestamp":"2024-01-01T10:00:00Z","Engineers":[{"Engineer":"Felicty Farseer","Rank":5}]}
{"event":"EngineerProgress","timestamp":"2024-01-02T10:00:00Z","Engineer":"Felicity Farseer","Rank":2}`)
	got, _, err := readJournal(path)
	if err != nil || len(got) != 1 || got["Felicity Farseer"].Rank != 2 {
		t.Fatal(got, err)
	}
}
