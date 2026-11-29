"""The step decide: it asks the model, checks the reply and returns the envelope.

It takes the bundle as a dict and a function that makes the chat, so its
tests run without Dagger.
"""

from __future__ import annotations

import json

# The tests import this file on its own, with no package around it.
if __package__:
    from . import prompts, role
else:
    import prompts
    import role

# The model and effort of the role (design A4 of the change add-choice-workflow).
MODEL = "claude-sonnet-5-5"
EFFORT = "high"
# One model call for the answer, and one more if its check fails.
MAX_STEPS = 2
MAX_TOKENS = 16000  # for one reply, thinking included


def check_reply(value: object, letters: list[str]) -> list[str]:
    """Check a reply: {"choice": one of the offered letters, "reason": a text that is not empty}."""
    if not isinstance(value, dict):
        return ['the reply is not a JSON object of the form {"choice": ..., "reason": ...}']
    offered = " and ".join([", ".join(letters[:-1]), letters[-1]]) if len(letters) > 1 else letters[0]
    errors = []
    choice = value.get("choice")
    if not isinstance(choice, str) or choice.strip() not in letters:
        got = json.dumps(choice) if choice is not None else "missing"
        errors.append(f"the field choice is {got}, and it must be one of the offered letters {offered}")
    reason = value.get("reason")
    if not isinstance(reason, str) or not reason.strip():
        errors.append("the field reason is not a text that is not empty")
    return errors


def answer_artifacts(output: dict) -> list[dict]:
    """Return the artifacts of decide: answer.json with its one item, and a why (design A1)."""
    content = {"answers": [{"id": "choice", "choice": output["choice"], "reason": output["reason"]}]}
    why = f"The option that the model picked for the question of the run: {output['choice']}."
    return [{"name": "answer.json", "media_type": "application/json", "content": json.dumps(content), "why": why}]


async def decide(bundle: dict, new_chat, tools=None) -> str:
    """Return the envelope of the step decide as JSON.

    new_chat(model, system, *, effort, max_steps, max_tokens) returns the
    chat with the model, as chat.Chat does. A question or a slot content
    that the role cannot read ends the step as invalid, with no model call.
    """
    try:
        prompt = prompts.decide(bundle)
        letters = list(prompts.question(bundle)["options"])
    except ValueError as err:
        return role.envelope("invalid", error=str(err))
    chat = new_chat(MODEL, prompts.SYSTEM, effort=EFFORT, max_steps=MAX_STEPS, max_tokens=MAX_TOKENS)
    read = role.json_reader(lambda value: check_reply(value, letters))
    outcome, value, error = await role.checked(chat, prompt, read)
    output, artifacts = None, []
    if outcome == "done":
        # Only the fields of the answer go on, whatever else the model added.
        output = {"choice": value["choice"].strip(), "reason": value["reason"].strip()}
        artifacts = answer_artifacts(output)
    return role.envelope(outcome, output, artifacts=artifacts, conversations=[await chat.conversation()], error=error)
