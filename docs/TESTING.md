# Testing Strategy

POLIS uses co-located Go unit and integration tests. The committed Project
Policy runs `go test ./...`, `go vet ./...`, `go build ./...`, and module
verification; project-wide line coverage must remain above 80%. The CI workflow
also runs the race detector and coverage checks. These existing gates remain
the acceptance bar for changes.

Large-baseline regression covers a complete locked TAR above the former 32 MiB
ceiling, producer gate execution, package verification, consumer admission,
and tamper rejection. A separate over-limit case checks that failure is
reported as a baseline constraint with producer gates not run. Package tests
keep archive and aggregate limits finite and preserve historical-format
verification.

Run `polis gates --repo .` to execute the committed configured gates locally
without building or verifying a delivery artifact. A passing gate report is
not package verification; delivery still uses `polis build` followed by
`polis verify`.

For a locked change whose target remains in the agent's current checkout, use
`polis workspace validate --repo . --contract <locked-contract>` to run the
same required proof and complete target/project validation without creating a
`.polis` package. Its optional external JSON report is a local checkpoint, not
an authenticated or portable delivery artifact; validate again after any later
workspace edit. `polis workspace status --repo . --contract <external-locked-contract>
--report <external-workspace-report>` compares the saved report's source,
contract, and policy identities without running gates. Status requires an external
locked contract and report; an explicit external policy is also read with a
bounded file-descriptor path. It always reports that current validation and report authentication are not established; use
`workspace validate` for fresh checks and `polis build`/`polis verify` when
delivery packaging is required.

Prerequisite diagnostics are tested with a direct command-not-found case,
nested missing dependency and environment cases, and real assertion failures
(including exit 127). Red regression tests ensure a blocked command cannot
pass a Red oracle with a matching exit code.

Red probe scope preflight tests cover exact and directory-prefix matches,
multiple rejected paths with their `test_scope.allowed_paths` rule, invalid
path and stale-baseline rejection, text/JSON output, and preservation of the
source repository. `capture-red` tests still validate actual patch paths and
verify that rejected probes produce no proof.

For repository artifact retention, unit tests cover strict manifest parsing,
HEAD/working-copy agreement, content-addressed atomic writes, path containment,
and Git status filtering. Integration tests use temporary committed Git
repositories to exercise producer behavior, retained inputs, compatibility
when the manifest is absent, and preservation of the real index and refs. CLI
tests verify text and JSON reporting across the producer commands.

Run the focused package tests during development, then run `go test ./...`,
`go test -race ./...`, project coverage, `go vet ./...`, `go build ./...`,
`go mod verify`, and the POLIS build/verify flow before delivery. A failing
test is fixed or removed; it is not skipped indefinitely.

Incremental gate tests cover exact category identities, index/worktree
changes, dependency closure, mapping fallbacks, valid reuse, missing identity,
dependency-output changes, version/environment invalidation, new replay
execution, empty selections, contract/baseline binding, source mutation,
bounded manifest parsing, tampering and secret-value exclusion. Scheduler
tests coordinate real child processes through external start/release files,
proving overlap, the concurrency bound, exclusive unsafe gates, prerequisite
completion, unrelated outcomes after failure and stable evidence order without
relying on elapsed-time comparisons. The race detector covers both seams.

## GitHub CI

- Linux runs the full functional suite once with project-wide coverage and the
  existing strict line-coverage threshold (>80%). The independent Quality gates
  job still checks formatting, vet, module integrity, and the full race suite.
- macOS runs the full uninstrumented suite. Windows runs the same native suite
  across three disjoint package shards: CLI, consumer apply, and everything
  else (including producer build). The selector uses the runner's actual
  `go list ./...`, so new packages are included automatically. The stable
  `Test (windows-latest)` check requires a successful result from each of the three independent jobs;
  a missing, skipped, cancelled, or failed shard cannot satisfy it.
- All three operating systems run `doctor` from the native binary just built.
  GitGuardian remains a separate repository check. Test caching does not replace
  executing the suites.

The [initial Windows baseline](https://github.com/MarcosAlves90/polis/actions/runs/46557089938/job/142334788324)
spent 536 seconds in `go test`, versus 49 seconds setting up Go and 10 seconds
building and running the CLI. Consumer apply, CLI, and producer build were the
longest Go packages in that run (371, 357, and 301 seconds, respectively). Those
package times overlap. Sharding aims to reduce elapsed time by giving these
suites separate runners; it does not reduce the number of Windows tests or
guarantee savings in runner minutes. This does not change consumer gate
execution, the POLIS policy, or any release workflow.
