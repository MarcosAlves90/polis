package precontract

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func example(t *testing.T) (Document, []byte) {
	t.Helper()
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join("..", "..", "docs", "examples", name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	d, err := DecodeDocument(read("pre-contract-csv.json"))
	if err != nil {
		t.Fatal(err)
	}
	return d, read("pre-contract-csv-fixtures.json")
}

func TestReadinessRejectsInvalidSignals(t *testing.T) {
	for _, test := range []struct {
		name, code string
		mutate     func(*Document, *[]byte)
	}{
		{"unsupported comparator", "SPEC_COMPARATOR_UNSUPPORTED", func(d *Document, _ *[]byte) { d.Scenarios[0].Check.Comparator = "shell" }},
		{"qualified fixture path", "SPEC_CHECK_ID", func(d *Document, _ *[]byte) { d.Scenarios[0].Check.FixtureID = "../fixture.json" }},
		{"missing typed expectation", "SPEC_EXPECTATION_INVALID", func(d *Document, _ *[]byte) { d.Scenarios[0].Check.Expected = nil }},
		{"missing check", "SPEC_MISSING_CHECK", func(d *Document, _ *[]byte) { d.Scenarios[0].Check = nil }},
		{"implementation with comparator", "SPEC_IMPLEMENTATION_CHECK", func(d *Document, _ *[]byte) { d.Scenarios[1].Check = d.Scenarios[0].Check }},
		{"uncovered", "SPEC_UNCOVERED_CRITERION", func(d *Document, _ *[]byte) { d.Scenarios = d.Scenarios[:1] }},
		{"no action", "SPEC_SCENARIO_OUTCOME", func(d *Document, _ *[]byte) { d.Scenarios[0].Action = "" }},
		{"broken requirement", "SPEC_SCENARIO_TRACE", func(d *Document, _ *[]byte) { d.Scenarios[0].RequirementIDs = []string{"REQ-other"} }},
		{"wrong criterion", "SPEC_SCENARIO_TRACE", func(d *Document, _ *[]byte) { d.Scenarios[0].CriterionID = "AC-other" }},
		{"wrong scenario kind", "SPEC_SCENARIO_KIND", func(d *Document, _ *[]byte) { d.Scenarios[0].Kind = "command" }},
		{"case collision", "SPEC_SCENARIO_ID", func(d *Document, _ *[]byte) { d.Scenarios[1].ID = strings.ToLower(d.Scenarios[0].ID) }},
		{"case-colliding canonical", "SPEC_CANONICAL_ID", func(d *Document, _ *[]byte) { d.Specification.Invariants[0].ID = "Req-csv" }},
		{"blocked", "SPEC_BLOCKING_QUESTION", func(d *Document, _ *[]byte) { d.OpenQuestions = []Question{{ID: "Q-1", Text: "How?", Blocking: true}} }},
		{"question ID", "SPEC_QUESTION_INVALID", func(d *Document, _ *[]byte) { d.OpenQuestions = []Question{{ID: "..", Text: "How?"}} }},
		{"no bundle", "SPEC_FIXTURE_MISSING", func(_ *Document, data *[]byte) { *data = nil }},
		{"no matching data", "SPEC_FIXTURE_MISSING", func(_ *Document, data *[]byte) { *data = []byte(`{"schema_version":1,"fixtures":[]}`) }},
		{"unused data", "SPEC_FIXTURE_UNUSED", func(_ *Document, data *[]byte) {
			*data = []byte(`{"schema_version":1,"fixtures":[{"id":"else","value":[]}]}`)
		}},
		{"case-colliding data", "SPEC_FIXTURE_INVALID", func(_ *Document, data *[]byte) {
			*data = []byte(`{"schema_version":1,"fixtures":[{"id":"csv-header","value":[]},{"id":"CSV-HEADER","value":[]}]}`)
		}},
		{"bad bundle version", "SPEC_FIXTURE_INPUT_INVALID", func(_ *Document, data *[]byte) { *data = []byte(`{"schema_version":2,"fixtures":[]}`) }},
		{"duplicate bundle keys", "SPEC_FIXTURE_INPUT_INVALID", func(_ *Document, data *[]byte) { *data = []byte(`{"schema_version":1,"fixtures":[],"fixtures":[]}`) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			d, raw := example(t)
			test.mutate(&d, &raw)
			r := CheckReady(d, raw, Pins{})
			if r.Readiness != "NOT_READY" || r.FixtureTests != "NOT_RUN" || r.ImplementationTests != "NOT_RUN" {
				t.Fatalf("understated failure: %+v", r)
			}
			for _, diag := range r.Diagnostics {
				if diag.Code == test.code {
					return
				}
			}
			t.Fatalf("want diagnostic %s; got %+v", test.code, r.Diagnostics)
		})
	}
}

func TestPinsAndPlanningOnlyStates(t *testing.T) {
	d, raw := example(t)
	first := CheckReady(d, raw, Pins{})
	if first.Readiness != "READY" || first.Scenarios[0].Status != "PASS" || first.Scenarios[1].Status != "NOT_RUN" {
		t.Fatalf("%+v", first)
	}
	pins := Pins{first.SpecificationSHA256, first.FixtureManifestSHA256}
	if !pins.Valid() || CheckReady(d, raw, pins).ReviewedPins != "MATCH" {
		t.Fatal("valid pins not matched")
	}
	// No semantic change: exact fixture bytes still no longer match the review.
	reformatted := CheckReady(d, append(raw, '\n'), pins)
	if reformatted.ReviewedPins != "MISMATCH" || reformatted.FixtureTests != "NOT_RUN" {
		t.Fatalf("%+v", reformatted)
	}
	d.Specification.Objective += " Changed."
	if r := CheckReady(d, raw, pins); r.ReviewedPins != "MISMATCH" || r.Diagnostics[0].Code != "SPEC_REVIEWED_SPECIFICATION_MISMATCH" {
		t.Fatalf("%+v", r)
	}
	d.Scenarios = d.Scenarios[1:]
	d.OpenQuestions = []Question{{ID: "Q-1", Text: "How?", Blocking: true, Resolution: "Resolved."}}
	if r := CheckReady(d, nil, Pins{}); r.Readiness != "READY" || r.FixtureTests != "NOT_RUN" {
		t.Fatalf("%+v", r)
	}
}

func TestStrictDocumentInput(t *testing.T) {
	for _, raw := range [][]byte{
		[]byte(`{"schema_version":1,"schema_version":1}`), []byte(`{"schema_version":1,"SCHEMA_VERSION":1}`),
		[]byte(`{"schema_version":"1"}`), []byte(`{"schema_version":3}`), []byte(`{"schema_version":1} {}`),
		[]byte(`{"schema_version":1,"specification":{"objective":"a","Objective":"b"}}`),
		[]byte(`{"schema_version":1,"specification":{"objective":"a","objectiv\u0065":"b"}}`),
		[]byte(`{"schema_version":1,"scenarios":[null]}`), []byte(`{"schema_version":1,"scenarios":null}`),
		[]byte(`{"schema_version":1,"scenarios":[{"check":{"expected":[null]}}]}`),
		[]byte(`{"schema_version":1,"scenarios":[{"check":{"path":"../foreign.txt"}}]}`),
		[]byte(`{"schema_version":1,"specification":{"objective":{}`),
		append([]byte(`{"schema_version":1}`), 0xff), bytes.Repeat([]byte(" "), MaxInputBytes+1),
	} {
		if _, err := DecodeDocument(raw); err == nil {
			t.Fatalf("unexpected success for %q", raw[:min(len(raw), 80)])
		}
	}
	d, _ := example(t)
	raw, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeDocument(raw); err != nil {
		t.Fatal(err)
	}
}

func TestReadInputBoundaries(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "input")
	if _, err := ReadInput(d); err == nil {
		t.Fatal("accepted directory")
	}
	for _, size := range []int{0, MaxInputBytes, MaxInputBytes + 1} {
		if err := os.WriteFile(p, make([]byte, size), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := ReadInput(p)
		if size <= MaxInputBytes && (err != nil || len(got) != size || got == nil) {
			t.Fatalf("size=%d len=%d err=%v", size, len(got), err)
		}
		if size > MaxInputBytes && err == nil {
			t.Fatal("accepted oversized file")
		}
	}
	link := filepath.Join(d, "link")
	if os.Symlink(p, link) == nil {
		if _, err := ReadInput(link); err == nil {
			t.Fatal("accepted symlink")
		}
	}
}

func TestRejectUnpairedUnicodeSurrogates(t *testing.T) {
	d, fixture := example(t)
	d.Specification.Objective = "Reviewed replacement: �"
	clean := CheckReady(d, fixture, Pins{})
	pins := Pins{clean.SpecificationSHA256, clean.FixtureManifestSHA256}
	if !pins.Valid() || clean.Readiness != "READY" {
		t.Fatalf("control document is not ready: %+v", clean)
	}
	source, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{`\ud800`, `\udfff`, `\ud800\u0041`, `\ud800\ud800`, `\ud800\\udc00`} {
		raw := bytes.Replace(source, []byte("�"), []byte(invalid), 1)
		if parsed, err := DecodeDocument(raw); err == nil {
			t.Errorf("document accepted %q; reviewed_pins=%s", invalid, CheckReady(parsed, fixture, pins).ReviewedPins)
		}
		// Replace the array value, keeping the wire key intact.
		altered := bytes.Replace(fixture, []byte(`["id", "name"]`), []byte(`["`+invalid+`", "name"]`), 1)
		if bytes.Equal(altered, fixture) {
			t.Fatal("fixture did not change")
		}
		if r := CheckReady(d, altered, Pins{}); r.FixtureTests != "NOT_RUN" || len(r.Diagnostics) != 1 || r.Diagnostics[0].Code != "SPEC_FIXTURE_INPUT_INVALID" {
			t.Errorf("fixture accepted invalid Unicode %q: %+v", invalid, r)
		}
	}
	for _, valid := range []string{`\ufffd`, `\uFFFD`, `\uD83D\uDE00`, `\\ud800`, `\\\uD83D\uDE00`} {
		raw := bytes.Replace(source, []byte("�"), []byte(valid), 1)
		if _, err := DecodeDocument(raw); err != nil {
			t.Errorf("document rejected valid Unicode/escape %q: %v", valid, err)
		}
	}
}
