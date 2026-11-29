"""The question set of the owner for the choice workflow: read it and check it."""

import json

# The fields of an entry that hold the recommendation, the reason or a prediction of the agent.
AGENT_FIELDS = ("recommended", "recommendation", "reason", "predicted_answer", "predicted_outcome", "prediction")

MIN_OPTIONS = 2
MAX_OPTIONS = 4


def read_questions(path):
    """Return the entries of the question set at path; raise ValueError on a set it cannot use.

    The error names the entry and what is wrong: a second entry with the same id, fewer than
    two or more than four options, a letter that is not one of the options, or a field of the agent.
    """
    with open(path, encoding="utf-8") as f:
        entries = json.load(f)
    if not isinstance(entries, list):
        raise ValueError(f"{path}: the question set is not a JSON list")
    seen = set()
    for n, e in enumerate(entries):
        if not isinstance(e, dict) or not isinstance(e.get("id"), str):
            raise ValueError(f"{path}: entry {n} is not an object with an id")
        name = e["id"]
        if name in seen:
            raise ValueError(f"{name}: a second entry has the same id")
        seen.add(name)
        for field in AGENT_FIELDS:
            if field in e:
                raise ValueError(f"{name}: holds {field}, a field of the agent")
        options = e.get("options")
        if not isinstance(options, dict):
            raise ValueError(f"{name}: options is not an object of letters")
        if not MIN_OPTIONS <= len(options) <= MAX_OPTIONS:
            raise ValueError(f"{name}: offers {len(options)} options, not {MIN_OPTIONS} to {MAX_OPTIONS}")
        letter = e.get("letter")
        if letter not in options:
            raise ValueError(f"{name}: the letter {letter} is not one of its options")
    return entries
