#!/usr/bin/env python3
"""Draws the three figures of look 1 from the files of the passes.

Usage: python3 eval/cve/look-1/figures.py

It reads `passes/*.json` beside this file and the cases in `eval/cve/`.
It writes `figure-1.svg`, `figure-2.svg` and `figure-3.svg` beside the record
of the look, in `docs/milestones/2-feedback/cve-look-1/`, and it prints the
numbers that the figures show. It calls no model.
"""

import json
import math
from fractions import Fraction
from html import escape
from pathlib import Path

HERE = Path(__file__).resolve().parent
CASES = HERE.parent
RECORD = HERE.parents[2] / "docs" / "milestones" / "2-feedback" / "cve-look-1"
ORDER = ["low", "moderate", "important", "critical"]
W = 760
FONT = "system-ui, -apple-system, 'Segoe UI', sans-serif"

# The colors of a light page, then of a dark page.
STYLE = """
.surface{fill:#ffffff}
.ink{fill:#191919}
.ink2{fill:#666666}
.onfill{fill:#ffffff}
.grid{stroke:#e7e7e7}
.axis{stroke:#c2c2c2}
.mark{stroke:#191919}
.gap{stroke:#ffffff}
.lo2{fill:#0f4a96}
.lo1{fill:#257de0}
.hi{fill:#ec4647}
.with{fill:#6a4ce2;stroke:#ffffff}
.without{fill:#ffffff;stroke:#6a4ce2}
.link{stroke:#6a4ce2}
.won{fill:#00b894}
.lost{fill:#f47230}
.same{fill:#c2c2c2}
.node{fill:#666666}
@media (prefers-color-scheme: dark){
.surface{fill:#191919}
.ink{fill:#efefef}
.ink2{fill:#9c9c9c}
.grid{stroke:#303030}
.axis{stroke:#474747}
.mark{stroke:#efefef}
.gap{stroke:#191919}
.lo2{fill:#9dc8f7}
.lo1{fill:#338ced}
.hi{fill:#eb6263}
.with{fill:#9887ef;stroke:#191919}
.without{fill:#191919;stroke:#9887ef}
.link{stroke:#9887ef}
.won{fill:#00a888}
.lost{fill:#e76624}
.same{fill:#474747}
.node{fill:#9c9c9c}
}
"""


def truth(name):
    cases = json.loads((CASES / f"{name}.json").read_text())
    return {case["id"]: case["severity"] for case in cases}


TRUTH = {"teach": truth("teach"), "test-1": truth("test-1")}


def load(label):
    """The pass, and per case the Red Hat severity and the answer of the agent."""
    data = json.loads((HERE / "passes" / f"{label}.json").read_text())
    red_hat = TRUTH[data["set"]]
    answers = {}
    for result in data["results"]:
        severity = result.get("severity")
        answers[result["id"]] = (red_hat[result["id"]], severity if severity in ORDER else None)
    return data, answers


def pct(share, places=0):
    """A share as a percentage, with halves rounded up."""
    scaled = math.floor(share * 100 * 10**places + Fraction(1, 2))
    return f"{scaled / 10**places:.{places}f}%"


def text(x, y, content, cls="ink", size=12, anchor="start", weight=None):
    bold = f' font-weight="{weight}"' if weight else ""
    return (
        f'<text x="{x:.1f}" y="{y:.1f}" class="{cls}" font-size="{size}" '
        f'text-anchor="{anchor}"{bold}>{escape(content)}</text>'
    )


def width(content, size):
    """A rough width of a text, to place what follows it."""
    return len(content) * size * 0.54


def line(x0, y0, x1, y1, cls, stroke=1):
    return f'<line class="{cls}" x1="{x0:.1f}" y1="{y0:.1f}" x2="{x1:.1f}" y2="{y1:.1f}" stroke-width="{stroke}"/>'


def bar(x0, x1, y, h, cls, left=False, right=False):
    """A bar from x0 to x1. An end is round where asked and square elsewhere."""
    r = min(4, (x1 - x0) / 2, h / 2)
    rl, rr = (r if left else 0), (r if right else 0)
    d = f"M{x0 + rl:.2f},{y:.2f} H{x1 - rr:.2f} "
    if rr:
        d += f"A{rr:.2f},{rr:.2f} 0 0 1 {x1:.2f},{y + rr:.2f} V{y + h - rr:.2f} "
        d += f"A{rr:.2f},{rr:.2f} 0 0 1 {x1 - rr:.2f},{y + h:.2f} "
    else:
        d += f"V{y + h:.2f} "
    d += f"H{x0 + rl:.2f} "
    if rl:
        d += f"A{rl:.2f},{rl:.2f} 0 0 1 {x0:.2f},{y + h - rl:.2f} V{y + rl:.2f} "
        d += f"A{rl:.2f},{rl:.2f} 0 0 1 {x0 + rl:.2f},{y:.2f} "
    return f'<path class="{cls}" d="{d}Z"/>'


