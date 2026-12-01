package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func planningExample(t *testing.T, filename string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "examples", filename))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func planningFile(t *testing.T, dir, name string, raw []byte) string {
	t.Helper()
	file := filepath.Join(dir, name)
	if err := os.WriteFile(file, raw, 0600); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestSpecCheckOffline(t *testing.T) {
	plan := planningExample(t, "pre-contract-csv.json")
	fixture := planningExample(t, "pre-contract-csv-fixtures.json")
	dir := t.TempDir()
	doc := planningFile(t, dir, "doc.json", plan)
	bundle := planningFile(t, dir, "data.json", fixture)
	t.Setenv("PATH", dir) // No Git, shell, or proof executable can be found.
	args := []string{"spec", "check", "--file", doc, "--fixtures", bundle, "--ready", "--format", "json"}
	invoke := func(args []string, want int) (string, map[string]any) {
		t.Helper()
		var out, errOut bytes.Buffer
		if code := run(args, &out, &errOut); code != want || errOut.Len() != 0 {
			t.Fatalf("args=%v code=%d want=%d stdout=%s stderr=%s", args, code, want, out.String(), errOut.String())
		}
		var decoded map[string]any
		if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
			t.Fatal(err)
		}
		return out.String(), decoded
	}
	first, ready := invoke(args, exitPass)
	second, _ := invoke(args, exitPass)
	if first != second {
		t.Fatalf("non-deterministic JSON: %q vs %q", first, second)
	}
	assertJSONFields(t, ready, map[string]string{"readiness": "READY", "fixture_tests": "PASS", "implementation_tests": "NOT_RUN", "reviewed_pins": "NOT_CHECKED"})
	if files, err := os.ReadDir(dir); err != nil || len(files) != 2 {
		t.Fatalf("unexpected output files: %v %v", files, err)
	}
	for i, path := range []string{doc, bundle} {
		got, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, [][]byte{plan, fixture}[i]) {
			t.Fatalf("input changed: %s %v", path, err)
		}
	}

	pinned := append(append([]string{}, args...), "--specification-sha256", ready["specification_sha256"].(string),
		"--fixture-manifest-sha256", ready["fixture_manifest_sha256"].(string))
	_, matched := invoke(pinned, exitPass)
	assertJSONFields(t, matched, map[string]string{"reviewed_pins": "MATCH"})

	planningFile(t, dir, "data.json", bytes.Replace(fixture, []byte(`["id", "name"]`), []byte(`["name", "id"]`), 1))
	out, failed := invoke(args, exitValidationFailed)
	assertJSONFields(t, failed, map[string]string{"readiness": "NOT_READY", "fixture_tests": "FAIL", "implementation_tests": "NOT_RUN"})
	for _, want := range []string{"SPEC_FIXTURE_MISMATCH", "AC-HEADER", "CHECK-HEADER-ORDER"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %s: %s", want, out)
		}
	}
	if failed["specification_sha256"] != ready["specification_sha256"] || failed["fixture_manifest_sha256"] == ready["fixture_manifest_sha256"] {
		t.Fatalf("fixture mutation did not selectively change manifest: %v / %v", ready, failed)
	}
	_, stale := invoke(pinned, exitValidationFailed)
	assertJSONFields(t, stale, map[string]string{"reviewed_pins": "MISMATCH", "fixture_tests": "NOT_RUN"})
}

func TestSpecCLIOutcomes(t *testing.T) {
	dir := t.TempDir()
	doc := planningFile(t, dir, "draft.json", []byte(`{"schema_version":1}`))
	for _, tc := range []struct {
		name     string
		args     []string
		want     int
		contains string
	}{
		{"draft", []string{"check", "--file", doc}, exitPass, "DRAFT"},
		{"not ready", []string{"check", "--file", doc, "--ready"}, exitValidationFailed, "SPEC_SCENARIO_COUNT"},
		{"missing document", []string{"check", "--file", filepath.Join(dir, "absent")}, exitInvalidArtifact, "SPEC_UNREADABLE_DOCUMENT"},
		{"bad document", []string{"check", "--file", planningFile(t, dir, "bad.json", []byte(`{}`))}, exitInvalidArtifact, "SPEC_INVALID_DOCUMENT"},
		{"missing bundle", []string{"check", "--file", doc, "--ready", "--fixtures", filepath.Join(dir, "absent")}, exitInvalidArtifact, "SPEC_UNREADABLE_FIXTURES"},
		{"no subcommand", nil, exitUsage, "Usage:"},
		{"help", []string{"check", "--help"}, exitPass, "--ready"},
		{"unsupported flag", []string{"check", "--repo", dir}, exitUsage, "flag provided"},
		{"incomplete pin", []string{"check", "--file", doc, "--ready", "--specification-sha256", strings.Repeat("a", 64)}, exitUsage, "both lowercase"},
		{"empty pin", []string{"check", "--file", doc, "--ready", "--specification-sha256="}, exitUsage, "both lowercase"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if code := run(append([]string{"spec"}, tc.args...), &out, &errOut); code != tc.want || !strings.Contains(out.String()+errOut.String(), tc.contains) {
				t.Fatalf("code=%d want=%d; stdout=%s stderr=%s", code, tc.want, out.String(), errOut.String())
			}
		})
	}
}
