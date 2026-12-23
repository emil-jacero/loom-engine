"""The commands of the lesson test. The design is docs/milestones/8-recall-verification/lesson-test.md.

    python3 eval/lessons/run.py check                 the companies, the notices, and the size of a run; calls no model
    python3 eval/lessons/run.py stand-in [--poor]     a whole run on a stand-in whose result is known; calls no model
    python3 eval/lessons/run.py dry --limit 5         ten cases that never count, on the real model
    python3 eval/lessons/run.py look 1 --limit 100    a scored run; refused until the marks are set
    python3 eval/lessons/run.py report <folder>       the numbers of a finished run

--limit is the most dollars that a run may cost, at the list price. A run that stopped goes on
with the same command. The address and the key of the model come from ANTHROPIC_BASE_URL and
ANTHROPIC_API_KEY. A run keeps its files under .loom/lessons/.
"""

from __future__ import annotations

import argparse
import fcntl
import json
import shutil
import signal
import sys
import time
from collections import Counter
from contextlib import contextmanager
from pathlib import Path

import cases
import model
import report
import ways
from look import Look

KEEP = cases.HERE.parents[1] / ".loom" / "lessons"


def marks() -> dict:
    given = json.loads(report.MARKS.read_text())
    for name, mark in given["marks"].items():
        whole = name in ("2 learners won at least", "4 lost on other notices at most, points")
        good = type(mark) is int if whole else isinstance(mark, list) and len(mark) == 2 and all(type(p) is int and p > 0 for p in mark)
        if not good:
            sys.exit(f"refused: the mark {name!r} in {report.MARKS} is {mark}. A share is two whole numbers, such as [1, 3], and any other mark is one.")
    return given


def fixed_marks(folder: Path) -> dict:
    """The marks that a scored run began with, or those of today when the folder is of no scored run."""
    kept = folder / "marks.json"
    return json.loads(kept.read_text()) if kept.exists() else marks()


def scored(number: int, limit: float, at_once: int) -> None:
    """A scored run. Its marks are the ones that stood when it began, and nobody can move them after that."""
    if number < 1:
        sys.exit("the looks are counted from 1")
    given, folder = marks(), KEEP / f"look-{number}"
    if given["status"] != "set" or not given["set_by"] or not given["set_on"]:
        sys.exit(f"refused: the marks in {report.MARKS} are {given['status']}. A scored run needs the word of the owner first.")
    for begun in sorted(KEEP.glob("look-*/marks.json")):
        if json.loads(begun.read_text()) != given:
            sys.exit(f"refused: {report.MARKS} is not what it was when {begun.parent.name} began. The marks cannot move after the first scored run.")
    folder.mkdir(parents=True, exist_ok=True)
    (folder / "marks.json").write_text(json.dumps(given, indent=2) + "\n")
    begin(folder, cases.LOOK, number, limit, at_once)


def check() -> None:
    all_notices = cases.notices()
    teaching, test = cases.batches(cases.LOOK, all_notices)
    for name in cases.LOOK.companies:
        about, taught = cases.company(name), [n for batch in teaching[name] for n in batch]
        rules = Counter(about.rule(n) + 1 for n in taught)
        given = Counter(about.answer(n) for n in taught)
        after = Counter(about.answer(n, True) for n in taught)
        print(f"{name}: of {len(taught)} teaching notices, by rule {[rules[i + 1] for i in range(len(about.rules))]}, by answer {dict(given)}, after the change {dict(after)}")
    look = Look(KEEP / "none", cases.LOOK)
    keys = {look.round_key(c, k, w, n) for c, k in look.learners for w in ways.LEARNING for n in range(1, cases.LOOK.rounds + 1)}
    tests = sum(len(look.test_keys(c)) for c in look.companies)
    distilled = sum(look._source(k, n) == k for _, k in look.learners for n in range(1, cases.LOOK.rounds + 1))
    print(f"test notices: {len(test)} of {len(cases.test_pool(all_notices))} that may test")
    print(f"a look: {len(keys) * cases.LOOK.batch + tests * len(test):,} answers and {distilled} runs of the distiller")
    print(f"the marks are {marks()['status']}")


