"""The reply of the distiller: how code collects it from the calls of the reply tools, and its check.

The model gives its reply as calls of the six reply tools of the recall
module, so each entry has a JSON Schema (design V1 of the change
add-recall). Code collects the calls of one reply into one dict with the
lists decisions, new_lessons, links and set_aside (assumption A10), and
checks that dict whole: Dagger checks each call alone. A new lesson names an
id only to keep the id that the earlier draft of the same run gave (A12).

This file imports nothing of Dagger, so its tests run without an engine.
"""

from __future__ import annotations

from collections.abc import Collection

LISTS = ("decisions", "new_lessons", "links", "set_aside")  # the four lists of a reply
DECISIONS = ("keep", "change", "drop")
# The reply tools, by the names that Dagger shows the model, each with the list that its calls go into.
# A call of keep, change or drop is a decision, and the name of the tool is the decision.
TOOLS = {"keep": "decisions", "change": "decisions", "drop": "decisions", "newLesson": "new_lessons", "link": "links", "setAside": "set_aside"}
FIELDS = ("observed", "why", "scope", "text", "expects")  # the texts of a lesson, which a change can give anew


def check(
    reply: object,
    earlier: dict,
    frozen: Collection[str],
    new: Collection[str],
    draft: Collection[str],
) -> list[str]:
    """Return every error of the reply, each naming the lesson or the record it is about; an empty list when it passes.

    earlier is the dict that earlier.earlier_lessons returns, frozen the ids
    of the records of the frozen file, new the ids of the new records, and
    draft the ids that the earlier draft of the same run gave to its new
    lessons (empty in a first draft). A list that the reply leaves out is an
    empty list. A new lesson with no id is named by its place, as new lesson
    <n> counted from 1.
    """
    if not isinstance(reply, dict):
        return [f"the reply is not a JSON object with the lists {', '.join(LISTS[:-1])} and {LISTS[-1]}"]
    errors: list[str] = []
    lists = {}
    for name in LISTS:
        value = reply.get(name)
        if value is None:
            value = []
        elif not isinstance(value, list):
            errors.append(f"the reply: {name} is not a list")
            value = []
        lists[name] = value

    lesson_ids = [lesson["id"] for lesson in earlier["lessons"]]
    frozen = set(frozen)
    dropped = _check_decisions(lists["decisions"], lesson_ids, errors)
    used = _check_new_lessons(lists["new_lessons"], set(lesson_ids), frozen, set(draft), errors)
    used |= _check_links(lists["links"], set(lesson_ids), dropped, frozen, errors)
    set_aside = _check_set_aside(lists["set_aside"], frozen, used, errors)
    for record in new:
        if record not in used and record not in set_aside:
            errors.append(f"record {record}: the new record is in no new lesson, no link and no entry of set_aside")
    return errors


def read_calls(
    calls: list[tuple[str, dict]],
    earlier: dict,
    frozen: Collection[str],
    new: Collection[str],
    draft: Collection[str],
) -> tuple[dict, list[str]]:
    """Return the reply that the calls of the reply tools give, and every error of it.

    calls is the calls of the reply tools of one reply, in their order, each
    as the name that Dagger shows the model and the arguments of the call.
    The reply is the dict with the lists decisions, new_lessons, links and
    set_aside, each with the entries of its calls in their order. An entry
    holds the arguments that its call gave and no other field, so a change
    holds only the texts that it changes, and a new lesson holds an id only
    when its call names one. A kind of call that the reply does not hold
    gives an empty list. A reply with no call of a reply tool is refused.
    The other arguments are the ones of check.
    """
    value: dict[str, list] = {name: [] for name in LISTS}
    for tool, arguments in calls:
        if tool not in TOOLS:
            continue  # a call of another tool is no part of the reply
        entry = dict(arguments) if isinstance(arguments, dict) else {}
        if tool in DECISIONS:
            entry = {**entry, "decision": tool}
        value[TOOLS[tool]].append(entry)
    if not any(value.values()):
        names = list(TOOLS)
        return value, [f"the reply holds no call of a reply tool: give the reply as calls of {', '.join(names[:-1])} and {names[-1]}"]
    return value, check(value, earlier, frozen, new, draft)


