#!/usr/bin/env python3
"""Benchmark a new locked replay of GitRex #11 in disposable hosted checkouts."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import platform
import re
import subprocess
import sys
import time

REPO = "https://github.com/MarcosAlves90/gitrex.git"
BASE = "a6f6e5c7f853c9917c4f5b64555a70b6e86fc4d1"
TARGET = "c631be035b8fef6e3660bcc3bec732f401c8fbc3"
BIN_SOURCES = {
    "before": "01607cad7c701ccbc7eb41f4f280714d1d410078",
    "after": "52158d61da0f818b751a014c7a29415d4425d776",
}
POLICY = ".polis/policy.json"
DRAFT = ".polis/contracts/issue-11.json"
HISTORICAL_RED = ".polis/contracts/issue-11-red.patch"

def require(value, message):
    if not value:
        raise RuntimeError(message)

def event(**info):
    print(json.dumps(info, sort_keys=True), flush=True)

def git(repo, *args, env=None):
    return subprocess.run(
        ["git", "-c", "core.autocrlf=false", "-c", "core.longpaths=true", *args],
        cwd=repo, env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE, check=True,
    ).stdout

def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

def installed(args):
    for argv, name, pin in (
        (["rustc", "--version"], "rustc", args.rust),
        (["cargo", "--version"], "cargo", args.rust),
        (["cargo", "llvm-cov", "--version"], "cargo-llvm-cov", args.llvm_cov),
    ):
        s = subprocess.check_output(argv, text=True).strip()
        require(re.match(r"^" + re.escape(name) + r"\s+" + re.escape(pin) + r"(\s|$)", s),
                f"toolchain mismatch: wanted {name} {pin}; saw {s}")
        event(tool=name, version=s)
    tools = subprocess.check_output(["rustup", "component", "list", "--installed"], text=True)
    for name in ("rustfmt", "clippy", "llvm-tools"):
        require(any(s.startswith(name) for s in tools.splitlines()), f"missing Rust component {name}")
    event(tool="git", version=subprocess.check_output(["git", "--version"], text=True).strip(),
          os=platform.platform(), cpus=os.cpu_count(), image=os.environ.get("ImageVersion"),
          cache="as-found runner Cargo build/dependency cache; not a cold/warm matrix")

def stage(directory, command, repo, label, *, want_json=True, timeout=5400):
    log_dir = directory / "logs"
    name = re.sub(r"[^A-Za-z0-9._-]", "_", label)
    t = time.perf_counter()
    with (log_dir / f"{name}.stdout").open("xb") as out, (log_dir / f"{name}.stderr").open("xb") as err:
        try:
            p = subprocess.run([str(x) for x in command], cwd=repo, stdout=out, stderr=err,
                               check=False, timeout=timeout)
        except subprocess.TimeoutExpired:
            event(stage=label, outcome="TIMEOUT", seconds=round(time.perf_counter() - t, 3))
            raise RuntimeError(f"{label}: timed out; no successful timing sample") from None
    elapsed = round(time.perf_counter() - t, 3)
    event(stage=label, outcome="OK" if p.returncode == 0 else "FAIL",
          exit=p.returncode, seconds=elapsed)
    if p.returncode != 0:
        stderr = (log_dir / f"{name}.stderr").read_text(encoding="utf-8", errors="replace")
        for line in reversed(stderr.splitlines()):
            try:
                payload = json.loads(line)
            except (TypeError, ValueError):
                continue
            if not isinstance(payload, dict) or payload.get("status") != "FAIL":
                continue
            diagnostic = payload.get("diagnostic") or {}
            safe = {k: v for k, v in diagnostic.items() if k in
                    ("code", "category", "observed_cause", "stage") and isinstance(v, str)
                    and re.fullmatch(r"[A-Za-z0-9_ -]{1,70}", v)}
            error = payload.get("error", "")
            safe["oracle"] = next((key for key, phrase in (
                ("wrong_exit", "regression baseline exit code"),
                ("missing_expected_marker", "regression baseline output missing token"),
                ("blocked_prerequisite", "regression prerequisite blocked"),
                ("scope", "Red probe scope"),
                ("git_apply", "regression probe apply"),
            ) if phrase in error), "other")
            vals = re.search(r"regression baseline exit code (-?\d+), want (-?\d+)", error)
            if vals:
                safe.update(actual_exit=int(vals[1]), expected_exit=int(vals[2]))
            known_gates = {"test.complete", "coverage", "lint", "regression", "behavior", "affected"}
            safe["gate_statuses"] = {k: v for k, v in (diagnostic.get("gate_statuses") or {}).items()
                                     if k in known_gates and v in ("PASS", "FAIL", "BLOCKED", "EXCLUDED", "NOT_APPLICABLE")}
            reasons = ("no such file", "no coverage", "failed to merge", "failed to write",
                       "failed to create", "failed to parse", "link.exe", "linking with",
                       "is outside", "filtered", "not covered", "could not compile",
                       "permission denied", "failed to open", "timed out", "missing executable",
                       "could not find", "not found", "unknown key", "failed to run")
            for command in diagnostic.get("commands") or []:
                if not isinstance(command, dict) or command.get("gate") not in known_gates:
                    continue
                combined = " ".join(str(command.get(k, "")) for k in
                                    ("stderr_context", "stdout_context", "prerequisite")).lower()
                event(stage=label, failed_gate=command["gate"], exit=command.get("exit_code"),
                      reasons=[r for r in reasons if r in combined], timed_out=command.get("timed_out", False))
            event(stage=label, diagnostic=safe)
            break
    require(p.returncode == 0, f"{label}: exit {p.returncode}; inspect local diagnostic logs")
    if not want_json:
        return None
    data = json.loads((log_dir / f"{name}.stdout").read_bytes())
    require(isinstance(data, dict) and data.get("status") == "PASS", f"{label}: expected JSON PASS")
    return data

def fresh(seed, dest):
    git(seed.parent, "clone", "--quiet", "--no-checkout", "--no-hardlinks", str(seed), str(dest))
    git(dest, "config", "core.autocrlf", "false")
    git(dest, "config", "core.longpaths", "true")
    git(dest, "checkout", "--quiet", "--detach", BASE)
    git(dest, "remote", "remove", "origin")
    require(not git(dest, "status", "--porcelain=v1", "-z"), "unclean initial consumer")

def state(repo):
    return (
        git(repo, "rev-parse", "HEAD").strip(),
        git(repo, "write-tree").strip(),
        git(repo, "status", "--porcelain=v1", "-z", "--untracked-files=all"),
        git(repo, "diff", "--binary", "--no-ext-diff", "--no-textconv", "HEAD"),
    )

def materialized_tree(repo, temp_index):
    env = os.environ.copy()
    env["GIT_INDEX_FILE"] = str(temp_index)
    git(repo, "read-tree", "HEAD", env=env)
    git(repo, "add", "-A", env=env)
    result = git(repo, "write-tree", env=env).decode("ascii").strip()
    temp_index.unlink()
    return result

def verify_target(payload, expected, label):
    require(payload.get("target_tree") == expected, f"{label}: target tree mismatch")
    require(payload.get("validation_level") == "strict", f"{label}: expected strict result")

def semantic(payload):
    return {k: payload[k] for k in (
        "status", "target_tree", "validation_level", "enabled_gates", "disabled_gates",
        "producer_deferred_gates", "outstanding_deferred_gates",
        "consumer_validation_required", "consumer_validation_status", "consumer_gate_statuses",
    )}

def run(args):
    installed(args)
    start = time.perf_counter()
    basebin, afterbin = args.before.resolve(strict=True), args.after.resolve(strict=True)
    work = args.work.resolve()
    require(not work.exists(), "choose a new disposable work path")
    work.mkdir()
    (work / "logs").mkdir()
    seed, producer = work / "seed", work / "producer"
    seed.mkdir()
    git(seed, "init", "--quiet")
    git(seed, "config", "core.autocrlf", "false")
    git(seed, "config", "core.longpaths", "true")
    git(seed, "fetch", "--quiet", "--no-tags", "--depth=1", REPO, BASE, TARGET)
    git(seed, "update-ref", "refs/heads/benchmark-base", BASE)
    git(seed, "update-ref", "refs/heads/benchmark-target", TARGET)
    git(seed, "symbolic-ref", "HEAD", "refs/heads/benchmark-base")
    expected = git(seed, "rev-parse", f"{TARGET}^{{tree}}").decode("ascii").strip()
    committed = git(seed, "show", f"{BASE}:{POLICY}")
    require(committed == git(seed, "show", f"{TARGET}:{POLICY}"),
            "historical change modifies the policy; abort unreviewed replay")
    observed_policy = hashlib.sha256(committed).hexdigest()
    require(observed_policy == "2f02ca7650034ebc62e306f1965e6b5ba20337ce595952d30d96dac0ff1c4597", "unexpected committed policy")
    event(gitrex_base=BASE, gitrex_target=TARGET, policy_sha256=observed_policy,
          target_tree=expected, jobs=1, binary_sources=BIN_SOURCES,
          binary_sha256={"before": digest(basebin), "after": digest(afterbin)},
          model="new lock from historical draft under exact committed policy")
    files = {key: work / filename for key, filename in (
        ("policy", "committed-policy.json"), ("draft", "draft.json"),
        ("historical_red", "historical-red.patch"), ("delta", "historical-change.patch"),
        ("lock", "locked.json"), ("plan", "implementation-plan.json"),
        ("red", "captured-red.patch"), ("workspace", "workspace-report.json"),
    )}
    files["policy"].write_bytes(committed)
    files["draft"].write_bytes(git(seed, "show", f"{TARGET}:{DRAFT}"))
    files["historical_red"].write_bytes(git(seed, "show", f"{TARGET}:{HISTORICAL_RED}"))
    files["delta"].write_bytes(git(seed, "diff", "--binary", "--no-ext-diff", "--no-textconv",
                                   "--no-renames", BASE, TARGET))
    packages = work / "packages"
    packages.mkdir()
    fresh(seed, producer)
    clean = state(producer)
    args_repo = ["--repo", producer]
    explicit_policy = ["--policy", files["policy"]]
    lock = ["--contract", files["lock"]]
    plan = ["--implementation-plan", files["plan"]]
    proof = ["--regression-patch", files["red"]]
    json_flag = ["--format", "json"]
    def execute(binary, label, repo, *argv, j=True):
        return stage(work, [binary, *argv], repo, label, want_json=j)
    execute(afterbin, "producer.start", producer, "start", *args_repo, *explicit_policy,
            "--contract", files["draft"], "--out", files["lock"], j=False)
    execute(afterbin, "producer.plan", producer, "implementation-plan", *args_repo,
            *explicit_policy, *lock, "--out", files["plan"], *json_flag)
    require(state(producer) == clean, "start or plan unexpectedly changed producer")
    git(producer, "apply", "--check", str(files["historical_red"]))
    git(producer, "apply", str(files["historical_red"]))
    try:
        execute(afterbin, "producer.capture-red", producer, "capture-red", *args_repo,
                *lock, *plan, "--out", files["red"], *json_flag)
    except RuntimeError:
        # The direct probe is diagnostic only; it cannot accept Red or continue the replay.
        spec = json.loads(files["draft"].read_bytes())["regression"]
        command = spec["command"]
        allowed = {key.upper() for key in command["environment"]["pass"]}
        env = {key: value for key, value in os.environ.items() if key.upper() in allowed}
        try:
            for kind, probe_env in (("policy", env), ("runner", os.environ.copy())):
                # Run in separate empty output directories to avoid a failed cold run
                # priming the second probe. Diagnostic only, never proof.
                argv = [*command["argv"]]
                boundary = argv.index("--")
                argv[boundary:boundary] = ["--message-format=json", "--target-dir",
                                           str(work / ("diagnostic-" + kind))]
                p = subprocess.run(argv, cwd=producer, env=probe_env,
                                   capture_output=True, timeout=min(command["timeout_seconds"], 300))
                raw_stdout = p.stdout.decode("utf-8", "replace")
                stderr = p.stderr.decode("utf-8", "replace")
                out = (raw_stdout + "\n" + stderr).lower()
                candidates = []
                for line in raw_stdout.splitlines():
                    try:
                        msg = json.loads(line)
                    except ValueError:
                        continue
                    if isinstance(msg, dict) and msg.get("reason") == "compiler-message":
                        detail = msg.get("message", {})
                        if detail.get("level") == "error":
                            candidates.append(detail.get("message", ""))
                candidates += [line for line in stderr.splitlines() if line.startswith("error:")]
                # Generic diagnostic templates only: no raw environment or commands.
                phrases = (
                    "access is denied", "permission denied", "cannot find the path",
                    "cannot find the file", "filename or extension is too long",
                    "link.exe", "linking with", "could not execute process", "never executed",
                    "build command", "rustc exited", "could not compile", "failed to download",
                    "failed to load", "failed to create", "unsupported", "panicked",
                    "the system cannot find", "invalid argument", "cannot execute", "dll",
                )
                reasons = sorted({phrase for phrase in phrases
                                  if any(phrase in line.lower() for line in candidates)})
                codes = sorted(set(re.findall(r"\b(?:e[0-9]{4}|lnk[0-9]{4}|(?:os|system) error [0-9]{1,5})\b", out)))[:16]
                event(stage="diagnose.red-environment", environment=kind, exit=p.returncode,
                      reasons=reasons, codes=codes,
                      expected_marker=all(t.lower() in out for t in spec["baseline_output_contains"]))
        except (OSError, subprocess.TimeoutExpired) as e:
            event(stage="diagnose.direct-red", outcome=type(e).__name__)
        raise
    git(producer, "apply", "--reverse", str(files["historical_red"]))
    require(state(producer) == clean, "captured Red or reversing probe changed producer")
    git(producer, "apply", "--check", str(files["delta"]))
    git(producer, "apply", str(files["delta"]))
    require(materialized_tree(producer, work / "producer.tmpindex") == expected,
            "historical patch is not the exact historical target tree")
    producer_state = state(producer)
    shared = [*args_repo, *explicit_policy, *lock, *plan, *proof, "--jobs", "1", *json_flag]
    w = execute(afterbin, "producer.workspace", producer, "workspace", "validate",
                *shared, "--out-report", files["workspace"])
    require(state(producer) == producer_state, "workspace validation mutated producer")
    require(w.get("target_tree") == expected, "workspace validated different target")
    b = execute(afterbin, "producer.build", producer, "build", *shared, "--project",
                "gitrex", "--change", "issue-11-benchmark", "--out", packages)
    verify_target(b, expected, "build")
    require(state(producer) == producer_state, "build mutated producer")
    path = Path(b["artifact"]).resolve(strict=True)
    require(path.parent == packages and path.suffix == ".polis", "unexpected artifact path")
    archive_sha = digest(path)
    require(archive_sha == b["sha256"], "built artifact checksum mismatch")
    event(producer_gate_statuses=b.get("producer_gate_statuses"), lock_sha256=digest(files["lock"]),
          plan_sha256=digest(files["plan"]), captured_red_sha256=digest(files["red"]),
          artifact_sha256=archive_sha)
    if args.controlled:
        require(os.environ.get("GITHUB_ACTIONS") == "true",
                "controlled Cargo cache only supported on the disposable hosted runner")
        home_var = "USERPROFILE" if os.name == "nt" else "HOME"
        config = Path(os.environ[home_var]) / ".cargo" / "config.toml"
        require(not config.with_name("config").exists(), "unexpected legacy Cargo configuration")
        native_config = config.read_text(encoding="utf-8-sig") if config.exists() else None
        require(not re.search(r"(?m)^\s*\[\s*build(?:\s*\]|\.)", native_config or ""),
                "unexpected existing Cargo build configuration")
        reference = {}
        order = [args.first, "after" if args.first == "before" else "before"]
        try:
            for variant in order:
                binary = basebin if variant == "before" else afterbin
                for operation in ("preflight", "apply"):
                    target = work / f"cargo-{variant}-{operation}"
                    require(not target.exists(), "private Cargo target unexpectedly exists")
                    cfg = (native_config or "") + "\n[build]\njobs = 2\nbuild-dir = " + json.dumps(target.as_posix()) + "\n"
                    config.parent.mkdir(parents=True, exist_ok=True)
                    config.write_text(cfg, encoding="utf-8")
                    for condition in ("cold", "warm"):
                        if condition == "warm":
                            require(target.is_dir() and any(target.iterdir()),
                                    "priming did not populate the expected Cargo target")
                        label = f"controlled.{variant}.{operation}.{condition}"
                        repo = work / f"{variant}-{operation}-{condition}"
                        fresh(seed, repo)
                        unchanged = state(repo)
                        commit_opts = ("--commit-mode", "none") if operation == "apply" else ()
                        payload = execute(binary, label, repo, operation, "--repo", repo,
                                          "--jobs", "1", *commit_opts, *json_flag, path)
                        verify_target(payload, expected, label)
                        if operation == "preflight":
                            require(payload.get("safe_to_apply") is True and state(repo) == unchanged,
                                    "preflight verdict missing or consumer changed")
                        else:
                            require(payload.get("committed") is False and state(repo)[:2] == unchanged[:2],
                                    "apply changed consumer history or index")
                            require(materialized_tree(repo, work / f"{label}.index") == expected,
                                    "consumer produced nonmatching target tree")
                        require(digest(path) == archive_sha, "consumer modified artifact")
                        current = semantic(payload)
                        require(reference.setdefault(operation, current) == current,
                                f"{label}: strict proof parity failed")
                        event(stage=label, result="PASS", target_tree=expected,
                              consumer_gate_statuses=payload["consumer_gate_statuses"])
        finally:
            if native_config is None:
                config.unlink(missing_ok=True)
            else:
                config.write_text(native_config, encoding="utf-8")
        event(result="PASS", total_harness_seconds=round(time.perf_counter() - start, 3),
              caveat="cold and warm Cargo intermediate build cache, shared dependency registry prefilled by real producer")
        return
    reference = {}
    order = ["before", "after"] if args.replicates == 1 else [
        "before", "after", "after", "before", "before", "after"]
    for i, variant in enumerate(order, 1):
        binary = basebin if variant == "before" else afterbin
        label = f"consumer.{i}.{variant}"
        repo = work / f"consumer-{i}"
        fresh(seed, repo)
        unchanged = state(repo)
        v = execute(binary, label + ".verify", repo, "verify", *json_flag, path)
        verify_target(v, expected, label + ".verify")
        pre = execute(binary, label + ".preflight", repo, "preflight", "--repo", repo,
                      "--jobs", "1", *json_flag, path)
        verify_target(pre, expected, label + ".preflight")
        require(pre.get("safe_to_apply") is True and state(repo) == unchanged,
                "preflight verdict missing or consumer changed")
        apply = execute(binary, label + ".apply", repo, "apply", "--repo", repo,
                        "--jobs", "1", "--commit-mode", "none", *json_flag, path)
        verify_target(apply, expected, label + ".apply")
        require(apply.get("committed") is False and state(repo)[:2] == unchanged[:2],
                "apply changed consumer HEAD/index or committed unexpectedly")
        require(materialized_tree(repo, work / f"applied-{i}.tmpindex") == expected,
                "consumer produced nonmatching target tree")
        require(digest(path) == archive_sha, "consumer modified artifact")
        for operation, payload in (("preflight", pre), ("apply", apply)):
            observed = semantic(payload)
            if operation not in reference:
                reference[operation] = observed
            else:
                require(reference[operation] == observed, f"{operation}: semantic parity failed")
        event(variant=variant, trial=i, result="PASS", target_tree=expected,
              consumer_gate_statuses=apply["consumer_gate_statuses"],
              preflight_nonmutating=True, preflight_safe_to_apply=True)
    event(result="PASS", total_harness_seconds=round(time.perf_counter() - start, 3),
          caveat="pilot/phase timing only; serial locked GitRex policy, no claimed gate overlap")

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--before", type=Path, required=True, help="native rebuilt binary from 01607ca")
    p.add_argument("--after", type=Path, required=True, help="native rebuilt binary from 52158d6")
    p.add_argument("--rust", required=True, help="installed exact Rust version, e.g. 1.X.Y")
    p.add_argument("--llvm-cov", required=True, help="installed exact cargo-llvm-cov version")
    p.add_argument("--work", type=Path, required=True, help="new disposable scratch directory")
    p.add_argument("--replicates", type=int, choices=(1, 3), default=1)
    p.add_argument("--controlled", action="store_true")
    p.add_argument("--first", choices=("before", "after"), default="before")
    args = p.parse_args()
    try:
        run(args)
    except subprocess.CalledProcessError as e:
        event(result="FAIL", detail=f"{e.cmd[0]} exited {e.returncode}; check local Git/tool diagnostics")
        return 1
    except (OSError, RuntimeError, ValueError, KeyError) as e:
        event(result="FAIL", detail=str(e))
        return 1
    return 0

if __name__ == "__main__":
    sys.exit(main())
