"""A test step module that reads the snapshot folder that the kernel hands it.

A workflow folder of a test names this module as an agent step that names
the snapshot argument records (docs/snapshots.md), and the integration test
of the snapshot folder runs it. It calls no model. After a change here, run
`dagger generate -y`.
"""

from __future__ import annotations

import json

from dagger import function, object_type
from dagger_clients.core import Directory, File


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
class ReadSnapshot:
    @function(cache="never")
    async def run(self, bundle: File, records: Directory) -> str:
        """Return the workflow and the feedback ids of the snapshot folder.

        records is the snapshot folder of the run. The function reads the
        frozen file, snapshot.json, in it. The output holds the name of the
        workflow to learn from, and the id of each feedback record in the
        order of the file. The kernel hands every step the bundle, and this
        function makes no use of it.
        """
        snapshot = json.loads(await records.file("snapshot.json").contents())
        output = {
            "workflow": snapshot["workflow"],
            "feedback": [record["id"] for record in snapshot["feedback"]],
        }
        return envelope("run", output)
