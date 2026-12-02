# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Document how coding agents select POLIS discovery, local validation, or artifact handoff without treating proof as approval. Include reproducible routing evaluation fixtures; no new CLI commands or client configuration changes.
- Add optional `--jobs 1..16` to `polis preflight` and `polis apply` for independent, explicitly parallel-safe project gates. Both commands remain serial by default and independently execute the same required proof and checks.
- Add optional `polis spec check` for authoring and validating [pre-contract specifications](docs/pre-contract-specifications.md) offline, without a Git checkout or Project Policy. Ready checks validate requirement traceability, blocking questions, and declared checks against independent fixtures. Separate digests support manual adoption into the existing Change Contract workflow; planning results are not implementation proof.
- Add explicit `--stream-output` live validation events to `polis gates`, `polis workspace validate`, and `polis build`: bounded sanitized stdout/stderr chunks, real stage transitions, and immediate gate results are written to stderr as `polis-live-v1` JSON Lines with `--format json`, or as `POLIS STAGE:`/`POLIS LIVE:`/`POLIS RESULT:` text lines otherwise. Final stdout results, evidence, manifests, and packages are unchanged.
- Add optional `--events-file` for agent hosts that buffer stderr: a new 0600 regular non-symlink file outside the target worktree mirrors the JSON Lines, with fail-closed path checks and presentation-only write-error handling. Raw command output is not redacted; documented usage requires a trusted consumer and cleanup.
- Make bounded parallel validation discoverable and explicitly opt-in: `polis init --parallel-safe <id>` records reviewed command gates only, `polis plan` reports declared eligibility/dependencies/overlap groups/reason codes in text and JSON, and `gates`, `workspace validate`, and `build` report measured overlap separately from the jobs bound. Gate-run manifests and external workspace reports carry an additive optional `concurrency` field; evidence, retained records, and package schemas remain unchanged.
- Document fail-closed concurrency reason codes, setup rules, and measured Darwin/arm64 Go 1.27.3 fixture results: two sleep-bound gates took 6.072s at jobs 1 and 3.059s at jobs 2 in the Go benchmark (max concurrency 1 vs 2); a real CLI gate run took 6.217s vs 3.194s. These fixture numbers do not promise a universal speedup.
- Make repository retention a fail-closed completeness requirement for full locked-change `workspace validate` and `build`: publish and reverify exact retained contract, optional plan, required Red proof, validation evidence, and a bounded `repository_validation` record before PASS, without retaining delivery packages or mutating Git state.
- Add `polis status` retention readiness states (`empty`, `incomplete`, `stale`, `ambiguous`, `complete`) with evidence paths and corrective actions, kept separate from the operational workflow state.

### Changed
- Reuse the identical producer fixture across consumer apply tests, keeping independent Git repositories, artifact copies, and full consumer revalidation.
- Verify the delivery archive once per `polis preflight` or `polis apply` invocation. With a detached signature, verify and consume the same bounded snapshot; apply still performs fresh verification and consumer checks.
- Streamline repository CI: run Linux functional tests once with project-wide coverage, keep the independent race and quality checks, smoke-test the native binaries already built, and split the complete Windows package suite into parallel shards under the same aggregate check.

## [6.12.0] - 2026-10-18

### Changed
- Preserve a caller-provided `POLIS_OUTSIDE` in the first-change quickstart, run `polis doctor` before workspace setup, and make the fast-test contract reject packages outside its exact existing allowlist.
- Initially defer SDD-0043 REQ-007 while no representative apply workload is available; the authorized follow-up now implements explicit root-help discovery and local-only simulated-flow coverage without claiming a production workload.
- Add an explicitly partial 21-package local test path, measured once at 10.70s on Darwin/Go 1.27.1; keep the complete CI, race, and coverage gates authoritative.
- Split the V6 usage manual into a short navigation index and focused operational references; keep embedded CLI help in one canonical command-reference document.
- Add a first-change quickstart that directs local coding agents to package-free workspace validation and remote producers to external disposable package delivery.
- Separate remote/web-agent `.polis` package handoff from local coding-agent `workspace validate`; build outputs are external-only, disposable, and no longer retained in repositories.

