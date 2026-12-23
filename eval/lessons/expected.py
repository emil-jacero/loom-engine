"""The result of a run on the stand-in, worked out by hand before the first run (2026-12-23).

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
    if not poor:
        # Ahead of the search by 25 notices in each company, but a tie with noisy feedback: 16 of 20, just enough.
        same("won against all reviews", (r["marks"]["2"]["all reviews"]["won"], r["marks"]["2"]["all reviews"]["tied"]), (20, 0))
        same("won against the search", (r["marks"]["2"]["search"]["won"], r["marks"]["2"]["search"]["tied"]), (16, 4))
        # The gain falls from 400 to 300, which is three quarters, just enough.
        same("noise", r["marks"]["5"], {"gain with full": 400, "gain with noisy": 300, "met": True})
        same("lost by the change", r["marks"]["4"]["before on the others"], r["marks"]["4"]["after on the others"])
    same("equal passes", r["equal passes differ on"], 0)
    same("no answer", r["no answer"], 0)
    same("just once, in a lesson", r["once"]["in a lesson"], 0)
    same("just once, set aside", r["once"]["set aside"], r["once"]["said"])
    same("answers", sum(c["answers"] for c in r["cost"].values()), ANSWERS)
    same("distiller runs", r["cost"]["lessons"]["distiller runs"], DISTILLED)
    same("spent", r["spent"], round(SPENT, 4))
    return wrong
