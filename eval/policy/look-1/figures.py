#!/usr/bin/env python3
"""Draws the four figures of look 1 of the policy test from the files of the passes.

Usage: python3 eval/policy/look-1/figures.py

It reads the files of the passes and the revisions of the lessons beside this file,
and the notices and the two policies in `eval/policy/`. It writes `figure-1.svg` to
`figure-4.svg` beside the record of the look, in
`docs/milestones/2-feedback/policy-look-1/`, and it prints the numbers that the
figures show. It calls no model and no loom.
"""

import importlib.util
import json
import math
import re
from html import escape
from pathlib import Path

HERE = Path(__file__).resolve().parent
DATA = HERE.parent
RECORD = HERE.parents[2] / "docs" / "milestones" / "2-feedback" / "policy-look-1"

_spec = importlib.util.spec_from_file_location("policy", HERE.parents[1] / "policy.py")
policy = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(policy)

BINS = list(policy.BINS)
NOTICES = policy.read_notices(DATA / "notices.json")
ROUNDS = range(1, policy.ROUNDS + 1)
W = 760
FONT = "system-ui, -apple-system, 'Segoe UI', sans-serif"

# A short name for each clause, in the order of its policy. The record gives the full text.
NAMES = {
    "small": ["framework fa-wo-rc", "country IRL", "contract supplies", "no other clause fits"],
    "large": [
        "works over €2M",
        "activity health",
        "activity education",
        "category 72",
        "EU funds",
        "country MLT, BEL or LUX",
        "restricted or neg-w-call",
        "framework fa-wo-rc",
        "country IRL",
        "no other clause fits",
    ],
}

# The colors of a light page, then of a dark page.
STYLE = """
.surface{fill:#ffffff}
.ink{fill:#191919}
.ink2{fill:#666666}
.oncell{fill:#ffffff}
.grid{stroke:#e7e7e7}
.axis{stroke:#c2c2c2}
.band{fill:#666666;fill-opacity:0.1}
.empty{fill:none;stroke:#c2c2c2}
.cell{fill:#0f4a96}
.diag{fill:none;stroke:#191919}
.large{fill:#257de0;stroke:#ffffff}
.large-open{fill:#ffffff;stroke:#257de0}
.large-line{fill:none;stroke:#257de0}
.small{fill:#f47230;stroke:#ffffff}
.small-open{fill:#ffffff;stroke:#f47230}
.small-line{fill:none;stroke:#f47230}
.key{fill:#666666;stroke:#ffffff}
.key-open{fill:#ffffff;stroke:#666666}
.won{fill:#00b894}
.same{fill:#c2c2c2}
.works{fill:#6a4ce2;stroke:#ffffff}
.works-line{fill:none;stroke:#6a4ce2}
.lands{fill:#00b894;stroke:#ffffff}
.lands-line{fill:none;stroke:#00b894}
.rest{fill:#9c9c9c;stroke:#ffffff}
.rest-line{fill:none;stroke:#c2c2c2}
.truth{fill:#191919;stroke:#ffffff}
@media (prefers-color-scheme: dark){
.surface{fill:#191919}
.ink{fill:#efefef}
.ink2{fill:#9c9c9c}
.oncell{fill:#191919}
.grid{stroke:#303030}
.axis{stroke:#474747}
.band{fill:#9c9c9c;fill-opacity:0.14}
.empty{fill:none;stroke:#474747}
.cell{fill:#9dc8f7}
.diag{fill:none;stroke:#efefef}
.large{fill:#338ced;stroke:#191919}
.large-open{fill:#191919;stroke:#338ced}
.large-line{fill:none;stroke:#338ced}
.small{fill:#e76624;stroke:#191919}
.small-open{fill:#191919;stroke:#e76624}
.small-line{fill:none;stroke:#e76624}
.key{fill:#9c9c9c;stroke:#191919}
.key-open{fill:#191919;stroke:#9c9c9c}
.won{fill:#00a888}
.same{fill:#474747}
.works{fill:#9887ef;stroke:#191919}
.works-line{fill:none;stroke:#9887ef}
.lands{fill:#00a888;stroke:#191919}
.lands-line{fill:none;stroke:#00a888}
.rest{fill:#666666;stroke:#191919}
.rest-line{fill:none;stroke:#474747}
.truth{fill:#efefef;stroke:#191919}
}
"""


# The numbers


