#!/usr/bin/env python3
"""Run the Loom arm: each question is one run through the kernel.

    python3 eval/loom_arm.py                 # the scored round: all ten, into eval/loom/
    python3 eval/loom_arm.py --only 3 7      # some of them
    python3 eval/loom_arm.py --tuning T2     # a tuning question, into eval/tuning/
    python3 eval/loom_arm.py --dry-run       # show the first prompt, run nothing
    python3 eval/loom_arm.py --module DIR    # another workflow folder, default workflows/deep-research

A run starts the workflow folder `workflows/deep-research`, serves it to the
gate, approves the first plan unchanged (rule 3 in questions.md) and serves it
to the end. The prompt is the question, an empty line, then eval/template.md,
unchanged. The runs go one after the other, because the kernel serves one run
at a time.

A scored run saves its report unread to qNN.md, and its cost, time and models
to qNN.json. This script never prints a report. The store with the journal
and the findings is .loom/round, and it stays unread like the reports. A
scored run needs a clean tree under modules/, workflows/, cmd/ and internal/, so
that the commit and the module digest name what ran.

A tuning run saves its report and its findings to eval/tuning/, named by
question and module digest. They may be read freely.

The cost is counted from the token counts in the journal, at list prices. A
reply that was cut off is not in the journal, so its tokens are not counted.

A run is marked CHECK when it was not delivered, when its report is short, or
when an angle was not researched. The model key and the search key are read
from the environment: ANTHROPIC_API_KEY, ANTHROPIC_BASE_URL if the model API
is not Anthropic's own address, and BRAVE_API_KEY.
"""

import argparse
import datetime
import hashlib
import json
import os
import pathlib
import sqlite3
import subprocess
import sys
import time

import baseline

EVAL = pathlib.Path(__file__).resolve().parent
REPO = EVAL.parent
FROZEN = ["modules", "workflows", "cmd", "internal", "go.mod", "go.sum"]
WORKFLOW = REPO / "workflows" / "deep-research"  # the workflow folder that a run starts
KEYS = ["ANTHROPIC_API_KEY", "BRAVE_API_KEY"]
# USD per million tokens: input, output, cache read, cache write.
PRICES = {
    "claude-opus-5-5": (4.00, 20.00, 0.20, 5.00),
    "claude-haiku-5-5": (0.10, 0.50, 0.01, 0.125),
    "stub": (0, 0, 0, 0),  # the stub workflow calls no model
}
SEARCH_USD = 0.005  # Brave, for one search
COST_BASIS = "list prices on the journal's token counts, and $5 per 1,000 searches"
NOT_RESEARCHED = "This angle was not researched:"  # how `research` records an angle that failed


def git(*args):
    return subprocess.run(["git", *args], cwd=REPO, capture_output=True, text=True).stdout.strip()


def loom(home, *args, log=None):
    """Run the loom binary on the store in home. It runs outside the repo (rule 4)."""
    env = dict(os.environ, LOOM_HOME=str(home))
    out = open(log, "a") if log else subprocess.PIPE
    try:
        proc = subprocess.run([str(home / "loom"), *args], cwd=home, env=env, stdout=out, stderr=subprocess.STDOUT, text=True)
    finally:
        if log:
            out.close()
    return proc.returncode, (proc.stdout or "").strip()


def store(home):
    return sqlite3.connect(f"file:{home / 'loom.db'}?mode=ro", uri=True)


def status(home, run):
    row = store(home).execute("select status, state from runs where id = ?", (run,)).fetchone()
    return row or ("unknown", "")


def unfinished(home):
    if not (home / "loom.db").exists():
        return []
    return [r[0] for r in store(home).execute("select id from runs where status in ('ready', 'running')")]


def cost(conversations, tool_calls):
    total = tool_calls.get("search", 0) * SEARCH_USD
    for conv in conversations:
        price = next((p for model, p in PRICES.items() if conv["model"].startswith(model)), None)
        if price is None:
            sys.exit(f"no price for the model {conv['model']}")
        usage = conv["usage"]
        tokens = (usage["input"], usage["output"], usage["cache_read"], usage["cache_write"])
        total += sum(n * p for n, p in zip(tokens, price)) / 1e6
    return total


