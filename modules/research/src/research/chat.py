"""One conversation with a model, run by the Dagger engine.

The engine makes the model calls, so this module holds no model key. A role
steps the conversation itself instead of calling `loop()`: `loop()` raises at
its cap and the conversation is lost, and a step that ends as limit still has
to hand over what was said.
"""

from __future__ import annotations

import asyncio

from dagger import QueryError
from dagger_clients.core import LLMMessage, core

# Dagger's errors for a reply that the token cap or the context window cut off.
CUT_OFF = ("model finished: max_tokens", "model finished: model_context_window_exceeded")


class Chat:
    def __init__(self, model: str, system: str, *, effort: str, max_steps: int, max_tokens: int):
        """max_steps caps the model calls of the whole conversation, and
        max_tokens the output of each call, thinking included."""
        self.model, self.system = model, system
        self.steps_left, self.max_tokens = max_steps, max_tokens
        self.llm = (
            core()
            .llm(model=model)
            .without_default_system_prompt()
            .with_system_prompt(system)
            .with_reasoning_effort(effort)
        )

    async def send(self, prompt: str) -> str | None:
        """Send a prompt and return the model's reply.

        The model is called until it has no tool call left to answer. None
        means the budget ran out first: the step cap, or a cut-off reply.
        """
        self.llm = self.llm.with_prompt(prompt)
        while await self.llm.has_pending():
            if self.steps_left == 0:
                return None
            self.steps_left -= 1
            try:
                self.llm = await self.llm.step(max_tokens=self.max_tokens).sync()
            except QueryError as err:
                if any(reason in str(err) for reason in CUT_OFF):
                    return None
                raise
        return await self.llm.last_reply()

    async def conversation(self) -> dict:
        """Return the conversation as the envelope records it."""
        messages = await asyncio.gather(*[_message(m) for m in await self.llm.messages()])
        usage = {key: sum(m["usage"][key] for m in messages) for key in ("input", "output", "cache_read", "cache_write")}
        return {
            "model": self.model,
            "system": self.system,
            "tools": [],
            "messages": [m for m in messages if m["role"] != "system"],
            "usage": usage,
        }


async def _message(message: LLMMessage) -> dict:
    usage = message.token_usage()
    role, blocks, tokens_in, tokens_out, cache_read, cache_write = await asyncio.gather(
        message.role(),
        message.content(),
        usage.input_tokens(),
        usage.output_tokens(),
        usage.cached_token_reads(),
        usage.cached_token_writes(),
    )
    content = []
    for block in blocks:
        # The research slice adds the tool blocks. scope has no tools.
        kind, text = await asyncio.gather(block.kind(), block.text())
        content.append({"kind": kind.value.lower(), "text": text})
    return {
        "role": role.value.lower(),
        "content": content,
        "usage": {"input": tokens_in, "output": tokens_out, "cache_read": cache_read, "cache_write": cache_write},
    }