def legend(x, y, entries, size=11.5):
    """Entries are (drawing of the key, label). Returns the parts, left to right."""
    parts = []
    for key, label in entries:
        parts.append(key(x, y))
        parts.append(text(x + 16, y + 4, label, "ink2", size))
        x += 16 + width(label, size) + 22
    return parts


def swatch(cls):
    return lambda x, y: f'<rect class="{cls}" x="{x:.1f}" y="{y - 5:.1f}" width="10" height="10" rx="2"/>'


def write(name, height, title, desc, body):
    parts = [
        f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {height}" width="{W}" '
        f'height="{height}" role="img" font-family="{FONT}">',
        f"<title>{escape(title)}</title>",
        f"<desc>{escape(desc)}</desc>",
        f"<style>{STYLE}</style>",
        f'<rect class="surface" width="{W}" height="{height}" rx="6"/>',
        text(16, 27, title, "ink", 14, weight=600),
        *body,
        "</svg>",
    ]
    (RECORD / name).write_text("\n".join(parts) + "\n")


def figure_1():
    """The wrong answers of each pass, lower and higher than Red Hat."""
    groups = {}
    for label in ["teach-0", "teach-1", "teach-2", "teach-3", "test-0", "test-1"]:
        data, answers = load(label)
        steps = [ORDER.index(agent) - ORDER.index(red) for red, agent in answers.values() if agent]
        assert min(steps) >= -2, "the legend names no answer that is 3 steps lower"
        row = {
            "label": label,
            "lessons": "reads lessons, revision " + data["slot"].split("@")[1] if data["slot"] else "reads no lessons",
            "cases": len(answers),
            "lo2": sum(1 for step in steps if step == -2),
            "lo1": sum(1 for step in steps if step == -1),
            "hi": sum(1 for step in steps if step > 0),
            "hi2": sum(1 for step in steps if step > 1),
            "match": sum(1 for step in steps if step == 0),
            "none": len(answers) - len(steps),
        }
        groups.setdefault(data["set"], []).append(row)
        print(
            f"figure 1: {label}: {row['lo2']} 2 steps lower, {row['lo1']} 1 step lower, "
            f"{row['match']} matches, {row['hi']} higher ({row['hi2']} of them 2 steps), "
            f"{row['none']} no answer, of {row['cases']}"
        )

    left, per = 215, 4.875  # the plot starts at 60% lower, and 1% is 4.875 wide
    zero, right = left + 60 * per, left + 80 * per
    thick, pitch = 18, 34
    body = legend(
        left,
        50,
        [
            (swatch("lo2"), "2 steps lower than Red Hat"),
            (swatch("lo1"), "1 step lower"),
            (swatch("hi"), "higher"),
        ],
    )
    rows, spans, y = [], [], 66
    names = {
        "teach": "Teaching cases ({} cases): the lessons were written from these",
        "test-1": "Test cases ({} cases): no lesson was written from these",
    }
    for name, group in groups.items():
        y += 20
        rows.append(text(16, y, names[name].format(group[0]["cases"]), "ink2", 11.5, weight=600))
        y += 8
        spans.append((y, y + pitch * len(group)))  # the lines of the scale skip the headings
        for row in group:
            rows.append((y, row))
            y += pitch
        y += 6
    bottom = y - 6

    for tick in (-60, -40, -20, 20):
        x = zero + tick * per
        body.extend(line(x, start, x, end, "grid") for start, end in spans)
        body.append(text(x, bottom + 16, f"{abs(tick)}%", "ink2", 11.5, "middle"))
    body.append(text(zero, bottom + 16, "0", "ink2", 11.5, "middle"))
    body.append(text((left + zero) / 2, bottom + 35, "← share of the cases with a lower answer", "ink2", 11.5, "middle"))
    body.append(text(zero + 10 * per, bottom + 35, "higher →", "ink2", 11.5, "middle"))

    for item in rows:
        if isinstance(item, str):
            body.append(item)
            continue
        y, row = item
        mid, cases = y + pitch / 2, row["cases"]
        body.append(text(16, mid + 4, row["label"], "ink", 12.5, weight=600))
        body.append(text(84, mid + 4, row["lessons"], "ink2", 12))
        w1, w2, wh = (row[key] * 100 / cases * per for key in ("lo1", "lo2", "hi"))
        by = mid - thick / 2
        # The gap of 2 between two parts of a bar is cut from the parts. So is the gap at the centre line.
        if row["lo1"]:
            body.append(bar(zero - w1 + (1 if row["lo2"] else 0), zero - 1, by, thick, "lo1", left=not row["lo2"]))
        if row["lo2"]:
            body.append(bar(zero - w1 - w2, zero - w1 - 1, by, thick, "lo2", left=True))
        if row["hi"]:
            body.append(bar(zero + 1, zero + wh, by, thick, "hi", right=True))
        lower, higher = row["lo1"] + row["lo2"], row["hi"]
        if lower:
            body.append(text(zero - w1 - w2 - 6, mid + 4, pct(Fraction(lower, cases)), "ink", 12, "end"))
        if higher:
            body.append(text(zero + wh + 6, mid + 4, pct(Fraction(higher, cases)), "ink", 12))
        note = row["none"]
        body.append(text(626, mid + (-2 if note else 4), f"{row['match']} of {cases} match", "ink", 12))
        if note:
            body.append(text(626, mid + 12, f"{note} gave no answer", "ink2", 11))
    body.extend(line(zero, start - 2, zero, end + 2, "axis") for start, end in spans)

    write(
        "figure-1.svg",
        bottom + 50,
        "Wrong answers of each pass, by direction",
        "One bar per pass. The bar runs left from the centre line by the share of answers that are "
        "lower than the Red Hat severity, and right by the share that are higher.",
        body,
    )


