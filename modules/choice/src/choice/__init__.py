"""The choice workflow module: one question with lettered options, one answer.

The workflow is a test bed for recall. Its one agent step, decide, reads the
question and the lessons of the slot recall, and stores the letter it picks
in answer.json. A person corrects that letter as feedback.

`decide` is still a stub: section 3 of the change add-choice-workflow fills
it in, and until then it raises NotImplementedError. After a change of the
function list, run `dagger generate -y`: the list that Dagger reads is
generated.
"""

from __future__ import annotations

import json

from dagger import function, object_type
from dagger_clients.core import File

# The letters under which a question offers its options.
LETTERS = ["a", "b", "c", "d"]

TOPOLOGY = {
    "name": "choice",
    # One agent step and no gate: a gate would make each run of a pass wait
    # for a person.
    "steps": [
        {"id": "decide", "kind": "agent", "function": "decide"},
    ],
    "feedback": {
        "artifacts": {
            # answer.json is {"answers": [{"id": "choice", "choice": "<letter>", "reason": "<text>"}]}.
            # A person corrects the letter of the one item.
            "answer.json": {
                "items": {"path": "answers", "key": "id", "fields": {"choice": LETTERS}},
            }
        },
    },
    # A run reads one revision of a project artifact through this slot,
    # bound with --slot recall=<project artifact> at loom start (ADR 0011).
    "slots": {
        "recall": {"description": "The lessons of earlier runs: a JSON object with a list lessons. The role puts the text of each lesson into its prompt."},
    },
}


@object_type
class Choice:
    @function
    def workflow(self) -> str:
        """Return the topology as JSON."""
        return json.dumps(TOPOLOGY)

    @function(cache="never")
    async def decide(self, bundle: File) -> str:
        """Return the envelope of the step decide."""
        raise NotImplementedError("not implemented")
