"""The result of a run on the stand-in, worked out by hand before the first run (2026-12-23).

The learners, the rules and the numbers under the marks (_marks) were added after it. They are
counted here from the places of the notices, and not with the code of the report.

A test batch has 250 notices, so each last digit of the place stands there 25 times. The first d
of every ten notices are right, which gives 25 x d for a company and 100 x d for all four.
"""

import cases

GOOD = {"lessons": 7, "noisy": 6}
POOR = {"lessons": 3, "noisy": 3}  # lessons as good as nothing

# Right answers of 1,000, for the kinds with no change: nothing 3, all reviews 5, search 6, rules 9.
STEADY = {"nothing": 300, "all reviews": 500, "search": 600, "rules": 900}
ANSWERS, DISTILLED = 28_600, 72
# An answer: 1,000 tokens in at $0.10 and 300 out at $0.50 for a million. A distiller run: 3 calls, at $4 and $20.
SPENT = ANSWERS * 0.00025 + DISTILLED * 3 * 0.010


def compare(r: dict, poor: bool) -> list[str]:
    """Each number of the report that is not the known one."""
    wrong = []

    def same(what: str, got, want) -> None:
        if got != want:
            wrong.append(f"{what}: {got}, and it was known to be {want}")

    level = POOR if poor else GOOD
    lessons, noisy = level["lessons"], level["noisy"]
    test = cases.batches(cases.LOOK, cases.notices())[1]
    unchanged = lambda digits: sum(  # noqa: E731 - who does not follow the change is right on the other notices only
        i % 10 < digits and not cases.company(c).touched(n) for c in cases.LOOK.companies for i, n in enumerate(test))
    for kind, got in r["by kind"].items():
        if kind == "changing":
            same(kind, got, {"nothing": unchanged(3), "rules": 900, "lessons": 100 * level["lessons"], "all reviews": unchanged(5), "search": unchanged(6)})
        else:
            same(kind, got, STEADY | {"lessons": 100 * level["noisy" if kind == "noisy" else "lessons"]})
    same("marks met", r["met"], [not poor] * 5)
    same("passed", r["passed"], not poor)
    _marks(same, r, lessons, noisy, test)
    if not poor:
        # Ahead of the search by 25 notices in each company, but a tie with noisy feedback: 16 of 20, just enough.
        same("won against all reviews", (r["marks"]["2"]["all reviews"]["won"], r["marks"]["2"]["all reviews"]["tied"]), (20, 0))
        same("won against the search", (r["marks"]["2"]["search"]["won"], r["marks"]["2"]["search"]["tied"]), (16, 4))
        # The gain falls from 400 to 300, which is three quarters, just enough.
        same("noise", r["marks"]["5"], {"gain with full": 400, "gain with noisy": 300, "met": True})
        same("lost by the change", r["marks"]["4"]["before on the others"], r["marks"]["4"]["after on the others"])
    same("learners", [(x["company"], x["kind"]) for x in r["learners"]], [(c, k) for c in cases.LOOK.companies for k in cases.KINDS])
    same("rounds with no lessons", [x for x in r["lessons"] if x["rounds with none"] or x["lessons"] != 1], [])
    same("equal passes", r["equal passes differ on"], 0)
    same("no answer", r["no answer"], 0)
    same("just once, in a lesson", r["once"]["in a lesson"], 0)
    same("just once, set aside", r["once"]["set aside"], r["once"]["said"])
    same("answers", sum(c["answers"] for c in r["cost"].values()), ANSWERS)
    same("distiller runs", r["cost"]["lessons"]["distiller runs"], DISTILLED)
    same("spent", r["spent"], round(SPENT, 4))
    return wrong


def _marks(same, r: dict, lessons: int, noisy: int, test: list[dict]) -> None:
    """The numbers under the marks, the learners and the rules, counted from the first digits alone."""
    companies = {c: cases.company(c) for c in cases.LOOK.companies}

    def count(digits: int, keep) -> int:
        return sum(i % 10 < digits and keep(n) for i, n in enumerate(test))

    everything = lambda n: True  # noqa: E731
    fixed = {"nothing": 3, "all reviews": 5, "search": 6}  # these never follow the change
    for x in r["learners"]:
        about, new = companies[x["company"]], x["kind"] == "changing"
        kept = (lambda n, about=about: not about.touched(n)) if new else everything
        want = {way: count(d, kept) for way, d in fixed.items()} | {"rules": 225, "lessons": 25 * (noisy if x["kind"] == "noisy" else lessons)}
        same(f"{x['company']}, {x['kind']}", {k: x[k] for k in want}, want)

    # 1. The gain, the gap and the companies ahead.
    for kind, got in r["marks"]["1"].items():
        nothing = sum(count(3, (lambda n, c=c: not c.touched(n)) if kind == "changing" else everything) for c in companies.values())
        gain = 100 * (noisy if kind == "noisy" else lessons) - nothing
        ahead = sum(x["lessons"] > x["nothing"] for x in r["learners"] if x["kind"] == kind)
        same(f"gap, {kind}", (got["gain"], got["gap"], got["companies ahead"]), (gain, 900 - nothing, ahead))

    # 3. Each rule on its own, and those that go against the habit.
    habit = {"rules against the habit": 0, "lessons": 0, "rules": 0, "nothing": 0}
    want = []
    for c, about in companies.items():
        for i in range(len(about.rules)):
            mine = lambda n, about=about, i=i: about.rule(n) == i  # noqa: E731
            size, nothing, rules = count(10, mine), count(3, mine), count(9, mine)
            by_lessons = 3 * count(lessons, mine) + count(noisy, mine)  # four kinds with no change, one of them noisy
            against = size > 0 and 3 * nothing < size
            want.append((c, i + 1, size, nothing, nothing, count(5, mine), count(6, mine), round(by_lessons / 4, 1), rules, against))
            if against:
                for name, more in zip(habit, (1, by_lessons, 4 * rules, 4 * nothing)):
                    habit[name] += more
    names = ("company", "rule", "notices", "nothing 1", "nothing 2", "all reviews", "search", "lessons", "rules", "against the habit")
    for got, known in zip(r["rules"], want, strict=True):
        same(f"rule {known[1]} of {known[0]}", tuple(got[n] for n in names), known)
    same("the habit", {k: r["marks"]["3"][k] for k in habit}, habit)

    # 4. The notices of the changed rule, and the others.
    def both(digits: int, touched: bool) -> int:
        return sum(count(digits, lambda n, c=c: c.touched(n) == touched) for c in companies.values())

    change = {"changed notices": both(10, True), "lessons on them": both(lessons, True), "rules on them": both(9, True),
              "other notices": both(10, False), "before on the others": both(lessons, False), "after on the others": both(lessons, False)}
    same("the change", {k: r["marks"]["4"][k] for k in change}, change)