def fits(clauses, fields):
    """The clauses whose conditions all hold for a notice. The last clause has none, so it always fits."""
    return [n for n, clause in enumerate(clauses) if all(policy.holds(c, fields.get(c["field"])) for c in clause["when"])]


def scored(clauses, notices, results):
    """One row per notice: the clause that decides it, its right bin, and the bin that the agent gave."""
    given = {result["id"]: result.get("bin") for result in results}
    rows = []
    for notice in notices:
        clause = policy.deciding(clauses, notice["fields"])
        right = clauses[clause]["bin"]
        rows.append({"id": notice["id"], "fields": notice["fields"], "clause": clause, "right": right,
                     "given": given[notice["id"]], "ok": given[notice["id"]] == right})
    return rows


def lesson_order(clauses, path):
    """The order in which the numbered list of a revision of the lessons names the clauses of the policy."""
    lessons = json.loads(path.read_text())["lessons"]
    assert len(lessons) == 1, f"{path.name} holds more than one lesson"
    order = []
    for row in lessons[0]["text"].splitlines():
        if not re.match(r"\d+\. ", row):
            continue

        def named(condition):
            values = condition["is"] if "is" in condition else [condition["over"]]
            return all(policy.show(value) in row for value in values)

        found = [n for n, clause in enumerate(clauses)
                 if clause["when"] and clause["bin"] in row and all(named(c) for c in clause["when"])]
        if not found:
            assert clauses[-1]["bin"] in row, f"{path.name}: no clause fits the line {row!r}"
            found = [len(clauses) - 1]
        assert len(found) == 1, f"{path.name}: more than one clause fits the line {row!r}"
        order.append(found[0])
    assert sorted(order) == list(range(len(clauses))), f"{path.name} does not name each clause once"
    return order


class Look:
    """The files of one policy: its clauses, its rounds, its revisions of the lessons and its final passes."""

    def __init__(self, name):
        self.name = name
        self.clauses = policy.read_policy(DATA / f"{name}.json")
        self.rounds = {}  # the number of a round, to its file and its scored rows
        self.used = {}  # the number of a round, or "final", to the revision of the lessons in its requests
        revision = None
        for n in ROUNDS:
            path = HERE / name / "passes" / f"round-{n}.json"
            if not path.exists():
                break
            record = json.loads(path.read_text())
            self.rounds[n] = (record, scored(self.clauses, policy.batch(NOTICES, n), record["results"]))
            self.used[n] = revision
            revision = record.get("revision") or revision
        self.used["final"] = revision
        self.orders = {}
        for path in sorted((HERE / name).glob("lessons-*.json")):
            self.orders[int(path.stem.split("-")[1])] = lesson_order(self.clauses, path)

    def final(self, kind):
        record = json.loads((HERE / self.name / "passes" / f"final-{kind}.json").read_text())
        return scored(self.clauses, policy.batch(NOTICES, "final"), record["results"])

    def by_list(self, revision, rows):
        """The rows whose bin differs when the first clause that fits is taken in the order of the list of a revision."""
        order = self.orders[revision]
        wrong = []
        for row in rows:
            fitting = fits(self.clauses, row["fields"])
            first = next(n for n in order if n in fitting)
            if self.clauses[first]["bin"] != row["right"]:
                wrong.append(row["id"])
        return wrong


def wilson(k, n, z=1.959964):
    """The 95% interval of a share, after Wilson."""
    p = k / n
    d = 1 + z * z / n
    c = (p + z * z / (2 * n)) / d
    h = z * math.sqrt(p * (1 - p) / n + z * z / (4 * n * n)) / d
    return max(0.0, c - h), min(1.0, c + h)


def pct(k, n, places=0):
    return f"{100 * k / n:.{places}f}%"


# The drawing


def text(x, y, content, cls="ink", size=12, anchor="start", weight=None, turn=False):
    bold = f' font-weight="{weight}"' if weight else ""
    spin = f' transform="rotate(-90 {x:.1f} {y:.1f})"' if turn else ""
    return (
        f'<text x="{x:.1f}" y="{y:.1f}" class="{cls}" font-size="{size}" '
        f'text-anchor="{anchor}"{bold}{spin}>{escape(content)}</text>'
    )


def width(content, size):
    """A rough width of a text, to place what follows it."""
    return len(content) * size * 0.54


