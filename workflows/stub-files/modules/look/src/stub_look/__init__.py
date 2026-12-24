"""The step look of the workflow stub-files, which reads files that are no text.

It calls no model and no network. For each file that it takes, it gives the
digest and the size, as it finds them in its folder. After a
change here, run `dagger generate -y`.
"""

from __future__ import annotations

import hashlib
import json
from pathlib import Path

from dagger import function, object_type
from dagger_clients.core import Directory, File


def seen(path: Path) -> dict:
    """What the step sees of one file."""
    digest = hashlib.sha256()
    size = 0
    with path.open("rb") as file:
        while data := file.read(1 << 20):
            digest.update(data)
            size += len(data)
    return {"sha256": digest.hexdigest(), "size": size}


@object_type
class StubLook:
    @function(cache="never")
    async def run(self, bundle: File, files: Directory) -> str:
        """Say what stands in each file that the step takes."""
        b = json.loads(await bundle.contents())
        await files.export("files")
        taken = {name: thing for things in b.get("files", {}).values() for name, thing in things.items()}
        taken |= {name: memory for name, memory in b.get("memory", {}).items() if "path" in memory}
        return json.dumps(
            {
                "outcome": "done",
                "output": {"seen": {name: seen(Path("files") / thing["path"]) for name, thing in taken.items()}},
                "artifacts": [],
                "conversations": [],
                "tool_calls": {},
                "error": "",
            }
        )
