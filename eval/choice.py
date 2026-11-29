#!/usr/bin/env python3
"""Run a pass of the choice workflow on the question set of the owner, and score it.

    python3 eval/choice.py run <label>                         # every question of the set
    python3 eval/choice.py run <label> --only add-gate-ui/q3   # only the named questions
    python3 eval/choice.py run <label> --slot choice-lessons   # every run with --slot recall=choice-lessons

A pass starts one run of the workflow in modules/choice for each question of
eval/choice/questions.json, one after the other, because the kernel serves
one run at a time. The question of a run holds only the question and its
options. The run sees the options in an order that the id of the question
fixes, so that the first place says nothing of the owner's choice, and the
script translates the letter of the run back to the letter of the entry.

The store of the runs is .loom/choice, and it is never committed. The script
builds loom into it and keeps the results of a pass, with the run id, the
order and the letter of each question, in .loom/choice/passes/<label>.json.
It prints how many letters match, how many runs gave no answer, and under
which letter the runs most often saw the option of the owner.

Each run is a real model call and costs money: run a pass only with the
owner's word.
"""

import argparse
import collections
import hashlib
import json
import os
import pathlib
import re
import sqlite3
import subprocess
import sys

EVAL = pathlib.Path(__file__).resolve().parent
REPO = EVAL.parent
SET = EVAL / "choice" / "questions.json"
HOME = REPO / ".loom" / "choice"
MODULE = "modules/choice"
SLOT = "recall"
ANSWER = "answer.json"
DELIVERED = "delivered"
RUN_LETTERS = "abcd"

# The fields of an entry that hold the recommendation, the reason or a prediction of the agent.
AGENT_FIELDS = ("recommended", "recommendation", "reason", "predicted_answer", "predicted_outcome", "prediction")

MIN_OPTIONS = 2
MAX_OPTIONS = 4


def read_questions(path):
    """Return the entries of the question set at path; raise ValueError on a set it cannot use.

    The error names the entry and what is wrong: a second entry with the same id, fewer than
    two or more than four options, a letter that is not one of the options, or a field of the agent.
    """
    with open(path, encoding="utf-8") as f:
        entries = json.load(f)
    if not isinstance(entries, list):
        raise ValueError(f"{path}: the question set is not a JSON list")
    seen = set()
    for n, e in enumerate(entries):
        if not isinstance(e, dict) or not isinstance(e.get("id"), str):
            raise ValueError(f"{path}: entry {n} is not an object with an id")
        name = e["id"]
        if name in seen:
            raise ValueError(f"{name}: a second entry has the same id")
        seen.add(name)
        for field in AGENT_FIELDS:
            if field in e:
                raise ValueError(f"{name}: holds {field}, a field of the agent")
        options = e.get("options")
        if not isinstance(options, dict):
            raise ValueError(f"{name}: options is not an object of letters")
        if not MIN_OPTIONS <= len(options) <= MAX_OPTIONS:
            raise ValueError(f"{name}: offers {len(options)} options, not {MIN_OPTIONS} to {MAX_OPTIONS}")
        letter = e.get("letter")
        if letter not in options:
            raise ValueError(f"{name}: the letter {letter} is not one of its options")
    return entries


def order(entry):
    """Return the order in which a run sees the options of entry, as {run letter: entry letter}.

    The options are sorted by the SHA-256 of the id of the entry and the letter of the option,
    so that the order depends only on the id, and is the same in every pass (design A13).
    """
    key = lambda letter: hashlib.sha256(f"{entry['id']}\n{letter}".encode()).hexdigest()
    shuffled = sorted(sorted(entry["options"]), key=key)
    return dict(zip(RUN_LETTERS, shuffled))


def question_object(entry):
    """Return the question of the run for entry: {"question": text, "options": {run letter: text}}."""
    seen = order(entry)
    return {"question": entry["question"], "options": {run: entry["options"][own] for run, own in seen.items()}}


def start_args(entry, slot=None):
    """Return the arguments of loom for the start of a run for entry, with --slot recall=<slot> when slot is set."""
    args = ["start", MODULE, json.dumps(question_object(entry), ensure_ascii=False)]
    if slot:
        args += ["--slot", f"{SLOT}={slot}"]
    return args


def translate(seen, letter):
    """Return the letter of the entry for the letter that a run gave, by the order seen that the run saw.

    A run that gave no letter, or a letter it was not offered, gives None.
    """
    return seen.get(letter) if letter is not None else None


def select(entries, only):
    """Return the entries whose id is named in only, in the order of the set; with no only, every entry.

    Raise ValueError that names each id the set does not hold.
    """
    if not only:
        return list(entries)
    held = {e["id"] for e in entries}
    if unknown := [name for name in only if name not in held]:
        raise ValueError(f"the question set holds no entry {', '.join(unknown)}")
    named = set(only)
    return [e for e in entries if e["id"] in named]


def owner_under(seen, entry):
    """Return the run letter under which a run with the order seen saw the option of the owner."""
    return next(run for run, own in seen.items() if own == entry["letter"])


def score(results, entries):
    """Return the score text of a pass for its results.

    A run that is not delivered, or that gave no letter, gives no answer and is no match. The
    most common letter counts every run of the pass; a tie goes to the earliest letter (design A8).
    """
    by_id = {e["id"]: e for e in entries}
    matches = no_answer = 0
    under = collections.Counter()
    for r in results:
        e = by_id[r["id"]]
        under[owner_under(r["order"], e)] += 1
        given = translate(r["order"], r["letter"]) if r["status"] == DELIVERED else None
        if given is None:
            no_answer += 1
        elif given == e["letter"]:
            matches += 1
    total = len(results)
    lines = [
        f"{matches} of {total} letters match",
        f"{no_answer} run{'' if no_answer == 1 else 's'} gave no answer",
    ]
    if under:
        letter, count = min(under.items(), key=lambda item: (-item[1], item[0]))
        lines.append(f"{letter} held the owner's option in {count} of {total} questions")
    return "\n".join(lines) + "\n"


