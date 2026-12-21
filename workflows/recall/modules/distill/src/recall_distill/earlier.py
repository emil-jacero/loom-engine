"""The earlier lessons of the memory recall, the new records of a frozen file, and the count of each lesson.

The earlier lessons are the revision that the run bound to the memory recall
(assumption A7 of the change add-recall). A new record is a comment or a
correction that the earlier lessons do not name (A8). The count of a lesson
is two numbers: the reviewed runs that had the lesson, and how many of them
have a linked record (A9). No model writes a count.

This file imports nothing of Dagger, so its tests run without an engine. The
step passes it the bundle, the frozen file and a function that reads one file
of the snapshot folder by its path.
"""

from __future__ import annotations

import json
from collections.abc import Callable
from typing import NamedTuple

NEW_KINDS = {"comment", "correction"}  # the kinds of a record that can be new
REVIEW_KINDS = {"comment", "correction", "accept", "rating"}  # the kinds that make a run reviewed
LISTS = ("lessons", "links", "set_aside")  # the fields of the recall artifact that code knows, in the order of A6


class Count(NamedTuple):
    """The count of one lesson: of the reviewed runs that had it, how many have a linked record."""

    linked: int
    reviewed: int


def earlier_lessons(bundle: dict) -> dict:
    """Return the earlier lessons of the memory recall as a dict with the lists lessons, links and set_aside; raise ValueError on content it cannot read.

    A memory with no content, or with an empty text, names a project artifact
    with no revision yet, and gives three empty lists. A missing list links
    or set_aside is an empty list, so a person can start the artifact by hand
    with lessons only. A field of the revision that code does not know
    follows the three lists, with its value, so that the next revision keeps
    it (assumption A6).
    """
    content = ((bundle.get("memory") or {}).get("recall") or {}).get("content")
    if content is None or content == "":
        return {"lessons": [], "links": [], "set_aside": []}
    if not isinstance(content, str):
        raise ValueError("memory recall: the content is not a text")
    return _read(content)


def new_records(frozen: dict, earlier: dict) -> list[str]:
    """Return the ids of the new records of the frozen file, in the order of the file.

    A record is new when it is a comment or a correction, on an artifact or
    on a gate, and no earlier lesson, no earlier link and no earlier entry of
    set_aside names it. A link to a lesson that the list lessons does not
    hold names nothing.
    """
    named = set().union(*_linked(earlier).values())
    named.update(entry["record"] for entry in earlier["set_aside"])
    return [
        record["id"]
        for record in frozen.get("feedback") or []
        if record.get("kind") in NEW_KINDS and record.get("id") not in named
    ]


def count(frozen: dict, earlier: dict, artifact: str, read_file: Callable[[str], str]) -> dict[str, Count]:
    """Return the count of each earlier lesson, by its id.

    A run is reviewed when the frozen file holds a comment, a correction, an
    accept or a rating of it. A run had a lesson when one of the memories
    that it bound, listed under the key memory of the frozen file, names the
    project artifact that the distiller run bound, and the revision that it
    bound holds the id of the lesson. Code reads that revision from the file
    artifacts/<digest> of the folder through read_file. A memory that holds
    no revision has an empty digest, and gives the run no lesson. A
    revision that cannot be read holds no lesson. A frozen file made before
    the rename of slot to memory lists the memories under the key slots, and
    a run with no key memory is read through slots (_bound_memory). A record
    is linked to a lesson by an entry of links or by the records of the
    lesson, and two linked records in one run count once.
    """
    feedback = frozen.get("feedback") or []
    reviewed = {record.get("run") for record in feedback if record.get("kind") in REVIEW_KINDS}
    run_of = {record.get("id"): record.get("run") for record in feedback}
    linked = _linked(earlier)

    revisions: dict[str, set[str]] = {}  # the lesson ids that each bound revision holds, by its digest

    def held(digest: str) -> set[str]:
        if digest not in revisions:
            revisions[digest] = _ids(read_file, digest)
        return revisions[digest]

    had: dict[str, set[str]] = {}  # the reviewed runs that had each lesson id
    for run in frozen.get("runs") or []:
        if run.get("id") not in reviewed:
            continue
        ids: set[str] = set()
        for memory in _bound_memory(run).values():
            digest = memory.get("digest") if isinstance(memory, dict) and memory.get("artifact") == artifact else None
            if isinstance(digest, str) and digest:
                ids |= held(digest)
        for lesson_id in ids:
            had.setdefault(lesson_id, set()).add(run["id"])

    result = {}
    for lesson in earlier["lessons"]:
        runs = had.get(lesson["id"], set())
        with_link = {run_of.get(record) for record in linked.get(lesson["id"], set())}
        result[lesson["id"]] = Count(linked=len(runs & with_link), reviewed=len(runs))
    return result


