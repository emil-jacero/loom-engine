"""The review text of a draft of the lessons (assumption A18 of the change add-recall).

The step distill writes the text as review.md beside the lessons, and the
page of the gate review shows it. It names what the draft starts from, then
shows the new, the changed and the dropped lessons, then the records that
the reply links and those that the draft sets aside, then the kept lessons.
Each lesson has one heading with its id and its decision. A count stands as
two numbers, and the text never calls a lesson fixed.

This file imports nothing of Dagger, so its tests run without an engine. It
imports the plain file revision.py of the same folder as a top-level module,
as the tests load it.
"""

from __future__ import annotations

import json
import re

try:
    from .revision import CHANGE_FIELDS
except ImportError:  # loaded as a top-level module, as the tests load it
    from revision import CHANGE_FIELDS

# A line of a text from a person or a model that Markdown would read as a
# heading or as the line under a heading. It gets a backslash, so that a text
# never opens a part of its own in the review text.
_MARKUP = re.compile(r"^(\s*)(#|=+\s*$|-+\s*$)")


def review_text(
    workflow: str,
    artifact: str,
    revision: int | None,
    earlier: dict,
    reply: dict,
    next_revision: str,
    counts: dict,
    frozen: dict,
) -> str:
    """Return the Markdown text of review.md for one draft.

    workflow is the workflow to learn from, artifact the name of the project
    artifact that the run bound to the memory recall, and revision the number
    of the revision that the draft starts from (None for a name with no
    revision). earlier is the dict that earlier.earlier_lessons returns,
    reply the checked reply whose new lessons each hold their id, and
    next_revision the JSON text that revision.next_revision returns. counts
    maps the id of each earlier lesson to its earlier.Count, taken with the
    links of the draft. frozen is the frozen file.

    A lesson with no decision in the reply is kept, as revision.next_revision
    keeps it. An earlier lesson with no count says that its count is not
    known.
    """
    draft = json.loads(next_revision)
    records = {record.get("id"): record for record in frozen.get("feedback") or [] if isinstance(record, dict)}
    decisions = {entry["lesson"]: entry for entry in reply.get("decisions") or []}
    new_ids = [lesson["id"] for lesson in reply.get("new_lessons") or []]
    in_draft = {lesson["id"]: lesson for lesson in draft["lessons"]}
    draft_links = draft.get("links") or []

    new, changed, dropped, kept = [], [], [], []
    for lesson in earlier["lessons"]:
        kind = (decisions.get(lesson["id"]) or {}).get("decision", "keep")
        if kind == "drop":
            dropped.append(lesson)
        elif kind == "change":
            changed.append(lesson)
    for lesson in draft["lessons"]:
        if lesson["id"] in new_ids:
            new.append(lesson)
        elif (decisions.get(lesson["id"]) or {}).get("decision", "keep") == "keep":
            kept.append(lesson)

    if revision is None:
        start = f"The project artifact {artifact} has no earlier revision, so this draft is its first revision."
    else:
        start = f"The draft starts from revision {revision} of the project artifact {artifact}."
    parts = [
        "# Review of a draft of the lessons",
        f"Workflow to learn from: {workflow}\n\n{start}\n\n"
        f"The draft has {len(new)} new, {len(changed)} changed, {len(dropped)} dropped and {len(kept)} kept lessons.",
        "## New, changed and dropped lessons",
    ]
    if not (new or changed or dropped):
        parts.append("The draft adds, changes and drops no lesson.")
    for lesson in new:
        parts.append(_new(lesson, draft_links, records))
    for lesson in changed:
        parts.append(_changed(lesson, in_draft[lesson["id"]], decisions[lesson["id"]], draft_links, counts, records))
    for lesson in dropped:
        parts.append(_dropped(lesson, decisions[lesson["id"]], earlier["links"], counts, records))
    parts.append(_linked(reply.get("links") or [], records))
    parts.append(_set_aside(earlier["set_aside"], draft.get("set_aside") or [], records))
    parts.append("## Kept lessons")
    if not kept:
        parts.append("The draft keeps no earlier lesson.")
    for lesson in kept:
        parts.append(_kept(lesson, draft_links, counts, records))
    return "\n\n".join(parts) + "\n"


def _new(lesson: dict, links: list[dict], records: dict) -> str:
    """Return the part of a new lesson: each of its texts and its records."""
    lines = [f"### {lesson['id']}: new", ""]
    for field, label in (("text", "Text"), ("observed", "Observed"), ("why", "Why"), ("scope", "Scope"), ("expects", "Expects")):
        lines.append(_item(f"**{label}:** ", lesson.get(field)))
    return "\n".join(lines + _records(lesson, links, records))