### Fixed
- Verify the final published `.polis` archive against its expected SHA-256 and original file identity, rejecting modified or replaced outputs before returning success.
- Keep package-output cleanup bound to the file identity originally created, so a replacement at the same name is not deleted by cleanup.
- Clear package result path and checksum when finalization or post-retention validation fails, instead of returning stale metadata for an archive that was removed.
- Revalidate the pinned package output after optional retention publication and remove the final archive through the pinned handle if the last validation detects relocation.
- Pin package output writes and cleanup to a validated directory handle; detect and clean observed symlink retargeting or directory relocation, verify the candidate through the same open file handle, and surface cleanup failures. Document that another process with filesystem access can still relocate the output after the final check or after build returns.
- Make consumer apply's temporary target-tree calculation tolerate ignored `.polis` directories and stage non-ignored untracked filenames literally, preserving the exact tracked/untracked inclusion and artifact-exclusion rules.

## [6.11.1] - 2026-10-10

### Added
- Add rule-derived `source` and `reason` provenance to `polis plan` version 4 for validation level, gate configuration/state, producer action, consumer requirements, dependency edges, and guarantees in JSON and text output. `polis init` records per-gate profile-default versus explicit-override origins in a separately committed `.polis/policy-provenance.json` manifest. Only declarations whose saved digests still match retain generated-profile attribution; legacy and changed policies fall back conservatively. Required dependencies, executor deferrals, and `not_applicable` statuses retain their effective-rule origins. Project Policy schema and package formats remain unchanged.
- Preserve explicit `--validation-level strict` and default-level intent in the optional init manifest without changing policy v3 field serialization. Share provenance resolution between plan and producer build, and bound committed Git blob reads before loading optional metadata.

## [6.11.0] - 2026-10-10

### Added
- Add opt-in `polis doctor --repo` diagnostics with optional `--policy` to validate repository policy, dependency order, gate working directories, output paths, and executable availability without executing project gates. Report static `PASS`, `BLOCKED`, and `FAIL` checks in text or JSON; inspect delegated `env` executables and reject ambiguous option parsing.
- Extend `polis status` into a unified workflow projection that accepts explicit external Policy, Change Contract, Implementation Plan, Red proof, workspace checkpoint, and package inputs while preserving automatic repository-retention discovery.
- Add agent-oriented `proven`, `stale_or_unproven`, and `missing` status projections so resumed workflows distinguish verified evidence from historical or incomplete state.
- Add stable machine-readable CLI failure diagnostics with error codes, categories, observed causes, affected operations, and remediation guidance for known gate, prerequisite, baseline, and Red-probe scope failures; sanitize prerequisite details without changing existing exit codes or text output.
- Add intermediate command progress that always reports the current action and its reason, including per-gate start events and structured JSON Lines progress for `--format json`.
- Add paired `started` and `completed` progress events for executing commands and launched gates, with stable scope/IDs, completion status, and elapsed milliseconds; preserve JSON result ordering and support concurrent gate execution.
- Add `--jobs <1..16>` to `polis build` and `polis workspace validate`, reusing the deterministic `parallel_safe` gate scheduler while keeping serial execution as the default.
- Add opt-in input-scoped `polis gates --reuse` for command gates declaring `input_paths_complete: true` and exhaustive `input_paths`; fingerprint in-scope files (including ignored files), Git metadata, dependencies, policy, and environment while retaining conservative global invalidation for other gates.
- Add portability validation for shell command-string wrappers and host-incompatible Project Policy commands before gate execution.
- Add a cross-platform Python multi-tool runner example that uses `sys.executable`, direct subprocess argv, explicit working directories, and fail-closed prerequisite checks.

