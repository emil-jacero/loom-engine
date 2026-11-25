#!/usr/bin/env python3
"""Blind the reports of the scored round for judging (step 3 in judging.md).

    python3 eval/blind.py            # write eval/round/
    python3 eval/blind.py --dry-run  # count the reports, write nothing

For each question, the report of every arm is copied to eval/round/qNN/ as
A.md and B.md, and C.md on questions 7 to 10, in random order. Text before a
report's title is dropped, so every copy starts with its title. Which report
is which goes to eval/round/key.json. The owner does not open the key before
the verdicts are committed.

verdicts.md gets a part to fill in for each question. It also holds the key's
SHA-256, so the key that is opened later can be shown to be the key of this
blinding.

A round is blind only once, so the script does not write over eval/round/. It
prints no report text and no part of the key.
"""

import argparse
import datetime
import hashlib
import json
import pathlib
import random
import sys

EVAL = pathlib.Path(__file__).resolve().parent
# Each arm's folder, and the questions it answers.
ARMS = {"baseline": range(1, 11), "loom": range(1, 11), "harness": range(7, 11)}
LETTERS = "ABC"
VERDICT = "- **Verdict:**\n- **Why:**\n- **Wrong facts that matter:**\n"


def form(letters):
    """The part of verdicts.md that the owner fills in for one question."""
    return VERDICT + "".join(f"- **Look and feel {letter}:**\n" for letter in letters) + "- **Arm guess:**\n"


def from_title(report):
    """Return (the report from its title on, whether it has a title)."""
    lines = report.strip().splitlines()
    for i, line in enumerate(lines):
        if line.startswith("# "):
            return "\n".join(lines[i:]) + "\n", True
    return "\n".join(lines) + "\n", False


def blind(root, shuffle, questions=range(1, 11), answering=ARMS):
    """Return (files to write by path under round/, the key, notes). Reads the arms' reports."""
    files, key, missing, untitled = {}, {}, [], 0
    for n in questions:
        label = f"q{n:02d}"
        reports = {}
        for arm, answered in answering.items():
            path = root / arm / f"{label}.md"
            if n not in answered:
                continue
            if not path.exists() or not path.read_text().strip():
                missing.append(f"{arm}/{label}.md")
                continue
            reports[arm] = path.read_text()
        arms = list(reports)
        shuffle(arms)
        key[label] = {}
        for letter, arm in zip(LETTERS, arms):
            text, titled = from_title(reports[arm])
            untitled += not titled
            files[f"{label}/{letter}.md"] = text
            key[label][letter] = arm
    return files, key, missing, untitled


def verdicts(key, key_sha256, today):
    lines = [
        "# Verdicts of the scored round", "",
        f"Blinded on {today}. The key is `key.json`, and its SHA-256 is `{key_sha256}`. Commit this file before the key is opened. No verdict changes after that.", "",
        "Judge one question at a time, as `../judging.md` says. A verdict is the better report or a tie. On questions 7 to 10 it is a ranking of the three, and two may share a place. A wrong fact that matters is written with the claim and the source that contradicts it.", "",
    ]
    for label, letters in key.items():
        lines += [f"## {label} ({', '.join(letters)})", "", form(letters)]
    return "\n".join(lines)


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument("--root", type=pathlib.Path, default=EVAL, help="the folder that holds the arms' folders (default eval)")
    parser.add_argument("--allow-missing", action="store_true", help="blind the round although a report is missing")
    parser.add_argument("--only", nargs="+", type=int, metavar="N",
                        help="blind these questions only. A question after 10 has a Loom and a baseline report.")
    parser.add_argument("--dry-run", action="store_true", help="count the reports, write nothing")
    args = parser.parse_args()

    out = args.root / "round"
    if out.exists():
        sys.exit(f"{out} exists. A round is blind only once, so it is not written again.")
    questions = args.only or range(1, 11)
    arms = {arm: [*answered, *(n for n in questions if n > 10 and arm != "harness")] for arm, answered in ARMS.items()}
    files, key, missing, untitled = blind(args.root, random.SystemRandom().shuffle, questions, arms)
    print(f"{len(files)} reports for {len(key)} questions, {untitled} without a title line")
    if missing:
        print("missing: " + ", ".join(missing))
        if not args.allow_missing:
            sys.exit("Nothing was written. A missing report is run again or, with --allow-missing, left out.")
    if args.dry_run:
        return

    out.mkdir()
    for name, text in files.items():
        (out / name).parent.mkdir(exist_ok=True)
        (out / name).write_text(text)
    key_text = json.dumps(key, indent=2) + "\n"
    (out / "key.json").write_text(key_text)
    key_sha256 = hashlib.sha256(key_text.encode()).hexdigest()
    (out / "verdicts.md").write_text(verdicts(key, key_sha256, datetime.date.today().isoformat()))
    print(f"written to {out}: read verdicts.md first, and do not open key.json")


if __name__ == "__main__":
    main()
