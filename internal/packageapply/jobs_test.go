package packageapply

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/MarcosAlves90/polis/v6/internal/policyexec"
	"github.com/MarcosAlves90/polis/v6/spec"
)

type consumeArtifact func(context.Context, string, string, Options) (Result, error)

func TestConsumerJobsRejectInvalidBoundsBeforeArtifactOrRepoRead(t *testing.T) {
	if jobs, err := consumerJobs(0); jobs != 1 || err != nil {
		t.Fatalf("zero-value options must remain serial: jobs=%d err=%v", jobs, err)
	}
	for name, consume := range map[string]consumeArtifact{"preflight": PreflightWithOptions, "apply": ApplyWithOptions} {
		for _, jobs := range []int{-1, policyexec.MaxJobs + 1} {
			t.Run(fmt.Sprintf("%s/%d", name, jobs), func(t *testing.T) {
				dir := t.TempDir()
				_, err := consume(context.Background(), filepath.Join(dir, "missing.polis"), filepath.Join(dir, "missing-repo"), Options{Jobs: jobs})
				if err == nil || err.Error() != policyexec.ValidateJobs(jobs).Error() {
					t.Fatalf("expected worker-bound error before I/O, got %v", err)
				}
			})
		}
	}
}

func consumerRendezvousPolicy(t *testing.T, dir string) []byte {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	var policy spec.Policy
	if err := json.Unmarshal(policyBytes(t), &policy); err != nil {
		t.Fatal(err)
	}
	for i := range policy.Gates {
		gate := &policy.Gates[i]
		switch gate.ID {
		case "test.complete", "lint", "dependency", "coverage":
			if gate.ID != "coverage" {
				gate.Mode, gate.Reason, gate.ParallelSafe = spec.GateModeCommand, nil, true
			}
			if gate.ID == "dependency" {
				gate.DependsOn = []string{"lint"}
			}
			gate.Command = &spec.CommandSpec{
				Argv: []string{exe, "-test.run=^TestConsumerGateProcess$", "--", dir, gate.ID},
				Cwd:  ".", TimeoutSeconds: 30, Environment: &spec.EnvironmentSpec{Mode: spec.EnvironmentModeInherit},
			}
		}
	}
	raw, err := json.Marshal(policy)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// TestConsumerGateProcess runs as a real child, not as a scheduler callback.
// A two-way rendezvous cannot pass unless both eligible commands are executing.
func TestConsumerGateProcess(t *testing.T) {
	args := os.Args
	if len(args) < 4 || args[len(args)-3] != "--" {
		return
	}
	dir, id := args[len(args)-2], args[len(args)-1]
	has := func(name string) bool {
		t.Helper()
		_, err := os.Stat(filepath.Join(dir, name))
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return err == nil
	}
	mark := func(name string) { writeFixtureFile(t, filepath.Join(dir, name), nil) }
	mark("started-" + id)
	switch id {
	case "test.complete", "lint":
		peer := "test.complete"
		if id == peer {
			peer = "lint"
		}
		if has("overlap") {
			deadline := time.Now().Add(8 * time.Second)
			for !has("started-" + peer) {
				if time.Now().After(deadline) {
					t.Fatal("eligible peer did not start")
				}
				time.Sleep(10 * time.Millisecond)
			}
		}
		if id == "lint" && has("fail-lint") {
			t.Fatal("controlled lint failure")
		}
	case "dependency":
		if !has("finished-lint") {
			t.Fatal("dependency ran before lint finished")
		}
	case "coverage":
		if !has("finished-test.complete") || (has("started-lint") && !has("finished-lint")) {
			t.Fatal("coverage overlapped an active command")
		}
		writeFixtureFile(t, filepath.Join(".polis", "coverage.out"), []byte("mode: set\nexample.com/polisfixture/calc.go:1.1,1.2 1 1\n"))
	default:
		t.Fatalf("unexpected fixture gate %q", id)
	}
	mark("finished-" + id)
}

func TestConsumerJobsLockedDefectParity(t *testing.T) {
	dir := t.TempDir()
	fixture := buildDefectFixtureWithPolicy(t, consumerRendezvousPolicy(t, dir))
	assertDefectPackage(t, fixture.built.Path)
	restoreDefectBaseline(t, fixture.repo)

	repo, artifact := fixture.repo, fixture.built.Path
	head := git(t, repo, "rev-parse", "HEAD")
	index := git(t, repo, "write-tree")
	worktrees := git(t, repo, "worktree", "list", "--porcelain")
	reset := func(t *testing.T, mode ...string) {
		t.Helper()
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if err := os.Remove(filepath.Join(dir, entry.Name())); err != nil {
				t.Fatal(err)
			}
		}
		for _, key := range mode {
			writeFixtureFile(t, filepath.Join(dir, key), nil)
		}
	}
	assertClean := func(t *testing.T) {
		t.Helper()
		if git(t, repo, "rev-parse", "HEAD") != head || git(t, repo, "write-tree") != index ||
			git(t, repo, "status", "--porcelain=v1", "--untracked-files=all") != "" ||
			git(t, repo, "worktree", "list", "--porcelain") != worktrees {
			t.Fatal("consumer Git state changed or an isolated worktree was left behind")
		}
	}

	for _, tc := range []struct {
		name    string
		run     consumeArtifact
		applies bool
	}{
		{"preflight", PreflightWithOptions, false},
		{"apply", ApplyWithOptions, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.applies {
				// The preceding preflight passed against the clean baseline.
				// Dirtying the real worktree must invalidate that result.
				path := filepath.Join(repo, "drift.txt")
				writeFixtureFile(t, path, []byte("unrelated consumer edit"))
				_, err := tc.run(context.Background(), artifact, repo, Options{Jobs: 2})
				if !errors.Is(err, ErrBaselineMismatch) {
					t.Fatalf("apply accepted drift after preflight: %v", err)
				}
				if data, err := os.ReadFile(path); err != nil || string(data) != "unrelated consumer edit" {
					t.Fatalf("apply changed consumer edit: %q, %v", data, err)
				}
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
				assertClean(t)
			}
			var serial Result
			for _, jobs := range []int{1, 2} {
				t.Run(fmt.Sprint(jobs), func(t *testing.T) {
					if jobs == 2 {
						reset(t, "overlap")
					} else {
						reset(t)
					}
					active := map[string]bool{}
					maximum := 0
					result, err := tc.run(context.Background(), artifact, repo, Options{
						Jobs: jobs,
						OnGateStart: func(gate spec.GatePolicy) {
							active[gate.ID] = true
							maximum = max(maximum, len(active))
							if active["coverage"] && len(active) > 1 {
								t.Error("coverage launched alongside another gate")
							}
						},
						OnGateComplete: func(gate spec.GatePolicy, _ policyexec.Outcome, _ int64) {
							delete(active, gate.ID)
						},
					})
					if err != nil || result.TargetTree != fixture.built.TargetTree || result.ConsumerValidationStatus != spec.StatusPass {
						t.Fatalf("result=%+v err=%v", result, err)
					}
					if maximum != max(1, jobs) || len(active) != 0 {
						t.Fatalf("jobs=%d max=%d remaining=%v", jobs, maximum, active)
					}
					if jobs == 1 {
						serial = result
					} else if !reflect.DeepEqual(serial, result) {
						t.Fatalf("serial and jobs=%d results differ:\n%+v\n%+v", jobs, serial, result)
					}
					if tc.applies {
						restoreDefectBaseline(t, repo)
					}
					assertClean(t)
				})
			}

			t.Run("failure", func(t *testing.T) {
				reset(t, "overlap", "fail-lint")
				outcomes := map[string]spec.Status{}
				_, err := tc.run(context.Background(), artifact, repo, Options{
					Jobs: 2,
					OnGateComplete: func(gate spec.GatePolicy, outcome policyexec.Outcome, _ int64) {
						outcomes[gate.ID] = outcome.Status
					},
				})
				if !errors.Is(err, ErrValidationFailed) || outcomes["lint"] != spec.StatusFail || outcomes["test.complete"] != spec.StatusPass {
					t.Fatalf("failing gate did not block consumer: %v", err)
				}
				if _, err := os.Stat(filepath.Join(dir, "started-dependency")); !os.IsNotExist(err) {
					t.Fatalf("dependent command should not have run: %v", err)
				}
				assertClean(t)
			})

			t.Run("cancellation", func(t *testing.T) {
				reset(t, "overlap")
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				cancelled := false
				_, err := tc.run(ctx, artifact, repo, Options{Jobs: 2, OnGateStart: func(gate spec.GatePolicy) {
					if gate.ID == "lint" {
						cancelled = true
						cancel()
					}
				}})
				if !cancelled || !errors.Is(err, ErrValidationFailed) {
					t.Fatalf("gate phase cancellation did not block consumer: cancelled=%t err=%v", cancelled, err)
				}
				assertClean(t)
			})
		})
	}
}
