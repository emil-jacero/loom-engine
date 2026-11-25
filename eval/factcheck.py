#!/usr/bin/env python3
"""Check the facts in the blinded reports with Claude Code (judging.md).

    python3 eval/factcheck.py --model <model-id>              # all ten, into eval/round/checks/
    python3 eval/factcheck.py --model <model-id> --only 3 7   # some
    python3 eval/factcheck.py --model <model-id> --tuning T2  # Loom and the baseline on T2, into eval/tuning/
    python3 eval/factcheck.py --model <model-id> --propose    # propose a verdict on facts
    python3 eval/factcheck.py --dry-run                       # show the command and the brief, run nothing

One run for each question gets the brief in eval/factcheck.md, the question,
and the blinded copies A, B and C of that question. It lists the claims each
report rests on and whether each claim's cited source supports it. It gives
no verdict. The run starts in an empty directory outside the repo, with
WebSearch and WebFetch only, like the first baseline.

The check is saved unread to round/checks/qNN.md, and its cost and time to
qNN.json. The checks are sealed like the reports. This script never prints a
report or a check.

With --propose, a second run for each question gets the brief in
eval/factcheck-verdict.md, the question, the copies and the check. It decides
which flagged claims are wrong facts that matter. From that the script
derives the verdict on facts by the rule in judging.md, saves both to
round/checks/qNN-proposal.json, and adds two lines marked "Agent" to each
question in round/verdicts.md. The owner's own verdict stays the record.

A tuning run gives the two T2 reports in a random order, writes which letter
is which into its JSON, and saves to eval/tuning/T2-factcheck.md. It may be
read freely.
"""

import argparse
import concurrent.futures
import datetime
import hashlib
import json
import os
import pathlib
import random
import re
import shutil
import subprocess
import sys
import tempfile
import time

import baseline

EVAL = baseline.EVAL
BRIEF = EVAL / "factcheck.md"
PROPOSE_BRIEF = EVAL / "factcheck-verdict.md"
AGENT_FACTS = "- **Agent, wrong facts that matter:**"
AGENT_VERDICT = "- **Agent, verdict on facts:**"
ARM = baseline.ARMS["prompt"]
MAX_PROMPT = 120_000  # bytes. Linux takes at most 128 KiB in one argument.
TUNING = {"T2": {"loom": "T2-report-c9471f9e8079-r-99c209.md", "baseline": "T2-baseline.md"}}


def prompt_for(brief, question, reports):
    """The brief, the question, then each report under its letter. reports: {letter: text}."""
    parts = [brief.strip(), "# The question", question.strip()]
    for letter in sorted(reports):
        parts += [f"# Report {letter}", reports[letter].strip()]
    return "\n\n".join(parts) + "\n"


def parse_claims(text):
    """The claims from the last ```json block of a reply. Raise ValueError if it is missing or malformed."""
    blocks = re.findall(r"```json\s*(.*?)```", text, flags=re.S)
    if not blocks:
        raise ValueError("no json block")
    claims = json.loads(blocks[-1])["claims"]
    for c in claims:
        if not isinstance(c, dict) or c.get("report") not in ("A", "B", "C") or not isinstance(c.get("wrong"), bool) or not isinstance(c.get("matters"), bool):
            raise ValueError(f"bad claim: {c!r}")
    return claims


def facts_verdict(letters, claims):
    """The verdict on facts (judging.md): a report with a wrong fact that matters loses to every report without one."""
    bad = sorted({c["report"] for c in claims if c["wrong"] and c["matters"]} & set(letters))
    good = [x for x in letters if x not in bad]
    if not bad:
        return "no decision on facts: no report has a wrong fact that matters"
    if not good:
        return "tie on facts: every report has a wrong fact that matters"
    if len(letters) == 2:
        return good[0]
    return " = ".join(good) + ", then " + " = ".join(bad)


def agent_lines(letters, claims):
    """The lines that go into one question of verdicts.md."""
    lines = [AGENT_FACTS + (" none" if not any(c["wrong"] and c["matters"] for c in claims) else "")]
    for c in claims:
        if c["wrong"] and c["matters"]:
            lines.append(f"  - {c['report']}: {c.get('claim', '').strip()}. {c.get('why', '').strip()} ({c.get('source', '').strip()})")
    lines.append(f"{AGENT_VERDICT} {facts_verdict(letters, claims)}")
    return lines


def fill_verdicts(text, proposals):
    """Add the agent's lines after each question's arm guess. proposals: {label: lines}."""
    if AGENT_VERDICT in text:
        raise ValueError("verdicts.md already holds the agent's lines")
    out, label, done = [], None, set()
    for line in text.splitlines():
        out.append(line)
        if line.startswith("## q"):
            label = line[3:6]
        elif line.startswith("- **Arm guess:**") and label in proposals:
            out.extend(proposals[label])
            done.add(label)
    if done != set(proposals):
        raise ValueError(f"no arm guess line for {sorted(set(proposals) - done)}")
    return "\n".join(out) + "\n"


