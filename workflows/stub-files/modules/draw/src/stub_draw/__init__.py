"""The step draw of the workflow stub-files, which hands over a picture.

It calls no model and no network. It draws a small bar chart as a PNG. When
the question of the run is a number of bytes, such as "1000000 bytes", it
writes a file of that size in its place, whose bytes only look like a PNG.
After a change here, run `dagger generate -y`.
"""

from __future__ import annotations

import hashlib
import json
import os
import re
import struct
import zlib
from pathlib import Path

from dagger import function, object_type
from dagger_clients.core import Directory, File, core

# What a module wrote is handed over from here: workdir reads below /scratch.
OUT = Path("/scratch/out")
SIGNATURE = b"\x89PNG\r\n\x1a\n"


def chart(values: list[int]) -> bytes:
    """Return a PNG with one bar for each value, 16 pixels wide."""
    height = max(values) + 1
    rows = b"".join(
        b"\x00" + b"".join((b"\x2a\x6f\xdb" if value >= height - row else b"\xff\xff\xff") * 16 for value in values)
        for row in range(height)
    )

    def part(name: bytes, data: bytes) -> bytes:
        return struct.pack(">I", len(data)) + name + data + struct.pack(">I", zlib.crc32(name + data))

    head = struct.pack(">IIBBBBB", 16 * len(values), height, 8, 2, 0, 0, 0)
    return SIGNATURE + part(b"IHDR", head) + part(b"IDAT", zlib.compress(rows)) + part(b"IEND", b"")


def write(path: Path, question: str) -> tuple[str, int]:
    """Write the picture, and return its digest and its size."""
    digest = hashlib.sha256()
    size = 0
    wanted = re.fullmatch(r"(\d+) bytes", question)
    with path.open("wb") as out:
        if wanted is None:
            parts = iter([chart([8, 21, 13, 34, 55])])
        else:
            left = int(wanted[1])
            step = 1 << 20
            parts = (os.urandom(min(step, left - at)) for at in range(0, left, step))
        for data in parts:
            out.write(data)
            digest.update(data)
            size += len(data)
    return digest.hexdigest(), size


@object_type
class StubDraw:
    @function(cache="never")
    async def run(self, bundle: File) -> Directory:
        """Return a folder with the envelope and the picture."""
        b = json.loads(await bundle.contents())
        folder = OUT
        folder.mkdir(parents=True)
        digest, size = write(folder / "chart.png", b["input"]["question"])
        envelope = {
            "outcome": "done",
            "output": {"drawn": {"sha256": digest, "size": size}},
            "artifacts": [
                {
                    "name": "chart.png",
                    "media_type": "image/png",
                    "why": "The stub workflow draws a chart.",
                }
            ],
            "conversations": [],
            "tool_calls": {},
            "error": "",
        }
        (folder / "envelope.json").write_text(json.dumps(envelope))
        return core().current_module().workdir("out")