def line(x0, y0, x1, y1, cls, stroke=1, dash=None, opacity=None):
    more = (f' stroke-dasharray="{dash}"' if dash else "") + (f' stroke-opacity="{opacity}"' if opacity else "")
    return f'<line class="{cls}" x1="{x0:.1f}" y1="{y0:.1f}" x2="{x1:.1f}" y2="{y1:.1f}" stroke-width="{stroke}"{more}/>'


def dot(x, y, cls, filled=True):
    """A filled dot for a pass with lessons, an open dot for a pass with no lessons."""
    if filled:
        return f'<circle class="{cls}" cx="{x:.1f}" cy="{y:.1f}" r="6.5" stroke-width="2"/>'
    return f'<circle class="{cls}-open" cx="{x:.1f}" cy="{y:.1f}" r="5" stroke-width="2.5"/>'


def legend(x, y, entries, size=11.5):
    """Entries are (drawing of the key, label). Returns the parts, left to right."""
    parts = []
    for key, label in entries:
        parts.append(key(x + 5, y))
        parts.append(text(x + 16, y + 4, label, "ink2", size))
        x += 16 + width(label, size) + 22
    return parts


def write(name, height, title, desc, body):
    parts = [
        f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {height:.0f}" width="{W}" '
        f'height="{height:.0f}" role="img" font-family="{FONT}">',
        f"<title>{escape(title)}</title>",
        f"<desc>{escape(desc)}</desc>",
        f"<style>{STYLE}</style>",
        f'<rect class="surface" width="{W}" height="{height:.0f}" rx="6"/>',
        text(16, 27, title, "ink", 14, weight=600),
        *body,
        "</svg>",
    ]
    RECORD.mkdir(parents=True, exist_ok=True)
    (RECORD / name).write_text("\n".join(parts) + "\n")


