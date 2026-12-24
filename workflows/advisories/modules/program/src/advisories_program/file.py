"""The step file: it writes the score into the artifact of its advisory.

The score is the artifact score.json, of the kind advisory-score, written
through the memory score. So each score of one advisory is the next revision
of one project artifact.
"""

from __future__ import annotations

import json

# The tests import this file on its own, with no package around it.
if __package__:
    from .envelope import envelope
else:
    from envelope import envelope


def content(match: dict, score: dict) -> dict:
    """Return the content of score.json. A list shows the first five; the rest is for who opens it."""
    return {
        "severity": score["severity"],
        "package": match["package"],
        "advisory": match["advisory"],
        "affects": match["affects"],
        "why": score["why"],
        "doubt": score["doubt"],
        "project": match["project"],
        "url": f"https://github.com/advisories/{match['ghsa']}",
        "found": match["hits"],
    }


def file(bundle: dict) -> str:
    """Return the envelope of the step file."""
    match, score = bundle["outputs"]["match"]["match"], bundle["outputs"]["score"]["score"]
    says = f"{match['advisory']} is {score['severity']} for {match['project']}: {match['package']} in {match['affects']}."
    return envelope(
        "done",
        {"says": says},
        [
            {
                "name": "score.json",
                "media_type": "application/json",
                "content": json.dumps(content(match, score), indent=2, ensure_ascii=False),
                "memory": "score",
                "why": says,
            }
        ],
    )