### Changed
- Label nonempty `--environment-id` values as `environment_assurance: "caller_asserted"` in gate-run evidence and reuse/replay reports, clarify that environment identity is not verified or hermetic, and preserve compatibility with older checksummed records.
- Reduce baseline-proof subprocess overhead by batching Git object inspection/materialization and avoid redundant per-gate source snapshots when reuse is not active.
- Reduce large-baseline verification memory by comparing canonical TAR bytes without constructing a second full archive, and avoid copying package payloads when callers only request verification.
- Stream offline executable packaging, bundle verification, and output hashing so export no longer keeps or rereads whole executable/member payloads in memory.
- Reduce release distribution size by stripping Go debug/symbol data from release binaries and Deflate-compressing deterministic offline ZIP members.
- Compose `environment.mode=clean` from an empty POLIS base, present Windows structural bootstrap variables, and the explicit policy allowlist, with case-insensitive Windows matching and deterministic deduplication.
- Reject selected Windows environment-name collisions with conflicting values; continue omitting absent structural variables and all unapproved ambient variables.

### Fixed
- Avoid creating `__pycache__` inside the source checkout when running the Python validation-runner integration tests.
- Invalidate input-scoped gate reuse when directory topology changes within declared input paths, including empty subdirectories.

## [6.10.0] - 2026-10-04

### Added
- Add `polis workspace validate` for complete agent-native workspace validation with an external checkpoint report and no `.polis` package creation.
- Add `polis workspace status` to compare a saved checkpoint with current source, contract, and effective policy identities without rerunning gates.
- Add detailed operational instructions to `polis help <command>` and per-command `-h`/`--help` aliases, with one canonical embedded guide.
- Add input-bound, checksummed gate-run manifests, explicit and affected gate selection, valid-evidence reuse, inspection, and fresh replay execution to `polis gates`.
- Add a validated 1..16 jobs bound and explicit policy `parallel_safe` and `input_paths` declarations while preserving complete delivery validation.

### Fixed
- Block dependent gates after unsuccessful prerequisites without suppressing unrelated gate results; emit outcomes in stable plan order.
- Escape manifest-derived text in `polis gates --inspect-run` output to prevent raw terminal control sequences from altering display.
- Bound committed-policy blob reads and ignore Git replacement refs in workspace status, preventing replacement-ref changes from bypassing the policy size limit.

## [6.9.0] - 2026-09-28

### Added
- Add `polis status` to summarize persisted strict-development workflow evidence and identify the next valid action without treating incomplete evidence as proof.
- Add committed repository artifact-retention preferences and content-addressed copies for generated contracts, plans, proofs, validation evidence, and delivery packages.
- Add `polis gates` to run configured Project Policy gates without building or verifying a delivery artifact.
- Add `polis check-red-scope` to preflight proposed Red probe paths against a locked Change Contract without executing the probe or capturing proof.

### Changed
- Support complete, identity-checked locked baselines up to 128 MiB with coordinated 256 MiB package bounds, so supported large baselines reach configured gates.

### Fixed
- Distinguish missing command prerequisites from failed checks in regression and project gate reports, and state when intended checks did not run.
- Report unprocessable locked baselines as baseline constraints with producer gates explicitly not run.
- Add actionable, structured diagnostics to baseline-size, capture-red scope, and project-gate failures, with equivalent text and JSON output.
- Identify the `test_scope.allowed_paths` rule for every path rejected during `capture-red`.

## [6.8.1] - 2026-09-24

### Fixed

- Report the current release version in `polis doctor`.

## [6.8.0] - 2026-09-24

### Added

- Add optional contract-bound Implementation Plan schema v1 and `polis implementation-plan`, with deterministic steps, scope and baseline binding, dependency ordering, and project-gate validation.
- Validate an explicitly supplied Implementation Plan during `capture-red` and `build`; planned builds use package format v6 with the exact plan bytes as a ninth checksummed member, manifest digest, and inspect traceability.
- Add optional artifact-bound commit messages and consumer-authorized `none`, `prompt`, and `auto` apply modes that commit exactly the validated consumer tree.
- Add repeatable `--defer-gate` support to plan/build, with canonical gate selection, dependency-closure checks, and explicit producer/consumer responsibility reports.
- Add Evidence v3 deferred-gate inventory and `DEFERRED` status for new format-v5 and v6 packages while preserving Evidence v2 behavior for formats v2-v4.
- Report authenticated deferred obligations in verify/inspect and consumer gate outcomes in preflight/apply text and JSON.

