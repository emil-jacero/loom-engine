"""The program of the workflows stub-item and stub-list.

It is the module of their process steps: it calls no model and no network.
The config of the step says what it does. rate gives a score to one item,
which is the question of the run: the first whole number in it, or else its
length. An item that starts with "fail" ends as invalid, and one that starts
with "sleep N" takes N seconds first. sort puts a list of scores in order.
After a change here, run `dagger generate -y`.
"""

from __future__ import annotations

import asyncio
import json
import re

from dagger import function, object_type
from dagger_clients.core import File


def envelope(outcome: str, output: dict | None = None, artifacts: list[dict] | None = None, error: str = "") -> str:
    """Return an envelope with no conversation, because no model took part."""
    return json.dumps(
        {
            "outcome": outcome,
            "output": output,
            "artifacts": artifacts or [],
            "conversations": [],
            "tool_calls": {},
            "error": error,
        }
    )


def rate(item: str) -> str:
    """Give one item its score, as data and as a note for a person."""
    if item.startswith("fail"):
        return envelope("invalid", error=f"the item {item!r} asks to fail")
    number = re.search(r"\d+", item)
    score = int(number.group()) if number else len(item)
    note = {
        "name": "note.md",
        "media_type": "text/markdown",
        "content": f"# {item}\n\nThe score is {score}.\n",
        "why": "The stub workflow writes a note for each item.",
    }
    return envelope("done", {"score": {"item": item, "score": score}}, [note])


def sort(scores: list[dict | None]) -> str:
    """Put the scores in order, the highest first."""
    known = [s for s in scores if s is not None]
    return envelope("done", {"sorted": sorted(known, key=lambda s: -s["score"])})


@object_type
class StubProgram:
    @function(cache="never")
    async def run(self, bundle: File) -> str:
        """Do what the config of the step says."""
        b = json.loads(await bundle.contents())
        if b["config"]["do"] == "sort":
            return sort(b["outputs"]["score"]["score"])
        item = b["input"]["question"]
        if wait := re.match(r"sleep (\d+)", item):
            await asyncio.sleep(int(wait.group(1)))
        return rate(item)