def record(home, run):
    """Read a run's numbers from the journal. Return (meta, outputs, report path or None)."""
    db = store(home)
    digest, state_status = db.execute("select module_digest, status from runs where id = ?", (run,)).fetchone()
    stamp = lambda s: datetime.datetime.fromisoformat(s[:26].rstrip("Z"))
    steps, outputs, models, opened, report, failed_calls = {}, {}, set(), {}, None, 0
    rows = db.execute("select event, step, time, attrs, body from journal where run_id = ? order by seq", (run,))
    for event, step, at, attrs, body in rows:
        if event == "loom.step.start":
            opened[step] = stamp(at)
        if event != "loom.step.end":
            continue
        attrs, body = json.loads(attrs), json.loads(body)
        conversations = body.get("conversations") or []
        models |= {c["model"] for c in conversations}
        failed_calls += sum(1 for c in conversations if c.get("error"))
        entry = steps.setdefault(step, {"seconds": 0, "cost_usd": 0.0, "tool_calls": {}})
        if step in opened:
            entry["seconds"] += round((stamp(at) - opened.pop(step)).total_seconds())
        entry["cost_usd"] += cost(conversations, attrs.get("tool_calls") or {})
        for tool, n in (attrs.get("tool_calls") or {}).items():
            entry["tool_calls"][tool] = entry["tool_calls"].get(tool, 0) + n
        entry["outcome"] = attrs.get("outcome")
        if attrs.get("error"):
            entry["error"] = attrs["error"]
        outputs[step] = body.get("output") or {}
        for artifact in body.get("artifacts") or []:
            if artifact["name"] == "report.md":
                report = home / "artifacts" / artifact["digest"]
    research = outputs.get("research", {})
    gaps = research.get("gaps", [])
    angle_errors = [str(g.get("text", ""))[len(NOT_RESEARCHED):].strip()[:200] for g in gaps if str(g.get("text", "")).startswith(NOT_RESEARCHED)]
    meta = {
        "run": run,
        "status": state_status,
        "module_digest": digest,
        "models_used": sorted(models),
        "cost_usd": sum(s["cost_usd"] for s in steps.values()),
        "cost_basis": COST_BASIS,
        "steps": steps,
        "angles": len(outputs.get("scope", {}).get("angles", [])),
        "angles_failed": len(angle_errors),
        "angle_errors": angle_errors,
        "model_calls_failed": failed_calls,
        "findings": len(research.get("findings", [])),
        "gaps": len(gaps),
        "dropped": len(research.get("dropped", [])),
        "sources": outputs.get("write", {}).get("sources"),
        "shortened": outputs.get("write", {}).get("shortened"),
    }
    return meta, outputs, report if state_status == "delivered" else None


def findings_markdown(label, meta, outputs):
    """A tuning run's research output as Markdown, for the owner to trace a claim."""
    research = outputs.get("research", {})
    lines = [f"# {label}: what `research` found", "", f"Run `{meta['run']}`, module digest `{meta['module_digest'][:12]}`.", ""]
    for n, angle in enumerate(outputs.get("scope", {}).get("angles", []), 1):
        lines += [f"## Angle {n}", "", angle["question"], ""]
        for f in (x for x in research.get("findings", []) if x.get("angle") == n):
            lines += [f"- {f['claim']}", f"  - <{f['url']}>", f"  - \"{f['quote']}\""]
        gaps = [g["text"] for g in research.get("gaps", []) if g.get("angle") == n]
        if gaps:
            lines += ["", "**Gaps**", ""] + [f"- {g}" for g in gaps]
        dropped = [d for d in research.get("dropped", []) if d.get("angle") == n]
        if dropped:
            lines += ["", "**Dropped**", ""] + [f"- {d['claim']} ({d['reason']})" for d in dropped]
        lines.append("")
    return "\n".join(lines)


