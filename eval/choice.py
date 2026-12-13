#!/usr/bin/env python3
"""Run a pass of the choice workflow on the question set of the owner, score it, and store its records.

    python3 eval/choice.py run <label>                                # every question of the set
    python3 eval/choice.py run <label> --only add-gate-ui/q3          # only the named questions
    python3 eval/choice.py run <label> --slot recall=choice-lessons   # every run with that flag
    python3 eval/choice.py records <label>                            # store the feedback records of the pass

A pass starts one run of the workflow folder workflows/choice for each question of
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

The command records writes the feedback records of a pass from the answers
of the owner, with the author kind person: an accept on a match, and on a
miss a correction of the letter, with the owner's words as its reason. It
stores the records of each run with one loom feedback import, and lists each
miss on a question with no words of the owner, so that the owner can add
words to the set. A run with no answer, and a miss with no words, get no record.
The records of a run are stored once: a second call stores only the records
that are new.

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
MODULE = "workflows/choice"
SLOT = "recall"
ANSWER = "answer.json"
DELIVERED = "delivered"
RUN_LETTERS = "abcd"

# The feedback records of a pass: what a correction names, and who gave the answer.
ITEM = "choice"
FIELD = "choice"
AUTHOR = "person"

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
    """Return the arguments of loom for the start of a run for entry.

    slot is the value of the flag --slot of the pass, recall=<name>. It goes to loom start as it
    is (design V3). With no slot, the run starts with no --slot.
    """
    args = ["start", MODULE, json.dumps(question_object(entry), ensure_ascii=False)]
    if slot:
        args += ["--slot", slot]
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


def given_letter(result):
    """Return the letter of the entry that the run of result gave, or None for no answer."""
    return translate(result["order"], result["letter"]) if result["status"] == DELIVERED else None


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
        given = given_letter(r)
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
    """Return the feedback records of the run of result, from entry: a list for one loom feedback import.

    A match gives an accept on answer.json. A miss gives a correction of the field choice of the
    item choice, with the owner's option under the letter that the run saw it under, and the words
    of the owner as its reason. A miss on an entry with no words, and a run with no answer, give none.
    """
    given = given_letter(result)
    if given is None:
        return []
    if given == entry["letter"]:
        return [{"target": {"artifact": ANSWER}, "kind": "accept", "author": {"kind": AUTHOR}}]
    if not entry.get("words"):
        return []
    return [{
        "target": {"artifact": ANSWER, "selector": {"item": ITEM, "field": FIELD}},
        "kind": "correction",
        "value": owner_under(result["order"], entry),
        "reason": entry["words"],
        "author": {"kind": AUTHOR},
    }]


def misses_with_no_words(results, entries):
    """Return the ids of the questions whose run gave another letter than the owner, on an entry with no words."""
    by_id = {e["id"]: e for e in entries}
    listed = []
    for r in results:
        e = by_id[r["id"]]
        given = given_letter(r)
        if given is not None and given != e["letter"] and not e.get("words"):
            listed.append(r["id"])
    return listed


def runs_to_store(results, entries, stored):
    """Return the runs of a pass whose records a records call stores now, as pairs (result, records).

    stored holds the ids of the runs whose records an earlier call stored. Such a run is not
    picked, and a run with no records is not picked either. The pairs keep the order of results
    (design V2).
    """
    by_id = {e["id"]: e for e in entries}
    picked = []
    for r in results:
        if r["run"] in stored:
            continue
        if records := run_records(r, by_id[r["id"]]):
            picked.append((r, records))
    return picked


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


def check_label(label):
    """Exit when label is not a name of letters, digits, dots, dashes and underscores."""
    if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]*", label):
        sys.exit(f"the label {label!r} is not a name of letters, digits, dots, dashes and underscores")


def run_pass(args):
    """Make a pass: run each selected question, keep the results in the file of the pass, print the score."""
    check_label(args.label)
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

    slot = f", --slot {args.slot}" if args.slot else ", no slot"
    print(f"pass {args.label}: {len(todo)} run(s){slot}, store {home}", flush=True)
    log = home / "passes" / f"{args.label}.serve.log"
    results = []
    for e in todo:
        results.append(run_one(home, e, args.slot, log))
        record = {"label": args.label, "slot": args.slot, "results": results}
        kept.write_text(json.dumps(record, indent=2) + "\n")
    print(score(results, entries), end="")


def store_records(args):
    """Store the feedback records of a pass: one loom feedback import for each run with records.

    The file of a run goes to .loom/choice/passes/<label>.records/<run>.json, and the ids that the
    import printed go beside it, to <run>.ids. The ids file marks its run as stored: a second
    call leaves such a run out, and imports only the runs that got records since
    (runs_to_store). The command then lists each miss on a question with no words of the owner.
    """
    check_label(args.label)
    home = HOME
    kept = home / "passes" / f"{args.label}.json"
    if not kept.exists():
        sys.exit(f"the pass {args.label} has no file {kept}; run the pass first")
    results = [r for r in json.loads(kept.read_text())["results"] if r["run"]]
    try:
        entries = read_questions(SET)
    except ValueError as err:
        sys.exit(str(err))
    held = {e["id"]: e for e in entries}
    if unknown := sorted({r["id"] for r in results if r["id"] not in held}):
        sys.exit(f"the question set holds no entry {', '.join(unknown)}")
    if not (home / "loom").exists():
        sys.exit(f"no loom binary in {home}; run a pass first")

    folder = home / "passes" / f"{args.label}.records"
    folder.mkdir(parents=True, exist_ok=True)
    stored = {r["run"] for r in results if (folder / f"{r['run']}.ids").exists()}
    picked = runs_to_store(results, entries, stored)
    for r, records in picked:
        file = folder / f"{r['run']}.json"
        file.write_text(json.dumps({"records": records}, indent=2, ensure_ascii=False) + "\n")
        code, out = loom(home, ["feedback", "import", r["run"], str(file)], cwd=home)
        if code:
            sys.exit(f"{r['id']}  FAILED loom feedback import {r['run']}: {out[:300]}")
        (folder / f"{r['run']}.ids").write_text(out + "\n")
        print(f"{r['id']}  {records[0]['kind']}  ({r['run']})", flush=True)
    print(f"pass {args.label}: records stored for {len(picked)} run(s), {len(stored)} run(s) stored already")
    if missed := misses_with_no_words(results, entries):
        print(f"{len(missed)} miss(es) on a question with no words of the owner; add words to {SET.relative_to(REPO)}:")
        for name in missed:
            print(f"  {name}")


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    commands = parser.add_subparsers(dest="command", required=True, metavar="command")
    run = commands.add_parser("run", help="make a pass of the question set and print its score",
                              description="Make a pass: one run for each question, then print the score.")
    run.add_argument("label", help="the name of the pass; its results go to .loom/choice/passes/<label>.json")
    run.add_argument("--slot", metavar=f"{SLOT}=NAME",
                     help=f"start every run with --slot {SLOT}=NAME; the value goes to loom start as it is")
    run.add_argument("--only", nargs="+", metavar="ID", help="run only the questions with these ids")
    records = commands.add_parser("records", help="store the feedback records of a pass, from the answers of the owner",
                                  description="Store the feedback records of a pass: one loom feedback import for each "
                                              "run, then list each miss on a question with no words of the owner.")
    records.add_argument("label", help="the name of the pass; its results are read from .loom/choice/passes/<label>.json")
    args = parser.parse_args()
    if args.command == "run":
        run_pass(args)
    elif args.command == "records":
        store_records(args)


if __name__ == "__main__":
    main()
