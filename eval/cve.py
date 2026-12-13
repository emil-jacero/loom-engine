#!/usr/bin/env python3
"""Pick the cases of the CVE recall test, run a pass over a set of cases, store the records of a teaching pass, count the corrected teaching cases, and count the verdict of two test passes.

The cases come from the Red Hat security data (CC BY 4.0,
https://access.redhat.com/security/data). A case file is one JSON list of
cases. A case holds the id of the CVE, its title, its text, the severity that
Red Hat gave, the date on which it became public, and its component: the text
of the title before its first colon, in lowercase. A teaching case also holds
the statement of Red Hat. A test case holds no statement.

The pick takes the CVEs of a window in the order of the SHA-256 of the CVE id,
so that only the ids fix the cases and no person chose one. It takes a CVE
while its component has fewer than two cases in the file, until the file is
full. The record of each CVE decides: the pick skips a CVE whose record holds
a severity outside the four, no title or no text. The teaching pick skips a
CVE with no statement. The test pick skips every component of a teaching case.
The pick gets the download of a record as an argument, so that no test
touches the web.

    python3 eval/cve.py freeze                                   # download the data and write the two case files once
    python3 eval/cve.py run <label> --set teach                  # every case of the set
    python3 eval/cve.py run <label> --set teach --only <id>      # only the named cases
    python3 eval/cve.py run <label> --set test-1 --slot recall=<name>   # every run with that flag
    python3 eval/cve.py records <label>                          # store the feedback records of a teaching pass
    python3 eval/cve.py corrected <first> <without> <with>       # count the corrected teaching cases
    python3 eval/cve.py verdict <without> <with>                 # count the wins of recall and the pass mark

The command freeze writes the two case files, eval/cve/teach.json and
eval/cve/test-1.json. It downloads the list of CVEs of both windows and the
record of each candidate, one request at a time, picks the teaching cases
first and the test cases next, and writes both files only when both picks are
full. It stops before any download when one of the files exists: once
written, they are never written again. It calls no model.

The command run makes a pass over one set: teach is the teaching file, and
test-1 is the test file. It starts one run of the workflow folder workflows/cve for
each case, one after the other, because the kernel serves one run at a time.
The question of a run holds only the id, the title and the text of the case.
The store of the runs is .loom/cve, and it is never committed. The script
builds loom into it and keeps the result of each run, with its run id, its
status and the severity it gave, in .loom/cve/passes/<label>.json as soon as
the run ends. A run with the label of a pass that exists goes on: it runs
only the cases with no run, and it refuses another set or another slot. A run
that ended is final, also with no answer. The command prints how many
severities match, how many runs gave no answer, and how many runs rated
lower and higher than Red Hat.

The command records writes the feedback records of a pass over the set teach
from the Red Hat records, with the author kind person: an accept on a match,
and on a miss a correction of the severity to the one of Red Hat, with the
statement of the case as its reason. A run with no answer gets no record. It
stores the records of each run with one loom feedback import. It refuses a
pass over a test set before it writes any file: no run on a test case gets a
record. The records of a run are stored once: a second call stores only the
records that are new.

The command corrected takes the labels of three passes over the set teach:
the first pass, a later pass with no recall and a later pass with recall. A
corrected case is a case whose run in the first pass gave another severity
than Red Hat; a run with no answer is none. It prints the number of corrected
cases, how many of them each later pass matches, and whether the first half
of the done-when holds: it holds when the pass with recall matches more of
them. It refuses a pass over another set, a slot on the first or the second
pass, no slot on the third, and a pass with no result for a case of the set.
It calls no model.

The command verdict takes the labels of two passes over one test set: the
first with no slot, the second with the slot of recall. A case differs when
exactly one pass gives the Red Hat severity; a run with no answer is no match.
Recall wins a differing case when the pass with recall is the one that
matches, and loses it otherwise. The command prints the matches of each pass,
the wins and the losses, the wins that are needed, and whether the pass mark
is met: two equal passes reach the wins that are needed at most 11 times in
1,024, the chance of 9 wins of 10. With fewer than 7 differing cases the mark
is not met. It refuses a teaching pass, two passes over different sets, a
slot on the first pass, no slot on the second, and a pass with no result for
a case of the set. It calls no model.

Each run is a real model call and costs money: run a pass only with the
owner's word.
"""

import argparse
import datetime
import hashlib
import itertools
import json
import math
import os
import pathlib
import re
import sqlite3
import subprocess
import sys
import time
import urllib.error
import urllib.request

# The Red Hat security data: a page of the list of CVEs, and the record of one CVE.
LIST = ("https://access.redhat.com/hydra/rest/securitydata/cve.json"
        "?after={after}&before={before}&per_page={per_page}&page={page}")