def run_one(label, question, template, args, home, outdir, commit):
    """Run one question. Return (ok, summary line). Never return report text."""
    tuning = bool(args.tuning)
    if not tuning and (outdir / f"{label}.md").exists() and not args.force:
        return True, f"{label}  kept   (already exists, use --force to run it again)"
    if left := unfinished(home):
        return False, f"{label}  FAILED the store {home} has unfinished runs ({', '.join(left)}); use another --home"

    prompt = f"{question}\n\n{template}"
    log = home / f"{label}.serve.log"
    started = datetime.datetime.now(datetime.timezone.utc).isoformat(timespec="seconds")
    clock = time.monotonic()
    code, run = loom(home, "start", str(args.module), prompt)
    if code:
        return False, f"{label}  FAILED loom start: {run[:300]}"
    loom(home, "serve", "--drain", log=log)
    if status(home, run) == ("waiting", "plan"):
        loom(home, "answer", run, "approve")
        loom(home, "serve", "--drain", log=log)
    seconds = round(time.monotonic() - clock)

    meta, outputs, report_path = record(home, run)
    report = report_path.read_text() if report_path else ""
    words = len(report.split())
    meta = {"arm": "loom", "question": label, "started": started, "seconds": seconds, "words": words, **meta,
            "git_commit": commit, "prompt_sha256": hashlib.sha256(prompt.encode()).hexdigest()}
    name = label
    if tuning:
        name = f"{label}-report-{meta['module_digest'][:12]}"
        if (outdir / f"{name}.md").exists():
            name += f"-{run}"
    if report:
        (outdir / f"{name}.md").write_text(report)
    (outdir / f"{name}.json").write_text(json.dumps(meta, indent=2) + "\n")
    if tuning:
        (outdir / f"{name.replace('-report-', '-findings-')}.md").write_text(findings_markdown(label, meta, outputs))

    ok = meta["status"] == "delivered" and words >= baseline.MIN_WORDS and not meta["angles_failed"]
    note = f"{meta['angles']} angles, {meta['findings']} findings, {meta['gaps']} gaps"
    if meta["angles_failed"]:
        note += f", {meta['angles_failed']} angle(s) not researched"
    if meta["model_calls_failed"]:
        note += f", {meta['model_calls_failed']} model call(s) failed"
    if meta["status"] != "delivered":
        last = next(reversed(meta["steps"].items()), ("no step", {}))
        note += f", {meta['status']} at {last[0]}: {last[1].get('outcome')} {str(last[1].get('error', ''))[:200]}"
    state = "ok    " if ok else "CHECK "
    return ok, f"{label}  {state} {words:>5} words  ${meta['cost_usd']:>6.2f}  {seconds:>5}s  {note}  ({run}, {name}.json)"


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument("--only", nargs="+", type=int, metavar="N", help="question numbers to run")
    parser.add_argument("--tuning", nargs="+", metavar="T", help="tuning questions to run, such as T2")
    parser.add_argument("--home", type=pathlib.Path, help="the store (default .loom/round, or .loom/tuning)")
    parser.add_argument("--out", type=pathlib.Path, help="where the reports go (default eval/loom, or eval/tuning)")
    parser.add_argument("--module", type=pathlib.Path, default=WORKFLOW, help="the workflow folder (default workflows/deep-research)")
    parser.add_argument("--force", action="store_true", help="run again even if the report exists")
    parser.add_argument("--dry-run", action="store_true", help="print the first prompt, run nothing")
    args = parser.parse_args()
    # loom runs in the store folder, so a relative folder must be resolved here, against the caller's folder.
    args.module = args.module.resolve()

    template = (EVAL / "template.md").read_text().strip()
    if args.tuning:
        known = baseline.tuning_questions()
        if missing := [t for t in args.tuning if t not in known]:
            parser.error(f"no tuning question {', '.join(missing)} in tuning.md")
        todo = {t: known[t] for t in args.tuning}
        outdir = EVAL / "tuning"
    else:
        todo = {f"q{n:02d}": q for n, q in baseline.questions().items() if (n in args.only if args.only else n <= 10)}
        outdir = EVAL / "loom"
    outdir = (args.out or outdir).resolve()
    home = (args.home or REPO / ".loom" / ("tuning" if args.tuning else "round")).resolve()

    if args.dry_run:
        label, question = next(iter(todo.items()))
        print(f"questions: {', '.join(todo)}\nstore: {home}\nreports: {outdir}")
        print(f"--- prompt for {label} ---\n{question}\n\n{template}")
        return
    if args.module == WORKFLOW.resolve() and (unset := [k for k in KEYS if not os.environ.get(k)]):
        sys.exit(f"not set in the environment: {', '.join(unset)}")
    if not args.tuning and (dirty := git("status", "--porcelain", "--", *FROZEN)):
        sys.exit(f"a scored run needs a clean tree under modules/, workflows/, cmd/ and internal/:\n{dirty}")
    commit = git("rev-parse", "HEAD")

    home.mkdir(parents=True, exist_ok=True)
    outdir.mkdir(parents=True, exist_ok=True)
    build = subprocess.run(["go", "build", "-o", str(home / "loom"), "./cmd/loom"], cwd=REPO, capture_output=True, text=True)
    if build.returncode:
        sys.exit(f"go build failed:\n{build.stderr}")

    print(f"{len(todo)} run(s), arm loom, commit {commit[:7]}, store {home}, into {outdir}", flush=True)
    all_ok = True
    for label, question in todo.items():
        ok, line = run_one(label, question, template, args, home, outdir, commit)
        all_ok = all_ok and ok
        print(line, flush=True)
    sys.exit(0 if all_ok else 1)


if __name__ == "__main__":
    main()
