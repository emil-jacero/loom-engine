"""What every role does around its model.

It reads the reply, runs the step's check, sends a failed check back to the
model once, and builds the envelope. The conversation itself is behind
`chat.send`, so this file imports nothing of the Dagger SDK and its tests run
without it (ADR 0015, point 4).
"""

from __future__ import annotations

import datetime
import inspect
import json
from collections.abc import Callable

Read = Callable[[str], object]  # a reply -> (its value, the errors in it), or a coroutine that gives them


def today(bundle: dict) -> str:
    """Return the day that the role tells its model, such as 2027-01-31.

    It is the input `today` of the run, so every step of the run names the same
    day. A run from before that input has none, and gets the day of this launch.
    """
    return bundle.get("input", {}).get("today") or datetime.date.today().isoformat()


def parse_json(reply: str) -> object:
    """Return the JSON object in a reply.

    A model sometimes puts a code fence or a sentence around the object, so
    the text before the first brace and after the last one is dropped.
    """
    start, end = reply.find("{"), reply.rfind("}")
    if start < 0 or end < start:
        raise ValueError("it holds no JSON object")
    return json.loads(reply[start : end + 1])


def json_reader(check: Callable[[object], list[str]]) -> Read:
    """Return a Read that parses a reply as JSON and runs check on it."""

    def read(reply: str) -> tuple[object, list[str]]:
        try:
            value = parse_json(reply)
        except ValueError as err:
            return None, [f"the reply is not JSON: {err}"]
        return value, check(value)

    return read


def retry_prompt(errors: list[str]) -> str:
    lines = "\n".join(f"- {e}" for e in errors)
    return f"Your reply did not pass the check:\n{lines}\n\nReply again in full, in the format you were given, and with nothing else."


async def checked(chat, prompt: str, read: Read, final: Read | None = None) -> tuple[str, object, str]:
    """Send prompt and return the outcome, the reply's value and the error.

    A reply with errors goes back to the model once. A second one ends the
    step as invalid. `chat.send` returns None when the budget ran out, which
    ends the step as limit.

    A read may be a coroutine function. final reads the second reply in
    place of read: a role uses it to keep the part of a reply that passed.
    """
    errors: list[str] = []
    for reader in (read, final or read):
        reply = await chat.send(prompt)
        if reply is None:
            return "limit", None, f"the budget ran out before the model gave its reply: {chat.stopped}"
        result = reader(reply)
        value, errors = await result if inspect.isawaitable(result) else result
        if not errors:
            return "done", value, ""
        prompt = retry_prompt(errors)
    return "invalid", None, "the reply failed its check twice: " + "; ".join(errors)


def envelope(
    outcome: str,
    output: object = None,
    *,
    artifacts: list[dict] | None = None,
    conversations: list[dict] | None = None,
    tool_calls: dict[str, int] | None = None,
    error: str = "",
) -> str:
    """Return the envelope that every step prints (docs/program-design.md)."""
    return json.dumps(
        {
            "outcome": outcome,
            "output": output,
            "artifacts": artifacts or [],
            "conversations": conversations or [],
            "tool_calls": tool_calls or {},
            "error": error,
        }
    )
