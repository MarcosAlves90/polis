package precontract

import (
	"fmt"
	"slices"
	"strings"

	"github.com/MarcosAlves90/polis/v6/spec"
)

func (r *Result) validateDocument(d Document) {
	if err := d.Specification.Validate(); err != nil {
		r.Add("SPEC_INVALID_CANONICAL", err.Error())
	}
	r.validateCanonicalIDs(d.Specification)
	r.validateQuestions(d.OpenQuestions)
	if len(d.Scenarios) == 0 || len(d.Scenarios) > maxEntries {
		r.Add("SPEC_SCENARIO_COUNT", fmt.Sprintf("scenarios must contain 1 to %d entries", maxEntries))
		return
	}
	criteria := make(map[string][]string)
	for _, c := range d.Specification.AcceptanceCriteria {
		criteria[c.ID] = c.Requirements
	}
	seen := make(map[string]bool)
	checks := make(map[string]bool)
	future := make(map[string]bool)
	for _, s := range d.Scenarios {
		r.Scenarios = append(r.Scenarios, ScenarioResult{ScenarioID: s.ID, CriterionID: s.CriterionID, Kind: s.Kind, Status: "NOT_RUN"})
		if !recordID(seen, s.ID) {
			r.addScenario("SPEC_SCENARIO_ID", "scenario ID is invalid or duplicated", s)
		}
		reqs, exists := criteria[s.CriterionID]
		if !exists || !sameRequirements(reqs, s.RequirementIDs) {
			r.addScenario("SPEC_SCENARIO_TRACE", "scenario must name an existing criterion and exactly its distinct requirement IDs", s)
		}
		if empty(s.Input) || empty(s.Action) || empty(s.Outcome) {
			r.addScenario("SPEC_SCENARIO_OUTCOME", "provide a concrete input, action and observable outcome", s)
		}
		switch s.Kind {
		case implementation:
			future[s.CriterionID] = true
			if s.Check != nil {
				r.addScenario("SPEC_IMPLEMENTATION_CHECK", "implementation scenarios cannot declare a fixture check", s)
			}
		case fixture:
			r.validateCheck(s, checks)
		default:
			r.addScenario("SPEC_SCENARIO_KIND", "unsupported scenario kind", s)
		}
	}
	for _, c := range d.Specification.AcceptanceCriteria {
		if !future[c.ID] {
			r.Diagnostics = append(r.Diagnostics, Diagnostic{Code: "SPEC_UNCOVERED_CRITERION", CriterionID: c.ID, Message: "criterion has no future implementation scenario"})
		}
	}
}

func (r *Result) validateCanonicalIDs(d spec.DevelopmentSpecification) {
	seen := make(map[string]bool)
	for _, list := range [][]spec.SpecificationClause{d.Requirements, d.Invariants, d.ForbiddenStates, d.Inputs, d.Outputs, d.FailureSemantics} {
		for _, clause := range list {
			if !recordID(seen, clause.ID) {
				r.Add("SPEC_CANONICAL_ID", fmt.Sprintf("canonical clause ID %q is invalid or ambiguous", clause.ID))
				return
			}
		}
	}
	for _, c := range d.AcceptanceCriteria {
		if !recordID(seen, c.ID) {
			r.Add("SPEC_CANONICAL_ID", fmt.Sprintf("acceptance criterion ID %q is invalid or ambiguous", c.ID))
			return
		}
	}
}

func (r *Result) validateQuestions(questions []Question) {
	if len(questions) > maxEntries {
		r.Add("SPEC_QUESTION_COUNT", fmt.Sprintf("open_questions must contain at most %d entries", maxEntries))
		return
	}
	seen := make(map[string]bool)
	for _, q := range questions {
		if !recordID(seen, q.ID) || empty(q.Text) {
			r.Add("SPEC_QUESTION_INVALID", fmt.Sprintf("question %q needs a unique ID and nonempty text", q.ID))
		}
		if q.Blocking && empty(q.Resolution) {
			r.Add("SPEC_BLOCKING_QUESTION", fmt.Sprintf("question %q is still blocking", q.ID))
		}
	}
}

func (r *Result) validateCheck(s Scenario, seen map[string]bool) {
	c := s.Check
	if c == nil {
		r.addScenario("SPEC_MISSING_CHECK", "fixture scenario requires a check", s)
		return
	}
	r.Scenarios[len(r.Scenarios)-1].CheckID = c.ID
	if !recordID(seen, c.ID) || !idPattern.MatchString(c.FixtureID) {
		r.addScenario("SPEC_CHECK_ID", "check ID is invalid or duplicated, or fixture reference is not a logical ID", s)
	}
	if c.Comparator != orderedStrings {
		r.addScenario("SPEC_COMPARATOR_UNSUPPORTED", "only ordered_string_list is supported", s)
	}
	if !validStringList(c.Expected) {
		r.addScenario("SPEC_EXPECTATION_INVALID", "expected must be an explicit array of at most 256 strings", s)
	}
}

func (r *Result) validateFixtures(scenarios []Scenario, raw []byte) map[string][]string {
	if len(scenarios) > maxEntries {
		return nil
	}
	var bundle FixtureBundle
	if raw != nil {
		if err := decode(raw, &bundle); err != nil {
			r.Add("SPEC_FIXTURE_INPUT_INVALID", err.Error())
			return nil
		}
		if bundle.SchemaVersion != SchemaVersion || bundle.Fixtures == nil || len(bundle.Fixtures) > maxEntries {
			r.Add("SPEC_FIXTURE_INPUT_INVALID", "fixture bundle requires schema_version 1 and an explicit fixtures array with at most 256 entries")
			return nil
		}
	}
	values := make(map[string][]string)
	seen := make(map[string]bool)
	used := make(map[string]bool)
	for _, f := range bundle.Fixtures {
		if !recordID(seen, f.ID) || !validStringList(f.Value) {
			r.Add("SPEC_FIXTURE_INVALID", fmt.Sprintf("fixture %q needs a unique logical ID and an explicit array of at most 256 strings", f.ID))
			continue
		}
		values[f.ID] = f.Value
	}
	for _, s := range scenarios {
		if s.Kind != fixture || s.Check == nil {
			continue
		}
		id := s.Check.FixtureID
		used[id] = true
		if _, ok := values[id]; !ok {
			r.addScenario("SPEC_FIXTURE_MISSING", "referenced fixture data was not supplied", s)
		}
	}
	for _, f := range bundle.Fixtures {
		if _, ok := values[f.ID]; ok && !used[f.ID] {
			r.Add("SPEC_FIXTURE_UNUSED", fmt.Sprintf("fixture %q has no referencing check", f.ID))
		}
	}
	return values
}

func empty(s string) bool             { return strings.TrimSpace(s) == "" }
func validStringList(s []string) bool { return s != nil && len(s) <= maxEntries }

func sameRequirements(want, got []string) bool {
	if len(want) != len(got) {
		return false
	}
	w, g := slices.Clone(want), slices.Clone(got)
	slices.Sort(w)
	slices.Sort(g)
	return slices.Equal(w, g)
}
