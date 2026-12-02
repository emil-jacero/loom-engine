"""The step rate: it offers the model the tool answer, asks for one call of it, checks the answer and returns the envelope.

The step takes the bundle as a dict, a function that makes the chat and the
object that holds the tool, so its tests run without Dagger.
"""

from __future__ import annotations


async def rate(bundle: dict, new_chat, tools=None) -> str:
    """Return the envelope of the step rate as JSON.

    new_chat(model, system, *, effort, max_steps, max_tokens, tools, hide,
    tool_names) returns the chat with the model, as chat.Chat does. tools is
    the object whose functions the model may call: the module's client for
    itself.
    """
    raise NotImplementedError("the step rate is not built yet")
