"""PROTOTYPE, throwaway. Never fold this into product code.

Question: what does Dagger send to the model as the input_schema of a bound
function whose arguments are lists, lists of objects or optional, and can a
role read several tool calls of one model reply?

probe(bind, shelf_at, mode, mcp) makes one conversation:
  bind:  the functions of this object that the model sees, by their
         camel-case names, split by commas. Every other function goes into
         except_. Empty: this object is not bound.
  shelf_at: "before" or "after" binds the object of the second module,
         modules/shelf, before or after this object. "only" binds it alone.
  mode:  "one"  -> one step(), then stop
         "loop" -> step() while has_pending() (at most 4)
  mcp:   true adds an MCP server with one tool, reply, whose schema is
         nested (mcp_server.py), through with_mcp_server.
It returns what it saw after each step.
"""

from __future__ import annotations

import asyncio
import enum
import json
import pathlib

from dagger import enum_type, field, function, object_type
from dagger_clients.core import JSON, core
from dagger_clients.proto import proto
from dagger_clients.shelf import shelf

# The base image of the Python SDK (sdk/entrypoint/build.dang), which the engine already holds.
IMAGE = "python:3.14-slim@sha256:9aaa474097d094040649f2162a627c0049b408f52138d980916788d80f04802f"

# Every function of the object Proto, by the name that Dagger gives it.
ALL = [
    "probe", "makeEntry",
    "tags", "grid",
    "byObject", "oneObject", "byJson", "byJsonList",
    "opt",
    "keep", "change", "drop", "newLesson", "link", "setAside",
]


@enum_type
class Letter(enum.Enum):
    """The letter of an option."""

    A = "a"
    B = "b"


@object_type
class Entry:
    """One decision about an earlier lesson."""

    lesson: str = field()
    decision: str = field()
    reason: str = field(default="")


def _ran(**arguments) -> str:
    return json.dumps({"tool_ran": True, **arguments})


