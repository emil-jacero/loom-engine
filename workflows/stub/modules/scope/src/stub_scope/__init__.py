"""The canned scope step module of workflows/stub.

It calls no model and no network. It returns a canned plan and plan.md,
and echoes any bundle.config object in output["config"] for tests.
After a change here, run `dagger generate -y`.
"""

from __future__ import annotations

import asyncio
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


def render_plan(plan: dict) -> str:
    """Return plan.md: each angle's question, and its reason after it."""
    lines = ["# The plan", ""]
    for n, angle in enumerate(plan["angles"], 1):
        question = " ".join(angle["question"].split())
        lines += [f"## {n}. {question}", "", f"Why: {angle['why']}", ""]
    return "\n".join(lines)


@object_type
class StubScope:
    @function(cache="never")
    async def run(self, bundle: File) -> str:
        """Return a canned plan for the bundle's question, and plan.md."""
        b = json.loads(await bundle.contents())
        question = b["input"]["question"]
        if question.startswith("sleep "):
            await asyncio.sleep(float(question.removeprefix("sleep ")))
        angle = {"question": f"What is known about: {question}", "why": "It is the question."}
        answer = b.get("answer") or {}
        if answer.get("answer") == "revise":
            angle["why"] = f"Revised after the comment: {answer.get('comment', '')}"
        plan: dict = {"angles": [angle]}
        if "config" in b and b["config"] is not None:
            plan["config"] = b["config"]
        return envelope(
            "scope",
            plan,
            [
                {
                    "name": "plan.md",
                    "media_type": "text/markdown",
                    "content": render_plan(plan),
                    "why": "The stub workflow writes a canned plan.",
                }
            ],
        )