def figure_1(large, small):
    """The curve of each policy, the final batch of the large policy, and the corrections that each round gave."""
    left, right, top, bottom = 150, 740, 104, 344
    per = (bottom - top) / 100
    xs = {n: 190 + 62 * (n - 1) for n in ROUNDS}
    final_x, divider = 612, 546

    def y(share):
        return bottom - 100 * share * per

    most = 0
    for look in (large, small):
        for n, (record, rows) in look.rounds.items():
            k = sum(row["ok"] for row in rows)
            low, high = wilson(k, len(rows))
            common = max(sum(1 for row in rows if row["right"] == b) for b in BINS)
            most = max(most, common / len(rows))
            print(f"figure 1: {look.name} round {n}: {k} of {len(rows)} right ({pct(k, len(rows), 1)}), "
                  f"95% interval {100 * low:.1f}% to {100 * high:.1f}%, lessons {look.used[n] or 'none'}, "
                  f"{len(rows) - k} corrections, the most common bin holds {pct(common, len(rows), 1)}")
    base, recall = large.final("base"), large.final("recall")
    common = max(sum(1 for row in base if row["right"] == b) for b in BINS)
    most = max(most, common / len(base))
    kb, kr = sum(row["ok"] for row in base), sum(row["ok"] for row in recall)
    for label, k in (("no lessons", kb), ("lessons", kr)):
        low, high = wilson(k, len(base))
        print(f"figure 1: large final, {label}: {k} of {len(base)} right ({pct(k, len(base), 1)}), "
              f"95% interval {100 * low:.1f}% to {100 * high:.1f}%")
    print(f"figure 1: the most common bin of the final batch holds {pct(common, len(base), 1)}; "
          f"the largest share of a most common bin in any batch is {100 * most:.1f}%")

    body = legend(16, 50, [
        (lambda x, yy: dot(x, yy, "large"), "large policy (10 clauses)"),
        (lambda x, yy: dot(x, yy, "small"), "small policy (4 clauses)"),
        (lambda x, yy: dot(x, yy, "key", False), "ran with no lessons"),
        (lambda x, yy: dot(x, yy, "key"), "ran with lessons"),
    ])
    body.append(text(left, 74, "Teaching rounds: 150 new notices each,", "ink2", 11.5))
    body.append(text(left, 89, "corrected after the round", "ink2", 11.5))
    body.append(text(divider + 10, 74, "Final batch: 500 new notices,", "ink2", 11.5))
    body.append(text(divider + 10, 89, "never corrected", "ink2", 11.5))

    # What guessing reaches: from a random bin to always the most common bin.
    body.append(f'<rect class="band" x="{left}" y="{y(most):.1f}" width="{right - left}" height="{y(0.25) - y(most):.1f}"/>')
    for tick in (0, 25, 50, 75, 100):
        body.append(line(left, y(tick / 100), right, y(tick / 100), "axis" if tick == 0 else "grid"))
        body.append(text(left - 8, y(tick / 100) + 4, f"{tick}%", "ink2", 11.5, "end"))
    body.append(line(divider, top - 8, divider, bottom, "axis", dash="3 4"))
    body.append(text(100, (top + bottom) / 2, "share of the batch with the right bin", "ink2", 11.5, "middle", turn=True))
    body.append(text(262, y(most) - 6, f"always the most common bin: up to {100 * most:.0f}%", "ink2", 11))
    body.append(text(262, y(0.25) + 14, "a random bin: 25%", "ink2", 11))

    for look, shift, side in ((small, -13, "end"), (large, 0, "start")):
        cls = look.name
        points = []
        for n, (record, rows) in look.rounds.items():
            k = sum(row["ok"] for row in rows)
            points.append((xs[n] + shift, k, len(rows), look.used[n] is not None))
        if look is large:
            points.append((final_x, kr, len(recall), True))
        path = " ".join(f"{'M' if i == 0 else 'L'}{x:.1f},{y(k / n):.1f}" for i, (x, k, n, _) in enumerate(points))
        body.append(f'<path class="{cls}-line" d="{path}" stroke-width="2" stroke-linejoin="round"/>')
        for x, k, n, lessons in points:
            low, high = wilson(k, n)
            body.append(f'<line class="{cls}-line" x1="{x:.1f}" y1="{y(low):.1f}" x2="{x:.1f}" y2="{y(high):.1f}" stroke-width="1.5"/>')
        for i, (x, k, n, lessons) in enumerate(points):
            body.append(dot(x, y(k / n), cls, lessons))
            if x == final_x:
                continue
            # The count stands beside the dot. Near the top of the plot it stands under the dot, and to the
            # right of it where the line comes up steeply from the round before.
            under = k / n > 0.9 and side == "start"
            steep = under and points[i - 1][1] / points[i - 1][2] < 0.5
            lx = x + 8 if steep else x if under else x + (11 if side == "start" else -11)
            body.append(text(lx, y(k / n) + (20 if under else 4), str(k), "ink", 11.5,
                             "start" if steep else "middle" if under else side))
    # The final batch of the large policy: the same 500 notices with no lessons and with the lessons.
    low, high = wilson(kb, len(base))
    body.append(line(final_x, y(kb / len(base)), final_x, y(kr / len(recall)), "large-line", 2, opacity=0.4))
    body.append(line(final_x, y(low), final_x, y(high), "large-line", 1.5))
    body.append(dot(final_x, y(kb / len(base)), "large", False))
    body.append(dot(final_x, y(kr / len(recall)), "large"))
    body.append(text(final_x + 12, y(kr / len(recall)) + 20, f"{kr} of {len(recall)}", "ink", 11.5, weight=600))
    body.append(text(final_x + 12, y(kb / len(base)) + 4, f"{kb} of {len(base)}", "ink", 11.5, weight=600))
    won = sum(1 for a, b in zip(base, recall) if b["ok"] and not a["ok"])
    lost = sum(1 for a, b in zip(base, recall) if a["ok"] and not b["ok"])
    middle = (y(kb / len(base)) + y(kr / len(recall))) / 2
    body.append(text(final_x + 12, middle - 3, f"{won} more right,", "ink2", 11.5))
    body.append(text(final_x + 12, middle + 12, f"{lost} lost", "ink2", 11.5))

    # Under the plot: the revision of the lessons that each round read, and the corrections that it gave.
    row = bottom + 20
    for n in ROUNDS:
        body.append(text(xs[n], row, f"round {n}", "ink", 11.5, "middle"))
    body.append(text(final_x, row, "final batch", "ink", 11.5, "middle"))
    row += 12
    for look in (large, small):
        row += 16
        body.append(dot(21, row - 4, look.name))
        body.append(text(32, row, f"{look.name.capitalize()} policy", "ink", 11.5, weight=600))
        row += 16
        body.append(text(32, row, "lessons in use", "ink2", 11.5))
        for n in look.rounds:
            body.append(text(xs[n], row, f"rev. {look.used[n]}" if look.used[n] else "none", "ink", 11.5, "middle"))
        if look is large:
            body.append(text(final_x, row, f"none, and rev. {look.used['final']}", "ink", 11.5, "middle"))
        else:
            body.append(text(xs[len(look.rounds) + 1] - 18, row, f"the look stopped after round {len(look.rounds)}", "ink2", 11.5))
        row += 16
        body.append(text(32, row, "corrections after", "ink2", 11.5))
        for n, (record, rows) in look.rounds.items():
            body.append(text(xs[n], row, str(sum(not r["ok"] for r in rows)), "ink", 11.5, "middle"))
        if look is large:
            body.append(text(final_x, row, "none given", "ink2", 11.5, "middle"))
        row += 6

    write(
        "figure-1.svg",
        row + 10,
        "Right bins in each round, and on the final batch",
        "One curve per policy. A point is the share of a batch of notices that got the right bin, with its "
        "95% interval. An open dot ran with no lessons, and a filled dot ran with lessons. Under the plot, "
        "the revision of the lessons in use and the corrections that each round gave.",
        body,
    )