def _check_decisions(decisions: list, lesson_ids: list[str], errors: list[str]) -> set[str]:
    """Check that decisions holds one valid decision for each earlier lesson; return the ids of the lessons it drops."""
    known = set(lesson_ids)
    seen: dict[str, int] = {}
    dropped: set[str] = set()
    for n, entry in enumerate(decisions, 1):
        if not isinstance(entry, dict):
            errors.append(f"decision {n} is not a JSON object")
            continue
        lesson_id = entry.get("lesson")
        if not _text(lesson_id):
            errors.append(f"decision {n} has no field lesson that is a text")
            continue
        seen[lesson_id] = seen.get(lesson_id, 0) + 1
        if lesson_id not in known:
            errors.append(f"lesson {lesson_id}: no earlier lesson has this id, so it takes no decision")
            continue
        kind = entry.get("decision")
        if kind not in DECISIONS:
            errors.append(f"lesson {lesson_id}: the decision {kind!r} is not keep, change or drop")
            continue
        if kind in ("change", "drop") and not _text(entry.get("reason")):
            errors.append(f"lesson {lesson_id}: a {kind} needs a reason that is a text that is not empty")
        if kind == "change":
            given = [field for field in FIELDS if field in entry]
            if not given:
                errors.append(f"lesson {lesson_id}: a change gives no new value of {', '.join(FIELDS[:-1])} or {FIELDS[-1]}")
            for field in given:
                if not _text(entry[field]):
                    errors.append(f"lesson {lesson_id}: the changed field {field} is not a text that is not empty")
        if kind == "drop":
            dropped.add(lesson_id)
    for lesson_id in lesson_ids:
        if lesson_id not in seen:
            errors.append(f"lesson {lesson_id}: the reply holds no decision for the earlier lesson")
        elif seen[lesson_id] > 1:
            errors.append(f"lesson {lesson_id}: the reply holds {seen[lesson_id]} decisions for the earlier lesson, not one")
    return dropped


def _check_new_lessons(lessons: list, earlier: set[str], frozen: set[str], draft: set[str], errors: list[str]) -> set[str]:
    """Check that each new lesson is whole and names an id only by A12; return the records that the new lessons name."""
    named: set[str] = set()
    ids: dict[str, int] = {}
    for n, lesson in enumerate(lessons, 1):
        place = f"new lesson {n}"
        if not isinstance(lesson, dict):
            errors.append(f"{place} is not a JSON object")
            continue
        for field in FIELDS:
            if not _text(lesson.get(field)):
                errors.append(f"{place}: the field {field} is not a text that is not empty")
        records = lesson.get("records")
        if not isinstance(records, list) or not records:
            errors.append(f"{place}: the field records is not a list of at least one record")
        else:
            for record in records:
                if not _text(record):
                    errors.append(f"{place}: the field records holds {record!r}, which is not the id of a record")
                elif record not in frozen:
                    errors.append(f"{place}: the frozen file holds no record {record}")
                else:
                    named.add(record)
        if "id" in lesson:
            lesson_id = lesson["id"]
            if not _text(lesson_id):
                errors.append(f"{place}: the id {lesson_id!r} is not a text")
            elif lesson_id in earlier:
                errors.append(f"{place}: the id {lesson_id} is the id of an earlier lesson; a new lesson names only an id that the earlier draft gave to a new lesson")
            elif lesson_id not in draft:
                errors.append(f"{place}: the id {lesson_id} is no id that the earlier draft of the run gave to a new lesson")
            elif lesson_id in ids:
                errors.append(f"{place}: the id {lesson_id} is also the id of new lesson {ids[lesson_id]}")
            else:
                ids[lesson_id] = n
    return named


def _check_links(links: list, earlier: set[str], dropped: set[str], frozen: set[str], errors: list[str]) -> set[str]:
    """Check that each link names a record of the frozen file and an earlier lesson that the reply keeps; return the records it links."""
    named: set[str] = set()
    for n, link in enumerate(links, 1):
        if not isinstance(link, dict):
            errors.append(f"link {n} is not a JSON object")
            continue
        record, lesson_id = link.get("record"), link.get("lesson")
        if not _text(record):
            errors.append(f"link {n} has no field record that is a text")
        elif record not in frozen:
            errors.append(f"link {n}: the frozen file holds no record {record}")
        else:
            named.add(record)
        if not _text(lesson_id):
            errors.append(f"link {n} has no field lesson that is a text")
        elif lesson_id not in earlier:
            errors.append(f"link {n}: no earlier lesson has the id {lesson_id}")
        elif lesson_id in dropped:
            errors.append(f"link {n}: the reply drops the lesson {lesson_id}, so no record links to it")
    return named


def _check_set_aside(entries: list, frozen: set[str], used: set[str], errors: list[str]) -> set[str]:
    """Check that each entry of set_aside names a record of the frozen file, with a reason, that the reply uses nowhere else; return the records it sets aside."""
    named: set[str] = set()
    for n, entry in enumerate(entries, 1):
        if not isinstance(entry, dict):
            errors.append(f"entry {n} of set_aside is not a JSON object")
            continue
        record = entry.get("record")
        if not _text(record):
            errors.append(f"entry {n} of set_aside has no field record that is a text")
            continue
        if record not in frozen:
            errors.append(f"entry {n} of set_aside: the frozen file holds no record {record}")
            continue
        named.add(record)
        if not _text(entry.get("reason")):
            errors.append(f"entry {n} of set_aside: the record {record} needs a reason that is a text that is not empty")
        if record in used:
            errors.append(f"entry {n} of set_aside: the record {record} is set aside and also in a new lesson or a link")
    return named


def _text(value: object) -> bool:
    """Return whether the value is a text that is not empty."""
    return isinstance(value, str) and value != ""
