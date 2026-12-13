"""The prompts of the role decide: the system prompt, which asks for one call of the tool answer, and the prompt with the question of the run, its lettered options and the lessons of the slot recall."""

from __future__ import annotations

import json

from loom_role.lessons import lessons_section

# The letters under which a question offers its options, in their order.
LETTERS = ["a", "b", "c", "d"]

# The tool through which the model gives its answer: the function answer of the module (design V1).
TOOL = "answer"

SYSTEM = f"""\
You answer one design question of a software project. The question comes with two to four options, each under a letter. Pick the option that the owner of the project would choose.

Give your answer with one call of the tool {TOOL}, and write no other reply:
- choice: the letter of the option you pick. It is one of the letters that the question offers.
- reason: why this option, in one to three sentences. It is not empty."""


def question(bundle: dict) -> dict:
    """Return the question object of the run as {"question": text, "options": {letter: text}}; raise ValueError on a question it cannot read.

    The question of the run is the text of one JSON object. It holds
    question, a text that is not empty, and options, an object of two to
    four texts under the letters a, b, c and d, with no letter left out
    before the last one. The options come back in the order of the letters.
    Other fields of the object are not read. The role does not read
    input.prompt.
    """
    raw = (bundle.get("input") or {}).get("question")
    if not isinstance(raw, str):
        raise ValueError("the question is not a JSON object: the question of the run is not a text")
    try:
        value = json.loads(raw)
    except json.JSONDecodeError:
        value = None
    if not isinstance(value, dict):
        raise ValueError('the question is not a JSON object: it holds no {"question": ..., "options": ...}')
    text = value.get("question")
    if not isinstance(text, str) or not text.strip():
        raise ValueError("the field question is not a text that is not empty")
    options = value.get("options")
    if not isinstance(options, dict):
        raise ValueError("the field options is not a JSON object of lettered options")
    if not 2 <= len(options) <= len(LETTERS):
        raise ValueError(f"a question has two to four options, and this one has {len(options)}")
    unknown = sorted(key for key in options if key not in LETTERS)
    if unknown:
        raise ValueError(f"an option is under a key that is not one of the letters a, b, c and d: {', '.join(unknown)}")
    letters = LETTERS[: len(options)]
    missing = [letter for letter in letters if letter not in options]
    if missing:
        raise ValueError(f"a letter is left out of the options: {', '.join(missing)}")
    for letter in letters:
        option = options[letter]
        if not isinstance(option, str) or not option.strip():
            raise ValueError(f"the option {letter} is not a text that is not empty")
    return {"question": text.strip(), "options": {letter: options[letter].strip() for letter in letters}}


def decide(bundle: dict) -> str:
    """Return the prompt of decide: the question, its lettered options and the lessons; raise ValueError on a question or a slot content it cannot read."""
    q = question(bundle)
    options = "\n".join(f"{letter}) {text}" for letter, text in q["options"].items())
    return f"<question>\n{q['question']}\n</question>\n\n<options>\n{options}\n</options>" + lessons_section(bundle)