def propose_one(label, prompt, outdir, args, letters):
    """Run one proposal. Return (ok, summary line, agent lines or None). Never return report text."""
    env = {k: os.environ[k] for k in ("HOME", "PATH", "USER", "LANG") if k in os.environ}
    env["TERM"] = "dumb"
    workdir = tempfile.mkdtemp(prefix="loom-factcheck-")
    clock = time.monotonic()
    try:
        data, _, raw = baseline.call(baseline.command(ARM, prompt, args.model, args.effort), workdir, env, args.timeout)
    finally:
        shutil.rmtree(workdir, ignore_errors=True)
    seconds = round(time.monotonic() - clock)
    if not data:
        (outdir / f"{label}-proposal.error.txt").write_text(raw)
        return False, f"{label}  FAILED no result after {seconds}s", None
    text = (data.get("result") or "").strip()
    try:
        claims = parse_claims(text)
    except (ValueError, KeyError, json.JSONDecodeError) as err:
        (outdir / f"{label}-proposal.error.txt").write_text(text)
        return False, f"{label}  FAILED the reply has no valid claims ({err})", None
    lines = agent_lines(letters, claims)
    meta = {
        "question": label, "seconds": seconds, "model_asked": args.model, "effort": args.effort or "default",
        "cost_usd": data.get("total_cost_usd") or 0, "turns": data.get("num_turns") or 0,
        "brief_sha256": hashlib.sha256(PROPOSE_BRIEF.read_bytes()).hexdigest(),
        "claims": claims, "verdict_on_facts": facts_verdict(letters, claims),
    }
    (outdir / f"{label}-proposal.json").write_text(json.dumps(meta, indent=2) + "\n")
    upheld = sum(1 for c in claims if c["wrong"] and c["matters"])
    return True, f"{label}  ok     {len(claims):>3} claims judged, {upheld:>2} wrong and matter  ${meta['cost_usd']:>6.2f}  {seconds:>5}s", lines


