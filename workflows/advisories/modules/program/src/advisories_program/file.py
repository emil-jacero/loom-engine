"""The step file: it writes the score into the artifact of its advisory, and asks a person when it has to.

A critical score, and one with a doubt of the model, waits for a person: the
step ends as ask, with the words of the question, and the gate check follows.
Its score is written all the same, so the list shows it beside its question.
As every revision, it counts for other runs only when its run is delivered,
which is after the answer approve.

The score is the artifact score.json, of the kind advisory-score, written
through the memory score. So each score of one advisory is the next revision
of one project artifact.
"""

from __future__ import annotations

import json
import re

# The tests import this file on its own, with no package around it.
if __package__:
    from .envelope import envelope, plain
else:
    from envelope import envelope, plain

ROUNDS = 6  # the most scores of one run, which is the max_visits of the step score
LONGEST = 200  # the most characters of the advisory's own summary in a question


def content(match: dict, score: dict) -> dict:
    """Return the content of score.json. A list shows the first five; the rest is for who opens it."""
    return {
        "severity": score["severity"],
        "package": match["package"],
        "advisory": match["advisory"],
        "affects": match["affects"],
        "why": plain(score["why"]),
        "doubt": plain(score["doubt"]),
        "project": match["project"],
        "url": f"https://github.com/advisories/{match['ghsa']}",
        "found": match["hits"],
    }


def runs(match: dict) -> str:
    """Name each service with the version that it runs, whether that is known to be affected, and the version that fixes it."""
    words = []
    for hit in match["hits"]:
        version = plain(hit["version"]) or "in a version that nobody wrote down"
        if hit["version"] and not hit["certain"]:
            version += ", and nobody knows whether this version is affected"
        fixed = f"fixed in {plain(hit['fixed'])}" if hit["fixed"] else "no fixed version yet"
        words.append(f"{hit['service']} with {hit['package']} {version} ({fixed})")
    return "; ".join(dict.fromkeys(words))


def question(match: dict, score: dict, summary: object, last: bool) -> dict:
    """Return the title and the text of the question, which a person can answer without opening anything else."""
    severity, doubt = score["severity"], plain(score["doubt"])
    title = f'{match["package"]}: is "{severity}" right?'
    if doubt:
        title += " The model is not sure."
    text = [
        f"{match['advisory']} scores {severity} for {match['project']}: {plain(score['why'])}",
        f"{'Affected' if all(h['certain'] for h in match['hits']) else 'May be affected'}: {runs(match)}.",
    ]
    if doubt:
        text.append(f"What the model does not know: {doubt}")
    # A quotation mark of the publisher would end the quote, and the rest would read as the words of Loom.
    if said := re.sub('["\u201c-\u201f\u00ab\u00bb\uff02]', "'", plain(summary, LONGEST)):
        text.append(f'The publisher says: "{said}".')
    again = "ends the run, because it has scored the advisory as often as it may." if last else "has it scored again, with what you write in the comment."
    text.append(f'"approve" lets the score stand. "send back" {again}')
    return {"title": title, "text": " ".join(text)}


def file(bundle: dict) -> str:
    """Return the envelope of the step file."""
    match, given = bundle["outputs"]["match"]["match"], bundle["outputs"]["score"]
    score = given["score"]
    says = f"{match['advisory']} is {score['severity']} for {match['project']}: {match['package']} in {match['affects']}."
    written = {
        "name": "score.json",
        "media_type": "application/json",
        "content": json.dumps(content(match, score), indent=2, ensure_ascii=False),
        "memory": "score",
        "why": says,
    }
    if score["severity"] != "critical" and not score["doubt"].strip():
        return envelope("done", {"says": says}, [written])
    # Each score after the first one follows a comment of a person.
    last = len(given["said"]) + 1 >= ROUNDS
    asks = question(match, score, json.loads(bundle["input"]["question"]).get("summary"), last)
    words = {"name": "question.txt", "media_type": "text/plain", "content": f"{asks['title']}\n\n{asks['text']}\n", "why": "The question that a person answers about the score."}
    return envelope("ask", {"asks": asks, "says": says}, [written, words])