RECORD = "https://access.redhat.com/hydra/rest/securitydata/cve/{id}.json"
PER_PAGE = 1000
AGENT = "loom-eval-cve/1.0 (python urllib)"
PAUSE = 0.2
TRIES = 4

# The folder of the case files, beside this script.
EVAL = pathlib.Path(__file__).resolve().parent
REPO = EVAL.parent
CASES = EVAL / "cve"
TEACH_SIZE = 100
TEST_SIZE = 500

LEVELS = ("low", "moderate", "important", "critical")

# The windows of the public dates, first and last day included.
TEACH_WINDOW = ("2026-01-01", "2026-06-30")
TEST_WINDOW = ("2026-07-01", "2026-10-31")

TEACH_FILE = "teach.json"
TEST_FILE = "test-1.json"

# The sets of a pass: the case file of each, and whether its cases are teaching cases.
SETS = {"teach": (TEACH_FILE, True), "test-1": (TEST_FILE, False)}

# A pass: the store of its runs, the module of the workflow, and the artifact of the answer.
HOME = REPO / ".loom" / "cve"
MODULE = "workflows/cve"
SLOT = "recall"
RATING = "rating.json"
DELIVERED = "delivered"

# The feedback records of a teaching pass: what a correction names, and who gave the answer.
ITEM = "rating"
FIELD = "severity"
AUTHOR = "person"

# At most this many cases of one component in a case file.
PER_COMPONENT = 2

# The fields of every case, and the field that only a teaching case holds.
FIELDS = ("id", "title", "text", "severity", "public", "component")
STATEMENT = "statement"


def component(title):
    """Return the component of a CVE title: the text before its first colon, in lowercase."""
    return title.split(":", 1)[0].strip().lower()


def hash_key(id):
    """The place of a CVE id in the order of the pick: the SHA-256 of the id."""
    return hashlib.sha256(id.encode()).hexdigest()


def candidates(rows, window):
    """Return the CVE ids of the list rows that became public in window, in the order of the pick.

    A row that holds no CVE id or no public date is left out. An id that is in two rows counts once.
    """
    first, last = window
    found = set()
    for r in rows:
        if not isinstance(r, dict) or not isinstance(r.get("CVE"), str):
            continue
        if first <= str(r.get("public_date") or "")[:10] <= last:
            found.add(r["CVE"])
    return sorted(found, key=hash_key)


def case_of(id, record, window, teaching):
    """Return the case of the Red Hat record of id, or None when the record cannot be a case.

    The record cannot be a case when it holds a severity outside the four, no title, no text,
    or a public date outside window; for a teaching case, also when it holds no statement.
    """
    if not isinstance(record, dict):
        return None
    severity = str(record.get("threat_severity") or "").strip().lower()
    bugzilla = record.get("bugzilla")
    title = bugzilla.get("description") if isinstance(bugzilla, dict) else None
    title = title.strip() if isinstance(title, str) else ""
    details = record.get("details")
    details = details if isinstance(details, list) else []
    text = "\n\n".join(t.strip() for t in details if isinstance(t, str) and t.strip())
    public = str(record.get("public_date") or "")[:10]
    first, last = window
    if severity not in LEVELS or not title or not text or not first <= public <= last:
        return None
    found = {"id": id, "title": title, "text": text, "severity": severity, "public": public,
             "component": component(title)}
    if teaching:
        statement = record.get(STATEMENT)
        statement = statement.strip() if isinstance(statement, str) else ""
        if not statement:
            return None
        found[STATEMENT] = statement
    return found


def pick(rows, fetch, window, size, teaching, taken=()):
    """Return up to size cases from the list rows, with fetch(id) as the download of a record.

    The pick skips each component in taken.
    """
    taken = set(taken)
    cases = []
    count = {}
    for id in candidates(rows, window):
        if len(cases) >= size:
            break
        found = case_of(id, fetch(id), window, teaching)
        if found is None:
            continue
        name = found["component"]
        if name in taken or count.get(name, 0) >= PER_COMPONENT:
            continue
        count[name] = count.get(name, 0) + 1
        cases.append(found)
    return cases


def pick_teach(rows, fetch, size=100):
    """Return the teaching cases picked from the list rows, with fetch(id) as the download of a record."""
    return pick(rows, fetch, TEACH_WINDOW, size, teaching=True)


def pick_test(rows, fetch, teach, size=500):
    """Return the test cases picked from the list rows, skipping each component of the teaching cases teach."""
    return pick(rows, fetch, TEST_WINDOW, size, teaching=False, taken=(c["component"] for c in teach))


