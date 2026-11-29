"""The review text of a draft of the lessons (assumption A18 of the change add-recall).

This file imports nothing of Dagger, so its tests run without an engine.
"""

from __future__ import annotations


def review_text(
    workflow: str,
    artifact: str,
    revision: int | None,
    earlier: dict,
    reply: dict,
    next_revision: str,
    counts: dict,
    frozen: dict,
) -> str:
    """Return the Markdown text of review.md for one draft.

    workflow is the workflow to learn from, artifact the name of the project
    artifact that the run bound to the slot recall, and revision the number
    of the revision that the draft starts from (None for a name with no
    revision). earlier is the dict that earlier.earlier_lessons returns,
    reply the checked reply whose new lessons each hold their id, and
    next_revision the JSON text that revision.next_revision returns. counts
    maps the id of each earlier lesson to its earlier.Count, taken with the
    links of the draft. frozen is the frozen file.
    """
    raise NotImplementedError("review_text is not built yet")
