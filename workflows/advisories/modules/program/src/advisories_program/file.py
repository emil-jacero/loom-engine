"""The step file: it writes the score into the artifact of its advisory, or asks a person first.

A critical score, and one with a doubt of the model, waits for a person: the
step ends as ask, with the words of the question, and the gate check follows.
After the answer approve the step runs again and writes the score. Every
other score is written at once. So a score is in the list of scores only when
it is settled.

The score is the artifact score.json, of the kind advisory-score, written
through the memory score. So each score of one advisory is the next revision
of one project artifact.
"""

from __future__ import annotations

import json

# The tests import this file on its own, with no package around it.
if __package__:
    from .envelope import envelope, plain
else:
    from envelope import envelope, plain

APPROVE = "approve"  # the answer of the gate check that lets a score through
LONGEST = 200  # the most characters of the advisory's own summary in a question


def content(match: dict, score: dict, approved: bool) -> dict:
    """Return the content of score.json. A list shows the first five; the rest is for who opens it."""
    return {
        "severity": score["severity"],
        "package": match["package"],
        "advisory": match["advisory"],
        "affects": match["affects"],
        "why": plain(score["why"]),
        "doubt": plain(score["doubt"]),
        "approved": approved,
        "project": match["project"],
        "url": f"https://github.com/advisories/{match['ghsa']}",
        "found": match["hits"],
    }


def runs(match: dict) -> str:
    """Name each service with the version that it runs, and the version that fixes it."""
    words = []
    for hit in match["hits"]:
        version = plain(hit["version"]) or "in a version that nobody wrote down"
        fixed = f"fixed in {plain(hit['fixed'])}" if hit["fixed"] else "no fixed version yet"
        words.append(f"{hit['service']} with {hit['package']} {version} ({fixed})")
    return "; ".join(dict.fromkeys(words))


def question(match: dict, score: dict, summary: object) -> dict:
    """Return the title and the text of the question, which a person can answer without opening anything else."""
    severity, doubt = score["severity"], plain(score["doubt"])
    title = f'{match["package"]}: is "{severity}" right?'
    if doubt:
        title += " The model is not sure."
    text = [
        f"{match['advisory']} scores {severity} for {match['project']}: {plain(score['why'])}",
        f"Affected: {runs(match)}.",
    ]
    if doubt:
        text.append(f"What the model does not know: {doubt}")
    if said := plain(summary, LONGEST):
        text.append(f'The publisher says: "{said}".')
    text.append(f'"{APPROVE}" puts the score into the list. "send back" has it scored again, with what you write in the comment.')
    return {"title": title, "text": " ".join(text)}


def file(bundle: dict) -> str:
    """Return the envelope of the step file."""
    match, score = bundle["outputs"]["match"]["match"], bundle["outputs"]["score"]["score"]
    # After send back comes a new score, so only approve leads straight back here.
    approved = ((bundle.get("answers") or {}).get("check") or {}).get("answer") == APPROVE
    says = f"{match['advisory']} is {score['severity']} for {match['project']}: {match['package']} in {match['affects']}."
    if not approved and (score["severity"] == "critical" or score["doubt"].strip()):
        asks = question(match, score, json.loads(bundle["input"]["question"]).get("summary"))
        return envelope(
            "ask",
            {"asks": asks, "says": says},
            [{"name": "question.txt", "media_type": "text/plain", "content": f"{asks['title']}\n\n{asks['text']}\n", "why": "The question that a person answers before the score counts."}],
        )
    why = says + (" A person approved it." if approved else "")
    return envelope(
        "done",
        {"says": says},
        [
            {
                "name": "score.json",
                "media_type": "application/json",
                "content": json.dumps(content(match, score, approved), indent=2, ensure_ascii=False),
                "memory": "score",
                "why": why,
            }
        ],
    )
