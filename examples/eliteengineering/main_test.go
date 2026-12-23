package main

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func invoke(t *testing.T, input string, args ...string) report {
	t.Helper()
	var out, diag bytes.Buffer
	if code := run(append([]string{"-json"}, args...), strings.NewReader(input), &out, &diag); code != 0 || diag.Len() != 0 {
		t.Fatalf("%v: exit %d: %s", args, code, diag.String())
	}
	var r report
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestDemo(t *testing.T) {
	var out, diag bytes.Buffer
	if code := run(nil, strings.NewReader(""), &out, &diag); code != 0 {
		t.Fatal(code, diag.String())
	}
	for _, part := range []string{"1 of 2 pinned", "2 of 2 pinned", "Lori Jameson", "Bill Turner"} {
		if !strings.Contains(out.String(), part) {
			t.Fatalf("missing %q in demo", part)
		}
	}
	out.Reset()
	if code := run([]string{"-json"}, strings.NewReader(""), &out, &diag); code != 0 {
		t.Fatal(code, diag.String())
	}
	var runs []report
	if err := json.Unmarshal(out.Bytes(), &runs); err != nil {
		t.Fatal(err)
	}
	if len(runs) != 2 || len(runs[0].Current.Pins) != 1 || len(runs[1].Current.Pins) != 2 ||
		runs[1].Current.ByKey["ls:LifeSupport_LightWeight"] != "Bill Turner" ||
		runs[1].Current.ByKey["fs:FuelScoop_ScoopRateEnhanced"] != "Lori Jameson" {
		t.Fatal(runs)
	}
}

func TestEmbeddedCatalog(t *testing.T) {
	c, err := loadCatalog("", "")
	if err != nil {
		t.Fatal(err)
	}
	providers := map[string]bool{}
	for key, grades := range c.offers {
		for _, e := range grades[1] {
			providers[e] = true
		}
		if len(grades[1]) == 0 {
			t.Fatal(key)
		}
	}
	if len(c.names) != 25 || len(providers) != 25 || len(c.offers) != 181 {
		t.Fatal(len(c.names), len(providers), len(c.offers))
	}
	if c.group("hpt_multicannon_fixed_medium_advanced") != "advmc" || c.group("hpt_multicannon_fixed_medium") != "mc" || c.group("int_hyperdrive_overcharge_size5_class5") != "fsd" {
		t.Fatal("family lookup")
	}
}

func TestWorkshopDistances(t *testing.T) {
	c, err := loadCatalog("", "")
	if err != nil {
		t.Fatal(err)
	}
	for name, w := range c.shops {
		if w.SolLy == nil || (*w.SolLy == 0) != (w.System == "Sol") {
			t.Fatalf("invalid distance for %s", name)
		}
	}
	// A user-supplied catalog without distances should not imply 0 ly.
	if got := (workshop{System: "Deciat"}).location(); got != "Deciat" {
		t.Fatal(got)
	}
	var out bytes.Buffer
	if err := listEngineers(c, &out, false); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 25 || !strings.Contains(lines[0], "Sol · 0.0 ly") || !strings.Contains(lines[24], "Asura · 22016.6 ly") {
		t.Fatal(lines)
	}
	out.Reset()
	if err := listEngineers(c, &out, true); err != nil {
		t.Fatal(err)
	}
	var shops map[string]workshop
	if err := json.Unmarshal(out.Bytes(), &shops); err != nil || !reflect.DeepEqual(shops, c.shops) {
		t.Fatal("workshop directory round trip", err)
	}
}

func TestSingleShipAndFleet(t *testing.T) {
	const archive = "testdata/fleet.jsonl"
	all := invoke(t, "", "-journal", archive)
	if all.Fleet == nil || len(all.Fleet.Ships) != 15 || all.Fleet.Fitted != 15 || all.Fleet.Matched != 155 || len(all.Goals) != 39 {
		t.Fatal("unexpected fleet or demand", all.Fleet)
	}
	if len(all.Current.Pins) != 17 || all.Current.Alternatives != 8 || all.Current.CoveredFleetPairs != 81 || all.Current.TotalFleetPairs != 116 {
		t.Fatal(all.Current)
	}
	if len(all.Potential.Pins) != 21 || all.Potential.Alternatives != 128 || all.Potential.CoveredFleetPairs != 91 || all.Potential.TotalFleetPairs != 116 {
		t.Fatal(all.Potential)
	}

	one := invoke(t, "", "-journal", archive, "-ship", "008")
	if one.Fleet == nil || len(one.Fleet.Ships) != 1 || one.Fleet.Ships[0].ShipID != 8 || one.Fleet.Ships[0].Name != "Quaternion" {
		t.Fatal(one.Fleet)
	}
	if all.Current.CoveredByShip[8] != 7 || all.Potential.CoveredByShip[8] != 8 || one.Fleet.Ships[0].Recipes != 14 {
		t.Fatal("unexpected fleet coverage for Quaternion", all.Current.CoveredByShip, all.Potential.CoveredByShip)
	}
	if len(one.Goals) != 14 || one.Current.CoveredFleetPairs != 12 || one.Potential.CoveredFleetPairs != 13 {
		t.Fatal(one.Current, one.Potential)
	}
}

func TestReferralExample(t *testing.T) {
	r := invoke(t, "", "testdata/referrals.json")
	if r.Potential.Alternatives != 2 || !reflect.DeepEqual(r.Potential.Unlock, []string{"The Dweller", "Marsha Hicks", "Lei Cheung"}) {
		t.Fatal(r.Potential)
	}
}

func TestTarget(t *testing.T) {
	const file = "testdata/caspian.slef.json"
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	solo := invoke(t, "", "-target", file)
	if !solo.CatalogOnly || len(solo.Potential.Pins) != 8 || len(solo.Effects) != 4 || solo.Fleet != nil {
		t.Fatal(solo)
	}
	manual := invoke(t, string(raw), "-target", "-", "-journal", "testdata/fleet.jsonl")
	if manual.CatalogOnly || manual.Fleet != nil || len(manual.Current.Pins) != 6 || !reflect.DeepEqual(solo.Goals, manual.Goals) ||
		!reflect.DeepEqual(manual.Potential.Unlock, []string{"Etienne Dorn", "Marsha Hicks"}) {
		t.Fatal(manual)
	}
	planned := invoke(t, "", "testdata/plan.json")
	if len(planned.Current.Pins) != 8 || planned.Current.ByKey["fsd:FSD_LongRange"] != "Felicity Farseer" ||
		planned.Current.ByKey["ls:LifeSupport_LightWeight"] != "Bill Turner" || planned.Current.ByKey["fs:FuelScoop_ScoopRateEnhanced"] != "Lori Jameson" {
		t.Fatal(planned.Current)
	}
	override := invoke(t, string(raw), "-target", "-", "-target", file, "-fleet=false", "testdata/plan.json")
	if override.Fleet != nil || len(override.Effects) != 8 || !reflect.DeepEqual(override.Goals, planned.Goals) {
		t.Fatal(override)
	}
}

func TestFleetRaisesTargetGrade(t *testing.T) {
	const target = `{"Ship":"asp","Modules":[
		{"Item":"int_lifesupport_size3_class2","Engineering":{"BlueprintName":"LifeSupport_LightWeight","Level":3}},
		{"Item":"int_fuelscoop_size4_class5","Engineering":{"BlueprintName":"FuelScoop_ScoopRateEnhanced","Level":4}}
	]}`
	const scoop = "fs:FuelScoop_ScoopRateEnhanced"
	mixed := invoke(t, target, "-target", "-", "-journal", "testdata/fleet.jsonl", "-fleet")
	if mixed.Fleet == nil || len(mixed.Goals) != 40 || mixed.Goals[0].Grade != 4 || mixed.Current.ByKey[scoop] != "" ||
		len(mixed.Fleet.Warnings) != 1 || !strings.Contains(mixed.Fleet.Warnings[0], "from G3 to G4") {
		t.Fatal(mixed)
	}
	lowered := invoke(t, target, "-target", "-", "-fleet", "testdata/plan.json")
	if lowered.Fleet == nil || len(lowered.Fleet.Warnings) != 0 || lowered.Goals[0].Grade != 3 || lowered.Current.ByKey[scoop] != "Lori Jameson" {
		t.Fatal(lowered)
	}
}

func TestRecordedReferral(t *testing.T) {
	for _, progress := range []string{"Invited", "Known"} {
		path := writeJournal(t, t.TempDir(), "partial.log", `{"event":"EngineerProgress","timestamp":"2024-01-02T01:00:00Z","Engineers":[{"Engineer":"Etienne Dorn","Progress":"`+progress+`"}]}`)
		target := `{"Ship":"asp","Modules":[{"Item":"int_lifesupport_size3_class2","Engineering":{"BlueprintName":"LifeSupport_LightWeight","Level":5}}]}`
		r := invoke(t, target, "-journal", path, "-target", "-")
		if !reflect.DeepEqual(r.Potential.Unlock, []string{"Etienne Dorn"}) || len(r.Steps) != 1 || !strings.Contains(r.Steps[0], "already "+strings.ToLower(progress)) {
			t.Errorf("%s: %v", progress, r.Steps)
		}
	}
}

func TestFleetText(t *testing.T) {
	var out, diag bytes.Buffer
	if code := run([]string{"-journal", "testdata/fleet.jsonl"}, strings.NewReader(""), &out, &diag); code != 0 {
		t.Fatal(code, diag.String())
	}
	summary, _, found := strings.Cut(out.String(), "Last StoredShips")
	if !found || !strings.Contains(summary, "17/39 blueprints · 81/116") || !strings.Contains(summary, "21/39 blueprints · 91/116") {
		t.Fatal("expected both fleet scores above the roster", summary)
	}
	for _, want := range []string{"#8", "Quaternion", "#32", "ROCINANTE", "Etienne Dorn", "already invited"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in %s", want, out.String())
		}
	}
}

