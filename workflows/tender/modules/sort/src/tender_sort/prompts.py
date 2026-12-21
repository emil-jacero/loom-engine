"""The prompts of the step sort: the system prompt, which names the four bins and asks for one call of the tool answer, and the prompt with the notice of the run, its id, its title, its text and its fields, and the lessons of the memory recall.

The system prompt is A3 of the design of the change recall-policy-test. The
prompt of a run holds no bin and no word of the rule: the lessons are all
that the agent knows of it.
"""

from __future__ import annotations

import json
import math

from loom_role.lessons import lessons_section

# The tool through which the model gives its answer: the function answer of the module.
TOOL = "answer"

# The four bins: names of trees, with no order and no meaning for a notice
# (design A1 of the change recall-policy-test).
BINS = ["alder", "birch", "cedar", "maple"]

# The texts of the question object that the step reads, in the order of the prompt (design A4).
TEXTS = ["id", "title", "text"]

SYSTEM = f"""\
You sort one public procurement notice into one of four bins: {", ".join(BINS[:-1])} and {BINS[-1]}.
The names of the bins say nothing about the notices that go into them. A fixed rule decides the bin of each notice from its facts, and you are not told the rule.
The lessons in the prompt, when it holds any, are all that you know of the rule. They come from corrections of earlier notices. With no lessons, give the bin that you judge most likely.

Give your answer with one call of the tool {TOOL}, and write no other reply."""


def notice(bundle: dict) -> dict:
    """Return the notice of the run as {"id": text, "title": text, "text": text, "fields": {name: value}}; raise ValueError on a question it cannot read.

    The question of the run is the text of one JSON object. It holds id,
    title and text, each a text that is not empty, and fields, an object
    whose values are each a text, a number or null. Other keys of the
    object, such as a bin, are not read. The step does not read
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
        raise ValueError('the question is not a JSON object: it holds no {"id": ..., "title": ..., "text": ..., "fields": {...}}')
    for name in TEXTS:
        text = value.get(name)
        if not isinstance(text, str) or not text.strip():
            raise ValueError(f"the field {name} of the notice is not a text that is not empty")
    fields = value.get("fields")
    if not isinstance(fields, dict):
        raise ValueError("the field fields of the notice is not a JSON object")
    for name, field in fields.items():
        if not readable(field):
            raise ValueError(f"the field {name} in fields of the notice holds {kind(field)}, and it must hold a text, a number or null")
    return {**{name: value[name].strip() for name in TEXTS}, "fields": fields}


def readable(value: object) -> bool:
    """Tell whether a value of fields is a text, a finite number or null. JSON true and false are no numbers."""
    if value is None or isinstance(value, str):
        return True
    if isinstance(value, bool):
        return False
    if isinstance(value, int):
        return True
    return isinstance(value, float) and math.isfinite(value)


def kind(value: object) -> str:
    """Name the JSON kind of a value of fields that the step cannot read."""
    if isinstance(value, list):
        return "a list"
    if isinstance(value, dict):
        return "an object"
    if isinstance(value, bool):
        return "true or false"
    return "a number that is not finite"


def shown(value: str | int | float | None) -> str:
    """Return the value of a field as the prompt shows it: a text as it is, a number as JSON writes it, and null as the word none."""
    if value is None:
        return "none"
    if isinstance(value, str):
        return value
    return json.dumps(value)


def sort(bundle: dict) -> str:
    """Return the prompt of sort: the id, the title, the text and the fields of the notice, and the lessons; raise ValueError on a question or a memory content it cannot read.

    The fields stand one to a line, in the order of the object. A run with
    no bound memory recall gets no part for lessons, so its prompt ends with
    the notice.
    """
    n = notice(bundle)
    prompt = f"<notice>{n['id']}</notice>\n\n<title>\n{n['title']}\n</title>\n\n<text>\n{n['text']}\n</text>"
    if n["fields"]:
        lines = "\n".join(f"- {name}: {shown(value)}" for name, value in n["fields"].items())
        prompt += f"\n\n<fields>\n{lines}\n</fields>"
    return prompt + lessons_section(bundle)
