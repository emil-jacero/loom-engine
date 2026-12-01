"""The step distill: it asks the distiller for its decisions, builds the next revision of the lessons and returns the envelope.

The step reads the frozen file and the earlier lessons, and ends before a
model call when the run bound no slot, when it cannot read the earlier
lessons, or when no comment and no correction is new (assumption A14 of the
change add-recall). Otherwise it asks the model through role.checked, which
sends a failed check back once (A15). It builds the next revision and the
review text, and returns lessons.json through the slot recall, review.md,
the output with the draft (A16) and the conversation. Code writes both whys
(A17).

This file imports nothing of Dagger, so its tests run without an engine. It
imports the plain files of the same folder as top-level modules, as the
tests load it.
"""

from __future__ import annotations

import json
from collections.abc import Callable

from loom_role import role

try:
    from . import earlier as lessons_read
    from . import prompts, reply, review, revision
except ImportError:  # loaded as a top-level module, as the tests load it
    import earlier as lessons_read
    import prompts
    import reply
    import review
    import revision

# The model and effort of the distiller (the spec recall-workflow).
MODEL = "claude-opus-5-5"
EFFORT = "high"
# The budget of one conversation (A15): model calls, and tokens for one reply, thinking included.
MAX_STEPS = 40
MAX_TOKENS = 32000
RESERVE = 4  # the calls left when the model is told to reply now
WRAP_UP = (
    "Your budget is nearly used up. Do not call a tool again. "
    "Reply now with the JSON object, from what you have read so far."
)
# The functions of the snapshot tools, which the model may call.
TOOLS = ("files", "read", "search")
SLOT = "recall"
SLOT_FLAG = "--slot recall=<project artifact>"


async def distill(bundle: dict, read_file: Callable[[str], str], new_chat, tools=None, reply_tools=None) -> str:
    """Return the envelope of the step distill as JSON.

    read_file reads one file of the snapshot folder by its path. new_chat
    makes the chat with the model, as chat.Chat does, and tools is the
    object whose functions the model may call: the snapshot tools.
    reply_tools is the object that holds the six reply tools: the module's
    client for itself (design V1). The step does not use it yet: the
    argument is a compile-only stub of the fix round after verify.
    """
    slot = (bundle.get("slots") or {}).get(SLOT)
    if not isinstance(slot, dict) or not isinstance(slot.get("artifact"), str) or not slot["artifact"]:
        return role.envelope(
            "invalid",
            error=f"the run bound no project artifact to the slot recall: start the run with {SLOT_FLAG}",
        )
    artifact = slot["artifact"]
    draft = _draft(bundle)

    try:
        frozen = _frozen(read_file)
        earlier = lessons_read.earlier_lessons(bundle)
        prompt = prompts.distill(bundle, read_file)
        # The ids in use are read before the model call, so that a revision
        # that cannot be read costs no model call.
        used = max([draft["highest"]] + [revision.number(lesson["id"]) for lesson in earlier["lessons"]])
        highest = revision.highest(frozen, artifact, read_file, used)
    except (OSError, UnicodeDecodeError, ValueError) as err:
        return role.envelope("invalid", error=str(err))
    workflow = bundle["input"]["question"].strip()  # prompts.distill checked it
    new = lessons_read.new_records(frozen, earlier)
    if not new:
        return role.envelope(
            "invalid",
            error=f"no comment and no correction of the workflow {workflow} is new: "
            f"the lessons of {artifact} name every one of them, so there is nothing to distill",
        )

    frozen_ids = [record.get("id") for record in frozen.get("feedback") or [] if isinstance(record, dict)]
    draft_ids = [lesson["id"] for lesson in draft["reply"].get("new_lessons") or [] if isinstance(lesson, dict) and "id" in lesson]

    def check(value: object) -> list[str]:
        return reply.check(value, earlier, frozen_ids, new, draft_ids)

    chat = new_chat(
        MODEL,
        prompts.SYSTEM,
        effort=EFFORT,
        max_steps=MAX_STEPS,
        max_tokens=MAX_TOKENS,
        tools=tools,
        hide=(),
        tool_names=TOOLS,
        wrap_up=WRAP_UP,
        reserve=RESERVE,
    )
    outcome, value, error = await role.checked(chat, prompt, role.json_reader(check))
    conversations = [await chat.conversation()]
    if outcome != "done":
        return role.envelope(outcome, conversations=conversations, error=error)

    checked = _plain(value)
    try:
        ids = revision.new_ids(checked["new_lessons"], frozen, artifact, read_file, highest)
    except OSError as err:
        return role.envelope("invalid", conversations=conversations, error=str(err))
    checked["new_lessons"] = [{"id": lesson_id, **lesson} for lesson_id, lesson in zip(ids, checked["new_lessons"], strict=True)]
    next_text = revision.next_revision(earlier, checked, ids)

    # The count of each earlier lesson, the dropped ones included, taken with the links of the draft.
    linked = {"lessons": earlier["lessons"], "links": earlier["links"] + checked["links"], "set_aside": earlier["set_aside"]}
    counts = lessons_read.count(frozen, linked, artifact, read_file)
    revision_number = slot.get("revision") if isinstance(slot.get("revision"), int) else None
    review_md = review.review_text(workflow, artifact, revision_number, earlier, checked, next_text, counts, frozen)

    revised = _revised(bundle)
    artifacts = [
        {
            "name": "lessons.json",
            "media_type": "application/json",
            "content": next_text,
            "why": _lessons_why(workflow, artifact, len(new), earlier, checked) + revised,
            "slot": SLOT,
        },
        {
            "name": "review.md",
            "media_type": "text/markdown",
            "content": review_md,
            "why": f"The review text of the draft of the lessons of the workflow {workflow}, for the gate review." + revised,
        },
    ]
    output = {
        "workflow": workflow,
        "artifact": artifact,
        "reply": checked,
        "highest": max([highest] + [revision.number(lesson_id) for lesson_id in ids]),
    }
    return role.envelope("done", output, artifacts=artifacts, conversations=conversations)