func TestCaspianTradeoffs(t *testing.T) {
	bothG4 := invoke(t, "", "testdata/caspian-g4-g4.json")
	if len(bothG4.Current.Pins) != 7 || bothG4.Current.ByKey["ls:LifeSupport_LightWeight"] != "Lori Jameson" ||
		bothG4.Current.ByKey["fs:FuelScoop_ScoopRateEnhanced"] != "" {
		t.Fatal(bothG4.Current)
	}
	mixed := invoke(t, "", "-fleet", "-target", "testdata/caspian.slef.json", "-journal", "testdata/fleet.jsonl")
	if mixed.Current.CoveredFleetPairs != 74 || mixed.Potential.CoveredFleetPairs != 86 ||
		mixed.Current.CoveredByShip[32] != 9 || mixed.Current.TotalFleetPairs != 116 {
		t.Fatal("unexpected fleet coverage when prioritizing the Caspian", mixed.Current, mixed.Potential)
	}
}

func TestWindowsJSON(t *testing.T) {
	const bom = "\xef\xbb\xbf"
	if _, err := decodePlan([]byte(bom+`{"version":1,"targets":["-"]}`), "."); err != nil {
		t.Error(err)
	}
	const target = `{"Ship":"asp","Modules":[{"Item":"int_hyperdrive_size5_class5","Engineering":{"BlueprintName":"FSD_LongRange","Level":5,"PreEngineeredBlueprints":[ ]}}]}`
	c, err := loadCatalog("", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, data := range []string{target, bom + target} {
		if _, _, err := c.importTarget([]byte(data)); err != nil {
			t.Error(err)
		}
	}
	if _, _, err := c.importTarget([]byte(strings.Replace(target, "[ ]", "[{}]", 1))); err == nil {
		t.Fatal("accepted a pre-engineered module")
	}
}

func TestCoriolisOverride(t *testing.T) {
	path := writeJournal(t, t.TempDir(), "index.json", `{
		"Modules":{"standard":{"fsd":[{"Symbol":"Int_Hyperdrive_Size5_Class5"}]}},
		"Modifications":{"modules":{"fsd":{"blueprints":{"FSD_LongRange":{"grades":{
			"1":{"engineers":["Felicty Farseer","Elvira Martuuk"]},
			"2":{"engineers":["Felicity Farseer"]}
		}}}}}}
	}`)
	c, err := loadCatalog(path, "")
	if err != nil {
		t.Fatal(err)
	}
	grades := c.offers["fsd:FSD_LongRange"]
	if c.group("int_hyperdrive_size5_class5") != "fsd" || len(grades[1]) != 2 || !reflect.DeepEqual(grades[2], []string{"Felicity Farseer"}) || len(grades[3]) != 0 {
		t.Fatal(c.groups, grades)
	}
}

func TestBadArguments(t *testing.T) {
	for _, args := range [][]string{{"extra", "plan"}, {"-fleet"}, {"-ship", "0"}, {"-ship", "-1"}, {"-ship", "8", "-fleet"}, {"-journal", "testdata/fleet.jsonl", "-ship", "99"}, {"-list", "-json"}} {
		var out, diag bytes.Buffer
		if code := run(args, strings.NewReader(""), &out, &diag); code == 0 || out.Len() != 0 || diag.Len() == 0 {
			t.Fatalf("%v: code %d, out %s, err %s", args, code, out.String(), diag.String())
		}
	}
}

func TestPlanValidation(t *testing.T) {
	for _, raw := range []string{`{"version":2}`, `{"version":1,"misspelled":[]}`, `{"version":1}{}`} {
		if _, err := decodePlan([]byte(raw), "."); err == nil {
			t.Fatal(raw)
		}
	}
}