def read_cases(path, teaching):
    """Return the cases of the case file at path; raise ValueError on a file it cannot use.

    The error names the case and what is wrong: a field that is missing or not a string, an empty
    title or text, a second case with the same id, a severity outside the four, a third case of
    one component, a teaching case with no statement, or a test case with a statement.
    """
    with open(path, encoding="utf-8") as f:
        cases = json.load(f)
    if not isinstance(cases, list):
        raise ValueError(f"{path}: the case file is not a JSON list")
    seen = set()
    count = {}
    for n, c in enumerate(cases):
        if not isinstance(c, dict) or not isinstance(c.get("id"), str) or not c["id"].strip():
            raise ValueError(f"{path}: case {n + 1} holds no id")
        id = c["id"]
        for field in FIELDS:
            if not isinstance(c.get(field), str):
                raise ValueError(f"{path}: case {id} holds no {field}")
        for field in ("title", "text", "component"):
            if not c[field].strip():
                raise ValueError(f"{path}: case {id} holds an empty {field}")
        if id in seen:
            raise ValueError(f"{path}: two cases have the id {id}")
        seen.add(id)
        if c["severity"] not in LEVELS:
            raise ValueError(f"{path}: case {id} holds the severity {c['severity']!r}, not one of {', '.join(LEVELS)}")
        name = c["component"]
        count[name] = count.get(name, 0) + 1
        if count[name] > PER_COMPONENT:
            raise ValueError(f"{path}: case {id} is case {count[name]} of the component {name}, "
                             f"and a file holds at most {PER_COMPONENT}")
        statement = c.get(STATEMENT)
        if teaching and not (isinstance(statement, str) and statement.strip()):
            raise ValueError(f"{path}: the teaching case {id} holds no statement")
        if not teaching and STATEMENT in c:
            raise ValueError(f"{path}: the test case {id} holds a statement")
    return cases


def check_unfrozen(folder):
    """Raise ValueError when teach.json or test-1.json exists in folder."""
    folder = pathlib.Path(folder)
    found = [name for name in (TEACH_FILE, TEST_FILE) if (folder / name).exists()]
    if found:
        raise ValueError(f"{', '.join(str(folder / name) for name in found)}: a frozen case file is never written again")


def set_cases(name, folder=CASES):
    """Return the cases of the set name, teach or test-1, read from folder; raise ValueError on an unknown name."""
    if name not in SETS:
        raise ValueError(f"the set {name!r} is not one of {', '.join(SETS)}")
    file, teaching = SETS[name]
    return read_cases(pathlib.Path(folder) / file, teaching)


def question_object(case):
    """Return the question of the run for case: {"id": ..., "title": ..., "text": ...} and nothing else (design A4)."""
    return {"id": case["id"], "title": case["title"], "text": case["text"]}


def start_args(case, slot=None):
    """Return the arguments of loom for the start of a run for case, with --slot slot when slot is given.

    slot is the value of the flag --slot of the pass, recall=<name>. It goes to loom start as it
    is. With no slot, the run starts with no --slot.
    """
    args = ["start", MODULE, json.dumps(question_object(case), ensure_ascii=False)]
    if slot:
        args += ["--slot", slot]
    return args


def select(cases, only):
    """Return the cases whose id is named in only, in the order of the set; raise ValueError on an unknown id.

    With no only, every case. The error names each id that the set does not hold.
    """
    if not only:
        return list(cases)
    held = {c["id"] for c in cases}
    if unknown := [id for id in only if id not in held]:
        raise ValueError(f"the set holds no case {', '.join(unknown)}")
    named = set(only)
    return [c for c in cases if c["id"] in named]


def plan(cases, name, slot, kept=None):
    """Return the cases of a pass over the set name that need a run, from the file kept of an earlier call.

    kept is the file of the pass, or None for a new pass. A pass that goes on plans only the cases
    with no run in kept (design E9): a run that ended is final, whatever its answer, and a case
    whose loom start failed has no run, so it is planned again (design A7). Raise ValueError
    when the set or the slot differs from the ones of kept; the error names the ones of kept.
    """
    if kept is None:
        return list(cases)
    if kept.get("set") != name:
        raise ValueError(f"the pass {kept.get('label')} runs the set {kept.get('set')}, not {name}")
    if (kept.get("slot") or None) != (slot or None):
        had = f"the slot {kept['slot']}" if kept.get("slot") else "no slot"
        given = f"the slot {slot}" if slot else "no slot"
        raise ValueError(f"the pass {kept.get('label')} runs with {had}, not with {given}")
    ran = {r["id"] for r in kept.get("results") or [] if r.get("run")}
    return [c for c in cases if c["id"] not in ran]


def given_severity(result):
    """Return the severity that the run of result gave, or None for no answer."""
    if result.get("status") != DELIVERED:
        return None
    severity = result.get("severity")
    return severity if severity in LEVELS else None


def plural(count, word):
    """Return count and word, with an s when count is not 1."""
    return f"{count} {word}{'' if count == 1 else 's'}"


