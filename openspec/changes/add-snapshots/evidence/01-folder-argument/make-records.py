#!/usr/bin/env python3
"""Make the records folder of the prototype: 20 text files of about 1.65 MB
each, with one marker in the middle of each file, and two small JSON files.

Usage: python3 make-records.py [folder]    (default: ./records)

The text is random words from a short list. It stands in for the journal of
a research run, which is about 1.65 MB.
"""

import pathlib
import random
import sys

WORDS = ["alpha", "beta", "gamma", "delta", "plan", "step", "result", "source", "report", "angle"]
SIZE = 1_650_000  # characters in one file

folder = pathlib.Path(sys.argv[1] if len(sys.argv) > 1 else "records")
folder.mkdir(parents=True, exist_ok=True)
random.seed(1)

for n in range(20):
    lines, length = [], 0
    while length < SIZE:
        line = " ".join(random.choice(WORDS) for _ in range(12))
        lines.append(line)
        length += len(line) + 1
    lines[len(lines) // 2] = f"NEEDLE_{n} is the marker of this file"
    (folder / f"run-{n:02d}.log").write_text("\n".join(lines) + "\n")

(folder / "a.json").write_text('{"a":1}\n')
(folder / "b.json").write_text('{"b":2}\n')
print(f"wrote 22 files to {folder}")