### Changed

- Keep unplanned new packages on format v5 and use format v6 only when a plan is supplied; retain exact reader compatibility for formats v2-v5.
- Update current offline schemas, V6 specification, usage guide, and delivery-guide metadata for package v6 and Implementation Plan v1.
- Remove unowned schema `$id` values while retaining the standard JSON Schema `$schema` declarations.
- Require planned artifacts to cover every enabled Project Policy gate exactly once, report test, implementation, and proof traceability separately, and use the same canonical step-ID rule in the schema and decoder.

## [6.7.0] - 2026-09-17

### Added

- Add package format v4 with an authenticated, bounded `polis/polis-baseline.tar` containing the locked producer commit and complete tree/blob closure so permissive consumers can replay development proof without importing producer history into their repository.
- Validate v4 baseline portability during producer build by replaying locked development proof from the materialized embedded snapshot; commands that require omitted refs or parent history now fail before artifact publication.
- Validate embedded Git objects with native Git semantics and reject projected baseline members over 32 MiB before loading full object payloads.
- Align the canonical manifest JSON Schema with package format v4 and mandatory `baseline_sha256`.
- Add explicit `--allow-missing-baseline-proof` authorization for exceptional permissive consumption of historical artifacts whose producer baseline cannot be established, with stable text/JSON reporting of the proof source, override state, and bypassed guarantees.

### Changed

- Separate baseline-proof storage from consumer target validation so embedded producer proof can execute in temporary Git state while target validation continues against the actual consumer repository.
- Centralize version-specific package member inventories and size limits while retaining exact seven-member v2/v3 compatibility.

### Security

- Keep malformed embedded baselines, dirty consumers, payload conflicts, scope failures, target-validation failures, and transactional post-apply mismatches fail-closed even when the missing-baseline override is explicitly supplied.
- Verify embedded object identity, complete tree/blob closure, canonical tar encoding, SHA-1/SHA-256 object format, manifest/checksum binding, and the locked base tree before baseline material is used.

## [6.6.0] - 2026-09-16

### Added

- Add explicit consumer `--baseline-mode strict|compatible|permissive` to `polis preflight` and `polis apply`, preserving exact-base behavior by default while allowing controlled compatibility validation on divergent consumer commits.
- Add deterministic rebased consumer target-tree validation, ancestry-aware compatible admission, explicit permissive risk reporting, and regression coverage for safe descendant, non-descendant, conflict, and read-only preflight scenarios.

### Changed

- Separate consumer baseline compatibility admission from isolated payload execution so relaxed modes retain locked-base development proof, scope validation, packaged-policy execution, `git apply --check`, clean-state requirements, and transactional post-apply tree verification.

## [6.5.0] - 2026-09-13

### Added

- Add Linux amd64 and Windows amd64 offline POLIS bundles to every release alongside the native host bundle.

### Changed

- Allow `polis export` to package an explicit executable and target runtime without executing the embedded binary.

## [6.4.0] - 2026-09-12

### Added

- Add the read-only `polis help` command with command-specific syntax and top-level `-h`/`--help` aliases.

## [6.3.1] - 2026-09-11

### Changed

- Restructure the README as a concise landing page and move operational V6 reference material into `docs/usage.md`.

### Fixed

- Make the offline-bundle CLI test accept the native Windows executable member name, `bin/polis.exe`.

## [6.3.0] - 2026-09-11

### Added

- Add `polis export` to generate a self-contained, checksummed offline runtime bundle with the native V6 executable, specification, schemas, and usage guidance for coding agents without language runtimes or internet access.
- Make the GitHub release flow build and upload the matching native offline bundle and release-level `SHA256SUMS` asset automatically for every release.

## [6.2.0] - 2026-09-10

### Added

- Add policy dependency graph linting with explicit `depends_on` edges, built-in essential dependencies, deterministic topological execution order, and fail-closed rejection of disabled dependencies.

