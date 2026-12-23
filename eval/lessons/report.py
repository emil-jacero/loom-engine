"""The numbers of a finished run, and whether each mark is met. It counts what is on disk and calls no model."""

from __future__ import annotations

import json

import cases
import distiller
import ways
from look import Look

MARKS = cases.HERE / "marks.json"


class Unfinished(ValueError):
    """The run lacks answers, so it has no numbers yet."""


def numbers(look: Look, marks: dict) -> dict:
    test, companies = look.test, look.companies
    missing = [k for c in companies for k in look.test_keys(c) if any(n["id"] not in look.answers(k) for n in test)]
    if missing:
        raise Unfinished(f"the run is not finished: {len(missing)} test passes lack answers, such as {missing[0]}")

    def right(company: str, key: str, changed: bool, keep=lambda n: True) -> int:
        """How many of the kept test notices a pass has right."""
        given, about = look.answers(f"{company}/{key}"), companies[company]
        return sum(given[n["id"]]["answer"] == about.answer(n, changed) for n in test if keep(n))

    def total(key: str, changed: bool = False) -> int:
        return sum(right(c, key, changed) for c in companies)

    asked = len(test) * len(companies)
    by_kind = {}
    for kind in cases.KINDS:
        new = kind == "changing"
        by_kind[kind] = {"nothing": total("test/nothing 2", new), "rules": total("test/rules changed" if new else "test/rules", new)}
        by_kind[kind] |= {way: total(f"{kind}/{way}/test", new) for way in ways.LEARNING}
    learners = [
        {"company": c, "kind": k, "nothing": right(c, "test/nothing 2", k == "changing"),
         "rules": right(c, "test/rules changed" if k == "changing" else "test/rules", k == "changing"),
         **{way: right(c, f"{k}/{way}/test", k == "changing") for way in ways.LEARNING}}
        for c, k in look.learners
    ]

    # 1. Each kind closes a part of the gap, and no company ends at or below Nothing.
    up, down = marks["1 gap closed at least"]
    one = {}
    for kind, r in by_kind.items():
        gain, gap = r["lessons"] - r["nothing"], r["rules"] - r["nothing"]
        ahead = sum(x["lessons"] > x["nothing"] for x in learners if x["kind"] == kind)
        one[kind] = {"gain": gain, "gap": gap, "companies ahead": ahead, "met": gap > 0 and gain * down >= gap * up and ahead == len(companies)}

    # 2. Learners won against each simple way. A tie is no win.
    needed = marks["2 learners won at least"]
    two = {way: {"won": sum(x["lessons"] > x[way] for x in learners), "tied": sum(x["lessons"] == x[way] for x in learners)} for way in ways.SIMPLE}
    for r in two.values():
        r["met"] = r["won"] >= needed

    # 3. The rules that the first pass with nothing gets right on fewer than a third of their notices.
    up, down = marks["3 right against the habit, share of Rules at least"]
    rules, against = [], {}
    kinds = [k for k in cases.KINDS if k != "changing"]
    for c, about in companies.items():
        against[c] = set()
        for i, rule in enumerate(about.rules):
            mine = lambda n, about=about, i=i: about.rule(n) == i  # noqa: E731
            count = sum(map(mine, test))
            row = {"company": c, "rule": i + 1, "text": rule["text"], "notices": count, "nothing 1": right(c, "test/nothing 1", False, mine),
                   "nothing 2": right(c, "test/nothing 2", False, mine), "rules": right(c, "test/rules", False, mine)}
            row |= {way: round(sum(right(c, f"{k}/{way}/test", False, mine) for k in kinds) / len(kinds), 1) for way in ways.LEARNING}
            row["against the habit"] = count > 0 and 3 * row["nothing 1"] < count
            if row["against the habit"]:
                against[c].add(i)
            rules.append(row)

    def habit(key: str) -> int:
        return sum(right(c, key, False, lambda n, c=c: companies[c].rule(n) in against[c]) for c in companies)

    with_rules = habit("test/rules") * len(kinds)
    with_lessons = sum(habit(f"{k}/lessons/test") for k in kinds)
    three = {"rules against the habit": sum(map(len, against.values())), "lessons": with_lessons, "rules": with_rules,
             "nothing": habit("test/nothing 2") * len(kinds), "met": with_rules > 0 and with_lessons * down >= with_rules * up}

    # 4. The change: the notices with a new right answer, and all others against the lessons just before it.
    up, down = marks["4 right on changed notices, share of Rules at least"]
    touched = lambda c: companies[c].touched  # noqa: E731
    other = lambda c: lambda n: not companies[c].touched(n)  # noqa: E731
    four = {
        "changed notices": sum(sum(map(touched(c), test)) for c in companies),
        "lessons on them": sum(right(c, "changing/lessons/test", True, touched(c)) for c in companies),
        "rules on them": sum(right(c, "test/rules changed", True, touched(c)) for c in companies),
        "other notices": sum(sum(map(other(c), test)) for c in companies),
        "before on the others": sum(right(c, "full/lessons/test before the change", False, other(c)) for c in companies),
        "after on the others": sum(right(c, "changing/lessons/test", True, other(c)) for c in companies),
    }
    lost = four["before on the others"] - four["after on the others"]
    four["met"] = (four["rules on them"] > 0 and four["lessons on them"] * down >= four["rules on them"] * up
                   and 100 * lost <= marks["4 lost on other notices at most, points"] * four["other notices"])

    # 5. What is left of the gain when some reviews are wrong.
    up, down = marks["5 gain kept under noise at least"]
    full, noisy = one["full"]["gain"], one["noisy"]["gain"]
    five = {"gain with full": full, "gain with noisy": noisy, "met": full > 0 and noisy * down >= full * up}

    met = [all(r["met"] for r in one.values()), all(r["met"] for r in two.values()), three["met"], four["met"], five["met"]]
    first, second = "test/nothing 1", "test/nothing 2"
    differ = sum(look.answers(f"{c}/{first}")[n["id"]]["answer"] != look.answers(f"{c}/{second}")[n["id"]]["answer"] for c in companies for n in test)
    return {
        "counts": look.shape.counts, "look": look.look, "asked": asked, "by kind": by_kind, "learners": learners, "rules": rules,
        "marks": {"1": one, "2": two, "3": three, "4": four, "5": five}, "marks asked": marks, "met": met, "passed": all(met),
        "equal passes differ on": differ, "once": once(look), "lessons": sizes(look), "no answer": no_answer(look),
        "cost": costs(look), "spent": round(look.spent(), 4),
    }


