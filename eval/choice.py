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


def order(entry):
    """Return the order in which a run sees the options of entry, as {run letter: entry letter}."""
    raise NotImplementedError("not implemented")


def question_object(entry):
    """Return the question of the run for entry: {"question": text, "options": {run letter: text}}."""
    raise NotImplementedError("not implemented")


def start_args(entry, slot=None):
    """Return the arguments of loom for the start of a run for entry, with --slot recall=<slot> when slot is set."""
    raise NotImplementedError("not implemented")


def translate(seen, letter):
    """Return the letter of the entry for the letter that a run gave, by the order seen that the run saw."""
    raise NotImplementedError("not implemented")


def select(entries, only):
    """Return the entries whose id is named in only; raise ValueError that names an id the set does not hold."""
    raise NotImplementedError("not implemented")


def score(results, entries):
    """Return the score text of a pass for its results."""
    raise NotImplementedError("not implemented")