## [6.1.0] - 2026-09-09

### Added

- Add the canonical V6 zero-residue workflow with explicit external Project Policy input for `polis start --policy` and `polis build --policy`, allowing target repositories to operate without a committed `.polis/policy.json`.
- Add end-to-end zero-residue validation proving successful execution preserves `HEAD`, the real index, refs, Git configuration, linked-worktree administration, and persistent Git objects while leaving only the intended product payload.
- Add configurable `strict`, `standard`, and `minimal` validation reinforcement levels, selective project-gate disabling, and per-execution evidence of the effective gate inventory.
- Add the read-only `polis plan` command and `internal/policyplan` module to compile effective policies into explicit commands, gate inventories, mandatory invariants, and guarantee summaries.

### Changed

- Make schema-v4 consumers validate with the Project Policy packaged in the artifact and keep temporary validation state plus default apply evidence outside the target repository; committed `.polis/policy.json` remains available only as a compatibility path.
- Propagate the effective validation level and enabled/disabled project gates through initialization, start, build, verify, inspect, preflight, and apply output.

### Fixed

- Allow V6 producer `build` to package descendant post-`start` commits from the locked baseline while preserving exact `capture-red` and consumer baseline rejection; non-descendant producer history still fails closed.

## [6.0.0] - 2026-09-06

### Added

- Add strict Change Contract schema v3 as the specification draft consumed by mandatory `polis start`, with explicit test scope, requirement-to-acceptance proof traceability, and Red-to-Green semantics for features and defects.
- Add Green-to-Green characterization proof for strict `behavior_preserving` changes, requiring the same explicit characterization command to pass on baseline and target without a regression patch.
- Add `polis start` and locked strict Change Contract schema v4 (`strict_sdd_tdd_v2`) to bind the Specification and committed Project Policy to an exact clean Git baseline before implementation.
- Add versioned Change Contract JSON Schemas for v1-v4 and an aggregate supported-schema entrypoint.
- Add traceability output to `polis inspect` as deterministic `REQ -> AC -> regression` links.

### Changed

- Make locked Change Contract schema v4 mandatory for every new POLIS V6 build; schema v1-v3 remain read-compatible but cannot produce a new V6 artifact.
- Require `polis capture-red` to use a schema-v4 contract produced by `polis start`, closing the unlocked schema-v3 producer path.
- Migrate the Go module and repository-owned imports to `github.com/MarcosAlves90/polis/v6` and set CLI release metadata to `6.0.0`.
- Generalize baseline proof execution so strict Red-to-Green and Green-to-Green workflows share one explicit proof model while retaining legacy v1/v2 semantics.
- Revalidate schema-v4 baseline locks during `capture-red`, producer build, consumer preflight, and consumer apply; offline verification checks only lock facts provable from artifact bytes.
- Generalize strict captured-test immutability to all strict schemas instead of coupling it to schema v3.
- Update the End-to-End Guide and README to describe the strict SDD/TDD workflow while keeping Change Contract v2 supported.

### Security

- Locked strict development fails closed on Git commit/tree, committed policy, or Specification drift between `polis start` and later proof/build/consumer transitions.
- Strict Red tests cannot be weakened, replaced, or removed after capture while retaining a valid delivery proof.

## [5.0.1] - 2026-08-31

### Changed

- Migrated the repository's committed `.polis/policy.json` from schema v2 to schema v3 with explicit clean environment contracts while preserving existing gate commands, timeouts, coverage threshold, and gate semantics.
- Updated the committed security-gate rationale to the canonical V5 wording and removed the obsolete alpha reference.
- Set the CLI release metadata to `5.0.1` instead of the lingering `5.0.0-dev` development version.

### Fixed

- Allow repositories without a root-level `go.mod` to create a schema-v3 POLIS policy through explicit `--profile custom` direct-argv test and coverage inputs, supported coverage adapter/report selection, and an optional threshold.
- Preserve literal argv elements, keep `--profile auto` fail-closed and the canonical Go profile unchanged, reject custom-only inputs outside `custom`, and support mutation-free `--dry-run` initialization.