def check_one(label, prompt, outdir, args, extra):
    """Run one check. Return (ok, summary line). Never return the check's text."""
    out = outdir / f"{label}.md"
    if out.exists() and not args.force:
        return True, f"{label}  kept   (already exists, use --force to run it again)"
    if len(prompt.encode()) > MAX_PROMPT:
        return False, f"{label}  FAILED the prompt has {len(prompt.encode())} bytes, more than {MAX_PROMPT}"
    env = {k: os.environ[k] for k in ("HOME", "PATH", "USER", "LANG") if k in os.environ}
    env["TERM"] = "dumb"
    workdir = tempfile.mkdtemp(prefix="loom-factcheck-")
    started = datetime.datetime.now(datetime.timezone.utc).isoformat(timespec="seconds")
    clock = time.monotonic()
    try:
        data, _, raw = baseline.call(baseline.command(ARM, prompt, args.model, args.effort), workdir, env, args.timeout)
    finally:
        shutil.rmtree(workdir, ignore_errors=True)
    seconds = round(time.monotonic() - clock)
    if not data:
        (outdir / f"{label}.error.txt").write_text(raw)
        return False, f"{label}  FAILED no result after {seconds}s, see {label}.error.txt"
    text = (data.get("result") or "").strip()
    rows = sum(1 for line in text.splitlines() if line.startswith("| ") and line[2:3].isdigit())
    flagged = sum(1 for line in text.splitlines()
                  if line.startswith("| ") and ("| not supported |" in line or "| contradicted |" in line))
    ok = not data.get("is_error") and text.startswith("## Report A") and rows > 0
    out.write_text(text + "\n")
    meta = {
        "question": label,
        "started": started,
        "seconds": seconds,
        "model_asked": args.model,
        "models_used": sorted(data.get("modelUsage") or {}),
        "effort": args.effort or "default",
        "cost_usd": data.get("total_cost_usd") or 0,
        "turns": data.get("num_turns") or 0,
        "claims": rows,
        "flagged": flagged,
        "is_error": data.get("is_error"),
        "brief_sha256": hashlib.sha256(BRIEF.read_bytes()).hexdigest(),
        **extra,
    }
    (outdir / f"{label}.json").write_text(json.dumps(meta, indent=2) + "\n")
    state = "ok    " if ok else "CHECK "
    return ok, f"{label}  {state} {rows:>3} claims, {flagged:>2} flagged  ${meta['cost_usd']:>6.2f}  {seconds:>5}s  {meta['turns']} turns"


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument("--model", help="model id")
    parser.add_argument("--effort", help="effort level; the CLI default when left out")
    parser.add_argument("--only", nargs="+", type=int, metavar="N", help="question numbers to check")
    parser.add_argument("--tuning", choices=sorted(TUNING), help="check a tuning question's reports instead")
    parser.add_argument("--jobs", type=int, default=2, help="runs at the same time (default 2)")
    parser.add_argument("--timeout", type=int, default=3600, help="seconds per run (default 3600)")
    parser.add_argument("--force", action="store_true", help="run again even if the check exists")
    parser.add_argument("--round", type=pathlib.Path, default=EVAL / "round", help="the blinded round (default eval/round)")
    parser.add_argument("--propose", action="store_true", help="propose a verdict on facts from the checks, into verdicts.md")
    parser.add_argument("--dry-run", action="store_true", help="print the command and the brief, run nothing")
    args = parser.parse_args()

    brief = BRIEF.read_text()
    jobs = {}  # label: (prompt, extra metadata)
    if args.tuning:
        if args.only:
            parser.error("--tuning takes no --only")
        arms = list(TUNING[args.tuning].items())
        random.SystemRandom().shuffle(arms)
        letters = dict(zip("AB", arms))
        reports = {k: (EVAL / "tuning" / name).read_text() for k, (_, name) in letters.items()}
        question = baseline.tuning_questions()[args.tuning]
        jobs[f"{args.tuning}-factcheck"] = (prompt_for(brief, question, reports), {"letters": {k: a for k, (a, _) in letters.items()}})
        outdir = EVAL / "tuning"
    else:
        rounddir = args.round
        if not rounddir.is_dir():
            sys.exit(f"no {rounddir}: run blind.py first")
        for n, question in baseline.questions().items():
            qdir = rounddir / f"q{n:02d}"
            if (args.only and n not in args.only) or not qdir.is_dir():
                continue
            reports = {p.stem: p.read_text() for p in sorted(qdir.glob("[A-C].md"))}
            if args.propose:
                check = (rounddir / "checks" / f"q{n:02d}.md").read_text()
                prompt = prompt_for(PROPOSE_BRIEF.read_text(), question, reports) + "\n# The fact check\n\n" + check.strip() + "\n"
                jobs[f"q{n:02d}"] = (prompt, {"reports": sorted(reports)})
            else:
                jobs[f"q{n:02d}"] = (prompt_for(brief, question, reports), {"reports": sorted(reports)})
        outdir = rounddir / "checks"
    if args.propose and args.tuning:
        parser.error("--propose works on the round only")

    if args.dry_run:
        shown = baseline.command(ARM, "<prompt>", args.model or "<model-id>", args.effort)
        print("command:", " ".join(part or '""' for part in shown))
        for label, (prompt, extra) in jobs.items():
            print(f"{label}: {len(prompt.encode())} bytes, {extra}")
        print(f"--- brief ---\n{brief}")
        return
    if not args.model:
        parser.error("--model is required")

    outdir.mkdir(exist_ok=True)
    if args.propose:
        verdicts = args.round / "verdicts.md"
        if AGENT_VERDICT in verdicts.read_text():
            sys.exit("verdicts.md already holds the agent's lines")
        print(f"{len(jobs)} proposal(s), model {args.model}, effort {args.effort or 'default'}")
        proposals, all_ok = {}, True
        with concurrent.futures.ThreadPoolExecutor(max_workers=args.jobs) as pool:
            futures = {pool.submit(propose_one, label, p, outdir, args, extra["reports"]): label for label, (p, extra) in jobs.items()}
            for future in concurrent.futures.as_completed(futures):
                ok, line, lines = future.result()
                all_ok = all_ok and ok
                if lines:
                    proposals[futures[future]] = lines
                print(line, flush=True)
        if not all_ok:
            sys.exit("Nothing was written to verdicts.md. Run --propose again for all questions.")
        verdicts.write_text(fill_verdicts(verdicts.read_text(), proposals))
        print(f"verdicts.md: agent lines added to {len(proposals)} question(s)")
        return
    print(f"{len(jobs)} check(s), model {args.model}, effort {args.effort or 'default'}, into {outdir}")
    all_ok = True
    with concurrent.futures.ThreadPoolExecutor(max_workers=args.jobs) as pool:
        futures = [pool.submit(check_one, label, p, outdir, args, extra) for label, (p, extra) in jobs.items()]
        for future in concurrent.futures.as_completed(futures):
            ok, line = future.result()
            all_ok = all_ok and ok
            print(line, flush=True)
    sys.exit(0 if all_ok else 1)


if __name__ == "__main__":
    main()
