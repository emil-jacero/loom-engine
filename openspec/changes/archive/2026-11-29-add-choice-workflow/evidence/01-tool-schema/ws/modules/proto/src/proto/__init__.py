"""PROTOTYPE, throwaway. Never fold this into product code.

Question: how does Dagger send a bound tool's arguments to the model, and can
a role read one tool call after one model call?

probe(which, mode) makes one conversation with a tool object bound:
  which: "self"  -> this module's own object, through the module's client for itself
         "desk"  -> the object of the second module, modules/desk
         "none"  -> no with_tools call
  mode:  "one"   -> one step(), then stop
         "loop"  -> step() while has_pending(), as the product's chat.send does (at most 4)
         "retry" -> one step(), then a second prompt (a failed check that goes back) and one more step()
It returns what it saw after each step.
"""

from __future__ import annotations

import asyncio
import enum
import json

from dagger import enum_type, function, object_type
from dagger_clients.core import core
from dagger_clients.desk import desk
from dagger_clients.proto import proto

# The functions of this object that are not for a model.
NOT_TOOLS = ["probe", "answerText"]


@enum_type
class Letter(enum.Enum):
    """The letter of an option."""

    A = "a"
    B = "b"
    C = "c"
    D = "d"


@object_type
class Proto:
    @function
    def answer(self, choice: Letter, reason: str) -> str:
        """Give your answer: the letter of the option you pick, and why."""
        return json.dumps({"tool_ran": True, "choice": choice.value, "reason": reason})

    @function
    def answer_text(self, choice: str, reason: str) -> str:
        """Give your answer: the letter of the option you pick, as a text, and why."""
        return json.dumps({"tool_ran": True, "choice": choice, "reason": reason})

    @function(cache="never")
    async def probe(self, which: str, mode: str) -> str:
        """Run one conversation and return what was seen after each step."""
        llm = core().llm(model="claude-sonnet-5-5").without_default_system_prompt().with_system_prompt("PROTOTYPE system prompt.")
        if which == "self":
            llm = llm.with_tools(proto(), except_=NOT_TOOLS)
        elif which == "selftext":
            llm = llm.with_tools(proto(), except_=["probe", "answer"])
        elif which == "desk":
            llm = llm.with_tools(desk())
        llm = llm.with_reasoning_effort("high").with_prompt("Pick one option: a) red b) blue.")
        seen = [{"before": True, "has_pending": await llm.has_pending()}]
        steps = 0
        limit = 4 if mode == "loop" else 1
        while await llm.has_pending() and steps < limit:
            steps += 1
            try:
                llm = await llm.step(max_tokens=1000).sync()
            except Exception as err:  # noqa: BLE001 the prototype reports every error
                seen.append({"step": steps, "error": str(err)[:1500]})
                break
            seen.append({"step": steps, "has_pending": await llm.has_pending(), "messages": await _messages(llm)})
        if mode == "retry":
            llm = llm.with_prompt("Your reply did not pass the check. Call answer again.")
            steps += 1
            llm = await llm.step(max_tokens=1000).sync()
            seen.append({"step": steps, "has_pending": await llm.has_pending(), "messages": await _messages(llm)})
        try:
            last = await llm.last_reply()
        except Exception as err:  # noqa: BLE001
            last = f"ERROR {err}"[:500]
        return json.dumps({"which": which, "mode": mode, "steps": steps, "last_reply": last, "seen": seen}, indent=1)


async def _messages(llm) -> list[dict]:
    return [m for m in await asyncio.gather(*[_message(m) for m in await llm.messages()]) if m["role"] != "system"]


async def _message(message) -> dict:
    role, blocks = await asyncio.gather(message.role(), message.content())
    return {"role": role.value.lower(), "content": await asyncio.gather(*[_block(b) for b in blocks])}


async def _block(block) -> dict:
    kind = (await block.kind()).value.lower()
    if kind == "tool_call":
        tool, arguments, call_id = await asyncio.gather(block.tool_name(), block.arguments(), block.call_id())
        return {"kind": kind, "tool": tool, "arguments": arguments, "call_id": call_id}
    if kind == "tool_result":
        text, call_id, errored = await asyncio.gather(block.text(), block.call_id(), block.errored())
        return {"kind": kind, "call_id": call_id, "errored": errored, "text": text}
    return {"kind": kind, "text": await block.text()}
