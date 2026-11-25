#!/usr/bin/env python3
"""Run the two baselines with Claude Code.

    --arm prompt    The first baseline: one `claude -p` prompt per question,
                    all ten, saved in eval/baseline/. This is the default.
    --arm harness   The second baseline: Claude Code's built-in /deep-research
                    workflow on questions 7 to 10, saved in eval/harness/.

Each run starts in an empty directory outside the repo. It cannot read the
reference reports, and it loads no user settings, hooks, CLAUDE.md, plugins
or MCP servers. Both arms search with WebSearch and WebFetch. The harness
also has the Workflow tool, which starts its subagents, and may read the
result file that its workflow writes.

The prompt is the question, an empty line, then eval/template.md, unchanged.
The harness gets the same prompt after `/deep-research `. The report is saved
unread to qNN.md. Its cost, time and models go to qNN.json. This script never
prints a report.

A tuning run answers a question from eval/tuning.md with the first baseline
and saves it to eval/tuning/ as T2-baseline.md, for comparing with Loom's
report on the same question. It may be read freely.

The rules are in eval/questions.md and eval/judging.md.

    python3 eval/baseline.py --model <model-id>                 # first baseline, all ten
    python3 eval/baseline.py --model <model-id> --only 3 7      # some
    python3 eval/baseline.py --model <model-id> --arm harness   # second baseline, 7 to 10
    python3 eval/baseline.py --model <model-id> --smoke         # one throwaway question
    python3 eval/baseline.py --model <model-id> --tuning T2     # a tuning question, into eval/tuning/
    python3 eval/baseline.py --dry-run                          # show the command, run nothing
"""

import argparse
import concurrent.futures
import datetime
import hashlib
import json
import os
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile
import time

EVAL = pathlib.Path(__file__).resolve().parent
ROW = re.compile(r"^\|\s*(\d+)\s*\|[^|]*\|\s*(.+?)\s*\|[^|]*\|\s*$")
TUNING_ROW = re.compile(r"^\|\s*(T\d+)\s*\|[^|]*\|\s*(.+?)\s*\|\s*$")
ARMS = {
    # Restricted mode ignores every settings file and has no slash commands.
    "prompt": {
        "flags": ["--restricted", "--strict-mcp-config", "--disable-slash-commands", "--no-session-persistence"],
        "tools": "WebSearch,WebFetch",
        "allowed": "WebSearch,WebFetch",
        "prefix": "",
        "outdir": "baseline",
        "questions": range(1, 11),
        "jobs": 2,
    },
    # Restricted mode has no workflows. Safe mode keeps the built-in ones and
    # turns off CLAUDE.md, hooks, plugins, skills from disk and MCP servers.
    # An empty --setting-sources also drops the user's settings file. The
    # session is kept on disk so that a clarifying question can be answered.
    # A workflow hands back a long result as a file under /tmp/claude-<uid>/,
    # so the session may read there and nowhere else.
    "harness": {
        "flags": ["--safe-mode", "--setting-sources", "", "--strict-mcp-config"],
        "tools": "Workflow,WebSearch,WebFetch,Read",
        "allowed": "Workflow,WebSearch,WebFetch,Read(//tmp/claude-*/**)",
        "prefix": "/deep-research ",
        "outdir": "harness",
        "questions": range(7, 11),
        "jobs": 1,
    },
}
PROCEED = "proceed as written"  # the answer to a clarifying question, rule 3 in questions.md
MIN_WORDS = 1000  # the template asks for 1,500 to 2,500
SMOKE_QUESTION = "What is the newest stable release of SQLite, and what did it change?"


def questions():
    found = {}
    for line in (EVAL / "questions.md").read_text().splitlines():
        match = ROW.match(line)
        if match:
            found[int(match.group(1))] = match.group(2)
    if not set(range(1, 11)) <= set(found):
        sys.exit(f"expected questions 1 to 10 in questions.md, found {sorted(found)}")
    return found


def tuning_questions():
    rows = (TUNING_ROW.match(line) for line in (EVAL / "tuning.md").read_text().splitlines())
    return {m.group(1): m.group(2) for m in rows if m}