def once(look: Look) -> dict:
    """What became of the reviews that said "just this once": how many a lesson rests on, and how many were set aside."""
    said = {"said": 0, "in a lesson": 0, "set aside": 0}
    for company in look.companies:
        frozen = json.loads(look.snapshot(company, "noisy", look.shape.rounds)["snapshot.json"])
        ids = {r["id"] for r in frozen["feedback"] if r.get("reason") in cases.ONCE}
        revisions = look.revisions(company, "noisy", look.shape.rounds)
        last = json.loads(revisions[-1]["text"]) if revisions else {"lessons": [], "links": [], "set_aside": []}
        used = {r for lesson in last["lessons"] for r in lesson.get("records", [])} | {link["record"] for link in last["links"]}
        said["said"] += len(ids)
        said["in a lesson"] += len(ids & used)
        said["set aside"] += len(ids & {e["record"] for e in last["set_aside"]} - used)
    return said


def sizes(look: Look) -> list[dict]:
    """The lessons of each learner at the end: how many, how many words, and the rounds that gave no new ones.

    A round gives none when no correction was new, and then the distiller makes no call. When it made calls, it failed.
    """
    rows = []
    for company, kind in look.learners:
        revisions = look.revisions(company, kind, look.shape.rounds)
        texts = [x["text"] for x in json.loads(revisions[-1]["text"])["lessons"]] if revisions else []
        none = [n for n in range(1, look.shape.rounds + 1) if look.distilled(company, kind, n)["outcome"] != "done"]
        failed = [n for n in none if look.distilled(company, kind, n)["bills"] and look._source(kind, n) == kind]
        rows.append({"company": company, "kind": kind, "revisions": len(revisions), "lessons": len(texts), "words": sum(len(t.split()) for t in texts), "rounds with none": none, "rounds that failed": failed})
    return rows


def _passes(look: Look) -> list[tuple[str, str]]:
    """Every pass once, with the way that it belongs to. Round 1 belongs to no way."""
    found = {}
    for c, k in look.learners:
        for way in ways.LEARNING:
            for n in range(1, look.shape.rounds + 1):
                found[look.round_key(c, k, way, n)] = "round 1" if n == 1 else way
    for c in look.companies:
        for key, (_, way, _n) in look.test_keys(c).items():
            found[key] = way
    return list(found.items())


def no_answer(look: Look) -> int:
    return sum(a["answer"] is None for key, _ in _passes(look) for a in look.answers(key).values())


def costs(look: Look) -> dict:
    """For each way: the answers, their tokens and dollars, and those of the distiller."""
    rows: dict[str, dict] = {}

    def add(way: str, bills: list[dict], answers: int = 0, distilled: int = 0) -> None:
        row = rows.setdefault(way, {"answers": 0, "distiller runs": 0, "tokens in": 0, "tokens out": 0, "dollars": 0.0, "distiller dollars": 0.0, "seconds": 0.0})
        row["answers"] += answers
        row["distiller runs"] += distilled
        for b in bills:
            row["tokens in"] += b["usage"]["input"] + b["usage"]["cache_read"] + b["usage"]["cache_write"]
            row["tokens out"] += b["usage"]["output"]
            row["dollars"] += b["cost"]
            row["seconds"] += b["seconds"]
            if distilled:
                row["distiller dollars"] += b["cost"]

    for key, way in _passes(look):
        for a in look.answers(key).values():
            add(way, a["bills"], answers=1)
    for c, k in look.learners:
        for n in range(1, look.shape.rounds + 1):
            if look._source(k, n) == k:
                made = look.distilled(c, k, n)
                add("lessons", made["bills"], distilled=1 if made["bills"] else 0)
    return rows


