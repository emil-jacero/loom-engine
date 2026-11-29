"""The prompts of the role decide: the system prompt, which asks for one call of the tool answer, and the prompt with the question of the run, its lettered options and the lessons of the slot recall."""

from __future__ import annotations

import json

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


def lessons(bundle: dict) -> list[str]:
    """Return the lesson texts of the slot recall, in the order of its list; raise ValueError on content it cannot read.

    Copied from modules/research/src/research/prompts.py (design E9 of the
    change add-choice-workflow); keep the two copies the same.

    The content is a JSON object with a list lessons of objects. Only the
    field text of a lesson is read, and a lesson with no text gives none.
    An empty slot, or a slot whose project artifact has no revision yet,
    gives no lesson.
    """
    content = ((bundle.get("slots") or {}).get("recall") or {}).get("content")
    if content is None:
        return []
    if not isinstance(content, str):
        raise ValueError("slot recall: the content is not a text")
    try:
        value = json.loads(content)
    except json.JSONDecodeError as e:
        raise ValueError(f"slot recall: the content is not JSON: {e}") from None
    if not isinstance(value, dict):
        raise ValueError("slot recall: the content is not a JSON object")
    if not isinstance(value.get("lessons"), list):
        raise ValueError("slot recall: the content has no list lessons")
    texts = []
    for n, lesson in enumerate(value["lessons"], 1):
        if not isinstance(lesson, dict):
            raise ValueError(f"slot recall: lesson {n} is not a JSON object")
        text = lesson.get("text")
        if text is None:
            continue
        if not isinstance(text, str):
            raise ValueError(f"slot recall: the field text of lesson {n} is not a string")
        if text.strip():
            texts.append(text.strip())
    return texts


def lessons_section(bundle: dict) -> str:
    """Return the section of a role's prompt that holds the lesson texts, or an empty text when there is none.

    Copied from modules/research/src/research/prompts.py (design E9).
    """
    texts = lessons(bundle)
    if not texts:
        return ""
    lines = "\n".join(f"- {text}" for text in texts)
    return (
        "\n\n<lessons>\nThese are lessons from feedback on earlier runs. "
        "Check that a lesson fits this task before you use it.\n\n"
        f"{lines}\n</lessons>"
    )


def decide(bundle: dict) -> str:
    """Return the prompt of decide: the question, its lettered options and the lessons; raise ValueError on a question or a slot content it cannot read."""
    q = question(bundle)
    options = "\n".join(f"{letter}) {text}" for letter, text in q["options"].items())
    return f"<question>\n{q['question']}\n</question>\n\n<options>\n{options}\n</options>" + lessons_section(bundle)
