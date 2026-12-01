// Package precontract checks standalone specifications without a repository,
// proof execution, or filesystem access selected by document contents.
package precontract

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/MarcosAlves90/polis/v6/spec"
)

const (
	SchemaVersion  = 1
	MaxInputBytes  = 256 * 1024
	maxEntries     = 256
	implementation = "implementation"
	fixture        = "fixture"
	orderedStrings = "ordered_string_list"
)

type Document struct {
	SchemaVersion int                           `json:"schema_version"`
	Specification spec.DevelopmentSpecification `json:"specification"`
	Scenarios     []Scenario                    `json:"scenarios"`
	OpenQuestions []Question                    `json:"open_questions,omitempty"`
}

type Scenario struct {
	ID             string   `json:"id"`
	CriterionID    string   `json:"criterion_id"`
	RequirementIDs []string `json:"requirement_ids"`
	Kind           string   `json:"kind"`
	Input          string   `json:"input"`
	Action         string   `json:"action"`
	Outcome        string   `json:"outcome"`
	Check          *Check   `json:"check,omitempty"`
}

type Check struct {
	ID         string   `json:"id"`
	Comparator string   `json:"comparator"`
	FixtureID  string   `json:"fixture_id"`
	Expected   []string `json:"expected"`
}

type Question struct {
	ID         string `json:"id"`
	Text       string `json:"text"`
	Blocking   bool   `json:"blocking"`
	Resolution string `json:"resolution,omitempty"`
}

type FixtureBundle struct {
	SchemaVersion int           `json:"schema_version"`
	Fixtures      []FixtureData `json:"fixtures"`
}

type FixtureData struct {
	ID    string   `json:"id"`
	Value []string `json:"value"`
}

type Result struct {
	SchemaVersion         int              `json:"schema_version"`
	Readiness             string           `json:"readiness"`
	FixtureTests          string           `json:"fixture_tests"`
	ImplementationTests   string           `json:"implementation_tests"`
	ReviewedPins          string           `json:"reviewed_pins"`
	SpecificationSHA256   string           `json:"specification_sha256,omitempty"`
	FixtureManifestSHA256 string           `json:"fixture_manifest_sha256,omitempty"`
	Scenarios             []ScenarioResult `json:"scenarios"`
	Diagnostics           []Diagnostic     `json:"diagnostics"`
}

type ScenarioResult struct {
	ScenarioID  string `json:"scenario_id"`
	CriterionID string `json:"criterion_id"`
	Kind        string `json:"kind"`
	CheckID     string `json:"check_id,omitempty"`
	Status      string `json:"status"`
}

type Diagnostic struct {
	Code        string `json:"code"`
	Message     string `json:"message"`
	ScenarioID  string `json:"scenario_id,omitempty"`
	CriterionID string `json:"criterion_id,omitempty"`
	CheckID     string `json:"check_id,omitempty"`
}

// Pins are independently reviewed identities. A matched pin is not authorization.
type Pins struct {
	Specification   string
	FixtureManifest string
}

func NewResult() Result {
	return Result{SchemaVersion: SchemaVersion, Readiness: "DRAFT", FixtureTests: "NOT_RUN",
		ImplementationTests: "NOT_RUN", ReviewedPins: "NOT_CHECKED",
		Scenarios: []ScenarioResult{}, Diagnostics: []Diagnostic{}}
}

var idPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,63}$`)
var pinPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

func (p Pins) Supplied() bool { return p != (Pins{}) }
func (p Pins) Valid() bool {
	return pinPattern.MatchString(p.Specification) && pinPattern.MatchString(p.FixtureManifest)
}

func DecodeDocument(raw []byte) (Document, error) {
	var d Document
	err := decode(raw, &d)
	if err == nil && d.SchemaVersion != SchemaVersion {
		err = fmt.Errorf("unsupported specification schema_version %d; expected %d", d.SchemaVersion, SchemaVersion)
	}
	return d, err
}

func (r *Result) Add(code, message string) {
	r.Diagnostics = append(r.Diagnostics, Diagnostic{Code: code, Message: message})
}

func (r *Result) addScenario(code, message string, s Scenario) {
	diag := Diagnostic{Code: code, Message: message, ScenarioID: s.ID, CriterionID: s.CriterionID}
	if s.Check != nil {
		diag.CheckID = s.Check.ID
	}
	r.Diagnostics = append(r.Diagnostics, diag)
}

// CheckReady independently checks structure, fixture data, and optional pins.
// It never changes a scenario's implementation status from NOT_RUN.
func CheckReady(d Document, fixtureRaw []byte, pins Pins) Result {
	r := NewResult()
	r.Readiness = "NOT_READY"
	r.validateDocument(d)
	fixtures := r.validateFixtures(d.Scenarios, fixtureRaw)
	if len(r.Diagnostics) != 0 {
		return r
	}

	r.SpecificationSHA256, _ = d.Specification.SHA256() // This struct contains only JSON-native values.
	r.FixtureManifestSHA256 = manifestDigest(d.Scenarios, fixtureRaw)
	r.verifyPins(pins)
	if len(r.Diagnostics) != 0 {
		return r
	}

	for i, s := range d.Scenarios {
		if s.Kind != fixture {
			continue
		}
		if r.FixtureTests == "NOT_RUN" {
			r.FixtureTests = "PASS"
		}
		r.Scenarios[i].Status = "PASS"
		if !slices.Equal(s.Check.Expected, fixtures[s.Check.FixtureID]) {
			r.Scenarios[i].Status = "FAIL"
			r.FixtureTests = "FAIL"
			r.addScenario("SPEC_FIXTURE_MISMATCH", "actual fixture list does not match the expected ordered string list", s)
		}
	}
	if len(r.Diagnostics) == 0 {
		r.Readiness = "READY"
	}
	return r
}

func manifestDigest(s []Scenario, fixtureRaw []byte) string {
	var fixtureSHA string
	if fixtureRaw != nil {
		fixtureSHA = digest(fixtureRaw)
	}
	// Domain-separate this identity from the existing contract specification digest.
	payload := struct {
		Domain              string     `json:"domain"`
		Scenarios           []Scenario `json:"scenarios"`
		FixtureBundleSHA256 string     `json:"fixture_bundle_sha256,omitempty"`
	}{"polis-pre-contract-fixture-manifest-v1", s, fixtureSHA}
	b, _ := json.Marshal(payload)
	return digest(b)
}

func digest(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func (r *Result) verifyPins(pins Pins) {
	if !pins.Supplied() {
		return
	}
	r.ReviewedPins = "MISMATCH"
	if pins.Specification != r.SpecificationSHA256 {
		r.Add("SPEC_REVIEWED_SPECIFICATION_MISMATCH", "canonical specification does not match the reviewed digest")
	}
	if pins.FixtureManifest != r.FixtureManifestSHA256 {
		r.Add("SPEC_REVIEWED_MANIFEST_MISMATCH", "scenario/fixture manifest does not match the reviewed digest")
	}
	if len(r.Diagnostics) == 0 {
		r.ReviewedPins = "MATCH"
	}
}

func recordID(seen map[string]bool, id string) bool {
	key := strings.ToLower(id)
	if !idPattern.MatchString(id) || seen[key] {
		return false
	}
	seen[key] = true
	return true
}
