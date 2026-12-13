"""A test step module that asks the model the question of its bundle.

It is the one test module that calls a model. The integration test of the
model proxy runs it with a stand-in for the model (ADR 0007). After a change
here, run `dagger generate -y`.
"""

from __future__ import annotations

import json

from dagger import function, object_type
from dagger_clients.core import File, core


def envelope(step: str, output: dict, artifacts: list[dict] | None = None) -> str:
    """Return a canned envelope that ends as done."""
    conversation = {
        "model": "stub",
        "system": f"You are the canned {step} step.",
        "tools": [],
        "messages": [
            {"role": "user", "content": "The bundle."},
            {"role": "assistant", "content": json.dumps(output)},
        ],
        "usage": {"input": 0, "output": 0, "cache_read": 0, "cache_write": 0},
    }
    return json.dumps(
        {
            "outcome": "done",
            "output": output,
            "artifacts": artifacts or [],
            "conversations": [conversation],
            "tool_calls": {"search": 0, "fetch": 0},
            "error": "",
        }
    )


async def read(bundle: File) -> dict:
    return json.loads(await bundle.contents())


@object_type
class Probe:
    @function(cache="never")
    async def run(self, bundle: File) -> str:
        """Ask the model the bundle's question and return what it did."""
        b = await read(bundle)
        llm = core().llm(model="claude-haiku-5-5").without_default_system_prompt().with_prompt(b["input"]["question"])
        steps = 0
        while await llm.has_pending() and steps < 4:
            llm = await llm.step().sync()
            steps += 1
        calls = [
            await block.tool_name()
            for message in await llm.messages()
            for block in await message.content()
            if "TOOL_CALL" in str(await block.kind())
        ]
        return envelope("run", {"reply": await llm.last_reply(), "steps": steps, "calls": calls})
