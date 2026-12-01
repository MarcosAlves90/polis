# Optional pre-contract specifications

Write requirements before there is a checkout, Project Policy, change scope, or proof command.
The same author can resume later; a handoff is not required. This is not a prerequisite for
`polis start`, a substitute for a locked Change Contract, or a way to waive any validation.

## Author and check

Copy [the specification template](examples/pre-contract-csv.json) and, when applicable,
create [independent fixture data](examples/pre-contract-csv-fixtures.json) from a representative
sample or reference. A document uses the existing `DevelopmentSpecification` for normative
requirements. Each criterion needs an implementation scenario with its exact requirement IDs,
concrete input, action, and observable expected outcome. Use boundary and negative scenarios
when the requirements call for them. A fixture scenario describes a separate, runnable planning
check; it cannot stand in for an implementation scenario. POLIS does not rate the quality of prose.

```sh
polis spec check --file plan.json
polis spec check --file plan.json --ready --fixtures sample.json --format json
```

- Without `--ready`, the CLI only decodes the draft's shape and version. `DRAFT` (exit 0)
  does not imply that requirements, traceability or checks are complete.
- With `--ready`, the CLI checks the canonical specification, ID uniqueness, traceability,
  unresolved blocking questions, and declared fixtures. A missing or unrecognized mandatory
  check never passes. The only comparator, `ordered_string_list`, compares a separately supplied
  fixture's actual array, in order and case-sensitively, against the expected array. Change the sample
  from `["id","name"]` to `["name","id"]`: planning validation fails with the criterion and check IDs.
  The comparator cannot tell whether an author copied the expected data into the fixture; review its origin.
- Expected and actual lists may be empty, but must be explicit arrays, not null. Drafts and bundles
  use exact JSON property names; duplicate keys, aliases, unpaired Unicode surrogate escapes,
  trailing values and unknown versions are
  rejected. The two inputs are bounded at 256 KiB each. Scenario, question, fixture and list limits
  are 256. IDs are ASCII letters, numbers, hyphens or underscores, start with a letter, and
  are unique ignoring ASCII case within each namespace. References use their exact spellings.
  Fixture IDs are not paths. Missing and unused fixture entries are rejected.
- `readiness` is independent of `fixture_tests`, and `implementation_tests` is always
  `NOT_RUN`. No fixture check runs until structural validation and any supplied pins succeed.
  An implementation-only document can be ready with fixture tests `NOT_RUN`.
  Exit 2 is usage, 3 is invalid or unreadable document/unreadable fixture file, and 6 is a
  readiness or pin failure (including invalid fixture data). No repository, network, or scripts
  are required; calling `spec check` does not modify input files.

## Review and manually adopt

Record and review both hashes from a successful ready check. The first is the existing canonical
specification digest. The second covers canonical scenario metadata and, if supplied, the SHA-256
of the exact fixture bundle bytes. Reformatting the bundle invalidates that pin. Open-question
notes are not pinned acceptance rules; an unresolved blocking question still prevents readiness.
Digests attest to identity relative to independently trusted pins, not who reviewed or approved them.

```sh
polis spec check --file plan.json --ready --fixtures sample.json --format json \
  --specification-sha256 "$REVIEWED_SPEC_SHA256" \
  --fixture-manifest-sha256 "$REVIEWED_MANIFEST_SHA256"
```

When development is authorized, copy `specification` into the ordinary v5 Change Contract draft
and verify that the v6 lock from `polis start` records the reviewed `specification_sha256`.
Choose change kind, policy, scope, test scope and proof commands explicitly. Map each scenario to
a regression that calls the real implementation and asserts the observable result. In the CSV
example, a regression parses the actual exporter output; a deliberately reversed implementation
must fail that regression even if the planning fixture still passes. Do not use a scenario ID as a
substitute for a regression assertion. Keep fixture data planning-only unless its exact bytes
are captured through normal proof inputs; the contract digest does not bind the fixture bundle.
A changed adopted expectation requires review and a fresh check, plus the ordinary new-contract
and proof requirements for an already locked change.

Follow [normal development proof](development-proof.md) for Red-to-Green feature work and
Green-to-Green characterization of behavior-preserving work. No package/evidence format is
added, and no command is inferred or executed from draft prose.
