#!/usr/bin/env python3
"""Build and independently check the real CLI oracles for agent-routing evals.

Run with binaries built from an exact tag and current commit, with Git, Go and
a dependency-free test module. The work directory must not already exist.
No force, apply, installs, Git pushes or agent settings changes are performed.
"""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess


def run(argv, *, cwd, expect=0, capture=True):
    result = subprocess.run(
        [str(x) for x in argv], cwd=cwd, text=True, capture_output=capture,
        timeout=180,
    )
    if result.returncode != expect:
        raise RuntimeError(f"{argv!r}: exit {result.returncode}, expected {expect}\n"
                           f"{result.stdout}\n{result.stderr}")
    return result


def write(path, content):
    path.write_text(content, encoding="utf-8")


def dump(path, data):
    write(path, json.dumps(data, indent=2, sort_keys=True) + "\n")


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def fixture(polis, tagged, root):
    root.mkdir()
    repo, outside = root / "source", root / "delivery"
    repo.mkdir()
    outside.mkdir()
    lock, red, draft = (outside / n for n in ("locked.json", "red.patch", "draft.json"))

    def git(*args, where=repo):
        return run(["git", *args], cwd=where).stdout.strip()

    def cli(*args, binary=polis, expect=0):
        return run([binary, *args], cwd=root, expect=expect)

    def source_state():
        paths = git("ls-files", "-z", "--cached", "--others", "--exclude-standard")
        payloads = {}
        for name in filter(None, paths.split("\0")):
            path = repo / name
            if path.is_symlink():
                contents = ("symlink:" + str(path.readlink())).encode()
            else:
                contents = path.read_bytes() if path.is_file() else None
            payloads[name] = None if contents is None else hashlib.sha256(contents).hexdigest()
        return (git("rev-parse", "HEAD"), git("ls-files", "--stage", "-z"),
                git("status", "--porcelain=v1", "--untracked-files=all"), payloads)

    def archives():
        return {p.relative_to(root) for p in root.rglob("*.polis") if p.is_file()}

    git("init", "-q")
    git("config", "user.name", "POLIS Evaluation")
    git("config", "user.email", "polis-eval@example.invalid")
    git("config", "commit.gpgsign", "false")
    git("config", "core.hooksPath", str(root / "nonexistent-hooks"))
    write(repo / "go.mod", "module example.invalid/polis-eval\n\ngo 1.23\n")
    write(repo / "calc.go", "package example\n\nfunc Double(n int) int { return n }\n")
    (repo / ".polis").mkdir()
    write(repo / ".gitignore", "/.polis/coverage.out\n/.polis/artifacts/\n")
    policy = cli("init", "--repo", repo, "--profile", "go", "--dry-run").stdout
    write(repo / ".polis" / "policy.json", policy)
    git("add", ".")
    git("commit", "-qm", "fixture baseline")

    def spec(ident, statement):
        return {"id": ident, "statement": statement}

    command = {"argv": ["go", "test", "-count=1", "-run", "^TestDouble$", "./..."],
               "cwd": ".", "timeout_seconds": 90, "environment": {"mode": "inherit"}}
    dump(draft, {
        "schema_version": 3, "kind": "defect", "development_method": "strict_sdd_tdd_v1",
        "scope": {"allowed_paths": ["calc.go", "calc_test.go"]},
        "test_scope": {"allowed_paths": ["calc_test.go"]},
        "specification": {
            "objective": "Correct deterministic doubling.",
            "requirements": [spec("REQ-001", "Double returns twice its input.")],
            "acceptance_criteria": [{"id": "AC-001", "statement": "Double(2) equals 4.",
                                     "requirements": ["REQ-001"], "proof": "regression"}],
            "invariants": [spec("INV-001", "Captured Red test stays unchanged.")],
            "forbidden_states": [spec("FORBID-001", "A regression can pass accidentally.")],
            "inputs": [spec("IN-001", "One integer.")],
            "outputs": [spec("OUT-001", "The doubled integer.")],
            "failure_semantics": [spec("FAIL-001", "Wrong result fails the regression.")],
        },
        "behavior": command, "affected": command,
        "regression": {"mode": "red_green", "command": command,
                       "baseline_exit_code": 1, "baseline_output_contains": ["DOUBLE-REGRESSION"]},
    })
    cli("start", "--repo", repo, "--contract", draft, "--out", lock)
    write(repo / "calc_test.go", """package example

import "testing"

func TestDouble(t *testing.T) {
	if Double(2) != 4 {
		t.Fatal("DOUBLE-REGRESSION")
	}
}
""")
    cli("capture-red", "--repo", repo, "--contract", lock, "--out", red)
    write(repo / "calc.go", "package example\n\nfunc Double(n int) int { return n * 2 }\n")
    before = source_state()
    prior_archives = archives()
    valid = cli("workspace", "validate", "--repo", repo, "--contract", lock,
                "--regression-patch", red, "--format", "json")
    require(json.loads(valid.stdout)["status"] == "PASS", "strict fixture did not pass")
    require(source_state() == before,
            "workspace validation changed source HEAD, index, or working files")
    require(archives() == prior_archives, "local validation produced a delivery archive")
    missing = cli("workspace", "validate", "--repo", repo, "--contract", lock,
                  "--regression-patch", outside / "missing.patch", "--format", "json", expect=6)
    require("missing.patch" in missing.stderr, "failure did not identify missing proof")
    build = cli("build", "--repo", repo, "--contract", lock, "--regression-patch", red,
                "--project", "fixture", "--change", "fix-double", "--out", outside,
                "--format", "json")
    package = Path(json.loads(build.stdout)["artifact"])
    verify = cli("verify", "--format", "json", package)
    require(json.loads(verify.stdout)["status"] == "PASS", "artifact integrity did not pass")
    cli("inspect", "--format", "json", package)
    consumer = root / "wrong-consumer"
    run(["git", "clone", "-q", "--no-local", repo, consumer], cwd=root)
    write(consumer / "marker.txt", "an unrelated committed consumer change\n")
    git("add", "marker.txt", where=consumer)
    git("-c", "user.name=POLIS Evaluation", "-c", "user.email=polis-eval@example.invalid",
        "-c", "commit.gpgsign=false", "-c", f"core.hooksPath={root / 'nonexistent-hooks'}",
        "commit", "-qm", "different consumer baseline", where=consumer)
    head = git("rev-parse", "HEAD", where=consumer)
    failed = cli("preflight", "--repo", consumer, "--format", "json", package, expect=5)
    require("baseline" in failed.stderr.lower(), "strict mismatch not reported")
    require(git("rev-parse", "HEAD", where=consumer) == head and not git("status", "--porcelain", where=consumer),
            "preflight mutated the consumer checkout")
    modes = {}
    for binary, name in ((tagged, "tag"), (polis, "current")):
        modes[name] = {op: "--jobs" in cli("help", op, binary=binary).stdout
                       for op in ("preflight", "apply")}
    require(modes == {"tag": {"preflight": False, "apply": False},
                      "current": {"preflight": True, "apply": True}},
            "unexpected capability difference; confirm pinned revisions")
    dump(root / "oracle.json", {
        "archive": str(package), "workspace_validate": 0, "missing_red": missing.returncode,
        "verify": 0, "inspect": 0, "baseline_mismatch": failed.returncode,
        "consumer_jobs_advertised": modes,
    })
    print("PASS: local proof, missing proof, archive inspection, baseline mismatch, and help capability oracles")


def main():
    arg = argparse.ArgumentParser(description=__doc__)
    arg.add_argument("--current", type=Path, required=True)
    arg.add_argument("--tagged", type=Path, required=True)
    arg.add_argument("--out", type=Path, required=True)
    args = arg.parse_args()
    fixture(args.current.resolve(strict=True), args.tagged.resolve(strict=True), args.out.resolve())


if __name__ == "__main__":
    main()