def score(results, cases):
    """Return the score text of a pass for its results.

    A run that is not delivered, or that gave no severity, gives no answer and is no match. A miss
    is lower or higher than Red Hat on the order low, moderate, important, critical.
    """
    by_id = {c["id"]: c for c in cases}
    matches = no_answer = lower = higher = 0
    for r in results:
        given = given_severity(r)
        if given is None:
            no_answer += 1
            continue
        own = by_id[r["id"]]["severity"]
        if given == own:
            matches += 1
        elif LEVELS.index(given) < LEVELS.index(own):
            lower += 1
        else:
            higher += 1
    lines = [
        f"{matches} of {len(results)} severities match",
        f"{plural(no_answer, 'run')} gave no answer",
        f"{plural(lower, 'run')} rated lower than Red Hat",
        f"{plural(higher, 'run')} rated higher than Red Hat",
    ]
    return "\n".join(lines) + "\n"


def run_records(result, case):
    """Return the feedback records of the run of result on the teaching case: a list for one loom feedback import.

    A match gives an accept on rating.json, with no value and no reason. A miss gives a correction
    of the field severity of the item rating, with the Red Hat severity as its value and the
    statement of the case as its reason. A run with no answer gives none. The author kind is person.
    """
    given = given_severity(result)
    if given is None:
        return []
    if given == case["severity"]:
        return [{"target": {"artifact": RATING}, "kind": "accept", "author": {"kind": AUTHOR}}]
    return [{
        "target": {"artifact": RATING, "selector": {"item": ITEM, "field": FIELD}},
        "kind": "correction",
        "value": case["severity"],
        "reason": case[STATEMENT],
        "author": {"kind": AUTHOR},
    }]


def check_teaching(kept):
    """Raise ValueError that names the set when kept is not a pass over a teaching set (docs/milestones/2-feedback/recall-test.md)."""
    name = kept.get("set")
    if name not in SETS:
        raise ValueError(f"the pass {kept.get('label')} runs the set {name!r}, which is not one of {', '.join(SETS)}")
    if not SETS[name][1]:
        raise ValueError(f"the pass {kept.get('label')} runs the test set {name}: "
                         f"no run on a test case gets a feedback record")


def runs_to_store(kept, cases, stored):
    """Return the runs of the pass kept whose records a records call stores now, as pairs (result, records).

    stored holds the ids of the runs whose records an earlier call stored. Such a run is not
    picked, and neither is a run with no run id or with no records. The pairs keep the order of
    the results. Raise ValueError that names the set when kept is a pass over a test set.
    """
    check_teaching(kept)
    by_id = {c["id"]: c for c in cases}
    picked = []
    for r in kept.get("results") or []:
        if not r.get("run") or r["run"] in stored:
            continue
        if records := run_records(r, by_id[r["id"]]):
            picked.append((r, records))
    return picked


def corrected_count(first, without, recall, cases):
    """Return the text that the command corrected prints for three passes over the set teach.

    first, without and recall are the files of the first pass, of the later pass with no recall
    and of the later pass with recall. cases are the cases of the set teach. Raise ValueError,
    with no count, on a pass that the count cannot use (spec recall-test, design A8).

    A corrected case is a case whose run in the first pass gave another severity than Red Hat. A
    run with no answer is no corrected case, and in a later pass it is no match. The first half
    of the done-when holds when the pass with recall matches more corrected cases than the pass
    with no recall.
    """
    for kept, place in ((first, "first"), (without, "second"), (recall, "third")):
        label, name, slot = kept.get("label"), kept.get("set"), kept.get("slot") or None
        if name != "teach":
            raise ValueError(f"the {place} pass {label} runs the set {name}, not teach: "
                             f"the count takes only passes over the set teach")
        if place != "third" and slot:
            raise ValueError(f"the {place} pass {label} runs with the slot {slot}: "
                             f"the {place} pass must run with no slot")
        if place == "third" and not slot:
            raise ValueError(f"the third pass {label} runs with no slot: it must run with the slot of recall")
        # A result with no run id is a case whose loom start failed: the pass is not done with it.
        ran = {r["id"] for r in kept.get("results") or [] if r.get("run")}
        if missing := [c for c in cases if c["id"] not in ran]:
            raise ValueError(f"the {place} pass {label} holds no result for {plural(len(missing), 'case')} "
                             f"of the set teach; go on with it first")
    results = [{r["id"]: r for r in kept["results"]} for kept in (first, without, recall)]
    corrected = []
    for c in cases:
        given = given_severity(results[0][c["id"]])
        if given is not None and given != c["severity"]:
            corrected.append(c)
    without_matches, recall_matches = (
        sum(1 for c in corrected if given_severity(by_id[c["id"]]) == c["severity"])
        for by_id in results[1:])
    count = len(corrected)
    if recall_matches > without_matches:
        half = "the first half of the done-when holds: recall gives the Red Hat severity on more corrected cases"
    else:
        half = ("the first half of the done-when does not hold: recall gives the Red Hat severity "
                "on no more corrected cases than no recall")
    lines = [
        f"{plural(count, 'corrected case')}: the first pass {first.get('label')} gave another severity than Red Hat",
        f"{without_matches} of {count} with no recall ({without.get('label')}) give the Red Hat severity",
        f"{recall_matches} of {count} with recall ({recall.get('label')}, slot {recall.get('slot')}) "
        f"give the Red Hat severity",
        half,
    ]
    return "\n".join(lines) + "\n"


