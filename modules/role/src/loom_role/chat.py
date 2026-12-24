"""One conversation with a model, run by the Dagger engine.

The engine makes the model calls, so this module holds no model key. A role
steps the conversation itself instead of calling `loop()`: `loop()` raises at
its cap and the conversation is lost, and a step that ends as limit still has
to hand over what was said.

This file imports the Dagger SDK and the generated core client of the module
that imports the package, so no plain unit test loads it.
"""

from __future__ import annotations

import asyncio
import json
from collections.abc import Awaitable, Callable, Sequence

from dagger import QueryError
from dagger_clients.core import LLMContentBlock, LLMMessage, core

# Dagger's errors for a reply that the token cap or the context window cut off.
CUT_OFF = ("model finished: max_tokens", "model finished: model_context_window_exceeded")


class Chat:
    def __init__(
        self,
        model: str,
        system: str,
        *,
        effort: str,
        max_steps: int,
        max_tokens: int,
        tools=None,
        hide: tuple[str, ...] = (),
        more_tools: Sequence[tuple[object, Sequence[str]]] = (),
        tool_names: tuple[str, ...] = (),
        wrap_up: str = "",
        reserve: int = 0,
        stop: Callable[[object], Awaitable[str]] | None = None,
    ):
        """max_steps caps the model calls of the whole conversation, and
        max_tokens the output of each call, thinking included. A reply that
        max_tokens cuts off is asked for once more with twice the room, and
        the conversation keeps that room.

        tools is an object whose functions the model may call, except the
        ones in hide. more_tools holds each further such object, as a pair
        of the object and the names of its functions that are not for the
        model. The model gets the functions of every object together.
        tool_names is what the record says the model had. When only reserve
        calls are left and the model is still using tools, it gets the
        wrap_up prompt once, so that it replies while it still can.

        stop is called with the conversation after each model call that send
        makes. A text that it returns ends the conversation there, when the
        model is not done, and says why.
        """
        self.model, self.system, self.tool_names = model, system, list(tool_names)
        self.steps_left, self.max_tokens, self.cap = max_steps, max_tokens, max_tokens
        self.wrap_up, self.reserve = wrap_up, reserve
        self.stop = stop
        self.stopped = ""  # why send or call gave no reply
        self.read: tuple[object, list[dict]] | None = None  # the messages as last read, and their llm
        llm = core().llm(model=model).without_default_system_prompt().with_system_prompt(system)
        if tools is not None:
            llm = llm.with_tools(tools, except_=list(hide))
        for more, hidden in more_tools:
            llm = llm.with_tools(more, except_=list(hidden))
        self.llm = llm.with_reasoning_effort(effort)

    async def send(self, prompt: str) -> str | None:
        """Send a prompt and return the model's reply.

        The model is called until it has no tool call left to answer. None
        means the budget ran out first: the step cap, or a cut-off reply.
        stopped then says which.
        """
        self.llm = self.llm.with_prompt(prompt)
        first = True
        while await self.llm.has_pending():
            if self.steps_left == 0:
                self.stopped = "the cap on model calls was reached"
                return None
            if not first and self.wrap_up and self.steps_left <= self.reserve:
                # The tool results go to the model together with this prompt.
                self.llm, self.wrap_up = self.llm.with_prompt(self.wrap_up), ""
            first = False
            self.steps_left -= 1
            try:
                self.llm = await self.llm.step(max_tokens=self.max_tokens).sync()
            except QueryError as err:
                cut = [reason for reason in CUT_OFF if reason in str(err)]
                if not cut:
                    raise
                # Dagger gives no conversation with the cut-off reply in it, so
                # the same call can be made again. A reply that hit the cap gets
                # twice the room, once: without it the work so far is lost.
                if cut[0] != CUT_OFF[0] or self.max_tokens > self.cap or self.steps_left == 0:
                    self.stopped = f"a reply was cut off ({cut[0]})"
                    return None
                self.max_tokens *= 2
                continue
            if self.stop and (reason := await self.stop(self.llm)) and await self.llm.has_pending():
                self.stopped = reason
                return None
        return await self.llm.last_reply()

    async def call(self, prompt: str) -> list[tuple[str, dict]] | None:
        """Send a prompt, make one model call, and return the tool calls of its reply.

        A tool call is a pair, the name of the tool and its arguments. An
        empty list is a reply with no tool call. Dagger runs each tool
        itself, and the result of a tool is not handed back to the model
        here: that would be a second model call. It goes to the model with
        the next prompt, if there is one. None means the budget ran out
        first, as for send, and stopped says why.
        """
        before = len(await self.messages())
        self.llm = self.llm.with_prompt(prompt)
        while True:
            if self.steps_left == 0:
                self.stopped = "the cap on model calls was reached"
                return None
            self.steps_left -= 1
            try:
                self.llm = await self.llm.step(max_tokens=self.max_tokens).sync()
                break
            except QueryError as err:
                cut = [reason for reason in CUT_OFF if reason in str(err)]
                if not cut:
                    raise
                # As in send: the same call is made again, once, with twice the room.
                if cut[0] != CUT_OFF[0] or self.max_tokens > self.cap or self.steps_left == 0:
                    self.stopped = f"a reply was cut off ({cut[0]})"
                    return None
                self.max_tokens *= 2
        return [
            (block["tool"], block["arguments"])
            for message in (await self.messages())[before:]
            for block in message["content"]
            if block["kind"] == "tool_call"
        ]

    async def messages(self) -> list[dict]:
        """Return every message so far, as the envelope records them."""
        if self.read is None or self.read[0] is not self.llm:
            messages = await asyncio.gather(*[_message(m) for m in await self.llm.messages()])
            self.read = (self.llm, [m for m in messages if m["role"] != "system"])
        return self.read[1]

    async def tool_calls(self) -> list[tuple[str, dict]]:
        """Return the name and the arguments of each tool call the model made."""
        return [
            (block["tool"], block["arguments"])
            for message in await self.messages()
            for block in message["content"]
            if block["kind"] == "tool_call"
        ]

    async def conversation(self, name: str = "") -> dict:
        """Return the conversation as the envelope records it."""
        messages = await self.messages()
        usage = {key: sum(m["usage"][key] for m in messages) for key in ("input", "output", "cache_read", "cache_write")}
        record = {"model": self.model, "system": self.system, "tools": self.tool_names, "messages": messages, "usage": usage}
        return {"name": name, **record} if name else record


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
    return {
        "role": role.value.lower(),
        "content": await asyncio.gather(*[_block(b) for b in blocks]),
        "usage": {"input": tokens_in, "output": tokens_out, "cache_read": cache_read, "cache_write": cache_write},
    }


async def _block(block: LLMContentBlock) -> dict:
    kind = (await block.kind()).value.lower()
    if kind == "tool_call":
        tool, arguments, call_id = await asyncio.gather(block.tool_name(), block.arguments(), block.call_id())
        return {"kind": kind, "tool": tool, "arguments": json.loads(arguments or "{}"), "call_id": call_id}
    if kind == "tool_result":
        text, call_id, errored = await asyncio.gather(block.text(), block.call_id(), block.errored())
        return {"kind": kind, "call_id": call_id, "errored": errored, "text": text}
    return {"kind": kind, "text": await block.text()}
