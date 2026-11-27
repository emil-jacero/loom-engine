"""The stub workflow module: the real topology with canned envelopes.

It calls no model and no network, so the integration test and the restart
test are fast, free and repeatable. After a change here, run
`dagger generate -y`: the function list that Dagger reads is generated.

A question of the form "sleep N" makes `scope` wait N seconds first. The
stop test uses it to have a step that is still running when the kernel stops.

`probe` is the one function that calls a model. The topology does not name
it, so a run of the stub calls none. The integration test of the model proxy
calls it (ADR 0007).
"""

from __future__ import annotations

import asyncio
import json

from dagger import function, object_type
from dagger_clients.core import File, core

TOPOLOGY = {
    "name": "deep-research",
    "steps": [
        {"id": "scope", "kind": "agent", "function": "scope", "max_visits": 3},
        {
            "id": "plan",
            "kind": "gate",
            "answers": ["approve", "revise"],
            "continue_on": "approve",
            "jumps": [{"on": "revise", "to": "scope"}],
        },
        {"id": "research", "kind": "agent", "function": "research"},
        {"id": "write", "kind": "agent", "function": "write"},
    ],
    "feedback": {
        "scopes": {
            "sources": "Which sources the report uses, and how it cites them.",
            "style": "How the report is written and laid out.",
            "coverage": "Which parts of the question the report answers, and which it misses.",
        },
        "artifacts": {"report.md": {"ratings": {"overall": {"scale": [1, 5], "pass": 4}, "useful": "thumbs"}}},
    },
}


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
class Stub:
    @function
    def workflow(self) -> str:
        """Return the topology as JSON."""
        return json.dumps(TOPOLOGY)

    @function(cache="never")
    async def scope(self, bundle: File) -> str:
        """Return a canned plan for the bundle's question."""
        b = await read(bundle)
        question = b["input"]["question"]
        if question.startswith("sleep "):
            await asyncio.sleep(float(question.removeprefix("sleep ")))
        angle = {"question": f"What is known about: {question}", "why": "It is the question."}
        answer = b.get("answer") or {}
        if answer.get("answer") == "revise":
            angle["why"] = f"Revised after the comment: {answer.get('comment', '')}"
        return envelope("scope", {"angles": [angle]})

    @function(cache="never")
    async def research(self, bundle: File) -> str:
        """Return one canned finding for each angle of the plan."""
        b = await read(bundle)
        findings = [
            {"claim": f"A canned claim for: {a['question']}", "url": "https://example.com/", "quote": "A canned quote."}
            for a in b["outputs"]["scope"]["angles"]
        ]
        return envelope("research", {"findings": findings})

    @function(cache="never")
    async def write(self, bundle: File) -> str:
        """Return a canned report built from the findings."""
        b = await read(bundle)
        lines = [f"# {b['input']['question']}", "", "A canned report.", ""]
        lines += [f"- {f['claim']} ({f['url']})" for f in b["outputs"]["research"]["findings"]]
        report = "\n".join(lines) + "\n"
        return envelope(
            "write",
            {"title": b["input"]["question"]},
            [{"name": "report.md", "media_type": "text/markdown", "content": report}],
        )

    @function(cache="never")
    async def probe(self, bundle: File) -> str:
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
        return envelope("probe", {"reply": await llm.last_reply(), "steps": steps, "calls": calls})