def figure_2(large):
    """Where the 500 notices of the final batch went, with no lessons and with the lessons."""
    base, recall = large.final("base"), large.final("recall")
    cw, ch, top = 58, 40, 124
    body = []
    totals = {b: sum(1 for row in base if row["right"] == b) for b in BINS}
    for rows, x0, head, kind in ((base, 150, "No lessons", "no lessons"),
                                 (recall, 470, f"With the lessons, revision {large.used['final']}", "lessons")):
        k = sum(row["ok"] for row in rows)
        body.append(text(x0, 60, head, "ink", 13, weight=600))
        body.append(text(x0, 77, f"{k} of {len(rows)} notices got the right bin", "ink2", 11.5))
        body.append(text(x0 + 2 * cw, 99, "bin that the agent chose", "ink2", 11, "middle"))
        for j, chosen in enumerate(BINS):
            body.append(text(x0 + j * cw + cw / 2 - 1, 115, chosen, "ink", 11.5, "middle"))
        for i, right in enumerate(BINS):
            mid = top + i * ch + ch / 2 - 1
            if rows is base:
                body.append(text(x0 - 10, mid, right, "ink", 12, "end", 600))
                body.append(text(x0 - 10, mid + 13, f"{totals[right]} notices", "ink2", 10.5, "end"))
            else:
                body.append(text(x0 - 10, mid + 4, right, "ink", 12, "end", 600))
            counts = []
            for j, chosen in enumerate(BINS):
                count = sum(1 for row in rows if row["right"] == right and row["given"] == chosen)
                counts.append(count)
                share = count / totals[right]
                x, yy = x0 + j * cw, top + i * ch
                if count:
                    body.append(f'<rect class="cell" x="{x}" y="{yy}" width="{cw - 2}" height="{ch - 2}" rx="3" '
                                f'fill-opacity="{0.06 + 0.94 * share:.3f}"/>')
                else:
                    body.append(f'<rect class="empty" x="{x + 0.5}" y="{yy + 0.5}" width="{cw - 3}" height="{ch - 3}" rx="3"/>')
                if i == j:
                    body.append(f'<rect class="diag" x="{x - 1.5}" y="{yy - 1.5}" width="{cw + 1}" height="{ch + 1}" rx="4" stroke-width="1.5"/>')
                body.append(text(x + cw / 2 - 1, yy + ch / 2 + 3.5, str(count),
                                 "oncell" if share >= 0.62 else ("ink" if count else "ink2"), 13, "middle",
                                 600 if count else None))
            print(f"figure 2: {kind}: right bin {right}: chosen {dict(zip(BINS, counts))}")
    body.append(text(140, 99, "bin under", "ink2", 11, "end"))
    body.append(text(140, 113, "the policy", "ink2", 11, "end"))
    note = top + 4 * ch + 22
    x = 150
    for share in (0.1, 0.3, 0.5, 0.7, 0.9):
        body.append(f'<rect class="cell" x="{x}" y="{note - 10}" width="16" height="12" rx="2" fill-opacity="{0.06 + 0.94 * share:.3f}"/>')
        x += 18
    body.append(text(x + 6, note, "shade: the share of the row, from few notices to all of them", "ink2", 11.5))
    body.append(f'<rect class="diag" x="150.75" y="{note + 10.75}" width="14.5" height="10.5" rx="2" stroke-width="1.5"/>')
    body.append(text(174, note + 20, "outlined cell: the agent chose the bin of the policy", "ink2", 11.5))

    both = sum(1 for a, b in zip(base, recall) if a["ok"] and b["ok"])
    won = sum(1 for a, b in zip(base, recall) if b["ok"] and not a["ok"])
    lost = sum(1 for a, b in zip(base, recall) if a["ok"] and not b["ok"])
    neither = len(base) - both - won - lost
    print(f"figure 2: {both} right in both passes, {won} right only with the lessons, "
          f"{lost} right only with no lessons, {neither} right in neither")
    if won + lost:
        chance = sum(math.comb(won + lost, k) for k in range(won, won + lost + 1)) / 2 ** (won + lost)
        print(f"figure 2: two equal passes reach {won} wins of {won + lost} with chance {chance:.1e}")
    y0 = note + 58
    body.append(text(16, y0, f"The same {len(base)} notices, pass against pass", "ink", 13, weight=600))
    x0, x1, bar_y, bar_h = 150, 700, y0 + 16, 26
    per = (x1 - x0) / len(base)
    edge = x0 + both * per
    body.append(f'<rect class="same" x="{x0}" y="{bar_y}" width="{edge - 1 - x0:.1f}" height="{bar_h}" rx="4"/>')
    body.append(f'<rect class="won" x="{edge + 1:.1f}" y="{bar_y}" width="{x1 - edge - 1:.1f}" height="{bar_h}" rx="4"/>')
    body.append(text(x0, bar_y + bar_h + 17, f"{both} right in both", "ink", 12))
    body.append(text(edge + 1, bar_y + bar_h + 17, f"{won} right only with the lessons", "ink", 12, weight=600))
    body.append(text(x0, bar_y + bar_h + 35, f"{lost} right only with no lessons, and {neither} right in neither pass", "ink2", 11.5))

    write(
        "figure-2.svg",
        bar_y + bar_h + 51,
        f"The {len(base)} notices of the final batch of the large policy, by right bin and chosen bin",
        "Two tables of four rows and four columns, one for the pass with no lessons and one for the pass "
        "with the lessons. A row is the right bin under the policy, and a column is the bin that the agent "
        "chose. Below them, one bar splits the notices by the passes in which they got the right bin.",
        body,
    )


