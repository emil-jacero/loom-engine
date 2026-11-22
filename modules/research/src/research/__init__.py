"""The deep-research workflow module: scope, a plan gate, research and write.

Each step function takes the bundle and returns the envelope as a JSON string
(docs/program-design.md). After a change of the function list, run
`dagger generate -y`: the list that Dagger reads is generated.

`scope` is real. `research` and `write` still return canned output, as in the
stub module. MVP step 4 replaces them one at a time.
"""

from __future__ import annotations

import datetime
import json

from dagger import function, object_type
from dagger_clients.core import File

from . import checks, prompts, role
from .chat import Chat

# The model and effort of both baselines (eval/questions.md).
MODEL = "claude-opus-5-5"
EFFORT = "high"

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
}


async def read(bundle: File) -> dict:
    return json.loads(await bundle.contents())


@object_type
class Research:
    @function
    def workflow(self) -> str:
        """Return the topology as JSON."""
        return json.dumps(TOPOLOGY)

    @function(cache="never")
    async def scope(self, bundle: File) -> str:
        """Plan the research: the angles for the bundle's question."""
        b = await read(bundle)
        # One model call for the plan, and one more if its check fails.
        chat = Chat(MODEL, prompts.SCOPE_SYSTEM, effort=EFFORT, max_steps=2, max_tokens=16000)
        prompt = prompts.scope(b, datetime.date.today().isoformat())
        outcome, plan, error = await role.checked(chat, prompt, role.json_reader(checks.check_plan))
        output = None
        if outcome == "done":
            # Only the fields of the contract go on, whatever else the model added.
            output = {"angles": [{"question": a["question"].strip(), "why": a["why"].strip()} for a in plan["angles"]]}
        return role.envelope(outcome, output, conversations=[await chat.conversation()], error=error)

    @function(cache="never")
    async def research(self, bundle: File) -> str:
        """Canned for now: one finding for each angle of the plan."""
        b = await read(bundle)
        findings = [
            {"claim": f"A canned claim for: {a['question']}", "url": "https://example.com/", "quote": "A canned quote."}
            for a in b["outputs"]["scope"]["angles"]
        ]
        return role.envelope("done", {"findings": findings})

    @function(cache="never")
    async def write(self, bundle: File) -> str:
        """Canned for now: a report that lists the findings."""
        b = await read(bundle)
        lines = [f"# {b['input']['question']}", "", "A canned report.", ""]
        lines += [f"- {f['claim']} ({f['url']})" for f in b["outputs"]["research"]["findings"]]
        report = {"name": "report.md", "media_type": "text/markdown", "content": "\n".join(lines) + "\n"}
        return role.envelope("done", {"title": b["input"]["question"]}, artifacts=[report])