## [5.0.0] - 2026-08-30

### Added

- Add `scripts/github-release.sh` for explicit local-direct GitHub Release publication with default/custom `gh`, verified tags, optional frozen assets, SHA-256 manifests, and post-publication verification.
- Add `docs/releases.md` with the release preflight, publication boundary, GitHub CLI override, release notes, assets, and safety contract.
- POLIS V5 portable trust-boundary contracts: package format v3, Project Policy v3, Change Contract v2, and Evidence v2 while retaining V4 schema compatibility for migration.
- Bounded `.polis` parsing with explicit archive/member limits and fuzz targets for package paths and contract decoders.
- Change Contract scope enforcement through `scope.allowed_paths` on producer build and consumer isolated validation.
- Explicit command-environment contracts with clean allowlisting and environment metadata that never serializes variable values.
- Digested command evidence with byte counts, SHA-256, truncation flags, and semantic Red-state oracle events instead of raw stdout/stderr in format v3.
- `polis preflight` for full consumer validation without applying the payload and `polis inspect` for validated artifact metadata.
- Stable JSON output for automation-oriented CLI commands and categorized exit codes for artifact, baseline, validation, and apply failures.
- Detached `ed25519-sha256-v1` signatures whose trust root is supplied by the consumer.
- LCOV and Cobertura line-coverage adapters in addition to Go coverprofile.
- SDD/TDD 0023 and POLIS Specification v2 for the V5 contracts.
- Versioned `.polis/policy.json` so the repository carries its canonical validation policy, including complete tests, strict project-wide coverage above 80%, vet, build, and module-integrity gates.
- Local SonarQube configuration through `sonar-project.properties`, importing the same Go coverage profile used by POLIS from `.polis/coverage.out`.
- `scripts/sonar-local.sh` for local SonarQube Server analysis: it generates the canonical Go coverage profile before running `sonar-scanner`, defaults `SONAR_HOST_URL` to `http://localhost:9000`, and keeps authentication in `SONAR_TOKEN`.
- SDD/TDD records for the post-V4 maintainability, duplication, and SonarQube remediation work included in V5.

### Changed

- Migrated the Go module and active installation contract to `github.com/MarcosAlves90/polis/v5`.
- New `polis init` Go policies emit schema v3 with explicit clean environment contracts.
- Runtime command output capture is bounded to 1 MiB per stream while full-stream digests and byte counts are retained.
- Reduced cognitive complexity in package build/apply/verify, red-capture, policy, evidence, change-contract, and coverage code paths by decomposing large routines into focused helpers.
- Replaced repeated literals reported by SonarQube with shared constants while preserving rendered error messages.
- Replaced an excessive-parameter isolated-validation function with typed validation input.
- Consolidated duplicated Git execution, temporary worktree/index handling, tree inspection, isolated validation, external-file reads, and strict JSON EOF validation into shared internal packages.
- Centralized wrapped Git/isolation error formatting to prevent repeated `go:S1192` findings after the duplication refactor.
- Ignored disposable local SonarQube/SonarScanner state in `.scannerwork/`, `.sonar/`, and `.sonarlint/`.

### Security

- Artifact consumption now rejects oversized archives/members before unbounded reads.
- V5 scope contracts prevent a package from changing repository paths outside its declared authorization boundary.
- V5 evidence no longer persists raw command output by default, reducing accidental secret disclosure from tool output.

### Fixed

- Removed the remaining V5 Sonar maintainability findings in CLI and coverage-policy code by centralizing repeated labels/help text and decomposing cognitive-complexity hotspots without changing observable behavior.
- Increased behavioral/error-path coverage margin after a Go 1.27 consumer exposed toolchain-dependent `go-coverprofile-v1` instrumentation drift that could move the same source tree across the strict 80% gate.
- Added regression coverage for malformed coverage reports, digested evidence, CLI fail-closed paths, and detached-signature boundary failures without weakening the coverage threshold.
- Removed the SonarQube maintainability findings identified after the V4 release, including cognitive-complexity, duplicated-literal, and excessive-parameter findings.
- Reduced structural code duplication without using Sonar CPD exclusions.
- Corrected the residual duplicated policy error literal and the later duplicated wrapped-error format introduced during refactoring.