def figure_3(large):
    """The share of right bins for each clause on the final batch, and the probes of each clause."""
    base, recall = large.final("base"), large.final("recall")
    names = NAMES["large"]
    left, per, pitch, top = 250, 3.0, 38, 66
    column = left + 100 * per + 20
    bottom = top + pitch * len(names)
    body = [text(16, 54, "clause, in the order of the policy", "ink2", 11.5)]
    body += legend(left, 50, [
        (lambda x, yy: dot(x, yy, "large", False), "no lessons"),
        (lambda x, yy: dot(x, yy, "large"), f"with the lessons, revision {large.used['final']}"),
    ])
    body.append(text(column, 54, "no lessons → with lessons", "ink2", 11.5))
    for tick in range(0, 101, 20):
        x = left + tick * per
        body.append(line(x, top, x, bottom, "grid" if tick else "axis"))
        body.append(text(x, bottom + 16, f"{tick}%", "ink2", 11.5, "middle"))
    body.append(text(left + 50 * per, bottom + 35, "share of the notices that the clause decides, with the right bin",
                     "ink2", 11.5, "middle"))
    for n, name in enumerate(names):
        mine = [i for i, row in enumerate(base) if row["clause"] == n]
        a = sum(base[i]["ok"] for i in mine)
        b = sum(recall[i]["ok"] for i in mine)
        mid = top + n * pitch + pitch / 2
        xa, xb = left + 100 * a / len(mine) * per, left + 100 * b / len(mine) * per
        body.append(text(29, mid - 2, f"{n + 1}", "ink2", 12.5, "end"))
        body.append(text(36, mid - 2, name, "ink", 12.5, weight=600))
        body.append(text(36, mid + 13, f"to {large.clauses[n]['bin']}, decides {len(mine)} notices", "ink2", 11))
        body.append(line(xa, mid, xb, mid, "large-line", 2, opacity=0.45))
        body.append(dot(xa, mid, "large", False))
        body.append(dot(xb, mid, "large"))
        body.append(text(column, mid - 2, f"{pct(a, len(mine))} → {pct(b, len(mine))}", "ink", 12.5))
        body.append(text(column, mid + 13, f"{a} → {b} of {len(mine)} notices", "ink2", 11))
        print(f"figure 3: clause {n + 1} ({name}, to {large.clauses[n]['bin']}): {a} → {b} of {len(mine)} notices")

    # The probes: one square per pair, a filled square when the notice and its twin both got the right bin.
    passes = {}
    for kind, rows in (("base", base), ("recall", recall)):
        record = json.loads((HERE / "large" / "passes" / f"probes-{kind}.json").read_text())
        twin = {result["id"]: result.get("bin") for result in record["results"]}
        notice = {row["id"]: row["given"] for row in rows}
        passes[kind] = [(probe["clause"], notice[probe["notice"]] == probe["bin"] and twin[probe["twin"]] == probe["twin_bin"])
                        for probe in record["probes"]]
    y0 = bottom + 70
    total = len(passes["base"])
    body.append(text(16, y0, f"The {total} probes, by the clause that each one tests", "ink", 13, weight=600))
    body.append(text(16, y0 + 17, "A probe is a notice of the final batch and a copy of it with one field changed, so that "
                                  "the two have different right bins.", "ink2", 11.5))
    body.append(text(16, y0 + 32, "A filled square is a probe on which both got the right bin.", "ink2", 11.5))
    size, step, gap = 7.5, 9.5, 9
    groups = sorted({clause for clause, _ in passes["base"]})
    for r, (kind, label) in enumerate((("base", "no lessons"), ("recall", "with the lessons"))):
        yy = y0 + 62 + r * 22
        right = sum(ok for _, ok in passes[kind])
        body.append(text(16, yy + 7, f"{label}: {right} of {total}", "ink", 11.5, weight=600))
        x = 190
        for clause in groups:
            marks = [ok for c, ok in passes[kind] if c == clause]
            if r == 0:
                body.append(text(x + (len(marks) * step - (step - size)) / 2, yy - 8,
                                 f"clause {clause}" if clause == groups[0] else str(clause), "ink2", 11, "middle"))
            for ok in marks:
                if ok:
                    body.append(f'<rect class="large" x="{x:.1f}" y="{yy:.1f}" width="{size}" height="{size}" rx="1.5" stroke-width="0"/>')
                else:
                    body.append(f'<rect class="empty" x="{x + 0.5:.1f}" y="{yy + 0.5:.1f}" width="{size - 1}" height="{size - 1}" rx="1.5"/>')
                x += step
            x += gap
            print(f"figure 3: probes of clause {clause}, {label}: {sum(marks)} of {len(marks)}")

    write(
        "figure-3.svg",
        y0 + 62 + 22 + 24,
        "Right bins on the final batch of the large policy, for each clause",
        "One row per clause of the large policy. The open dot is the share of right bins with no lessons, "
        "and the filled dot is the share with the lessons. Below, one square per probe, for the pass with "
        "no lessons and for the pass with the lessons.",
        body,
    )