def _frozen(read_file: Callable[[str], str]) -> dict:
    """Return the frozen file of the snapshot folder; raise ValueError or OSError when it cannot be read."""
    try:
        frozen = json.loads(read_file(prompts.FROZEN_FILE))
    except json.JSONDecodeError as e:
        raise ValueError(f"{prompts.FROZEN_FILE}: the frozen file is not JSON: {e}") from None
    if not isinstance(frozen, dict):
        raise ValueError(f"{prompts.FROZEN_FILE}: the frozen file is not a JSON object")
    return frozen


def _draft(bundle: dict) -> dict:
    """Return the output of an earlier launch of distill in the same run, or an empty draft in a first launch.

    The draft gives the ids that its new lessons hold and the highest
    number it used (A12, A16).
    """
    output = (bundle.get("outputs") or {}).get("distill")
    if not isinstance(output, dict) or not isinstance(output.get("reply"), dict):
        return {"reply": {}, "highest": 0}
    highest = output.get("highest")
    return {"reply": output["reply"], "highest": highest if isinstance(highest, int) else 0}


def _plain(value: dict) -> dict:
    """Return the checked reply with the four lists, each entry with only the fields that the contract names (A10)."""
    decisions = []
    for entry in value.get("decisions") or []:
        kept = {"lesson": entry["lesson"], "decision": entry["decision"]}
        if isinstance(entry.get("reason"), str) and entry["reason"]:
            kept["reason"] = entry["reason"]
        if entry["decision"] == "change":
            kept.update({field: entry[field] for field in reply.FIELDS if field in entry})
        decisions.append(kept)
    new_lessons = []
    for lesson in value.get("new_lessons") or []:
        new_lesson = {field: lesson[field] for field in revision.LESSON_FIELDS}
        if "id" in lesson:
            new_lesson = {"id": lesson["id"], **new_lesson}
        new_lessons.append(new_lesson)
    return {
        "decisions": decisions,
        "new_lessons": new_lessons,
        "links": [{"record": link["record"], "lesson": link["lesson"]} for link in value.get("links") or []],
        "set_aside": [{"record": entry["record"], "reason": entry["reason"]} for entry in value.get("set_aside") or []],
    }


def _lessons_why(workflow: str, artifact: str, new_records: int, earlier: dict, checked: dict) -> str:
    """Return the why of lessons.json: what the draft was distilled from, the number of each kind of lesson, and the reason of each change and each drop (A17)."""
    decisions = {entry["lesson"]: entry for entry in checked["decisions"]}
    changed = [decisions[lesson["id"]] for lesson in earlier["lessons"] if decisions.get(lesson["id"], {}).get("decision") == "change"]
    dropped = [decisions[lesson["id"]] for lesson in earlier["lessons"] if decisions.get(lesson["id"], {}).get("decision") == "drop"]
    kept = len(earlier["lessons"]) - len(changed) - len(dropped)
    new = len(checked["new_lessons"])
    why = (
        f"Distilled {new_records} new {_plural(new_records, 'record')} of the workflow {workflow} "
        f"into the next revision of {artifact}: {new} new {_plural(new, 'lesson')}, "
        f"{len(changed)} changed, {len(dropped)} dropped and {kept} kept."
    )
    for entry in changed:
        why += f" Changed {entry['lesson']}: {entry['reason']}"
    for entry in dropped:
        why += f" Dropped {entry['lesson']}: {entry['reason']}"
    return why


def _revised(bundle: dict) -> str:
    """Return the sentence that a why gets after the answer revise, with its comment, or an empty text in a first draft."""
    answer = bundle.get("answer") or {}
    if answer.get("answer") != "revise":
        return ""
    comment = answer.get("comment")
    if not isinstance(comment, str) or not comment.strip():
        return " The draft was revised after the answer revise, which gave no comment."
    return f" The draft was revised after the answer revise, with the comment: {comment.strip()}"


def _plural(n: int, word: str) -> str:
    return word if n == 1 else word + "s"