def figure_2():
    """The share of matches per Red Hat severity, for the two test passes."""
    _, first = load("test-0")
    _, second = load("test-1")
    rows = []
    for severity in ORDER:
        ids = [case for case, (red, _) in first.items() if red == severity]
        a = sum(1 for case in ids if first[case][1] == severity)
        b = sum(1 for case in ids if second[case][1] == severity)
        rows.append((severity, f"{len(ids)} cases", Fraction(a, len(ids)), Fraction(b, len(ids)), f"{a} → {b} of {len(ids)} cases"))
    a = sum(1 for red, agent in first.values() if red == agent)
    b = sum(1 for red, agent in second.values() if red == agent)
    mean_a = sum(row[2] for row in rows) / len(rows)
    mean_b = sum(row[3] for row in rows) / len(rows)
    rows.append(("all cases", f"{len(first)} cases", Fraction(a, len(first)), Fraction(b, len(first)), f"{a} → {b} of {len(first)} cases"))
    rows.append(("mean of the four", "severities above", mean_a, mean_b, "each severity counts the same"))
    for name, _, share_a, share_b, counts in rows:
        print(f"figure 2: {name}: {pct(share_a, 1)} → {pct(share_b, 1)} ({counts})")

    left, per, pitch, top = 200, 3.6, 42, 66
    column = left + 100 * per + 22
    body = [text(16, 54, "Red Hat severity", "ink2", 11.5)]
    body += legend(
        left,
        50,
        [
            (lambda x, y: f'<circle class="without" cx="{x + 5:.1f}" cy="{y}" r="4.5" stroke-width="2.5"/>', "no lessons (test-0)"),
            (lambda x, y: f'<circle class="with" cx="{x + 5:.1f}" cy="{y}" r="5.5" stroke-width="0"/>', "with lessons (test-1)"),
        ],
    )
    body.append(text(column, 54, "no lessons → with lessons", "ink2", 11.5))
    split = top + 4 * pitch + 6  # a line parts the four severities from the two sums
    bottom = split + 6 + 2 * pitch
    for tick in range(0, 101, 20):
        x = left + tick * per
        body.append(line(x, top, x, bottom, "grid" if tick else "axis"))
        body.append(text(x, bottom + 16, f"{tick}%", "ink2", 11.5, "middle"))
    body.append(text(left + 50 * per, bottom + 35, "share of the cases on which the agent gave the Red Hat severity", "ink2", 11.5, "middle"))
    body.append(line(16, split, W - 16, split, "grid"))
    for index, (name, cases, share_a, share_b, counts) in enumerate(rows):
        mid = top + index * pitch + pitch / 2 + (12 if index >= 4 else 0)
        xa, xb = left + float(share_a) * 100 * per, left + float(share_b) * 100 * per
        body.append(text(16, mid - 2, name, "ink", 12.5, weight=600))
        body.append(text(16, mid + 13, cases, "ink2", 11))
        body.append(f'<line class="link" x1="{xa:.1f}" y1="{mid}" x2="{xb:.1f}" y2="{mid}" stroke-width="2" stroke-opacity="0.45"/>')
        body.append(f'<circle class="without" cx="{xa:.1f}" cy="{mid}" r="5" stroke-width="2.5"/>')
        body.append(f'<circle class="with" cx="{xb:.1f}" cy="{mid}" r="7" stroke-width="2"/>')
        body.append(text(column, mid - 2, f"{pct(share_a, 1)} → {pct(share_b, 1)}", "ink", 12.5))
        body.append(text(column, mid + 13, counts, "ink2", 11))

    write(
        "figure-2.svg",
        bottom + 50,
        "Matches on the test cases, by Red Hat severity",
        "One row per Red Hat severity. The open dot is the share of matches with no lessons, "
        "and the filled dot is the share with the lessons.",
        body,
    )


