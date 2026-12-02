"""The CVE workflow module: one CVE, one severity on the scale of Red Hat.

The workflow is the test bed of recall (ADR 0017). Its one agent step, rate,
reads one CVE, its id, its title and its text, and the lessons of the slot
recall, and stores the severity that it gives in rating.json. A person
corrects that severity as feedback.

The model gives its answer with one call of the tool answer, a function of
this object, so the answer has a JSON Schema, as in the choice workflow.

Each step function takes the bundle and returns the envelope as a JSON
string (docs/program-design.md). The step rate is not built yet: it ends as
invalid and calls no model. After a change of the function list, run
`dagger generate -y` twice: the list that Dagger reads is generated, and the
module's client for itself is one generation behind.
"""

from __future__ import annotations

import json

from dagger import function, object_type
from dagger_clients.core import File

# The four values of the severity, on the scale of Red Hat, from the lowest.
SEVERITIES = ["low", "moderate", "important", "critical"]

TOPOLOGY = {
    "name": "cve-severity",
    # One agent step and no gate: a gate would make each run of a pass wait
    # for a person.
    "steps": [
        {"id": "rate", "kind": "agent", "function": "rate"},
    ],
    "feedback": {
        "artifacts": {
            # rating.json is {"ratings": [{"id": "rating", "severity": "<level>", "reason": "<text>"}]}.
            # A person corrects the severity of the one item.
            "rating.json": {
                "items": {"path": "ratings", "key": "id", "fields": {"severity": SEVERITIES}},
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
class Cve:
    @function
    def workflow(self) -> str:
        """Return the topology as JSON."""
        return json.dumps(TOPOLOGY)

    @function
    def answer(self, severity: str, reason: str) -> str:
        """Give your rating of the CVE. severity is one of low, moderate, important and critical. reason says why you give this severity, in one to three sentences."""
        # The step reads the arguments from the model's call, and checks them
        # there.
        return "The answer is received. The step checks it before it counts."

    @function(cache="never")
    async def rate(self, bundle: File) -> str:
        """Rate the severity of the CVE of the run, and store it in rating.json."""
        # The step is not built yet. It ends as invalid and asks no model.
        return json.dumps(
            {
                "outcome": "invalid",
                "output": {},
                "artifacts": [],
                "conversations": [],
                "tool_calls": {},
                "error": "the step rate is not built yet",
            }
        )