@object_type
class Proto:
    # Part 1: lists of plain values.

    @function
    def tags(self, records: list[str]) -> str:
        """Name the records."""
        return _ran(records=records)

    @function
    def grid(self, rows: list[list[str]], counts: list[int], flags: list[bool], letters: list[Letter]) -> str:
        """Lists of lists, of numbers, of booleans and of enum members."""
        return _ran(rows=rows, counts=counts, flags=flags, letters=[letter.value for letter in letters])

    # Part 2: lists of objects, each way that the SDK takes.

    @function
    def make_entry(self, lesson: str, decision: str, reason: str = "") -> Entry:
        """Make one entry."""
        return Entry(lesson=lesson, decision=decision, reason=reason)

    @function
    async def by_object(self, entries: list[Entry]) -> str:
        """Give the decisions as a list of objects of the module."""
        return _ran(entries=[{"lesson": e.lesson, "decision": e.decision, "reason": e.reason} for e in entries])

    @function
    async def one_object(self, entry: Entry) -> str:
        """Give one decision as an object of the module."""
        return _ran(entry={"lesson": entry.lesson, "decision": entry.decision, "reason": entry.reason})

    @function
    def by_json(self, entries: JSON) -> str:
        """Give the decisions as one JSON value."""
        return _ran(python_type=type(entries).__name__, entries=str(entries))

    @function
    def by_json_list(self, entries: list[JSON]) -> str:
        """Give the decisions as a list of JSON values."""
        return _ran(python_types=[type(e).__name__ for e in entries], entries=[str(e) for e in entries])

    # Part 3: optional arguments.

    @function
    def opt(
        self,
        lesson: str,
        reason: str = "",
        text: str | None = None,
        count: int = 3,
        flag: bool = False,
        records: list[str] | None = None,
        letter: Letter | None = None,
    ) -> str:
        """One required argument and six optional ones."""
        return _ran(lesson=lesson, reason=reason, text=text, count=count, flag=flag, records=records,
                    letter=letter.value if letter else None)

    # Part 5: the flat form, one tool per kind of entry.

    @function
    def keep(self, lesson: str) -> str:
        """Keep an earlier lesson as it is."""
        return _ran(keep=lesson)

    @function
    def change(
        self,
        lesson: str,
        reason: str,
        observed: str = "",
        why: str = "",
        scope: str = "",
        text: str = "",
        expects: str = "",
    ) -> str:
        """Change an earlier lesson. Give only the fields that change."""
        return _ran(change=lesson, reason=reason, observed=observed, why=why, scope=scope, text=text, expects=expects)

    @function
    def drop(self, lesson: str, reason: str) -> str:
        """Drop an earlier lesson."""
        return _ran(drop=lesson, reason=reason)

    @function
    def new_lesson(self, observed: str, why: str, scope: str, records: list[str], text: str, expects: str, id: str = "") -> str:
        """Write a new lesson from the records it names."""
        return _ran(new_lesson=id, observed=observed, why=why, scope=scope, records=records, text=text, expects=expects)

    @function
    def link(self, record: str, lesson: str) -> str:
        """Link a record to an earlier lesson that is kept."""
        return _ran(link=record, lesson=lesson)

    @function
    def set_aside(self, record: str, reason: str) -> str:
        """Set a record aside."""
        return _ran(set_aside=record, reason=reason)

    @function(cache="never")
    async def probe(self, bind: str = "", shelf_at: str = "", mode: str = "one", mcp: bool = False) -> str:
        """Run one conversation and return what was seen after each step."""
        llm = core().llm(model="claude-sonnet-5-5").without_default_system_prompt().with_system_prompt("PROTOTYPE system prompt.")
        folder = core().directory().with_new_file("a.txt", "the text of a.txt")
        shown = [name for name in bind.split(",") if name]
        if shelf_at in ("before", "only"):
            llm = llm.with_tools(shelf(folder))
        if shown:
            llm = llm.with_tools(proto(), except_=[name for name in ALL if name not in shown])
        if shelf_at == "after":
            llm = llm.with_tools(shelf(folder))
        if mcp:
            source = (pathlib.Path(__file__).parent / "mcp_server.py").read_text()
            server = core().container().from_(IMAGE).with_new_file("/mcp_server.py", source)
            llm = llm.with_mcp_server("reply", server.as_service(args=["python", "/mcp_server.py"]))
        llm = llm.with_reasoning_effort("high").with_prompt("PROTOTYPE prompt.")
        try:
            documented = await llm.tools()
        except Exception as err:  # noqa: BLE001 the prototype reports every error
            documented = f"ERROR {err}"[:1500]
        seen = []
        steps = 0
        limit = 4 if mode == "loop" else 1
        while await llm.has_pending() and steps < limit:
            steps += 1
            try:
                llm = await llm.step(max_tokens=1000).sync()
            except Exception as err:  # noqa: BLE001
                seen.append({"step": steps, "error": str(err)[:1500]})
                break
            seen.append({"step": steps, "has_pending": await llm.has_pending(), "messages": await _messages(llm)})
        try:
            last = await llm.last_reply()
        except Exception as err:  # noqa: BLE001
            last = f"ERROR {err}"[:500]
        # The tool calls as chat.Chat.call of loom-engine reads them: every tool_call block, in order.
        calls = [
            [block["tool"], block["arguments"]]
            for message in (seen[-1].get("messages", []) if seen else [])
            for block in message["content"]
            if block["kind"] == "tool_call"
        ]
        return json.dumps(
            {"bind": shown, "shelf_at": shelf_at, "mode": mode, "mcp": mcp, "steps": steps, "last_reply": last,
             "tool_calls_in_order": calls, "seen": seen, "llm_tools": documented},
            indent=1,
        )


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
        text, call_id, errored, inner = await asyncio.gather(block.text(), block.call_id(), block.errored(), block.content())
        seen = {"kind": kind, "call_id": call_id, "errored": errored, "text": text}
        if inner:  # the content that a tool returned after its text
            seen["content"] = await asyncio.gather(*[_block(b) for b in inner])
        return seen
    return {"kind": kind, "text": await block.text()}