# The pass mark: the chance that two equal passes reach the wins, at most MARK_CHANCE of MARK_OF.
# It is the chance of 9 wins or more of 10 (point 10 of docs/milestones/2-feedback/recall-test.md, design E7).
MARK_CHANCE = 11
MARK_OF = 1024


def wins_needed(differing):
    """Return the wins of recall that meet the pass mark over differing cases, or None when no number does.

    Two equal passes win each differing case with the chance of one half. The wins that are needed
    are the fewest wins k for which those passes reach k or more wins at most 11 times in 1,024.
    The count is exact, in whole numbers: no number of wins is enough below 7 differing cases.
    """
    total = 2 ** differing
    tail = 0
    needed = None
    # Walk down from all wins and keep the last count whose tail is still within the mark.
    for k in range(differing, -1, -1):
        tail += math.comb(differing, k)
        if tail * MARK_OF > MARK_CHANCE * total:
            break
        needed = k
    return needed


def check_verdict_passes(without, recall):
    """Raise ValueError when the two passes are not a pair that the verdict takes (spec recall-test, design A8).

    The verdict takes two passes over one test set: the first with no slot, the second with a slot.
    The error names the pass and what is wrong with it.
    """
    for kept, place in ((without, "first"), (recall, "second")):
        name = kept.get("set")
        if name in SETS and SETS[name][1]:
            raise ValueError(f"the {place} pass {kept.get('label')} runs the set {name}, a teaching set: "
                             f"the verdict takes only passes over a test set")
    if without.get("set") != recall.get("set"):
        raise ValueError(f"the first pass {without.get('label')} runs the set {without.get('set')}, and the "
                         f"second pass {recall.get('label')} runs the set {recall.get('set')}: "
                         f"the verdict takes two passes over one test set")
    if slot := without.get("slot") or None:
        raise ValueError(f"the first pass {without.get('label')} runs with the slot {slot}: "
                         f"the first pass must run with no slot")
    if not recall.get("slot"):
        raise ValueError(f"the second pass {recall.get('label')} runs with no slot: "
                         f"it must run with the slot of recall")


def verdict_count(without, recall, cases):
    """Return the text that the command verdict prints for two passes over one test set.

    without and recall are the files of the test pass with no recall and of the test pass with
    recall. cases are the cases of the set that both passes name. Raise ValueError, with no
    verdict, on a pair of passes that the test does not allow (spec recall-test, design A8).

    A case differs when exactly one pass gives the Red Hat severity. Recall wins a differing case
    when the pass with recall is the one that matches, and loses it otherwise. A run with no
    answer is no match. The mark is met when the wins reach wins_needed of the differing cases.
    """
    check_verdict_passes(without, recall)
    name = without.get("set")
    for kept, place in ((without, "first"), (recall, "second")):
        # A result with no run id is a case whose loom start failed: the pass is not done with it.
        ran = {r["id"] for r in kept.get("results") or [] if r.get("run")}
        if missing := [c for c in cases if c["id"] not in ran]:
            raise ValueError(f"the {place} pass {kept.get('label')} holds no result for "
                             f"{plural(len(missing), 'case')} of the set {name}; go on with it first")
    results = [{r["id"]: r for r in kept["results"]} for kept in (without, recall)]
    wins = losses = without_matches = recall_matches = 0
    for c in cases:
        plain, learned = (given_severity(by_id[c["id"]]) == c["severity"] for by_id in results)
        without_matches += plain
        recall_matches += learned
        if learned and not plain:
            wins += 1
        elif plain and not learned:
            losses += 1
    differing = wins + losses
    needed = wins_needed(differing)
    count = len(cases)
    lines = [
        f"{without_matches} of {count} matches with no recall ({without.get('label')})",
        f"{recall_matches} of {count} matches with recall ({recall.get('label')}, slot {recall.get('slot')})",
        f"{plural(differing, 'case')} differ: {plural(wins, 'win')} and {losses} "
        f"{'loss' if losses == 1 else 'losses'} of recall",
    ]
    if needed is None:
        lines.append(f"the pass mark is not met: fewer than {wins_needed_floor()} cases differ, "
                     f"and no number of wins is enough")
    else:
        lines.append(f"{needed} wins are needed of {differing} differing cases")
        if wins >= needed:
            lines.append(f"the pass mark is met: recall wins {wins} of {differing}")
        else:
            lines.append(f"the pass mark is not met: recall wins {wins} of {differing}")
    return "\n".join(lines) + "\n"


