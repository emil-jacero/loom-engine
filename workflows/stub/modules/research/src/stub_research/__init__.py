"""The canned research step module of workflows/stub.

It calls no model and no network. It returns one canned finding for each
angle of the plan. After a change here, run `dagger generate -y`.
"""

from __future__ import annotations

import json

from dagger import function, object_type
from dagger_clients.core import File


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


@object_type
class StubResearch:
    @function(cache="never")
    async def run(self, bundle: File) -> str:
        """Return one canned finding for each angle of the plan."""
        b = json.loads(await bundle.contents())
        findings = [
            {"claim": f"A canned claim for: {a['question']}", "url": "https://example.com/", "quote": "A canned quote."}
            for a in b["outputs"]["scope"]["angles"]
        ]
        return envelope("research", {"findings": findings})