# --- words -----------------------------------------------------------------------


def text(r: dict, marks: dict, name: str) -> str:
    """The result as a page in Markdown. name is that of the folder, which says what kind of run it was."""
    asked = r["asked"]
    share = lambda n: f"{100 * n / asked:.1f}%"  # noqa: E731
    yes = lambda met: "met" if met else "not met"  # noqa: E731
    real = r["counts"] and not name.startswith("stand-in")
    out = [f"# The lesson test: {name}", ""]
    if real:
        out += [f"Scored run {r['look']}. The answers are from `{ways.MODEL}`, and the lessons from Loom's distiller on `{distiller.step.MODEL}`.", ""]
    if r["counts"] and not real:
        out += ["**A run on the stand-in. No model answered, so this says nothing about lessons.**", ""]
    elif not r["counts"]:
        out += ["**A dry run. Its cases never count, and no mark is judged by it.**", ""]
    elif marks["status"] != "set":
        out += ["**The marks below are proposed and not set, so this is no result of the test.**", ""]
    out += ["| Feedback | Nothing | All reviews | Search | Lessons | Rules |", "| --- | --- | --- | --- | --- | --- |"]
    out += [f"| {k} | {share(v['nothing'])} | {share(v['all reviews'])} | {share(v['search'])} | {share(v['lessons'])} | {share(v['rules'])} |" for k, v in r["by kind"].items()]
    out += ["", f"Each cell is the share of {asked} test answers that are right. Two equal passes with nothing gave another answer on {r['equal passes differ on']} of them. {r['no answer']} runs gave no answer.", ""]
    if r["counts"]:
        m = r["marks"]
        out += ["| Question | Result | Mark |", "| --- | --- | --- |"]
        closed = "; ".join(f"{k} {100 * v['gain'] / v['gap']:.0f}%" if v["gap"] > 0 else f"{k}: no gap" for k, v in m["1"].items())
        out.append(f"| 1. Do lessons help? | Part of the gap closed: {closed} | {yes(r['met'][0])} |")
        won = "; ".join(f"{v['won']} of {len(r['learners'])} against {k}, {v['tied']} tied" for k, v in m["2"].items())
        out.append(f"| 2. Better than the simple ways? | {won} | {yes(r['met'][1])} |")
        out.append(f"| 3. Against the habit? | {m['3']['lessons']} right, Rules {m['3']['rules']}, Nothing {m['3']['nothing']}, on {m['3']['rules against the habit']} rules | {yes(r['met'][2])} |")
        four = m["4"]
        out.append(f"| 4. After a change? | {four['lessons on them']} of {four['changed notices']} changed notices, Rules {four['rules on them']}. The others: {four['before on the others']} before, {four['after on the others']} after, of {four['other notices']} | {yes(r['met'][3])} |")
        out.append(f"| 5. Errors kept out? | Gain {m['5']['gain with noisy']} with noisy, {m['5']['gain with full']} with full | {yes(r['met'][4])} |")
        asked_for = "; ".join(f"{k} {v if isinstance(v, int) else f'{v[0]}/{v[1]}'}" for k, v in r["marks asked"].items())
        out += ["", f"The marks: {asked_for}. " + (f"Set by {marks['set_by']} on {marks['set_on']}." if real and marks["status"] == "set" else "They judge nothing here." if not real else "Nobody has set them.")]
        out += ["", f"**The test {'passes' if r['passed'] else 'does not pass'}.**", ""]
    broke = [f"{x['company']} {x['kind']} round {n}" for x in r["lessons"] for n in x["rounds that failed"]]
    if broke:
        out += [f"**{len(broke)} runs of the distiller failed** and gave no lessons: {', '.join(broke)}. The lessons were worse for it, and the numbers above count that.", ""]
    else:
        out += ["No run of the distiller failed.", ""]
    o = r["once"]
    out += [f"Of {o['said']} reviews that said \"just this once\", {o['in a lesson']} ended up in a lesson and {o['set aside']} were set aside.", ""]
    out += ["| Way | Answers | Distiller runs | Tokens in | Tokens out | Cost | Of it the distiller |", "| --- | --- | --- | --- | --- | --- | --- |"]
    out += [f"| {w} | {c['answers']:,} | {c['distiller runs']} | {c['tokens in']:,} | {c['tokens out']:,} | ${c['dollars']:.2f} | ${c['distiller dollars']:.2f} |" for w, c in r["cost"].items()]
    out += ["", f"All together ${r['spent']:.2f} at the list price.", ""]
    out += ["| Company | Rule | Notices | Nothing | All reviews | Search | Lessons | Rules | Against the habit |", "| --- | --- | --- | --- | --- | --- | --- | --- | --- |"]
    out += [f"| {x['company']} | {x['text'].split(': ')[0].rstrip('.')} | {x['notices']} | {x['nothing 2']} | {x['all reviews']} | {x['search']} | {x['lessons']} | {x['rules']} | {'yes' if x['against the habit'] else ''} |" for x in r["rules"]]
    return "\n".join(out) + "\n"
