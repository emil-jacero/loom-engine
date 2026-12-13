"""The text of the artifact plan.md, rendered from the plan's angles.

This file imports nothing from the package, so its tests run without Dagger.
"""

from __future__ import annotations


def render_plan(plan: dict) -> str:
    """Return plan.md for the output of `scope`: {"angles": [{"question", "why"}]}.

    Each angle is a heading with its question, and its reason follows as a
    paragraph, so that a person can mark a passage of either on a page. A
    heading holds one line, so the question's line breaks become spaces.
    """
    lines = ["# The plan", "", "The research takes these angles, one researcher for each.", ""]
    for n, angle in enumerate(plan["angles"], 1):
        question = " ".join(angle["question"].split())
        lines += [f"## {n}. {question}", "", f"Why: {angle['why']}", ""]
    return "\n".join(lines)
