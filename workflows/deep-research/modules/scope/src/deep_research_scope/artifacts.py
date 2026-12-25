"""The artifact that the step scope returns, with its why.

The why says why the step wrote this revision. The code of the step writes it:
no model is asked for it.

This file imports only plan_text, which needs no Dagger, so its tests run
without Dagger.
"""

from __future__ import annotations

try:
    from .plan_text import render_plan
except ImportError:  # the tests load this file on its own, outside the package
    from plan_text import render_plan


def plan_question(question: str, output: dict) -> dict:
    """Return the title and the text of the question that the gate plan asks."""
    angles = len(output["angles"])
    return {
        "title": "Is this research plan right?",
        "text": f"The plan has {angles} {'angle' if angles == 1 else 'angles'}, and plan.md shows them. "
        '"approve" starts the research, which costs money. '
        '"revise" has the model write another plan, with your comment. A run writes at most three plans. '
        f"The question: {' '.join(question.split())}",
    }


def plan_artifacts(output: dict, answer: dict | None) -> list[dict]:
    """Return the artifacts of `scope`: plan.md for its output, with a why.

    answer is the bundle's gate answer, {"step", "answer", "comment"}, or None.
    """
    if answer and answer.get("answer") == "revise":
        comment = (answer.get("comment") or "").strip()
        why = f"The plan, revised after the answer revise at the gate {answer.get('step') or 'plan'}"
        why += f", with the comment: {comment}" if comment else ", with no comment."
    else:
        why = "The first plan for the question."
    # The plan as a text for a person, rendered here and not by the model, so
    # that a page can show it at the gate plan.
    return [{"name": "plan.md", "media_type": "text/markdown", "content": render_plan(output), "why": why}]
