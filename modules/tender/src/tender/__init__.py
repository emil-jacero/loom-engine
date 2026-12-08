"""The tender workflow module: one public procurement notice, one of four bins.

The workflow is the test bed of the policy test of recall
(docs/milestones/2-feedback/policy-test.md). Its one agent step, sort,
reads one notice, its id, its title, its text and its fields, and the
lessons of the slot recall, and stores the bin that it gives in bin.json. A
person corrects that bin as feedback.

The model gives its answer with one call of the tool answer, a function of
this object, so the answer has a JSON Schema, as in the CVE workflow. The
step binds the module's client for itself with
`with_tools(..., except_=NOT_TOOLS)`, so its model sees only `answer`.

Each step function takes the bundle and returns the envelope as a JSON
string (docs/program-design.md). The step itself is in step.py, so that its
tests run without Dagger. After a change of the function list, run
`dagger generate -y` twice: the list that Dagger reads is generated, and the
module's client for itself is one generation behind.
"""

from __future__ import annotations

import json

from dagger import function, object_type
from dagger_clients.core import File
from dagger_clients.tender import tender as this_module
from loom_role.chat import Chat

from . import step
from .prompts import BINS

TOPOLOGY = {
    "name": "tender-sort",
    # One agent step and no gate: a gate would make each run of a round wait
    # for a person.
    "steps": [
        {"id": "sort", "kind": "agent", "function": "sort"},
    ],
    "feedback": {
        "artifacts": {
            # bin.json is {"bins": [{"id": "bin", "bin": "<bin>", "reason": "<text>"}]}.
            # A person corrects the bin of the one item.
            "bin.json": {
                "items": {"path": "bins", "key": "id", "fields": {"bin": BINS}},
            }
        },
    },
    # A run reads one revision of a project artifact through this slot,
    # bound with --slot recall=<project artifact> at loom start (the spec workflow-slots).
    "slots": {
        "recall": {"description": "The lessons of earlier runs: a JSON object with a list lessons. The role puts the text of each lesson into its prompt."},
    },
}


@object_type
class Tender:
    @function
    def workflow(self) -> str:
        """Return the topology as JSON."""
        return json.dumps(TOPOLOGY)

    @function
    def answer(self, bin: str, reason: str) -> str:
        """Give your bin for the notice. bin is one of alder, birch, cedar and maple. reason says why you give this bin, in one to three sentences."""
        # The step reads the arguments from the model's call, and checks them
        # there.
        return "The answer is received. The step checks it before it counts."

    @function(cache="never")
    async def sort(self, bundle: File) -> str:
        """Sort the notice of the run into one of four bins, and store it in bin.json."""
        return await step.sort(json.loads(await bundle.contents()), Chat, this_module())
