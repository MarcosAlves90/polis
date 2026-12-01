package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MarcosAlves90/polis/v6/internal/precontract"
	"github.com/MarcosAlves90/polis/v6/spec"
)

// This exercises the ordinary locked proof path with a real exporter assertion.
// The planning fixture intentionally passes even for the wrong implementation.
func TestSpecManualAdoptionKeepsImplementationProof(t *testing.T) {
	const correct = "id,name"
	const wrong = "name,id"
	for _, redGreen := range []bool{true, false} {
		name := "green-to-green"
		if redGreen {
			name = "red-to-green"
		}
		t.Run(name, func(t *testing.T) {
			repo := makeBuildRepo(t)
			doc, err := precontract.DecodeDocument(planningExample(t, "pre-contract-csv.json"))
			if err != nil {
				t.Fatal(err)
			}
			checked := precontract.CheckReady(doc, planningExample(t, "pre-contract-csv-fixtures.json"), precontract.Pins{})
			if checked.Readiness != "READY" || checked.ImplementationTests != "NOT_RUN" {
				t.Fatalf("unexpected planning state: %+v", checked)
			}
			export := func(header string, fields ...string) {
				planningFile(t, repo, "export.go", []byte(fmt.Sprintf("package polisfixture\nfunc Export(row map[string]string) string {\n return %q + row[%q] + \",\" + row[%q] + \"\\n\"\n}\n",
					header+"\n", fields[0], fields[1])))
			}
			regression := func() {
				planningFile(t, repo, "export_test.go", []byte(`package polisfixture
import ("encoding/csv";"strings";"testing";"slices")
func TestCSVHeader(t *testing.T){
  header,err:=csv.NewReader(strings.NewReader(Export(map[string]string{"name":"Ana","id":"7"}))).Read()
  if err!=nil || !slices.Equal(header,[]string{"id","name"}) {t.Fatalf("SC-HEADER-REGRESSION: unexpected header %v: %v",header,err)}
}
`))
			}
			if redGreen {
				export(wrong, "name", "id")
			} else {
				export(correct, "id", "name")
				regression()
			}
			cliGit(t, repo, "add", ".")
			cliGit(t, repo, "-c", "user.name=POLIS Test", "-c", "user.email=polis@example.invalid", "commit", "-m", "export baseline")
			commit := "test: preserve reviewed exporter contract"
			draftFile := cliDraftContract(t, repo, spec.CommitIntentDraftChangeContractSchemaVersion, &commit)
			raw, err := os.ReadFile(draftFile)
			if err != nil {
				t.Fatal(err)
			}
			var draft spec.ChangeContract
			if err := json.Unmarshal(raw, &draft); err != nil {
				t.Fatal(err)
			}
			draft.Specification = &doc.Specification
			draft.Regression.Command.Argv = []string{"go", "test", "-p=1", "./...", "-run", "^TestCSVHeader$"}
			draft.Scope = &spec.ChangeScope{AllowedPaths: []string{"export.go", "export_test.go"}}
			draft.TestScope = &spec.ChangeScope{AllowedPaths: []string{"export_test.go"}}
			if redGreen {
				draft.Kind = spec.ChangeKindFeature
				draft.Regression.Mode = spec.RegressionModeRedGreen
				baselineExit := 1
				draft.Regression.BaselineExitCode = &baselineExit
				draft.Regression.BaselineOutputContains = []string{"SC-HEADER-REGRESSION: unexpected header [name id]"}

			}
			raw, err = json.Marshal(draft)
			if err != nil {
				t.Fatal(err)
			}
			paths := t.TempDir()
			draftFile = planningFile(t, paths, "draft.json", raw)
			lock := filepath.Join(paths, "locked.json")
			var out, errOut bytes.Buffer
			if code := run([]string{"start", "--repo", repo, "--contract", draftFile, "--out", lock}, &out, &errOut); code != exitPass {
				t.Fatalf("start %d: %s %s", code, out.String(), errOut.String())
			}
			raw, err = os.ReadFile(lock)
			if err != nil {
				t.Fatal(err)
			}
			var locked spec.ChangeContract
			if err = json.Unmarshal(raw, &locked); err != nil || locked.BaselineLock == nil || locked.BaselineLock.SpecificationSHA256 != checked.SpecificationSHA256 {
				t.Fatalf("locked digest mismatch: %+v %v", locked.BaselineLock, err)
			}
			args := []string{"workspace", "validate", "--repo", repo, "--contract", lock, "--format", "json"}
			if redGreen {
				regression()
				patch := filepath.Join(paths, "regression.patch")
				runCLIJSON(t, "capture-red", "--repo", repo, "--contract", lock, "--out", patch, "--format", "json")
				args = append(args, "--regression-patch", patch)
			}
			export(wrong, "name", "id")
			out.Reset()
			errOut.Reset()
			if code := run(args, &out, &errOut); code != exitValidationFailed || !strings.Contains(errOut.String(), "SC-HEADER-REGRESSION: unexpected header [name id]") {
				t.Fatalf("wrong implementation did not fail its real regression: code=%d, %s, %s", code, out.String(), errOut.String())
			}
			export(correct, "id", "name")
			if !redGreen {
				f := filepath.Join(repo, "export.go")
				b, err := os.ReadFile(f)
				if err != nil {
					t.Fatal(err)
				}
				planningFile(t, repo, "export.go", append(b, []byte("// Preserve the reviewed CSV header.\n")...))
			}
			success := runCLIJSON(t, args...)
			assertJSONFields(t, success, map[string]string{"status": "PASS"})
		})
	}
}