def _bound_memory(run: dict) -> dict:
    """Return the memories that a run of a frozen file bound, by memory name.

    A run that holds the key memory, even an empty one, gives the memories of
    that key. A run with no key memory gives those of its key slots, the key
    of a frozen file made before the rename of slot to memory. The two keys
    are never merged, and a run with neither key gives none.
    """
    return (run["memory"] if "memory" in run else run.get("slots")) or {}


def _read(content: str) -> dict:
    """Return one revision of the recall artifact: its three lists, then each field that code does not know; raise ValueError on content it cannot read."""
    try:
        value = json.loads(content)
    except json.JSONDecodeError as e:
        raise ValueError(f"memory recall: the content is not JSON: {e}") from None
    if not isinstance(value, dict):
        raise ValueError("memory recall: the content is not a JSON object")
    lessons = value.get("lessons")
    if not isinstance(lessons, list):
        raise ValueError("memory recall: the content has no list lessons")
    seen: dict[str, int] = {}
    for n, lesson in enumerate(lessons, 1):
        if not isinstance(lesson, dict):
            raise ValueError(f"memory recall: lesson {n} is not a JSON object")
        if "id" not in lesson:
            raise ValueError(f"memory recall: lesson {n} has no field id")
        lesson_id = lesson["id"]
        if not isinstance(lesson_id, str) or not lesson_id:
            raise ValueError(f"memory recall: the field id of lesson {n} is not a text that is not empty")
        if lesson_id in seen:
            raise ValueError(f"memory recall: lesson {seen[lesson_id]} and lesson {n} have the same id {lesson_id}")
        seen[lesson_id] = n
        records = lesson.get("records", [])
        if not isinstance(records, list) or not all(isinstance(r, str) for r in records):
            raise ValueError(f"memory recall: the field records of lesson {n} ({lesson_id}) is not a list of texts")
    links = _entries(value, "links", ("record", "lesson"))
    set_aside = _entries(value, "set_aside", ("record", "reason"))
    for n, entry in enumerate(set_aside, 1):
        if "lesson" in entry and not isinstance(entry["lesson"], str):
            raise ValueError(f"memory recall: the field lesson of entry {n} of set_aside is not a text")
    unknown = {name: field for name, field in value.items() if name not in LISTS}
    return {"lessons": lessons, "links": links, "set_aside": set_aside, **unknown}


def _entries(value: dict, name: str, fields: tuple[str, ...]) -> list[dict]:
    """Return the list name of a revision, empty when it is missing; raise ValueError on an entry that lacks a field."""
    entries = value.get(name)
    if entries is None:
        return []
    if not isinstance(entries, list):
        raise ValueError(f"memory recall: {name} is not a list")
    for n, entry in enumerate(entries, 1):
        if not isinstance(entry, dict):
            raise ValueError(f"memory recall: entry {n} of {name} is not a JSON object")
        for field in fields:
            if not isinstance(entry.get(field), str) or not entry[field]:
                raise ValueError(f"memory recall: entry {n} of {name} has no field {field} that is a text")
    return entries


def _linked(earlier: dict) -> dict[str, set[str]]:
    """Return the ids of the records linked to each lesson of the list lessons, by the id of the lesson.

    A record is linked by the records of the lesson or by an entry of links.
    A link to a lesson that the list does not hold is left out.
    """
    linked = {lesson["id"]: set(lesson.get("records", [])) for lesson in earlier["lessons"]}
    for link in earlier["links"]:
        if link["lesson"] in linked:
            linked[link["lesson"]].add(link["record"])
    return linked


def _ids(read_file: Callable[[str], str], digest: str) -> set[str]:
    """Return the lesson ids of the revision stored under this digest, or none when it cannot be read."""
    try:
        return {lesson["id"] for lesson in _read(read_file(f"artifacts/{digest}"))["lessons"]}
    except (OSError, UnicodeDecodeError, ValueError):
        return set()
