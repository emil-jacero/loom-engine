"""The step distill: it asks the distiller for its decisions, builds the next revision of the lessons and returns the envelope.

The step reads the frozen file and the earlier lessons, and ends as invalid
before a model call when the run bound no memory or when it cannot read one
of the two (assumption A14 of the change add-recall). When no comment
and no correction is new, it ends as escalate, with a sentence that says so.
That is no fault, so the manifest delivers the run. Otherwise it asks the model through role.checked, which
sends a failed check back once (A15). The model gives its reply as calls of
the six reply tools, and the step reads them from the conversation (design
V1). It builds the next revision and the review text, and returns
lessons.json through the memory recall, review.md, the output with the question of the gate and the draft
(A16) and the conversation. Code writes both whys (A17).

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
    "Your budget is nearly used up. Do not call files, read or search again. "
    "Make the calls of the reply tools that your reply still lacks now, from what you have read so far, and then end your turn."
)
# The functions of the snapshot tools, which the model may call.
TOOLS = ("files", "read", "search")
# The functions of the step module distill that are not for the model, by the names that Dagger gives them.
# Its other functions are the six reply tools (reply.TOOLS).
NOT_TOOLS = ("run",)
MEMORY = "recall"
MEMORY_FLAG = "--memory recall=<project artifact>"


async def distill(bundle: dict, read_file: Callable[[str], str], new_chat, tools, reply_tools) -> str:
    """Return the envelope of the step distill as JSON.

    read_file reads one file of the snapshot folder by its path. new_chat
    makes the chat with the model, as chat.Chat does. tools is the object of
    the snapshot tools, and the model may call each of its functions.
    reply_tools is the object that holds the six reply tools: the module's
    client for itself. The model may call each of its functions but run.
    """
    memory = (bundle.get("memory") or {}).get(MEMORY)
    if not isinstance(memory, dict) or not isinstance(memory.get("artifact"), str) or not memory["artifact"]:
        return role.envelope(
            "invalid",
            error=f"the run bound no project artifact to the memory recall: start the run with {MEMORY_FLAG}",
        )
    artifact = memory["artifact"]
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
            "escalate",
            {"says": f"No comment and no correction of the workflow {workflow} is new, so {artifact} stays as it is."},
        )

    frozen_ids = [record.get("id") for record in frozen.get("feedback") or [] if isinstance(record, dict)]
    draft_ids = [lesson["id"] for lesson in draft["reply"].get("new_lessons") or [] if isinstance(lesson, dict) and "id" in lesson]

    chat = new_chat(
        MODEL,
        prompts.SYSTEM,
        effort=EFFORT,
        max_steps=MAX_STEPS,
        max_tokens=MAX_TOKENS,
        tools=tools,
        hide=(),
        more_tools=((reply_tools, NOT_TOOLS),),
        tool_names=TOOLS + tuple(reply.TOOLS),
        wrap_up=WRAP_UP,
        reserve=RESERVE,
    )
    seen = 0  # the number of messages that the earlier requests of the step added

    async def read_reply(_text: str) -> tuple[dict, list[str]]:
        """Return the reply of the newest request, and every error of it.

        The reply is the calls of the reply tools in the messages that the
        request added, so a call of an earlier request does not count. The
        text that ends the reply of the model is not read.
        """
        nonlocal seen
        messages = await chat.messages()
        calls, seen = _reply_calls(messages[seen:]), len(messages)
        return reply.read_calls(calls, earlier, frozen_ids, new, draft_ids)

    outcome, value, error = await role.checked(chat, prompt, read_reply)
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
    review_md = review.review_text(workflow, artifact, _bound_revision(memory), earlier, checked, next_text, counts, frozen)

    revised = _revised(bundle)
    artifacts = [
        {
            "name": "lessons.json",
            "media_type": "application/json",
            "content": next_text,
            "why": _lessons_why(workflow, artifact, len(new), earlier, checked) + revised,
            "memory": MEMORY,
        },
        {
            "name": "review.md",
            "media_type": "text/markdown",
            "content": review_md,
            "why": f"The review text of the draft of the lessons of the workflow {workflow}, for the gate review." + revised,
        },
    ]
    output = {
        "asks": _asks(workflow, artifact, len(new), earlier, checked),
        "workflow": workflow,
        "artifact": artifact,
        "reply": checked,
        "highest": max([highest] + [revision.number(lesson_id) for lesson_id in ids]),
    }
    return role.envelope("done", output, artifacts=artifacts, conversations=conversations)


def _bound_revision(memory: dict) -> int | None:
    """Return the number of the revision that the memory holds, or None for a memory that holds no revision.

    Revisions count from 1. The kernel writes the memory of a name with no
    revision yet with a revision of 0, no digest and no content, so a
    revision of 0 is no revision.
    """
    number = memory.get("revision")
    return number if type(number) is int and number >= 1 else None


def _reply_calls(messages: list[dict]) -> list[tuple[str, dict]]:
    """Return the calls of the reply tools in these messages, in their order, each as the name of the tool and its arguments.

    A call that Dagger refused, such as one with a missing required
    argument, is left out: its tool result is marked as errored. A call of a
    snapshot tool is no part of the reply.
    """
    blocks = [block for message in messages for block in message["content"]]
    refused = {block["call_id"] for block in blocks if block["kind"] == "tool_result" and block["errored"]}
    return [
        (block["tool"], block["arguments"])
        for block in blocks
        if block["kind"] == "tool_call" and block["tool"] in reply.TOOLS and block["call_id"] not in refused
    ]


def _frozen(read_file: Callable[[str], str]) -> dict:
    """Return the frozen file of the snapshot folder; raise ValueError or OSError when it cannot be read."""
    try:
        frozen = json.loads(read_file(prompts.FROZEN_FILE))
    except json.JSONDecodeError as e:
        raise ValueError(f"{prompts.FROZEN_FILE}: the frozen file is not JSON: {e}") from None
    if not isinstance(frozen, dict):
        raise ValueError(f"{prompts.FROZEN_FILE}: the frozen file is not a JSON object")
    if not isinstance(frozen.get("feedback"), list):  # else a broken file would look like one with nothing new
        raise ValueError(f"{prompts.FROZEN_FILE}: the frozen file has no list of feedback")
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


def _asks(workflow: str, artifact: str, new_records: int, earlier: dict, checked: dict) -> dict:
    """Return the title and the text of the question that the gate review asks. No word of a model or of a record is in them."""
    decisions = [entry["decision"] for entry in checked["decisions"]]
    new, changed, dropped = len(checked["new_lessons"]), decisions.count("change"), decisions.count("drop")
    parts = [f"{new} new {_plural(new, 'lesson')}"] if new else []
    for number, word in ((changed, "changed"), (dropped, "dropped")):
        if number:
            parts.append(f"{number} {word}" if parts else f"{number} {_plural(number, 'lesson')} {word}")
    records = "1 new comment or correction" if new_records == 1 else f"{new_records} new comments and corrections"
    return {
        "title": f"{workflow}: {', '.join(parts) or 'no lesson changes'}. Is that right?",
        "text": f"The draft comes from {records} on the runs of {workflow}. review.md shows each lesson and what it comes from. "
        f'"approve" makes them count: each later run of {workflow} that is bound to {artifact} reads them. '
        "Until then it reads the ones from before. "
        '"revise" has the model write another draft, with your comment. A run writes at most three drafts.',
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