def run_records(result, entry):
    """Return the feedback records of the run of result, from entry: a list for one loom feedback import."""
    raise NotImplementedError("not implemented")


def misses_with_no_words(results, entries):
    """Return the ids of the questions whose run gave another letter than the owner, on an entry with no words."""
    raise NotImplementedError("not implemented")


def loom(home, args, cwd, log=None):
    """Run the loom binary of home on the store in home. Return (exit code, output)."""
    env = dict(os.environ, LOOM_HOME=str(home), LOOM_MODULES=str(REPO / "modules"))
    out = open(log, "a") if log else subprocess.PIPE
    try:
        proc = subprocess.run([str(home / "loom"), *args], cwd=cwd, env=env, stdout=out, stderr=subprocess.STDOUT, text=True)
    finally:
        if log:
            out.close()
    return proc.returncode, (proc.stdout or "").strip()


def store(home):
    """Open the store of home read-only."""
    return sqlite3.connect(f"file:{home / 'loom.db'}?mode=ro", uri=True)


def unfinished(home):
    """Return the ids of the runs in the store of home that are not finished."""
    if not (home / "loom.db").exists():
        return []
    return [r[0] for r in store(home).execute("select id from runs where status in ('ready', 'running')")]


def status(home, run):
    """Return the status of run in the store of home."""
    row = store(home).execute("select status from runs where id = ?", (run,)).fetchone()
    return row[0] if row else "unknown"


def answer_letter(home, run):
    """Return the letter that run gave in its last answer.json, or None when it cannot be read."""
    rows = store(home).execute(
        "select body from journal where run_id = ? and event = 'loom.step.end' order by seq", (run,)
    )
    digest = None
    for (body,) in rows:
        for artifact in json.loads(body).get("artifacts") or []:
            if artifact.get("name") == ANSWER and not artifact.get("slot"):
                digest = artifact.get("digest")
    if not digest:
        return None
    try:
        answers = json.loads((home / "artifacts" / digest).read_text())["answers"]
        letter = answers[0]["choice"]
    except (OSError, ValueError, KeyError, IndexError, TypeError):
        return None
    return letter if isinstance(letter, str) else None


def run_one(home, entry, slot, log):
    """Start and serve the run of entry. Return its result: id, run, status, letter and order."""
    result = {"id": entry["id"], "run": None, "status": "not started", "letter": None, "order": order(entry)}
    code, out = loom(home, start_args(entry, slot), cwd=REPO)
    if code:
        print(f"{entry['id']}  FAILED loom start: {out[:300]}", flush=True)
        return result
    result["run"] = out.splitlines()[-1].strip()
    loom(home, ["serve", "--drain"], cwd=home, log=log)
    result["status"] = status(home, result["run"])
    if result["status"] == DELIVERED:
        result["letter"] = answer_letter(home, result["run"])
    given = result["letter"] or "no answer"
    print(f"{entry['id']}  {result['status']}  {given}  ({result['run']})", flush=True)
    return result


def run_pass(args):
    """Make a pass: run each selected question, keep the results in the file of the pass, print the score."""
    if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]*", args.label):
        sys.exit(f"the label {args.label!r} is not a name of letters, digits, dots, dashes and underscores")
    try:
        entries = read_questions(SET)
        todo = select(entries, args.only)
    except ValueError as err:
        sys.exit(str(err))
    home = HOME
    kept = home / "passes" / f"{args.label}.json"
    if kept.exists():
        sys.exit(f"the pass {args.label} exists already in {kept}; give another label")
    if left := unfinished(home):
        sys.exit(f"the store {home} has unfinished runs ({', '.join(left)})")

    kept.parent.mkdir(parents=True, exist_ok=True)
    build = subprocess.run(["go", "build", "-o", str(home / "loom"), "./cmd/loom"], cwd=REPO, capture_output=True, text=True)
    if build.returncode:
        sys.exit(f"go build failed:\n{build.stderr}")

    slot = f", --slot {SLOT}={args.slot}" if args.slot else ", no slot"
    print(f"pass {args.label}: {len(todo)} run(s){slot}, store {home}", flush=True)
    log = home / "passes" / f"{args.label}.serve.log"
    results = []
    for e in todo:
        results.append(run_one(home, e, args.slot, log))
        record = {"label": args.label, "slot": args.slot, "results": results}
        kept.write_text(json.dumps(record, indent=2) + "\n")
    print(score(results, entries), end="")


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    commands = parser.add_subparsers(dest="command", required=True, metavar="command")
    run = commands.add_parser("run", help="make a pass of the question set and print its score",
                              description="Make a pass: one run for each question, then print the score.")
    run.add_argument("label", help="the name of the pass; its results go to .loom/choice/passes/<label>.json")
    run.add_argument("--slot", metavar="NAME", help=f"start every run with --slot {SLOT}=NAME")
    run.add_argument("--only", nargs="+", metavar="ID", help="run only the questions with these ids")
    args = parser.parse_args()
    if args.command == "run":
        run_pass(args)


if __name__ == "__main__":
    main()
