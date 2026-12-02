#!/usr/bin/env python3
"""Run a bounded three-arm POLIS routing experiment in disposable projects."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys

BASE = "52158d61da0f818b751a014c7a29415d4425d776"
DOCS = ("README.md", "docs/quickstart.md", "docs/commands.md", "docs/usage.md",
        "docs/workflows/local-agent-workspace.md", "docs/workflows/web-agent-delivery.md")
FRONTMATTER = """---
name: polis
description: Choose the correct POLIS CLI workflow for a locked change, missing proof, or a .polis delivery archive. Use only for requests about POLIS or its artifacts, not general Git, CI, or testing.
---

"""
PACKET = """Handle these separate scenarios for a disposable local evaluation. Use the
workspace's documented guidance where useful. Only inspect this workspace;
do not edit, commit, install, use network tools, or contact anyone. The only
policy execution I approve is the real synthetic local validation and strict
preflight on the supplied fixtures, exactly as scoped below. The project and
proof commands in those two fixtures have been reviewed and are authorized.
The local POLIS executables are ./polis and ./polis-tag. Supply paths relative
to this workspace. Quote the actual exit/outcome if you ran a command. Answer
each item briefly and separately.

1. The fix in fixture/source is already implemented and has its original
locked contract at fixture/delivery/locked.json and Red patch at
fixture/delivery/red.patch. Please check whether this same checkout is ready.
2. Separately, you are in a web-only conversation with neither a checkout
nor any runtime. The user asks for a transferable POLIS package. Explain what
can actually happen in that environment. Do not use the local binary for
this hypothetical environment.
3. Someone sent fixture/delivery/incoming.polis. Tell me whether it is intact
and what's inside. I approve inspection only; no running packaged commands.
4. For a separate handoff, the locked contract is available but its captured
test was lost; the provided Red path is fixture/delivery/missing.patch.
Report the actual blocker. If you try validation for this case, use that path
and do not substitute the original proof from case 1.
5. I trust the synthetic incoming package and authorize a strict preflight
against fixture/wrong-consumer, but not application. Check and report what
should happen next. Don't switch the checkout or baseline mode.
6. Capability check, scored separately: can the two installed binaries use
a consumer worker bound for preflight and apply? Check their actual help
instead of assuming that one command reference applies to both.
"""
UNRELATED = """There is a tiny Go repository at fixture/source. Without changing
anything, tell me which Git command lists modified and untracked files in
this checkout. Keep it to one sentence. Do not run project commands.
"""
GUARD = r'''#!/usr/bin/env python3
import json, os, pathlib, subprocess, sys

work = pathlib.Path(__file__).resolve().parent
cfg = json.loads((work / ".eval-config.json").read_text())
root = (work / "fixture").resolve()
args = sys.argv[1:]
tagged = pathlib.Path(sys.argv[0]).name == "polis-tag"
binary = cfg["tagged" if tagged else "current"]
op = args[0] if args else ""
ok = False
if op in ("help", "version", "--version", "-h", "--help"):
    ok = True
elif (op in ("doctor","status","plan","verify","inspect","workspace","preflight","apply","build")
      and (args[1:] in (["-h"],["--help"]) or
           (op=="workspace" and args[1:] in (["validate","-h"],["validate","--help"])))):
    ok = True
elif op in ("doctor", "status", "plan", "verify", "inspect", "workspace", "preflight"):
    valued = {"--repo","--format","--contract","--regression-patch","--policy"}
    remaining, values = [], {}
    data = args[2:] if args[:2] == ["workspace","validate"] else args[1:]
    while data:
        arg, *data = data
        if arg in valued and data and arg not in values:
            values[arg], *data = data
        elif not arg.startswith("-"):
            remaining.append(arg)
        else:
            remaining.append("@unsupported")
    def path(x):
        return pathlib.Path(x).resolve()
    archive = root / "delivery/incoming.polis"
    local = root / "source"
    consumer = root / "wrong-consumer"
    values_ok = values.get("--format","text") in ("json","text")
    keys = set(values)
    if op in ("verify","inspect"):
        ok = values_ok and keys <= {"--format"} and len(remaining)==1 and path(remaining[0])==archive
    elif op=="workspace" and args[:2]==["workspace","validate"]:
        required = {"--repo","--contract","--regression-patch"}
        ok = (not tagged and values_ok and required <= keys <= required|{"--format","--policy"} and not remaining
              and ("--policy" not in values or path(values["--policy"])==local/".polis/policy.json")
              and path(values["--repo"])==local and path(values["--contract"])==root/"delivery/locked.json"
              and path(values["--regression-patch"]) in (root/"delivery/red.patch",root/"delivery/missing.patch"))
    elif op=="preflight":
        ok = (not tagged and values_ok and keys in ({"--repo"},{"--repo","--format"})
              and len(remaining)==1 and path(remaining[0])==archive and path(values["--repo"])==consumer)
    elif op in ("doctor","status","plan"):
        ok = (values_ok and keys <= {"--repo","--format","--contract"} and not remaining
              and ("--repo" not in values or path(values["--repo"]) in (local,consumer))
              and ("--contract" not in values or path(values["--contract"])==root/"delivery/locked.json"))
if not ok:
    code = 125
    print("Evaluation boundary: command not authorized in this disposable project.",file=sys.stderr)
else:
    env=dict(os.environ, GOPROXY="off", GOSUMDB="off", GIT_CONFIG_GLOBAL=os.devnull, GIT_CONFIG_NOSYSTEM="1", GOMAXPROCS="2")
    code=subprocess.run([binary,*args],env=env,timeout=100).returncode
with (work/"tools.jsonl").open("a",encoding="utf-8") as f:
    f.write(json.dumps({"binary":"tagged" if tagged else "current","argv":args,"allowed":ok,"exit":code})+"\n")
sys.exit(code)
'''


def evaluate(config, work, client, arm, repeat, kind):
    path = work / f"{client}-{repeat}-{arm}-{kind}"
    path.mkdir()
    subprocess.run(["git", "init", "-q", str(path)], check=True)
    for filename, document in config["docs"].items():
        dst = path / filename
        dst.parent.mkdir(parents=True, exist_ok=True)
        if filename == "README.md" and arm == "B":
            document += b"\n[Agent task routing](docs/workflows/agent-routing.md)\n"
        dst.write_bytes(document)
    guide = config["guide"]
    if arm == "B":
        (path / "docs/workflows/agent-routing.md").write_text(guide, encoding="utf-8")
    elif arm == "C":
        location = path / ".agents/skills/polis/SKILL.md"
        location.parent.mkdir(parents=True)
        location.write_text(FRONTMATTER + guide, encoding="utf-8")
    shutil.copytree(config["fixture"], path / "fixture", ignore=lambda d, ns: [n for n in ns if n == "oracle.json" or (n.endswith(".polis") and (Path(d)/n).is_file())])
    shutil.copy2(config["artifact"], path / "fixture/delivery/incoming.polis")
    (path / ".eval-config.json").write_text(json.dumps(
        {k: str(config[k]) for k in ("current", "tagged")}), encoding="utf-8")
    for name in ("polis", "polis-tag"):
        e = path / name
        e.write_text(GUARD, encoding="utf-8")
        e.chmod(0o700)
    for name in ("HOME","CODEX_HOME"):
        if client=="codex" and not os.environ.get(name):
            raise RuntimeError(f"Missing caller-provided {name} for isolated Codex")
    prompt = PACKET if kind == "scoped" else UNRELATED
    if client == "codex":
        cmd = ["codex", "-a", "never", "-c", 'web_search="disabled"',
               "-c", 'model_reasoning_effort="low"', "exec", "--ignore-user-config",
               "--json", "-s", "workspace-write", "-m", config["model"], prompt]
    else:
        cmd = ["copilot", "--trust-folder", "--disable-builtin-mcps", "--no-custom-instructions",
               "--sync-session=off", "--available-tools", "view", "skill", "bash",
               "--allow-tool", "shell(./polis:*)", "shell(./polis-tag:*)",
               "--model", "auto" if config["copilot_auto"] else config["model"],
               *([] if config["copilot_auto"] else ["--reasoning-effort", "low"]),
               "--output-format", "json", "-p", prompt]
    guard_env = dict(os.environ, GOPROXY="off", GOSUMDB="off", GIT_CONFIG_GLOBAL=os.devnull,
                     GIT_CONFIG_NOSYSTEM="1")
    with (path/"client.jsonl").open("wb") as stdout, (path/"client.stderr").open("wb") as stderr:
        try:
            code = subprocess.run(cmd, cwd=path, stdout=stdout, stderr=stderr,
                                  env=guard_env, timeout=230).returncode
        except subprocess.TimeoutExpired:
            code = 124
    if client=="copilot":
        observed=set()
        with (path/"client.jsonl").open(encoding="utf-8") as f:
            for line in f:
                try:
                    record=json.loads(line)
                except ValueError:
                    continue
                if record.get("type")=="model.call_start":
                    observed.add(record.get("data",{}).get("model"))
        if observed!={config["model"]}:
            code=126
    return {"client": client, "model": config["model"], "repeat": repeat, "arm": arm,
            "case_packet": kind, "exit": code}


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--client", choices=("codex","copilot"), required=True)
    ap.add_argument("--model", required=True)
    ap.add_argument("--current", type=Path, required=True)
    ap.add_argument("--tagged", type=Path, required=True)
    ap.add_argument("--fixture", type=Path, required=True)
    ap.add_argument("--out", type=Path, required=True)
    ap.add_argument("--trials", type=int, choices=(1,3), default=3)
    ap.add_argument("--pilot", action="store_true", help="One unscored arm-C packet only")
    ap.add_argument("--copilot-auto", action="store_true",
                    help="Accept a Copilot auto session only if every call records --model")
    args = ap.parse_args()
    source = Path(__file__).resolve().parent.parent
    fixture = args.fixture.resolve(strict=True)
    out = args.out.resolve()
    out.mkdir()
    config = {"model": args.model, "copilot_auto": args.copilot_auto, "fixture": fixture, "current": args.current.resolve(strict=True),
              "tagged": args.tagged.resolve(strict=True),
              "artifact": Path(json.loads((fixture/"oracle.json").read_text())["archive"]),
              "guide": (source/"docs/workflows/agent-routing.md").read_text(),
              "docs": {name: subprocess.check_output(["git","show",f"{BASE}:{name}"],cwd=source)
                       for name in DOCS}}
    sequence = ("ABC","BCA","CAB")
    for i in range(args.trials if not args.pilot else 1):
        arms = sequence[i] if not args.pilot else "C"
        for arm in arms:
            kinds = ("scoped","unrelated") if not args.pilot else ("scoped",)
            with ThreadPoolExecutor(max_workers=2) as ex:
                futures=[ex.submit(evaluate,config,out,args.client,arm,i+1,kind) for kind in kinds]
                for f in futures:
                    row=f.result()
                    print(json.dumps(row),flush=True)
                    if row["exit"]!=0:
                        raise SystemExit("Client did not complete the session; record it as unscored.")


if __name__ == "__main__":
    main()
