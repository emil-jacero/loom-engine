"""The reader of the lesson texts of the memory recall, and the part of a prompt that holds them.

Every role that learns from feedback reads its lessons here. Only the list
lessons and the field text of each lesson are read, so the other fields of a
lesson and the lists beside the lessons never reach a prompt.
"""

from __future__ import annotations

import json


def lessons(bundle: dict) -> list[str]:
    """Return the lesson texts of the memory recall, in the order of its list; raise ValueError on content it cannot read.

    The content is a JSON object with a list lessons of objects. Only the
    field text of a lesson is read, and a lesson with no text gives none.
    A bundle with no memory recall in its field memory gives no lesson. So
    does a memory whose project artifact has no revision yet: the kernel
    writes its content as an empty text.
    """
    content = ((bundle.get("memory") or {}).get("recall") or {}).get("content")
    if content is None or content == "":
        return []
    if not isinstance(content, str):
        raise ValueError("memory recall: the content is not a text")
    try:
        value = json.loads(content)
    except json.JSONDecodeError as e:
        raise ValueError(f"memory recall: the content is not JSON: {e}") from None
    if not isinstance(value, dict):
        raise ValueError("memory recall: the content is not a JSON object")
    if not isinstance(value.get("lessons"), list):
        raise ValueError("memory recall: the content has no list lessons")
    texts = []
    for n, lesson in enumerate(value["lessons"], 1):
        if not isinstance(lesson, dict):
            raise ValueError(f"memory recall: lesson {n} is not a JSON object")
        text = lesson.get("text")
        if text is None:
            continue
        if not isinstance(text, str):
            raise ValueError(f"memory recall: the field text of lesson {n} is not a string")
        if text.strip():
            texts.append(text.strip())
    return texts


def lessons_section(bundle: dict) -> str:
    """Return the part of a role's prompt that holds the lesson texts, or an empty text when there is none."""
    texts = lessons(bundle)
    if not texts:
        return ""
    lines = "\n".join(f"- {text}" for text in texts)
    return (
        "\n\n<lessons>\nThese are lessons from feedback on earlier runs. "
        "Check that a lesson fits this task before you use it.\n\n"
        f"{lines}\n</lessons>"
    )