## [4.0.0] - 2026-08-29

### Added

- POLIS V4 deterministic software-delivery protocol and Go CLI.
- `doctor`, `init`, `capture-red`, `build`, `verify`, and `apply` command flows.
- Package format v2 with the canonical manifest, policy, change contract, regression patch, payload patch, evidence stream, and checksums inventory.
- Project Policy schema v2 and Change Contract schema v1.
- Deterministic producer and consumer validation with exact target-tree verification.
- Defect delivery support with reproducible Red-to-Green evidence.
- Strict project-wide line coverage gate requiring coverage greater than 80%.
- Transactional apply behavior that validates in isolation and preserves the repository `HEAD` and index while applying the target to the working tree.
- Canonical physical-path and symlink boundary validation through `internal/pathguard`.
- Cross-platform validation workflow for Linux, macOS, and Windows.
- Native macOS validation evidence and deterministic Windows Git fixture handling.
- Cross-platform terminal installation documentation and POLIS project banner.
- SDD/TDD documentation covering the V4 protocol, policy execution, package building, transactional apply, coverage, policy initialization, change contracts, red capture, path boundaries, release preparation, CI, portability, and installation.

### Changed

- Migrated the Go module and all repository-owned imports to the semantic major-version path `github.com/MarcosAlves90/polis/v4`.
- Updated public installation commands to `go install github.com/MarcosAlves90/polis/v4/cmd/polis@latest`.

### Fixed

- Aligned the Go module identity with the repository before the V4 semantic import-path migration.
- Made Git-based CI fixtures deterministic across Windows line-ending behavior.

[Unreleased]: https://github.com/MarcosAlves90/polis/compare/v6.12.0...HEAD
[6.12.0]: https://github.com/MarcosAlves90/polis/compare/v6.11.1...v6.12.0
[6.11.1]: https://github.com/MarcosAlves90/polis/compare/v6.11.0...v6.11.1
[6.11.0]: https://github.com/MarcosAlves90/polis/compare/v6.10.0...v6.11.0
[6.10.0]: https://github.com/MarcosAlves90/polis/compare/v6.9.0...v6.10.0
[6.9.0]: https://github.com/MarcosAlves90/polis/compare/v6.8.1...v6.9.0
[6.8.1]: https://github.com/MarcosAlves90/polis/compare/v6.8.0...v6.8.1
[6.8.0]: https://github.com/MarcosAlves90/polis/compare/v6.7.0...v6.8.0
[6.7.0]: https://github.com/MarcosAlves90/polis/compare/v6.6.0...v6.7.0
[6.6.0]: https://github.com/MarcosAlves90/polis/compare/v6.5.0...v6.6.0
[6.5.0]: https://github.com/MarcosAlves90/polis/compare/v6.4.0...v6.5.0
[6.4.0]: https://github.com/MarcosAlves90/polis/compare/v6.3.1...v6.4.0
[6.3.1]: https://github.com/MarcosAlves90/polis/compare/v6.3.0...v6.3.1
[6.3.0]: https://github.com/MarcosAlves90/polis/compare/v6.2.0...v6.3.0
[6.2.0]: https://github.com/MarcosAlves90/polis/compare/v6.1.0...v6.2.0
[6.1.0]: https://github.com/MarcosAlves90/polis/compare/v6.0.0...v6.1.0
[6.0.0]: https://github.com/MarcosAlves90/polis/compare/v5.0.1...v6.0.0
[5.0.1]: https://github.com/MarcosAlves90/polis/compare/v5.0.0...v5.0.1
[5.0.0]: https://github.com/MarcosAlves90/polis/compare/v4.0.0...v5.0.0
[4.0.0]: https://github.com/MarcosAlves90/polis/releases/tag/v4.0.0