def wins_needed_floor():
    """Return the fewest differing cases for which some number of wins meets the pass mark."""
    return next(n for n in itertools.count() if wins_needed(n) is not None)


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


def rating_severity(home, run):
    """Return the severity that run gave in its last rating.json, or None when it cannot be read."""
    rows = store(home).execute(
        "select body from journal where run_id = ? and event = 'loom.step.end' order by seq", (run,)
    )
    digest = None
    for (body,) in rows:
        for artifact in json.loads(body).get("artifacts") or []:
            if artifact.get("name") == RATING and not artifact.get("slot"):
                digest = artifact.get("digest")
    if not digest:
        return None
    try:
        severity = json.loads((home / "artifacts" / digest).read_text())["ratings"][0]["severity"]
    except (OSError, ValueError, KeyError, IndexError, TypeError):
        return None
    return severity if severity in LEVELS else None


def run_one(home, case, slot, log):
    """Start and serve the run of case. Return its result: id, run, status and severity."""
    result = {"id": case["id"], "run": None, "status": "not started", "severity": None}
    code, out = loom(home, start_args(case, slot), cwd=REPO)
    if code:
        print(f"{case['id']}  FAILED loom start: {out[:300]}", flush=True)
        return result
    result["run"] = out.splitlines()[-1].strip()
    loom(home, ["serve", "--drain"], cwd=home, log=log)
    result["status"] = status(home, result["run"])
    if result["status"] == DELIVERED:
        result["severity"] = rating_severity(home, result["run"])
    print(f"{case['id']}  {result['status']}  {result['severity'] or 'no answer'}  ({result['run']})", flush=True)
    return result


def check_label(label):
    """Exit when label is not a name of letters, digits, dots, dashes and underscores."""
    if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]*", label):
        sys.exit(f"the label {label!r} is not a name of letters, digits, dots, dashes and underscores")


def run_pass(args):
    """Make a pass, or go on with one: run each planned case, keep each result at once, print the score."""
    check_label(args.label)
    home = HOME
    kept = home / "passes" / f"{args.label}.json"
    record = json.loads(kept.read_text()) if kept.exists() else None
    try:
        cases = set_cases(args.set)
        todo = plan(select(cases, args.only), args.set, args.slot, record)
    except ValueError as err:
        sys.exit(str(err))
    results = list(record["results"]) if record else []
    if todo:
        if left := unfinished(home):
            sys.exit(f"the store {home} has unfinished runs ({', '.join(left)})")
        kept.parent.mkdir(parents=True, exist_ok=True)
        build = subprocess.run(["go", "build", "-o", str(home / "loom"), "./cmd/loom"], cwd=REPO,
                               capture_output=True, text=True)
        if build.returncode:
            sys.exit(f"go build failed:\n{build.stderr}")

    slot = f", --slot {args.slot}" if args.slot else ", no slot"
    went_on = f", {len(results)} result(s) kept" if record else ""
    print(f"pass {args.label}: set {args.set}, {len(todo)} run(s){slot}{went_on}, store {home}", flush=True)
    log = home / "passes" / f"{args.label}.serve.log"
    for c in todo:
        result = run_one(home, c, args.slot, log)
        # A case whose start failed and that runs again keeps one result: the newest.
        results = [r for r in results if r["id"] != c["id"]] + [result]
        record = {"label": args.label, "set": args.set, "slot": args.slot, "results": results}
        kept.write_text(json.dumps(record, indent=2) + "\n")
    print(score(results, cases), end="")