@contextmanager
def alone(folder: Path):
    """Hold the folder of a run, so that no second process pays for the same answers."""
    folder.mkdir(parents=True, exist_ok=True)
    with (folder / "lock").open("w") as lock:
        try:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError:
            sys.exit(f"refused: another process is at work on {folder}")
        yield


@contextmanager
def stops_on_a_signal(client: model.Model):
    """After Ctrl-C or a kill no further call starts. The calls that are under way end and are kept. A second one ends at once."""
    def stop(number, _frame):
        client.stopped = client.stopped or model.Stop(f"by {signal.Signals(number).name}")
        for name in before:
            signal.signal(name, signal.SIG_DFL)

    before = {name: signal.signal(name, stop) for name in (signal.SIGINT, signal.SIGTERM)}
    try:
        yield
    finally:
        for name, was in before.items():
            signal.signal(name, was)


def finish(look: Look, folder: Path) -> dict:
    given = fixed_marks(folder)
    numbers = report.numbers(look, given["marks"])
    (folder / "report.json").write_text(json.dumps(numbers, indent=1, ensure_ascii=False) + "\n")
    page = report.text(numbers, given, folder.name)
    (folder / "report.md").write_text(page)
    print("\n" + page)
    print(f"written to {folder}/report.md and report.json")
    return numbers


def begin(folder: Path, shape: cases.Shape, number: int, limit: float, at_once: int, **where) -> dict:
    with alone(folder):
        look = Look(folder, shape, number)
        bill = model.Bill(limit, look.spent())
        client = model.Model(bill, **where)
        print(f"the model API is {client.base}, ${bill.spent:.2f} of ${limit:.2f} are spent, and the run is kept in {folder}")
        begun = time.monotonic()
        try:
            with stops_on_a_signal(client):
                look.run(client.call, answers_at_once=at_once)
        except model.Stop as stop:
            on = "The same command with a higher --limit" if isinstance(stop, model.Budget) else "The same command"
            sys.exit(f"stopped: {stop}\n${bill.spent:.2f} spent. What is done is kept in {folder}. {on} goes on from there.")
    print(f"{(time.monotonic() - begun) / 60:.1f} minutes, ${bill.spent:.2f}")
    return finish(look, folder)


def stand_in(poor: bool) -> None:
    import expected
    import standin

    folder = KEEP / ("stand-in-poor" if poor else "stand-in")
    if folder.exists():
        shutil.rmtree(folder)
    level = expected.POOR if poor else expected.GOOD
    with standin.running(cases.LOOK, lessons=level["lessons"], noisy=level["noisy"]) as url:
        numbers = begin(folder, cases.LOOK, 1, limit=1000, at_once=8, base=url, key="stand-in", wait=0.01)
    wrong = expected.compare(numbers, poor)
    print("\n".join(wrong) if wrong else "every number is the one that was known before the run")
    if wrong:
        sys.exit(1)


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("check")
    commands.add_parser("stand-in").add_argument("--poor", action="store_true", help="lessons that teach nothing: every mark has to fail")
    for name in ("dry", "look"):
        sub = commands.add_parser(name)
        if name == "look":
            sub.add_argument("number", type=int)
        sub.add_argument("--limit", type=float, required=True, help="dollars")
        sub.add_argument("--at-once", type=int, default=8, help="answers asked for at the same time")
    commands.add_parser("report").add_argument("folder", type=Path)
    given = parser.parse_args()
    sys.stdout.reconfigure(line_buffering=True)  # so that a log file shows how far a run is

    if given.command == "check":
        check()
    elif given.command == "stand-in":
        stand_in(given.poor)
    elif given.command == "dry":
        begin(KEEP / "dry", cases.DRY, 1, given.limit, given.at_once)
    elif given.command == "look":
        scored(given.number, given.limit, given.at_once)
    else:
        if not (given.folder / "answers").is_dir():
            sys.exit(f"there is no run in {given.folder}")
        shape = cases.DRY if (given.folder / "answers" / "dry").is_dir() else cases.LOOK
        number = int(given.folder.name.removeprefix("look-")) if given.folder.name.startswith("look-") else 1
        try:
            finish(Look(given.folder, shape, number), given.folder)
        except report.Unfinished as err:
            sys.exit(str(err))


if __name__ == "__main__":
    main()
