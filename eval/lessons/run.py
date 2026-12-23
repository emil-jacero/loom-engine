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
import json
import shutil
import sys
import time
from collections import Counter
from pathlib import Path

import cases
import model
import report
import ways
from look import Look

KEEP = cases.HERE.parents[1] / ".loom" / "lessons"


def marks() -> dict:
    return json.loads(report.MARKS.read_text())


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


def finish(look: Look, folder: Path) -> dict:
    given = marks()
    numbers = report.numbers(look, given["marks"])
    (folder / "report.json").write_text(json.dumps(numbers, indent=1, ensure_ascii=False) + "\n")
    page = report.text(numbers, given)
    (folder / "report.md").write_text(page)
    print("\n" + page)
    print(f"written to {folder}/report.md and report.json")
    return numbers


def begin(folder: Path, shape: cases.Shape, number: int, limit: float, at_once: int, **where) -> dict:
    look = Look(folder, shape, number)
    bill = model.Bill(limit, look.spent())
    client = model.Model(bill, **where)
    begun = time.monotonic()
    try:
        look.run(client.call, answers_at_once=at_once)
    except model.Stop as stop:
        sys.exit(f"stopped: {stop}\n${bill.spent:.2f} spent. What is done is kept in {folder}. The same command goes on from there.")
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

    if given.command == "check":
        check()
    elif given.command == "stand-in":
        stand_in(given.poor)
    elif given.command == "dry":
        begin(KEEP / "dry", cases.DRY, 1, given.limit, given.at_once)
    elif given.command == "look":
        set_by = marks()
        if set_by["status"] != "set" or not set_by["set_by"] or not set_by["set_on"]:
            sys.exit(f"refused: the marks in {report.MARKS} are {set_by['status']}. A scored run needs the word of the owner first.")
        begin(KEEP / f"look-{given.number}", cases.LOOK, given.number, given.limit, given.at_once)
    else:
        shape = cases.DRY if given.folder.name == "dry" else cases.LOOK
        number = int(given.folder.name.removeprefix("look-")) if given.folder.name.startswith("look-") else 1
        finish(Look(given.folder, shape, number), given.folder)


if __name__ == "__main__":
    main()
