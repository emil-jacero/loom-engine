"""The step score: it asks the model for one call of the tool answer, checks it, and returns the envelope.

The step takes the bundle as a dict, a function that makes the chat and the
object that holds the tool, so its tests run without Dagger.
"""

from __future__ import annotations

import json

from loom_role import role

# The tests import this file on its own, with no package around it.
if __package__:
    from . import prompts
else:
    import prompts

SEVERITIES = ["low", "moderate", "important", "critical"]  # from the lowest, as the kind declares them
LONGEST = 400  # the most characters of why and of doubt: a row of a list shows them

MODEL = "claude-sonnet-5-6"
EFFORT = "high"
MAX_STEPS = 2  # one model call for the answer, and one more if its check fails
MAX_TOKENS = 16000  # for one reply, thinking included
# The functions of the module that are not for the model, by the names that Dagger gives them.
NOT_TOOLS = ("run",)


def check_answer(arguments: object) -> list[str]:
    """Return what is wrong with an answer, the arguments of a call of the tool."""
    if not isinstance(arguments, dict):
        return [f"the arguments of the call of the tool {prompts.TOOL} are not a JSON object"]
    errors = []
    severity = arguments.get("severity")
    if not isinstance(severity, str) or severity.strip().lower() not in SEVERITIES:
        got = json.dumps(severity) if severity is not None else "missing"
        errors.append(f"the argument severity is {got}, and it must be one of {', '.join(SEVERITIES)}")
    for name in ("why", "doubt"):
        value = arguments.get(name)
        if not isinstance(value, str) or (name == "why" and not value.strip()):
            errors.append(f"the argument {name} is not a text" + (" that is not empty" if name == "why" else ""))
        elif len(value) > LONGEST:
            errors.append(f"the argument {name} has {len(value)} characters, and it may have {LONGEST}")
    return errors


def read_answer(calls: list[tuple[str, dict]]) -> tuple[dict | None, list[str]]:
    """Return the answer in the tool calls of one reply, and the errors in it. A reply holds one call of the tool."""
    answers = [arguments for name, arguments in calls if name == prompts.TOOL]
    if len(answers) != 1:
        return None, [f"the reply holds {len(answers)} calls of the tool {prompts.TOOL}, and it must hold one"]
    return answers[0], check_answer(answers[0])


async def ask(chat, prompt: str) -> tuple[str, dict | None, str]:
    """Send the prompt and return the outcome, the answer and the error. An answer with errors goes back to the model once."""
    errors: list[str] = []
    for _ in range(2):
        calls = await chat.call(prompt)
        if calls is None:
            return "limit", None, f"the budget ran out before the model gave its answer: {chat.stopped}"
        answer, errors = read_answer(calls)
        if not errors:
            return "done", answer, ""
        lines = "\n".join(f"- {e}" for e in errors)
        prompt = f"Your reply did not pass the check:\n{lines}\n\nAnswer again with one call of the tool {prompts.TOOL}. Write no other reply."
    return "invalid", None, "the reply failed its check twice: " + "; ".join(errors)


async def score(bundle: dict, new_chat, tools=None) -> str:
    """Return the envelope of the step score as JSON.

    new_chat makes the chat with the model, as loom_role.chat.Chat does.
    tools is the module's client for itself: the model gets its function
    answer, and not run. Lessons that cannot be read end the step as invalid,
    with no model call.
    """
    try:
        prompt = prompts.score(bundle)
    except ValueError as err:
        return role.envelope("invalid", error=str(err))
    chat = new_chat(MODEL, prompts.SYSTEM, effort=EFFORT, max_steps=MAX_STEPS, max_tokens=MAX_TOKENS, tools=tools, hide=NOT_TOOLS, tool_names=(prompts.TOOL,))
    outcome, answer, error = await ask(chat, prompt)
    output = None
    if outcome == "done":
        one_line = lambda text: " ".join(text.split())  # noqa: E731
        output = {"score": {"severity": answer["severity"].strip().lower(), "why": one_line(answer["why"]), "doubt": one_line(answer["doubt"])}, "said": prompts.said(bundle)}
    return role.envelope(outcome, output, conversations=[await chat.conversation()], error=error)