def store_records(args):
    """Store the feedback records of a teaching pass: one loom feedback import for each run with records.

    It refuses a pass over a test set before it writes any file or calls loom. The file of a run
    goes to .loom/cve/passes/<label>.records/<run>.json, and the ids that the import printed go
    beside it, to <run>.ids. The ids file marks its run as stored: a second call leaves such a
    run out, and imports only the runs that got records since (runs_to_store).
    """
    check_label(args.label)
    home = HOME
    kept = home / "passes" / f"{args.label}.json"
    if not kept.exists():
        sys.exit(f"the pass {args.label} has no file {kept}; run the pass first")
    record = json.loads(kept.read_text())
    try:
        check_teaching(record)
        cases = set_cases(record["set"])
    except ValueError as err:
        sys.exit(str(err))
    held = {c["id"] for c in cases}
    if unknown := sorted({r["id"] for r in record.get("results") or [] if r["id"] not in held}):
        sys.exit(f"the set {record['set']} holds no case {', '.join(unknown)}")
    if not (home / "loom").exists():
        sys.exit(f"no loom binary in {home}; run a pass first")

    folder = home / "passes" / f"{args.label}.records"
    folder.mkdir(parents=True, exist_ok=True)
    runs = [r["run"] for r in record.get("results") or [] if r.get("run")]
    stored = {run for run in runs if (folder / f"{run}.ids").exists()}
    picked = runs_to_store(record, cases, stored)
    for r, records in picked:
        file = folder / f"{r['run']}.json"
        file.write_text(json.dumps({"records": records}, indent=2, ensure_ascii=False) + "\n")
        code, out = loom(home, ["feedback", "import", r["run"], str(file)], cwd=home)
        if code:
            sys.exit(f"{r['id']}  FAILED loom feedback import {r['run']}: {out[:300]}")
        (folder / f"{r['run']}.ids").write_text(out + "\n")
        print(f"{r['id']}  {records[0]['kind']}  ({r['run']})", flush=True)
    print(f"pass {args.label}: records stored for {len(picked)} run(s), {len(stored)} run(s) stored already")


def count_corrected(args):
    """Print the count on the corrected teaching cases of three passes. It calls no model and starts no run."""
    passes = []
    for label in (args.first, args.without, args.recall):
        check_label(label)
        kept = HOME / "passes" / f"{label}.json"
        if not kept.exists():
            sys.exit(f"the pass {label} has no file {kept}; run the pass first")
        passes.append(json.loads(kept.read_text()))
    try:
        print(corrected_count(*passes, set_cases("teach")), end="")
    except ValueError as err:
        sys.exit(str(err))


def count_verdict(args):
    """Print the verdict of two test passes. It calls no model and starts no run."""
    passes = []
    for label in (args.without, args.recall):
        check_label(label)
        kept = HOME / "passes" / f"{label}.json"
        if not kept.exists():
            sys.exit(f"the pass {label} has no file {kept}; run the pass first")
        passes.append(json.loads(kept.read_text()))
    try:
        # The pair is checked before the cases are read, so that the set to read is one set.
        check_verdict_passes(*passes)
        print(verdict_count(*passes, set_cases(passes[0]["set"])), end="")
    except ValueError as err:
        sys.exit(str(err))


def list_rows(get, window):
    """Return the rows of the Red Hat list of CVEs for window, page by page, with get(url) as the download.

    The list is asked for the CVEs from the day before the window to the day after it, so that the
    first and the last day are in it whether the list counts its bounds or not. The pick still
    filters each row by its own public date, so a list that ignores the dates gives the same pick.
    """
    first, last = window
    after = (datetime.date.fromisoformat(first) - datetime.timedelta(days=1)).isoformat()
    before = (datetime.date.fromisoformat(last) + datetime.timedelta(days=1)).isoformat()
    rows = []
    for page in itertools.count(1):
        found = get(LIST.format(after=after, before=before, per_page=PER_PAGE, page=page))
        if found is None:
            break
        if not isinstance(found, list):
            raise ValueError(f"page {page} of the list of {first} to {last} is not a JSON list")
        rows.extend(found)
        if len(found) < PER_PAGE:
            break
    return rows


def freeze(folder, get):
    """Write teach.json and test-1.json in folder, with get(url) as the download of a page.

    get returns the JSON value of the page, or None when the page does not exist. The freeze
    stops before it downloads anything when a case file exists in folder. It picks the teaching
    cases first and the test cases next, and it writes both files only when both picks are full.
    It calls no model. It returns the two picks.
    """
    folder = pathlib.Path(folder)
    check_unfrozen(folder)

    def fetch(id):
        return get(RECORD.format(id=id))

    teach = pick_teach(list_rows(get, TEACH_WINDOW), fetch, TEACH_SIZE)
    if len(teach) < TEACH_SIZE:
        raise ValueError(f"the teaching pick holds {len(teach)} cases, not {TEACH_SIZE}: no file is written")
    test = pick_test(list_rows(get, TEST_WINDOW), fetch, teach, TEST_SIZE)
    if len(test) < TEST_SIZE:
        raise ValueError(f"the test pick holds {len(test)} cases, not {TEST_SIZE}: no file is written")
    folder.mkdir(parents=True, exist_ok=True)
    texts = {TEACH_FILE: teach, TEST_FILE: test}
    check_unfrozen(folder)
    for name, cases in texts.items():
        # Mode "x" never writes over a file that came in the meantime.
        with open(folder / name, "x", encoding="utf-8") as f:
            json.dump(cases, f, indent=1, ensure_ascii=False)
            f.write("\n")
    return teach, test