def figure_4(large):
    """The place of each clause in the list of each revision of the lessons, beside the order of the policy."""
    names = NAMES["large"]
    count = len(names)
    top, pitch = 126, 30
    columns = {revision: 235 + 105 * i for i, revision in enumerate(sorted(large.orders))}
    truth_x = max(columns.values()) + 85
    orders = {revision: large.orders[revision] for revision in columns}

    def y(place):
        return top + pitch * place

    # The rounds that each revision sorted, the wrong bins that the order of its list gives, and the wrong bins seen.
    tested = {revision: [] for revision in columns}
    for n, (record, rows) in large.rounds.items():
        if large.used[n]:
            tested[large.used[n]].append((f"round {n}", rows))
    tested[large.used["final"]].append(("the final batch", large.final("recall")))
    after = {record["revision"]: (n, sum(not row["ok"] for row in rows))
             for n, (record, rows) in large.rounds.items() if record.get("revision")}

    body = [text(16, 62, "place in", "ink2", 11.5), text(16, 77, "the list", "ink2", 11.5)]
    for revision, x in columns.items():
        n, corrections = after[revision]
        body.append(text(x, 62, f"Revision {revision}", "ink", 12.5, "middle", 600))
        body.append(text(x, 78, f"after round {n},", "ink2", 11, "middle"))
        body.append(text(x, 93, f"{corrections} correction{'s' if corrections != 1 else ''}", "ink2", 11, "middle"))
    body.append(text(truth_x - 6, 62, "The hidden policy", "ink", 12.5, weight=600))
    body.append(text(truth_x - 6, 78, "its clauses, in their order", "ink2", 11))
    for place in range(count):
        body.append(text(22, y(place) + 4, str(place + 1), "ink2", 11.5, "middle"))
        body.append(line(columns[min(columns)], y(place), truth_x, y(place), "grid"))

    moved = {0: "works", 5: "lands"}  # the two clauses that the first list had too low
    first = min(columns)
    for layer in (False, True):
        for clause in range(count):
            if (clause in moved) != layer:
                continue
            cls = moved.get(clause, "rest")
            stops = [(columns[r], y(orders[r].index(clause))) for r in sorted(columns)] + [(truth_x, y(clause))]
            d = f"M{stops[0][0]},{stops[0][1]}"
            for (xa, ya), (xb, yb) in zip(stops, stops[1:]):
                m = (xa + xb) / 2
                d += f" C{m},{ya} {m},{yb} {xb},{yb}"
            body.append(f'<path class="{cls}-line" d="{d}" stroke-width="{3 if layer else 1.5}"/>')
            for xa, ya in stops[:-1]:
                body.append(f'<circle class="{cls}" cx="{xa}" cy="{ya}" r="{6 if layer else 4.5}" stroke-width="2"/>')
            body.append(f'<rect class="truth" x="{truth_x - 5}" y="{y(clause) - 5}" width="10" height="10" rx="2" stroke-width="2"/>')
    for clause, name in enumerate(names):
        strong = 600 if clause in moved else None
        body.append(text(columns[first] - 14, y(orders[first].index(clause)) + 4, name, "ink", 12, "end", strong))
        body.append(text(truth_x + 14, y(clause) + 4, f"{clause + 1}  {name}", "ink", 12, weight=strong))
        print(f"figure 4: clause {clause + 1} ({name}): place "
              + ", ".join(f"{orders[r].index(clause) + 1} in revision {r}" for r in sorted(columns)))

    row = y(count - 1) + 40
    body.append(line(16, row - 18, W - 16, row - 18, "grid"))
    body.append(text(16, row + 8, "sorted with this revision", "ink2", 11.5))
    body.append(text(16, row + 40, "wrong bins, from its order", "ink2", 11.5))
    body.append(text(16, row + 66, "wrong bins, in the runs", "ink2", 11.5))
    for revision, x in columns.items():
        parts = tested[revision]
        where = [label for label, _ in parts]
        notices = sum(len(rows) for _, rows in parts)
        expected = [i for _, rows in parts for i in large.by_list(revision, rows)]
        seen = [r["id"] for _, rows in parts for r in rows if not r["ok"]]
        same = sorted(expected) == sorted(seen)
        print(f"figure 4: revision {revision} sorted {', '.join(where)} ({notices} notices): the order of its list "
              f"gives {len(expected)} wrong bins, the runs gave {len(seen)}, the same notices: {same}")
        numbers = [w.replace("round ", "") for w in where if w.startswith("round ")]
        rounds = ("round " if len(numbers) == 1 else "rounds ") + " and ".join(numbers)
        if len(numbers) < len(where):
            body.append(text(x, row, rounds + ",", "ink", 11.5, "middle"))
            body.append(text(x, row + 15, where[-1], "ink", 11.5, "middle"))
        else:
            body.append(text(x, row + 8, rounds, "ink", 11.5, "middle"))
        body.append(text(x, row + 40, f"{len(expected)} of {notices}", "ink", 12.5, "middle", 600))
        body.append(text(x, row + 66, f"{len(seen)} of {notices}", "ink", 12.5, "middle", 600))
        if seen:
            assert same, f"revision {revision}: the wrong bins of the runs are not those of the order of its list"
            body.append(text(x, row + 81, "the same " + ("notice" if len(seen) == 1 else "notices"), "ink2", 11, "middle"))

    write(
        "figure-4.svg",
        row + 98,
        "The place of each clause in the lessons of the large policy, revision by revision",
        "One line per clause of the large policy. The line runs through the place of the clause in the "
        "numbered list of each revision of the lessons, and ends at its place in the hidden policy. "
        "Under each revision, the wrong bins that the order of its list gives and the wrong bins of the runs.",
        body,
    )


if __name__ == "__main__":
    large, small = Look("large"), Look("small")
    for look in (large, small):
        for revision, order in look.orders.items():
            print(f"{look.name}: revision {revision} lists the clauses of the policy in the order {[n + 1 for n in order]}")
    figure_1(large, small)
    figure_2(large)
    figure_3(large)
    figure_4(large)
