#!/usr/bin/env python3
"""Throwaway check for the explore of recall-experiment: the table of the pass mark, and how often a real gain meets it.

    python3 simulate.py

It calls no model. Every rate below is assumed, and nothing is measured.
"""

import random
from math import comb

ALPHA = 11 / 1024  # the chance of the MVP's 9 wins of 10


def tail(n, w):
    """Return the chance of w or more wins of n differing questions, when both passes are equal."""
    return sum(comb(n, k) for k in range(w, n + 1)) / 2**n


def need(n):
    """Return the wins that n differing questions need, or None when no count meets the mark."""
    for w in range(n + 1):
        if tail(n, w) <= ALPHA:
            return w
    return None


def sim(questions, right, coin, fix, brk, runs, trials=4000, seed=1):
    """Return (share of trials that meet the mark, mean number of differing questions).

    right and coin are the shares of questions that the model gets right, or flips on like a coin,
    with no recall. The rest is wrong. A right or wrong question still flips in 5 of 100 runs.
    fix is the share of the wrong questions that recall turns right, and brk the share of the
    right ones that it turns wrong. runs is 1, or 3 with the letter of at least two runs.
    """
    rnd = random.Random(seed)
    passes = diffs = 0

    def vote(p):
        if runs == 1:
            return rnd.random() < p
        return sum(rnd.random() < p for _ in range(runs)) * 2 > runs

    for _ in range(trials):
        wins = losses = 0
        for _ in range(questions):
            u = rnd.random()
            if u < right:
                p0, p1 = 0.95, (0.05 if rnd.random() < brk else 0.95)
            elif u < right + coin:
                p0 = p1 = 0.5
            else:
                p0, p1 = 0.05, (0.95 if rnd.random() < fix else 0.05)
            a, b = vote(p0), vote(p1)
            if b and not a:
                wins += 1
            elif a and not b:
                losses += 1
        n = wins + losses
        diffs += n
        k = need(n) if n else None
        if k is not None and wins >= k:
            passes += 1
    return passes / trials, diffs / trials


if __name__ == "__main__":
    print("differing questions: wins needed (chance)")
    print("  " + "  ".join(f"{n}:{need(n)}" + (f"({tail(n, need(n)):.4f})" if need(n) is not None else "") for n in range(5, 31)))
    print("\nshare that meets the mark (mean differing questions); 10% coin flips, recall breaks 3% of the right ones")
    for right in (0.50, 0.65):
        for fix in (0.0, 0.3, 0.5, 0.7):
            row = []
            for questions in (40, 60, 100):
                for runs in (1, 3):
                    p, d = sim(questions, right, 0.10, fix, 0.03, runs)
                    row.append(f"N={questions} x{runs}: {p:4.0%} ({d:4.1f})")
            print(f"  right {right:.0%}, recall fixes {fix:.0%} of the wrong: " + " | ".join(row))
