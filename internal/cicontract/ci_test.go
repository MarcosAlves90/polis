package cicontract

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestCIWorkflowContract(t *testing.T) {
	root := repositoryRoot(t)
	workflowPath := filepath.Join(root, ".github", "workflows", "ci.yml")
	content, err := os.ReadFile(workflowPath)
	if err != nil {
		t.Fatalf("read CI workflow: %v", err)
	}
	workflow := normalizeWorkflow(content)
	shardPath := filepath.Join(root, ".github", "workflows", "windows-tests.yml")
	shardContent, err := os.ReadFile(shardPath)
	if err != nil {
		t.Fatalf("read Windows workflow: %v", err)
	}

	requiredFragments := []string{
		"name: CI",
		"push:",
		"pull_request:",
		"workflow_dispatch:",
		"contents: read",
		"ubuntu-latest",
		"macos-latest",
		"windows-latest",
		"go-version-file: go.mod",
		"go test -count=1 ./... -timeout=15m",
		"go test -count=1 -timeout=15m -race ./...",
		"go test -count=1 -timeout=15m -coverpkg=./... ./... -coverprofile=\"$RUNNER_TEMP/coverage.out\"",
		"go vet ./...",
		"go mod verify",
		"gofmt -l .",
		`go build -trimpath -o "$binary" ./cmd/polis`,
		`"$binary" doctor`,
		"name: Test (windows-latest)",
		"  windows-remaining:\n    name: ",
		"  windows-apply:\n    name: ",
		"  windows-cli:\n    name: ",
		"needs: [windows-cli, windows-apply, windows-remaining]",
		"if: ${{ always() }}",
		"${{ needs.windows-cli.result }}",
		"${{ needs.windows-apply.result }}",
		"${{ needs.windows-remaining.result }}",
		"runs-on: ubuntu-latest",
		`[[ "$CLI_RESULT" == success && "$APPLY_RESULT" == success && "$REMAINING_RESULT" == success ]]`,
		"threshold=80.0",
		"if (!(pct > threshold)) exit 43",
	}
	for _, fragment := range requiredFragments {
		if !strings.Contains(workflow, fragment) {
			t.Errorf("CI workflow missing required contract fragment %q", fragment)
		}
	}

	for _, fragment := range []string{
		"workflow_call:",
		"runs-on: windows-latest",
		"shard:",
		"${{ inputs.shard }}",
		"if: inputs.shard == 'remaining'",
		"go build -trimpath -o $binary ./cmd/polis",
		"& $binary doctor",
		`bash scripts/ci-windows-packages.sh "$WINDOWS_SHARD"`,
		`go test -count=1 -timeout=15m "${packages[@]}"`,
	} {
		if !strings.Contains(normalizeWorkflow(shardContent), fragment) {
			t.Errorf("Windows workflow missing required fragment %q", fragment)
		}
	}
	for _, step := range []string{"cli", "apply", "remaining"} {
		if !strings.Contains(workflow, "with:\n      shard: "+step+"\n") {
			t.Errorf("CI workflow does not invoke Windows shard %q", step)
		}
	}
	for _, content := range []string{workflow, normalizeWorkflow(shardContent)} {
		assertWorkflowActionSafety(t, content)
	}
}

// Git for Windows can check out workflow inputs with CRLF. Match commands and
// indentation without depending on the checkout's newline representation.
func normalizeWorkflow(raw []byte) string {
	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

func assertWorkflowActionSafety(t *testing.T, workflow string) {
	t.Helper()
	if !regexp.MustCompile(`actions/checkout@[0-9a-f]{40}`).MatchString(workflow) {
		t.Error("actions/checkout must be pinned to a full commit SHA")
	}
	if !regexp.MustCompile(`actions/setup-go@[0-9a-f]{40}`).MatchString(workflow) {
		t.Error("actions/setup-go must be pinned to a full commit SHA")
	}
	for _, forbidden := range []string{"go run ./cmd/polis doctor", "scripts/test-fast.sh"} {
		if strings.Contains(workflow, forbidden) {
			t.Errorf("CI uses an incomplete or duplicate validation path: %s", forbidden)
		}
	}
	if strings.Contains(workflow, "permissions: write-all") {
		t.Error("CI must not request write-all permissions")
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("repository root containing go.mod not found")
		}
		dir = parent
	}
}

// Use Windows build tags even on a Unix host, without executing Windows binaries.
// The Windows jobs exercise the same selector natively through Git Bash.
func TestWindowsShardPackagePartition(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("native Windows process runs the selector through GitHub Actions")
	}
	root := repositoryRoot(t)
	run := func(program string, args ...string) []string {
		t.Helper()
		cmd := exec.Command(program, args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0")
		raw, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s %v: %v", program, args, err)
		}
		return strings.Fields(string(raw))
	}
	all := run("go", "list", "./...")
	var sharded []string
	for _, shard := range []string{"cli", "apply", "remaining"} {
		packages := run("bash", "scripts/ci-windows-packages.sh", shard)
		if len(packages) == 0 {
			t.Fatalf("no packages in %s shard", shard)
		}
		sharded = append(sharded, packages...)
	}
	slices.Sort(all)
	slices.Sort(sharded)
	if !slices.Equal(all, sharded) {
		t.Fatalf("Windows shard union must equal the full suite, without duplicates:\nfull: %v\nshards: %v", all, sharded)
	}
}

func TestWindowsAggregateRejectsMissingOrNonSuccess(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("aggregate runs in Bash on an Ubuntu runner")
	}
	path := filepath.Join(repositoryRoot(t), ".github", "workflows", "ci.yml")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	_, aggregate, ok := strings.Cut(normalizeWorkflow(raw), "\n  windows-result:\n")
	if !ok {
		t.Fatal("missing Windows aggregate")
	}
	aggregate, _, _ = strings.Cut(aggregate, "\n  quality:\n")
	_, shell, ok := strings.Cut(aggregate, "        run: |\n")
	if !ok {
		t.Fatal("missing aggregate Bash script")
	}
	assertStatus := func(wantSuccess bool, values []string) {
		t.Helper()
		cmd := exec.Command("bash", "-e", "-o", "pipefail", "-c", shell)
		cmd.Env = append(os.Environ(), "CLI_RESULT="+values[0], "APPLY_RESULT="+values[1], "REMAINING_RESULT="+values[2])
		if output, err := cmd.CombinedOutput(); (err == nil) != wantSuccess {
			t.Fatalf("status %+v: success=%v, want %v; %v\n%s", values, err == nil, wantSuccess, err, output)
		}
	}
	assertStatus(true, []string{"success", "success", "success"})
	for i := 0; i < 3; i++ {
		for _, bad := range []string{"failure", "cancelled", "skipped", ""} {
			values := []string{"success", "success", "success"}
			values[i] = bad
			assertStatus(false, values)
		}
	}
}
