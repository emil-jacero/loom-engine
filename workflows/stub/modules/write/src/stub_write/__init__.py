"""The canned write step module of workflows/stub.

It calls no model and no network. It builds a canned report.md from the
findings of the research step. After a change here, run `dagger generate -y`.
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
class StubWrite:
    @function(cache="never")
    async def run(self, bundle: File) -> str:
        """Return a canned report built from the findings."""
        b = json.loads(await bundle.contents())
        lines = [f"# {b['input']['question']}", "", "A canned report.", ""]
        lines += [f"- {f['claim']} ({f['url']})" for f in b["outputs"]["research"]["findings"]]
        report = "\n".join(lines) + "\n"
        return envelope(
            "write",
            {"title": b["input"]["question"]},
            [
                {
                    "name": "report.md",
                    "media_type": "text/markdown",
                    "content": report,
                    "why": "The stub workflow writes a canned report.",
                    "facts": {"workflow": "stub"},
                }
            ],
        )