def command(arm, prompt, model, effort, resume=None):
    cmd = ["claude", *arm["flags"], "-p", prompt, "--model", model]
    cmd += ["--tools", arm["tools"], "--allowedTools", arm["allowed"]]
    cmd += ["--output-format", "stream-json", "--verbose"]
    if effort:
        cmd += ["--effort", effort]
    if resume:
        cmd += ["--resume", resume]
    return cmd


def call(cmd, workdir, env, timeout):
    """Run Claude Code once. Return (last result event or None, workflows finished, raw output)."""
    try:
        proc = subprocess.run(
            cmd, cwd=workdir, env=env, stdin=subprocess.DEVNULL,
            capture_output=True, text=True, timeout=timeout,
        )
        stdout, stderr = proc.stdout, proc.stderr
    except subprocess.TimeoutExpired as expired:
        stdout = expired.stdout or ""
        stdout = stdout.decode() if isinstance(stdout, bytes) else stdout
        stderr = f"timed out after {timeout} seconds"
    result, workflows = None, 0
    for line in stdout.splitlines():
        try:
            event = json.loads(line)
        except json.JSONDecodeError:
            continue
        if not isinstance(event, dict):
            continue
        if event.get("type") == "result":
            # The harness ends a turn when it starts the workflow, and another
            # when the workflow is done. The last result holds the report, and
            # its cost covers the whole session.
            result = event
        elif event.get("subtype") == "task_notification" and event.get("status") == "completed":
            workflows += 1
    return result, workflows, f"{stderr}\n---\n{stdout}"