def tail(wins, cases, share=Fraction(1, 2)):
    """The chance of at least `wins` wins in `cases` cases, at this share of wins."""
    return sum(math.comb(cases, k) * share**k * (1 - share) ** (cases - k) for k in range(wins, cases + 1))


def interval(wins, cases):
    """The exact 95% interval of the share of wins, after Clopper and Pearson."""

    def solve(chance, target):
        low, high = 0.0, 1.0
        for _ in range(60):
            middle = (low + high) / 2
            low, high = (middle, high) if chance(middle) < target else (low, middle)
        return low

    lower = solve(lambda share: tail(wins, cases, share), 0.025)
    upper = solve(lambda share: tail(wins + 1, cases, share), 0.975)
    return lower, upper


def figure_3():
    """The paired answers of the two test passes, and the cases that differ."""
    _, first = load("test-0")
    _, second = load("test-1")
    both = sum(1 for case, (red, agent) in first.items() if agent == red and second[case][1] == red)
    lost = sum(1 for case, (red, agent) in first.items() if agent == red and second[case][1] != red)
    won = sum(1 for case, (red, agent) in first.items() if agent != red and second[case][1] == red)
    neither = len(first) - both - lost - won
    differ = won + lost
    needed = next(k for k in range(differ + 1) if tail(k, differ) <= Fraction(11, 1024))
    low, high = interval(won, differ)
    print(f"figure 3: {both} match in both, {won} wins, {lost} losses, {neither} match in neither")
    print(f"figure 3: {needed} wins are needed of {differ}; two equal passes reach {won} wins with chance {float(tail(won, differ)):.2g}")
    print(f"figure 3: share of wins {pct(Fraction(won, differ), 1)}, 95% interval {low * 100:.1f}% to {high * 100:.1f}%")

    x0, x1, node = 178, 582, 12
    top, per, gap = 92, 0.56, 44
    body = legend(
        16,
        50,
        [
            (swatch("won"), "win: a match only with lessons"),
            (swatch("lost"), "loss: a match only with no lessons"),
            (swatch("same"), "the same in both passes"),
        ],
    )
    body.append(text(x0 + node, top - 10, "no lessons (test-0)", "ink2", 11.5, "end"))
    body.append(text(x1, top - 10, "with lessons (test-1)", "ink2", 11.5))

    # The four spans at each side, from the top: left match, left no match, and the same at the right.
    a0, a1, a2 = top, top + both * per, top + (both + lost) * per
    b0 = a2 + gap
    b1, b2 = b0 + won * per, b0 + (won + neither) * per
    c0, c1, c2 = top, top + both * per, top + (both + won) * per
    d0 = c2 + gap
    d1, d2 = d0 + lost * per, d0 + (lost + neither) * per
    fx0, fx1 = x0 + node, x1

    def ribbon(s0, s1, e0, e1, cls, opacity):
        m = (fx0 + fx1) / 2
        d = (
            f"M{fx0},{s0:.2f} C{m},{s0:.2f} {m},{e0:.2f} {fx1},{e0:.2f} V{e1:.2f} "
            f"C{m},{e1:.2f} {m},{s1:.2f} {fx0},{s1:.2f} Z"
        )
        return f'<path class="{cls} gap" fill-opacity="{opacity}" stroke-width="2" d="{d}"/>'

    body.append(ribbon(a0, a1, c0, c1, "same", 0.8))
    body.append(ribbon(b1, b2, d1, d2, "same", 0.8))
    body.append(ribbon(a1, a2, d0, d1, "lost", 1))
    body.append(ribbon(b0, b1, c1, c2, "won", 1))
    for x, y0, y1 in ((x0, a0, a2), (x0, b0, b2), (x1, c0, c2), (x1, d0, d2)):
        body.append(f'<rect class="node" x="{x}" y="{y0:.2f}" width="{node}" height="{y1 - y0:.2f}" rx="2"/>')
    body.append(text(x0 - 10, (a0 + a2) / 2 + 4, f"{both + lost} match", "ink", 12.5, "end", 600))
    body.append(text(x0 - 10, (b0 + b2) / 2 + 4, f"{won + neither} do not match", "ink", 12.5, "end", 600))
    body.append(text(x1 + node + 10, (c0 + c2) / 2 + 4, f"{both + won} match", "ink", 12.5, weight=600))
    body.append(text(x1 + node + 10, (d0 + d2) / 2 + 4, f"{lost + neither} do not match", "ink", 12.5, weight=600))
    centre = (fx0 + fx1) / 2
    body.append(text(centre, (a0 + a1) / 2 + 4, f"{both} match in both passes", "ink", 12.5, "middle"))
    body.append(text(centre, (b1 + b2) / 2 + 4, f"{neither} match in neither pass", "ink", 12.5, "middle"))
    body.append(text(fx0 + 12, (b0 + b1) / 2 + 4.5, f"{won} wins", "onfill", 13, weight=600))
    body.append(swatch("lost")(fx0 + 12, a2 + 20))
    body.append(text(fx0 + 28, a2 + 24, f"{lost} losses", "ink", 12.5, weight=600))

    # The second part: the cases that differ, as one bar.
    y = d2 + 44
    body.append(text(16, y, f"The {differ} cases on which the two passes differ", "ink", 14, weight=600))
    bar_top, bar_h = y + 36, 28
    per_case = (x1 + node - x0) / differ
    edge = x0 + won * per_case
    body.append(f'<rect class="won" x="{x0}" y="{bar_top}" width="{edge - 1 - x0:.2f}" height="{bar_h}" rx="4"/>')
    body.append(f'<rect class="lost" x="{edge + 1:.2f}" y="{bar_top}" width="{x1 + node - edge - 1:.2f}" height="{bar_h}" rx="4"/>')
    body.append(text(x0 + 10, bar_top + bar_h / 2 + 4.5, f"{won} wins of recall", "onfill", 13, weight=600))
    body.append(text(edge + 11, bar_top + bar_h / 2 + 4.5, f"{lost} losses", "onfill", 13, weight=600))
    even, mark = x0 + differ / 2 * per_case, x0 + needed * per_case
    body.append(line(even, bar_top - 8, even, bar_top + bar_h + 4, "mark", 1.5))
    body.append(line(mark, bar_top - 8, mark, bar_top + bar_h + 4, "mark", 1.5))
    body.append(text(even - 6, bar_top - 12, f"an even split: {differ / 2:g}", "ink2", 11.5, "end"))
    body.append(text(mark + 6, bar_top - 12, f"the pass mark: {needed} wins", "ink", 11.5, weight=600))
    wy = bar_top + bar_h + 20
    xl, xh = x0 + low * differ * per_case, x0 + high * differ * per_case
    body.append(line(xl, wy, xh, wy, "mark", 1.5))
    body.append(line(xl, wy - 4, xl, wy + 4, "mark", 1.5))
    body.append(line(xh, wy - 4, xh, wy + 4, "mark", 1.5))
    body.append(f'<circle class="ink gap" cx="{edge:.2f}" cy="{wy}" r="5" stroke-width="2"/>')
    body.append(
        text(
            x0,
            wy + 26,
            f"Recall wins {pct(Fraction(won, differ))} of these cases. "
            f"The 95% interval of that share is {low * 100:.0f}% to {high * 100:.0f}%.",
            "ink2",
            11.5,
        )
    )

    write(
        "figure-3.svg",
        wy + 44,
        f"The {len(first)} test cases, with no lessons and with lessons",
        "A flow from the answers with no lessons, at the left, to the answers with the lessons, at the right. "
        "Below it, one bar splits the cases that differ into the wins and the losses of recall.",
        body,
    )


if __name__ == "__main__":
    figure_1()
    figure_2()
    figure_3()