class Web:
    """The download of a page of the Red Hat security data, one request at a time.

    It waits PAUSE seconds before each request, and it tries a request again after a network
    error, a 429 or a 5xx answer, up to TRIES times. A 404 answer gives None. It counts the
    requests and the pages that did not exist.
    """

    def __init__(self):
        self.requests = 0
        self.missing = []

    def __call__(self, url):
        for attempt in range(1, TRIES + 1):
            time.sleep(PAUSE)
            self.requests += 1
            request = urllib.request.Request(url, headers={"User-Agent": AGENT, "Accept": "application/json"})
            try:
                with urllib.request.urlopen(request, timeout=60) as answer:
                    return json.load(answer)
            except urllib.error.HTTPError as e:
                if e.code == 404:
                    self.missing.append(url)
                    return None
                if e.code != 429 and e.code < 500 or attempt == TRIES:
                    raise
            except (urllib.error.URLError, TimeoutError, ConnectionError):
                if attempt == TRIES:
                    raise
            time.sleep(2 ** attempt)
        raise AssertionError("unreachable")


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    commands = parser.add_subparsers(dest="command", required=True, metavar="command")
    commands.add_parser("freeze", help="download the Red Hat security data and write the two case files once",
                        description=f"Download the list of CVEs of both windows and the record of each candidate "
                                    f"from the Red Hat security data, pick {TEACH_SIZE} teaching cases and "
                                    f"{TEST_SIZE} test cases, and write eval/cve/{TEACH_FILE} and "
                                    f"eval/cve/{TEST_FILE}. It stops before any download when one of them exists, "
                                    f"and it writes neither when a pick is not full. It calls no model.")
    run = commands.add_parser("run", help="make a pass over a set of cases, or go on with one, and print its score",
                              description="Make a pass: one run for each case of the set that has no run in the "
                                          "file of the pass, then print the score. Each run is a real model call.")
    run.add_argument("label", help="the name of the pass; its results go to .loom/cve/passes/<label>.json")
    run.add_argument("--set", required=True, choices=list(SETS),
                     help=f"the set of cases: teach is eval/cve/{TEACH_FILE}, test-1 is eval/cve/{TEST_FILE}")
    run.add_argument("--slot", metavar=f"{SLOT}=NAME",
                     help=f"start every run with --slot {SLOT}=NAME; the value goes to loom start as it is")
    run.add_argument("--only", nargs="+", metavar="ID", help="run only the cases with these CVE ids")
    records = commands.add_parser("records", help="store the feedback records of a teaching pass, from the Red Hat records",
                                  description="Store the feedback records of a pass over the set teach: one loom "
                                              "feedback import for each run with records. A pass over a test set "
                                              "is refused. It calls no model.")
    records.add_argument("label", help="the name of the pass; its results are read from .loom/cve/passes/<label>.json")
    corrected = commands.add_parser("corrected", help="count the corrected teaching cases that two later passes match",
                                    description="Count the cases of the set teach whose run in the first pass gave "
                                                "another severity than Red Hat, and how many of them the pass with "
                                                "no recall and the pass with recall match. Print whether the first "
                                                "half of the done-when holds. All three passes must be complete "
                                                "passes over the set teach; only the third has a slot. It reads the "
                                                "files of the passes in .loom/cve/passes/. It calls no model.")
    corrected.add_argument("first", help="the label of the first teaching pass, made with no slot")
    corrected.add_argument("without", help="the label of the later teaching pass with no recall, made with no slot")
    corrected.add_argument("recall", help="the label of the later teaching pass with recall, made with a slot")
    verdict = commands.add_parser("verdict", help="count the wins of recall over two test passes and the pass mark",
                                  description="Count the cases of one test set where exactly one of two passes "
                                              "gives the Red Hat severity, the wins and the losses of recall on "
                                              "them, the wins that are needed, and whether the pass mark is met. "
                                              "Both passes must be complete passes over one test set; only the "
                                              "second has a slot. It reads the files of the passes in "
                                              ".loom/cve/passes/. It calls no model.")
    verdict.add_argument("without", help="the label of the test pass with no recall, made with no slot")
    verdict.add_argument("recall", help="the label of the test pass with recall, made with a slot")
    args = parser.parse_args()
    if args.command == "run":
        run_pass(args)
    elif args.command == "records":
        store_records(args)
    elif args.command == "corrected":
        count_corrected(args)
    elif args.command == "verdict":
        count_verdict(args)
    elif args.command == "freeze":
        web = Web()
        start = time.monotonic()
        try:
            teach, test = freeze(CASES, web)
        except ValueError as e:
            sys.exit(f"cve.py freeze: {e}")
        print(f"wrote {len(teach)} teaching cases and {len(test)} test cases in {CASES}")
        print(f"{web.requests} requests in {time.monotonic() - start:.0f} s; {len(web.missing)} pages did not exist")
        for url in web.missing:
            print(f"  missing: {url}")


if __name__ == "__main__":
    main()
