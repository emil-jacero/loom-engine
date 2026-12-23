"""How often mark 2 of the lesson test would be met, if the truth were known. It calls no model.

A learner is one company with one kind of feedback. The lead of the lessons over another way has
a true size, a part that the kinds of one company share, a part of the learner alone, and the
luck of the draw of the test notices. The mark needs both simple ways to be beaten, and the two
comparisons share the lessons, so half of each spread is common to both. All three are
assumptions, and look 1 will show them.

    python3 eval/lessons/power.py
"""

import random
from math import comb, sqrt

COMPANIES, KINDS, CASES, NEEDED = 4, 5, 250, 16
SHARED, OWN = 3.0, 5.0  # points, assumed
DIFFER = 0.25  # share of the notices on which two ways differ, assumed
COMMON = 0.5  # share of a spread that comes from the lessons and not from the other way, assumed


def won(rng, lead) -> tuple[int, int]:
    """How many learners the lessons win against each of the two simple ways, in one test."""
    luck = 100 * sqrt(DIFFER / CASES)

    def two(spread):
        both = rng.gauss(0, spread * sqrt(COMMON))
        return [both + rng.gauss(0, spread * sqrt(1 - COMMON)) for _ in range(2)]

    wins = [0, 0]
    for _ in range(COMPANIES):
        shared = two(SHARED)
        for _ in range(KINDS):
            own, chance = two(OWN), two(luck)
            for i in range(2):
                wins[i] += lead + shared[i] + own[i] + chance[i] > 0
    return wins[0], wins[1]


def met(rng, lead, tries=20000) -> tuple[float, float]:
    """The share of tests that beat one simple way, and the share that beat both."""
    tests = [won(rng, lead) for _ in range(tries)]
    return sum(a >= NEEDED for a, _ in tests) / tries, sum(min(t) >= NEEDED for t in tests) / tries


if __name__ == "__main__":
    n = COMPANIES * KINDS
    chance = sum(comb(n, k) for k in range(NEEDED, n + 1)) / 2**n
    print(f"{NEEDED} of {n} by the toss of a coin: {100 * chance:.1f} times in 100")
    rng = random.Random(1)
    for lead in (0, 2, 4, 5, 6, 8, 10):
        one, both = met(rng, lead)
        print(f"true lead {lead:2} points over both: one simple way is beaten in {100 * one:.0f} of 100 tests, and both, as the mark needs, in {100 * both:.0f}")
