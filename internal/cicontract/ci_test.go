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
	workflow := string(content)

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
		"go build -trimpath -o $binary ./cmd/polis",
		"& $binary doctor",
		"shard: [cli, apply, remaining]",
		`bash scripts/ci-windows-packages.sh "$WINDOWS_SHARD"`,
		`go test -count=1 -timeout=15m "${packages[@]}"`,
		"name: Test (windows-latest)",
		"needs: windows-shards",
		`if [[ "$WINDOWS_RESULT" != success ]]; then`,
		"threshold=80.0",
		"if (!(pct > threshold)) exit 43",
	}
	for _, fragment := range requiredFragments {
		if !strings.Contains(workflow, fragment) {
			t.Errorf("CI workflow missing required contract fragment %q", fragment)
		}
	}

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
