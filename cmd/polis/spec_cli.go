package main

import (
	"flag"
	"fmt"
	"io"

	"github.com/MarcosAlves90/polis/v6/internal/precontract"
)

func runSpec(args []string, out, errOut io.Writer) int {
	if len(args) == 0 || args[0] != "check" {
		_ = runHelp([]string{"spec"}, errOut, errOut)
		return exitUsage
	}
	fs := flag.NewFlagSet("spec", flag.ContinueOnError)
	fs.SetOutput(errOut)
	document := fs.String("file", "", "standalone specification JSON file")
	fixtures := fs.String("fixtures", "", "independent fixture bundle JSON file (required when referenced)")
	ready := fs.Bool("ready", false, "enforce readiness and execute declared planning fixture checks")
	format := fs.String("format", "text", outputFormatHelp)
	specPin := fs.String("specification-sha256", "", "independently reviewed canonical specification digest")
	manifestPin := fs.String("fixture-manifest-sha256", "", "independently reviewed scenario and fixture manifest digest")
	if len(args) == 2 && (args[1] == "-h" || args[1] == "--help") {
		return runHelp([]string{"spec"}, out, errOut)
	}
	if err := fs.Parse(args[1:]); err != nil {
		return exitUsage
	}
	pins := precontract.Pins{Specification: *specPin, FixtureManifest: *manifestPin}
	pinFlags := false
	fs.Visit(func(x *flag.Flag) {
		if x.Name == "specification-sha256" || x.Name == "fixture-manifest-sha256" {
			pinFlags = true
		}
	})
	if fs.NArg() != 0 || *document == "" || !validFormat(*format) ||
		(!*ready && (*fixtures != "" || pinFlags)) || (pinFlags && !pins.Valid()) {
		return writeFailure(errOut, *format, "POLIS SPEC CHECK", exitUsage,
			fmt.Errorf("provide --file and a valid --format; --fixtures and both lowercase SHA-256 pins require --ready"))
	}

	result, code := checkStandaloneSpecification(*document, *fixtures, *ready, pins)
	if *format == "json" {
		writeJSON(out, result)
	} else {
		fmt.Fprintf(out, "POLIS SPEC CHECK: %s\nFixture tests: %s\nImplementation tests: %s\nReviewed pins: %s\n",
			result.Readiness, result.FixtureTests, result.ImplementationTests, result.ReviewedPins)
		if result.SpecificationSHA256 != "" {
			fmt.Fprintf(out, "Specification SHA-256: %s\nFixture manifest SHA-256: %s\n",
				result.SpecificationSHA256, result.FixtureManifestSHA256)
		}
		for _, d := range result.Diagnostics {
			fmt.Fprintf(out, "%s [scenario=%q criterion=%q check=%q]: %q\n", d.Code, d.ScenarioID, d.CriterionID, d.CheckID, d.Message)
		}
	}
	return code
}

func checkStandaloneSpecification(filename, fixtures string, ready bool, pins precontract.Pins) (precontract.Result, int) {
	r := precontract.NewResult()
	raw, err := precontract.ReadInput(filename)
	if err != nil {
		return invalidSpec(r, "SPEC_UNREADABLE_DOCUMENT", err)
	}
	document, err := precontract.DecodeDocument(raw)
	if err != nil {
		return invalidSpec(r, "SPEC_INVALID_DOCUMENT", err)
	}
	if !ready {
		return r, exitPass
	}
	var fixtureRaw []byte
	if fixtures != "" {
		fixtureRaw, err = precontract.ReadInput(fixtures)
		if err != nil {
			return invalidSpec(r, "SPEC_UNREADABLE_FIXTURES", err)
		}
	}
	r = precontract.CheckReady(document, fixtureRaw, pins)
	if r.Readiness != "READY" {
		return r, exitValidationFailed
	}
	return r, exitPass
}

func invalidSpec(r precontract.Result, code string, err error) (precontract.Result, int) {
	r.Readiness = "NOT_READY"
	r.Add(code, err.Error())
	return r, exitInvalidArtifact
}
