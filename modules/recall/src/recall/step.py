"""The step distill (section 9 of the change add-recall). Compile-only stub: the code writer of slice S9 fills it.

This file imports nothing of Dagger, so its tests run without an engine.
"""

from __future__ import annotations

from collections.abc import Callable


async def distill(bundle: dict, read_file: Callable[[str], str], new_chat, tools=None) -> str:
    """Return the envelope of the step distill as JSON.

    read_file reads one file of the snapshot folder by its path. new_chat
    makes the chat with the model, as chat.Chat does, and tools is the
    object whose functions the model may call: the snapshot tools.
    """
    raise NotImplementedError("the step distill is not built yet")
