"""The next revision of the recall artifact, and the id of each new lesson.

Code builds the next revision from the earlier lessons and the checked reply
(assumptions A6 and A11 of the change add-recall), and gives each new lesson
an id that no revision and no earlier draft used (A12).

This file imports nothing of Dagger, so its tests run without an engine.
"""

from __future__ import annotations

import json
import re
from collections.abc import Callable

LESSON_FIELDS = ("observed", "why", "scope", "records", "text", "expects")  # the fields of a new lesson after its id, in the order of A6
CHANGE_FIELDS = ("observed", "why", "scope", "text", "expects")  # the fields that a change can give anew
ID = re.compile(r"lesson-([0-9]+)")  # the form of an id that code gives
ID_IN_TEXT = re.compile(r'"id"\s*:\s*"lesson-([0-9]+)"')  # an id in the text of a revision that is not JSON


def new_ids(
    new_lessons: list[dict],
    frozen: dict,
    artifact: str,
    read_file: Callable[[str], str],
    used: int = 0,
) -> list[str]:
    """Return the id of each new lesson of the reply, in the order of the reply.

    frozen is the frozen file, artifact the name of the project artifact
    that the run bound to the memory recall, read_file a function that reads
    one file of the snapshot folder by its path, and used the highest number
    that the earlier draft of the same run used (0 in a first draft).

    A new lesson that names an id keeps it: the check lets through only an
    id that the earlier draft gave. Every other new lesson gets lesson-<n>,
    counted on from the highest number in every revision of the artifact
    that the frozen file lists, in the earlier draft, and in the ids that
    the reply keeps. A revision that is a pointer has no file and is skipped.
    Any other revision file that cannot be read raises OSError, so that no
    number is given twice.
    """
    highest_number = highest(frozen, artifact, read_file, used)
    for lesson in new_lessons:
        highest_number = max(highest_number, number(lesson.get("id")))

    ids = []
    for lesson in new_lessons:
        lesson_id = lesson.get("id")
        if isinstance(lesson_id, str) and lesson_id:
            ids.append(lesson_id)
        else:
            highest_number += 1
            ids.append(f"lesson-{highest_number}")
    return ids


def highest(frozen: dict, artifact: str, read_file: Callable[[str], str], used: int = 0) -> int:
    """Return the highest number of an id lesson-<n> in use, 0 when none is.

    It looks in every revision of the artifact that the frozen file lists,
    and takes used, the highest number that the earlier draft of the same
    run used, as a floor. It skips an entry with a storage_kind, which the
    frozen file names for a pointer only, and the folder holds no file for
    it. Any other revision file that cannot be read raises OSError, so that
    no number is given twice.
    """
    top = used
    for entry in (frozen.get("revisions") or {}).get(artifact) or []:
        if not isinstance(entry, dict) or entry.get("storage_kind"):
            continue
        digest = entry.get("digest")
        if isinstance(digest, str) and digest:
            top = max(top, _highest(read_file(f"artifacts/{digest}")))
    return top


def next_revision(earlier: dict, reply: dict, ids: list[str]) -> str:
    """Return the JSON text of the next revision of the recall artifact.

    earlier is the dict that earlier.earlier_lessons returns, reply the
    checked reply, and ids the id of each new lesson of the reply, in its
    order, as new_ids returns them.

    A kept lesson is carried over as it was read. A changed lesson keeps its
    id, its place, its records and its other fields, and takes the changed
    texts. A dropped lesson leaves the list, and its records and the records
    linked to it move to set_aside with the reason of the drop, unless a
    lesson or a link of the next revision still names them. The new lessons
    follow, with the seven fields of A6 and nothing else. The earlier links
    and entries of set_aside come first, then those of the reply. A link to
    a lesson that the next revision does not hold is left out, and a record
    that a new lesson or a new link names leaves set_aside. A field of the
    earlier revision that code does not know stands after the three lists,
    with its value.
    """
    decisions = {entry["lesson"]: entry for entry in reply.get("decisions") or []}
    new_lessons = reply.get("new_lessons") or []
    reply_links = [{"record": link["record"], "lesson": link["lesson"]} for link in reply.get("links") or []]
    reply_set_aside = [{"record": entry["record"], "reason": entry["reason"]} for entry in reply.get("set_aside") or []]

    lessons: list[dict] = []
    dropped: list[tuple[dict, str]] = []  # each dropped lesson with the reason of its drop
    for lesson in earlier["lessons"]:
        decision = decisions.get(lesson["id"], {"decision": "keep"})
        if decision["decision"] == "drop":
            dropped.append((lesson, decision["reason"]))
        elif decision["decision"] == "change":
            changed = dict(lesson)
            for field in CHANGE_FIELDS:
                if field in decision:
                    changed[field] = decision[field]
            lessons.append(changed)
        else:
            lessons.append(lesson)
    for lesson_id, lesson in zip(ids, new_lessons, strict=True):
        lessons.append({"id": lesson_id, **{field: lesson[field] for field in LESSON_FIELDS}})

    held = {lesson["id"] for lesson in lessons}
    links = [link for link in earlier["links"] if link["lesson"] in held] + reply_links

    named = {record for lesson in lessons for record in lesson.get("records", [])}
    named.update(link["record"] for link in links)
    taken = {record for lesson in new_lessons for record in lesson["records"]}
    taken.update(link["record"] for link in reply_links)
    set_aside = [entry for entry in earlier["set_aside"] if entry["record"] not in taken] + reply_set_aside

    aside = {entry["record"] for entry in set_aside}
    for lesson, reason in dropped:
        records = list(lesson.get("records", []))
        records += [link["record"] for link in earlier["links"] if link["lesson"] == lesson["id"]]
        for record in records:
            if record not in named and record not in aside:
                set_aside.append({"record": record, "reason": reason, "lesson": lesson["id"]})
                aside.add(record)

    value = {"lessons": lessons, "links": links, "set_aside": set_aside}
    value.update((name, field) for name, field in earlier.items() if name not in value)
    return json.dumps(value, indent=2, ensure_ascii=False) + "\n"


def _highest(text: str) -> int:
    """Return the highest number of an id lesson-<n> in the text of one revision, 0 when it holds none.

    A revision that is not JSON in the form of A6, such as one that a person
    broke by hand, is searched as text, so that its ids still count.
    """
    try:
        value = json.loads(text)
    except json.JSONDecodeError:
        return max((int(n) for n in ID_IN_TEXT.findall(text)), default=0)
    lessons = value.get("lessons") if isinstance(value, dict) else None
    if not isinstance(lessons, list):
        return max((int(n) for n in ID_IN_TEXT.findall(text)), default=0)
    return max((number(lesson.get("id")) for lesson in lessons if isinstance(lesson, dict)), default=0)


def number(lesson_id: object) -> int:
    """Return n of an id lesson-<n>, or 0 for an id in another form or no id."""
    if isinstance(lesson_id, str):
        match = ID.fullmatch(lesson_id)
        if match:
            return int(match.group(1))
    return 0
