"""How often the marks of the lesson test would be met, if the truth were known. It calls no model.

A learner is one company with one kind of feedback. The lead of the lessons over another way has
a true size, a part that the kinds of one company share, a part of the learner alone, and the
luck of the draw of the test notices. The two spreads are assumptions, and look 1 will show them.

    python3 eval/lessons/power.py
"""

import random
from math import comb, sqrt

COMPANIES, KINDS, CASES, NEEDED = 4, 5, 250, 16
SHARED, OWN = 3.0, 5.0  # points, assumed
DIFFER = 0.25  # share of the notices on which two ways differ, assumed


def leads(rng, lead):
    luck = 100 * sqrt(DIFFER / CASES)
    for _ in range(COMPANIES):
        shared = rng.gauss(0, SHARED)
        yield [lead + shared + rng.gauss(0, OWN) + rng.gauss(0, luck) for _ in range(KINDS)]


def met(rng, lead, tries=20000):
    return sum(sum(x > 0 for row in leads(rng, lead) for x in row) >= NEEDED for _ in range(tries)) / tries


if __name__ == "__main__":
    n = COMPANIES * KINDS
    chance = sum(comb(n, k) for k in range(NEEDED, n + 1)) / 2**n
    print(f"{NEEDED} of {n} by the toss of a coin: {100 * chance:.1f} times in 100")
    rng = random.Random(1)
    for lead in (0, 2, 4, 5, 6, 8, 10):
        print(f"true lead {lead:2} points: the mark is met in {100 * met(rng, lead):.0f} of 100 tests")