def _changed(lesson: dict, now: dict, decision: dict, links: list[dict], counts: dict, records: dict) -> str:
    """Return the part of a changed lesson: its reason, each changed field as it was and as it is, its count and its records."""
    lines = [f"### {lesson['id']}: changed", "", _item("**Reason:** ", decision.get("reason"))]
    fields = [field for field in CHANGE_FIELDS if field in decision]
    if "text" not in fields:
        lines.append(_item("**Text:** ", now.get("text")))
    for field in fields:
        lines.append(_item(f"**{field}** as it was: ", lesson.get(field)))
        lines.append(_item(f"**{field}** as it is: ", now.get(field)))
    lines.append(_count(lesson["id"], counts))
    return "\n".join(lines + _records(now, links, records))


def _dropped(lesson: dict, decision: dict, links: list[dict], counts: dict, records: dict) -> str:
    """Return the part of a dropped lesson: its text, its reason, its count and its records, which the draft sets aside."""
    lines = [
        f"### {lesson['id']}: dropped",
        "",
        _item("**Text:** ", lesson.get("text")),
        _item("**Reason:** ", decision.get("reason")),
        _count(lesson["id"], counts),
    ]
    return "\n".join(lines + _records(lesson, links, records))


def _kept(lesson: dict, links: list[dict], counts: dict, records: dict) -> str:
    """Return the part of a kept lesson: its text, its count and its records."""
    lines = [f"### {lesson['id']}: kept", "", _item("**Text:** ", lesson.get("text")), _count(lesson["id"], counts)]
    return "\n".join(lines + _records(lesson, links, records))


def _count(lesson_id: str, counts: dict) -> str:
    """Return the line with the count of one earlier lesson, as two numbers."""
    count = counts.get(lesson_id)
    if count is None:
        return "- **Count:** the count of this lesson is not known."
    linked, reviewed = count
    if reviewed == 0:
        return "- **Count:** no reviewed run had the lesson yet."
    return f"- **Count:** a linked record came in {linked} of {reviewed} reviewed runs that had the lesson."


def _records(lesson: dict, links: list[dict], records: dict) -> list[str]:
    """Return the lines with the records of a lesson and the records that a link names for it."""
    own = list(lesson.get("records") or [])
    linked = [link["record"] for link in links if link["lesson"] == lesson["id"] and link["record"] not in own]
    lines = ["- **Records:**" if own else "- **Records:** none."]
    lines += ["  " + _record(record_id, records) for record_id in own]
    if linked:
        lines.append("- **Linked records:**")
        lines += ["  " + _record(record_id, records) for record_id in linked]
    return lines


def _linked(links: list[dict], records: dict) -> str:
    """Return the part with each record that the reply links to an earlier lesson, with that lesson."""
    lines = ["## Records linked to an earlier lesson", ""]
    if not links:
        lines.append("The reply links no record to an earlier lesson.")
    for link in links:
        lines.append(_record(link["record"], records, f"linked to {link['lesson']}"))
    return "\n".join(lines)


def _set_aside(earlier: list[dict], draft: list[dict], records: dict) -> str:
    """Return the part with each record that the draft sets aside, with the reason of the distiller.

    A record is set aside by this draft when the set_aside of the draft names
    it and the earlier set_aside does not: the reply set it aside, or it was
    a record of a dropped lesson.
    """
    before = {entry["record"] for entry in earlier}
    lines = ["## Records set aside", ""]
    entries = [entry for entry in draft if entry["record"] not in before]
    if not entries:
        lines.append("No record was set aside in this draft.")
    for entry in entries:
        dropped = entry.get("lesson")
        why = f'"{_inline(entry.get("reason"))}"'
        note = f"set aside with the drop of {dropped}, for the reason of the drop: {why}" if dropped else f"set aside: {why}"
        lines.append(_record(entry["record"], records, note))
    if before:
        stay = "1 record stays" if len(before) == 1 else f"{len(before)} records stay"
        lines += ["", f"{stay} set aside from earlier revisions."]
    return "\n".join(lines)


def _record(record_id: str, records: dict, note: str = "") -> str:
    """Return one list item with a record: its id, its kind, its value and its reason, and a note."""
    record = records.get(record_id)
    if record is None:
        words = f"- {record_id} (the frozen file holds no record with this id)"
    else:
        words = f"- {record_id} ({_inline(record.get('kind'))})"
        if record.get("value") is not None:
            words += f'; value: "{_inline(record["value"])}"'
        if record.get("reason") is not None:
            words += f'; reason: "{_inline(record["reason"])}"'
    if note:
        words += "; " + note
    return words


def _item(label: str, value: object) -> str:
    """Return one list item with a label and a text of a person or a model, which may span lines."""
    if value is None:
        return f"- {label}none."
    lines = _plain(value).split("\n")
    return "\n".join([f"- {label}{lines[0]}"] + [f"  {_escape(line)}" for line in lines[1:]])


def _inline(value: object) -> str:
    """Return a value of a record on one line."""
    return " ".join(_plain(value).split())


def _plain(value: object) -> str:
    """Return a text as it is, and any other value as compact JSON."""
    if isinstance(value, str):
        return value
    return json.dumps(value, ensure_ascii=False)


def _escape(line: str) -> str:
    """Return a line with a backslash before a mark that would make it a heading."""
    return _MARKUP.sub(lambda m: m.group(1) + "\\" + m.group(2), line)
