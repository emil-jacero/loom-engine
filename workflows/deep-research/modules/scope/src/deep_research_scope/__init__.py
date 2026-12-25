"""The step module scope of the deep-research workflow: plan the research.

run takes the bundle and returns the envelope as a JSON string
(docs/program-design.md). After a change of the function list, run
`dagger generate -y`: the list that Dagger reads is generated.
"""

from __future__ import annotations

import json

from dagger import function, object_type
from dagger_clients.core import File
from loom_role import role
from loom_role.chat import Chat

from . import checks, prompts
from .artifacts import plan_artifacts, plan_question

# The model and effort of both baselines (docs/milestones/1-mvp/questions.md).
MODEL = "claude-opus-5-5"
EFFORT = "high"


async def read(bundle: File) -> dict:
    return json.loads(await bundle.contents())


@object_type
class DeepResearchScope:
    @function(cache="never")
    async def run(self, bundle: File) -> str:
        """Plan the research: the angles for the bundle's question, and plan.md."""
        b = await read(bundle)
        # One model call for the plan, and one more if its check fails.
        chat = Chat(MODEL, prompts.SCOPE_SYSTEM, effort=EFFORT, max_steps=2, max_tokens=16000)
        prompt = prompts.scope(b, role.today(b))
        outcome, plan, error = await role.checked(chat, prompt, role.json_reader(checks.check_plan))
        output, artifacts = None, []
        if outcome == "done":
            # Only the fields of the contract go on, whatever else the model added.
            output = {"angles": [{"question": a["question"].strip(), "why": a["why"].strip()} for a in plan["angles"]]}
            artifacts = plan_artifacts(output, b.get("answer"))
            output["asks"] = plan_question(b["input"]["question"], output)
        return role.envelope(outcome, output, artifacts=artifacts, conversations=[await chat.conversation()], error=error)
