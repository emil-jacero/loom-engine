"""The step sort: it offers the model the tool answer, asks for one call of it, checks the answer and returns the envelope.

The answer of the model is the arguments of its call of the tool, so the
answer has a JSON Schema, the schema of the tool. The step takes the bundle
as a dict, a function that makes the chat and the object that holds the
tool, as the step rate of modules/cve does, so its tests run without Dagger.
"""

from __future__ import annotations

import json

from loom_role import role

# The tests import this file on its own, with no package around it.
if __package__:
    from . import prompts
else:
    import prompts

# The model and effort of the agent (design A2 and owner decision q3 of the change recall-policy-test).
MODEL = "claude-haiku-5-5"
EFFORT = "high"
# One model call for the answer, and one more if its check fails.
MAX_STEPS = 2
MAX_TOKENS = 16000  # for one reply, thinking included
# The functions of the module that are not for the model, by the names that Dagger gives them.
NOT_TOOLS = ("workflow", "sort")


def bins_named(last: str) -> str:
    """Name the four bins in one phrase, with last before the final bin: "alder, birch, cedar and maple"."""
    return ", ".join(prompts.BINS[:-1]) + f" {last} " + prompts.BINS[-1]


def check_answer(arguments: object) -> list[str]:
    """Check an answer, the arguments of a call of the tool: bin is one of the four bins in any letter case, and reason is a text that is not empty.

    Dagger sends the schema of the tool with both arguments as plain texts.
    It cannot name the four values, so this check stands in for that.
    """
    if not isinstance(arguments, dict):
        return [f"the arguments of the call of the tool {prompts.TOOL} are not a JSON object"]
    errors = []
    value = arguments.get("bin")
    if not isinstance(value, str) or value.strip().lower() not in prompts.BINS:
        got = json.dumps(value) if value is not None else "missing"
        errors.append(f"the argument bin is {got}, and it must be one of {bins_named('and')}")
    reason = arguments.get("reason")
    if not isinstance(reason, str) or not reason.strip():
        errors.append("the argument reason is not a text that is not empty")
    return errors


def read_answer(calls: list[tuple[str, dict]]) -> tuple[dict | None, list[str]]:
    """Return the answer in the tool calls of one reply, and the errors in it.

    The answer is the arguments of the one call of the tool answer. A reply
    with no such call fails the check, and so does a reply with more than
    one: the step cannot tell which of them counts. A call of another tool
    is no answer.
    """
    answers = [arguments for name, arguments in calls if name == prompts.TOOL]
    if not answers:
        return None, [f"the reply holds no call of the tool {prompts.TOOL}"]
    if len(answers) > 1:
        return None, [f"the reply holds {len(answers)} calls of the tool {prompts.TOOL}, and it must hold one"]
    return answers[0], check_answer(answers[0])


def retry_prompt(errors: list[str]) -> str:
    """Return the prompt that sends a failed reply back: what is wrong, and the names of the four bins."""
    lines = "\n".join(f"- {e}" for e in errors)
    return (
        f"Your reply did not pass the check:\n{lines}\n\n"
        f"Answer again with one call of the tool {prompts.TOOL}. Its bin is {bins_named('or')}, and its reason is a text that is not empty. Write no other reply."
    )


async def ask(chat, prompt: str) -> tuple[str, dict | None, str]:
    """Send prompt and return the outcome, the answer and the error.

    Each try is one model call (chat.call): the tool result is never handed
    back to the model as a call of its own. An answer with errors goes back
    to the model once, with what is wrong. A second one ends the step as
    invalid. chat.call returns None when the budget ran out, which ends the
    step as limit.
    """
    errors: list[str] = []
    for _ in range(2):
        calls = await chat.call(prompt)
        if calls is None:
            return "limit", None, f"the budget ran out before the model gave its answer: {chat.stopped}"
        answer, errors = read_answer(calls)
        if not errors:
            return "done", answer, ""
        prompt = retry_prompt(errors)
    return "invalid", None, "the reply failed its check twice: " + "; ".join(errors)


def bin_artifacts(output: dict) -> list[dict]:
    """Return the artifacts of sort: bin.json with its one item, and a why that names the bin."""
    content = {"bins": [{"id": "bin", "bin": output["bin"], "reason": output["reason"]}]}
    why = f"The bin that the model gave the notice of the run: {output['bin']}."
    return [{"name": "bin.json", "media_type": "application/json", "content": json.dumps(content), "why": why}]


async def sort(bundle: dict, new_chat, tools=None) -> str:
    """Return the envelope of the step sort as JSON.

    new_chat(model, system, *, effort, max_steps, max_tokens, tools, hide,
    tool_names) returns the chat with the model, as chat.Chat does. tools is
    the object whose functions the model may call: the module's client for
    itself. The model gets its function answer, and not workflow and sort.
    A question or a slot content that the step cannot read ends the step as
    invalid, with no model call.
    """
    try:
        prompt = prompts.sort(bundle)
    except ValueError as err:
        return role.envelope("invalid", error=str(err))
    chat = new_chat(
        MODEL,
        prompts.SYSTEM,
        effort=EFFORT,
        max_steps=MAX_STEPS,
        max_tokens=MAX_TOKENS,
        tools=tools,
        hide=NOT_TOOLS,
        tool_names=(prompts.TOOL,),
    )
    outcome, answer, error = await ask(chat, prompt)
    output, artifacts = None, []
    if outcome == "done":
        # Only the two arguments of the answer go on, and the bin in lowercase.
        output = {"bin": answer["bin"].strip().lower(), "reason": answer["reason"].strip()}
        artifacts = bin_artifacts(output)
    return role.envelope(outcome, output, artifacts=artifacts, conversations=[await chat.conversation()], error=error)