def run_one(label, question, template, args, arm, outdir, version):
    """Run one question. Return (ok, summary line). Never return report text."""
    report_path = outdir / f"{label}.md"
    if report_path.exists() and not args.force:
        return True, f"{label}  kept   (already exists, use --force to run it again)"

    prompt = f"{question}\n\n{template}"
    env = {k: os.environ[k] for k in ("HOME", "PATH", "USER", "LANG") if k in os.environ}
    env["TERM"] = "dumb"
    workdir = tempfile.mkdtemp(prefix="loom-baseline-")
    started = datetime.datetime.now(datetime.timezone.utc).isoformat(timespec="seconds")
    clock = time.monotonic()
    harness = bool(arm["prefix"])
    calls, workflows = [], 0
    try:
        data, workflows, raw = call(command(arm, arm["prefix"] + prompt, args.model, args.effort), workdir, env, args.timeout)
        if data:
            calls.append(data)
        # Rule 3: if the harness asks instead of starting its workflow, it gets
        # one fixed answer. A short report after a finished workflow is its
        # answer, and stays as it is.
        asked = data and not data.get("is_error") and len((data.get("result") or "").split()) < MIN_WORDS
        if harness and asked and not workflows and data.get("session_id"):
            again = command(arm, PROCEED, args.model, args.effort, resume=data["session_id"])
            data, workflows, raw = call(again, workdir, env, args.timeout)
            if data:
                calls.append(data)
    finally:
        shutil.rmtree(workdir, ignore_errors=True)
    seconds = round(time.monotonic() - clock)

    if not data:
        (outdir / f"{label}.error.txt").write_text(raw)
        return False, f"{label}  FAILED no result after {seconds}s, see {label}.error.txt"

    report = (data.get("result") or "").strip()
    words = len(report.split())
    denials = sum(len(c.get("permission_denials") or []) for c in calls)
    ok = not data.get("is_error") and words >= MIN_WORDS
    if harness:  # exactly one workflow, and nothing it wanted was refused
        ok = ok and workflows == 1 and not denials
    report_path.write_text(report + "\n")
    models = sorted({m for c in calls for m in (c.get("modelUsage") or {})})
    meta = {
        "arm": args.arm,
        "question": label,
        "started": started,
        "seconds": seconds,
        "model_asked": args.model,
        "models_used": models,
        "effort": args.effort or "default",
        "cost_usd": sum(c.get("total_cost_usd") or 0 for c in calls),
        "turns": sum(c.get("num_turns") or 0 for c in calls),
        "words": words,
        "usage": data.get("usage"),
        "model_usage": data.get("modelUsage"),
        "tools": arm["allowed"],
        "workflow_runs": workflows if harness else None,
        "proceed_replies": len(calls) - 1,
        "permission_denials": denials,
        "is_error": data.get("is_error"),
        "subtype": data.get("subtype"),
        "prompt_sha256": hashlib.sha256(prompt.encode()).hexdigest(),
        "claude_version": version,
    }
    (outdir / f"{label}.json").write_text(json.dumps(meta, indent=2) + "\n")
    state = "ok    " if ok else "CHECK "
    note = f"  {workflows} workflow run(s), {len(calls) - 1} reply, {denials} denied" if harness else ""
    return ok, f"{label}  {state} {words:>5} words  ${meta['cost_usd']:>6.2f}  {seconds:>5}s  {meta['turns']} turns{note}"


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument("--arm", choices=sorted(ARMS), default="prompt", help="which baseline to run (default prompt)")
    parser.add_argument("--model", help="model id, the same one for every arm")
    parser.add_argument("--effort", help="effort level; the CLI default when left out")
    parser.add_argument("--only", nargs="+", type=int, metavar="N", help="question numbers to run")
    parser.add_argument("--jobs", type=int, help="runs at the same time (default 2, harness 1)")
    parser.add_argument("--timeout", type=int, default=3600, help="seconds per run (default 3600)")
    parser.add_argument("--force", action="store_true", help="run again even if the report exists")
    parser.add_argument("--smoke", action="store_true", help="run one throwaway question into a temp directory")
    parser.add_argument("--tuning", nargs="+", metavar="T", help="tuning questions to run, such as T2 (first baseline only)")
    parser.add_argument("--out", type=pathlib.Path, help="where the reports go (default the arm's folder)")
    parser.add_argument("--dry-run", action="store_true", help="print the command and the first prompt, run nothing")
    args = parser.parse_args()

    arm = ARMS[args.arm]
    template = (EVAL / "template.md").read_text().strip()
    extra = [n for n in questions() if n > 10] if args.arm == "prompt" else []  # one-question rounds after the scored round
    wanted = [n for n in [*arm["questions"], *extra] if (n in args.only if args.only else n <= 10)]
    if args.only and sorted(args.only) != wanted:
        parser.error(f"the {args.arm} arm answers questions {arm['questions'][0]} to {arm['questions'][-1]}")
    todo = {f"q{n:02d}": q for n, q in questions().items() if n in wanted}
    if args.tuning:
        if args.arm != "prompt" or args.only or args.smoke:
            parser.error("--tuning runs the first baseline, without --only or --smoke")
        known = tuning_questions()
        if missing := [t for t in args.tuning if t not in known]:
            parser.error(f"no tuning question {', '.join(missing)} in tuning.md")
        todo = {f"{t}-baseline": known[t] for t in args.tuning}

    if args.dry_run:
        label, question = next(iter(todo.items()))
        shown = command(arm, "<prompt>", args.model or "<model-id>", args.effort)
        print("command:", " ".join(part or '""' for part in shown))
        print(f"questions: {', '.join(todo)}")
        print(f"--- prompt for {label} ---\n{arm['prefix']}{question}\n\n{template}")
        return
    if not args.model:
        parser.error("--model is required")

    version = subprocess.run(["claude", "--version"], capture_output=True, text=True).stdout.strip()
    if args.smoke:
        outdir = pathlib.Path(tempfile.mkdtemp(prefix="loom-baseline-smoke-"))
        todo = {"smoke": SMOKE_QUESTION}
    else:
        outdir = args.out or EVAL / ("tuning" if args.tuning else arm["outdir"])
        outdir.mkdir(parents=True, exist_ok=True)

    print(f"{len(todo)} run(s), arm {args.arm}, model {args.model}, effort {args.effort or 'default'}, into {outdir}")
    all_ok = True
    with concurrent.futures.ThreadPoolExecutor(max_workers=args.jobs or arm["jobs"]) as pool:
        futures = [pool.submit(run_one, label, q, template, args, arm, outdir, version) for label, q in todo.items()]
        for future in concurrent.futures.as_completed(futures):
            ok, line = future.result()
            all_ok = all_ok and ok
            print(line, flush=True)
    sys.exit(0 if all_ok else 1)


if __name__ == "__main__":
    main()
