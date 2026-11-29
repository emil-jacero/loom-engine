"""The step decide: it asks the model, checks the reply and returns the envelope.

It takes the bundle as a dict and a function that makes the chat, so its
tests run without Dagger.
"""

from __future__ import annotations


async def decide(bundle: dict, new_chat) -> str:
    """Return the envelope of the step decide as JSON.

    new_chat(model, system, *, effort, max_steps, max_tokens) returns the
    chat with the model, as chat.Chat does.
    """
    raise NotImplementedError("not implemented")
