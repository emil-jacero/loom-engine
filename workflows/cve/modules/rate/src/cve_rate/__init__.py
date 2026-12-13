"""The step module rate of the cve workflow: one CVE, one severity on the scale of Red Hat.

The workflow is the folder workflows/cve, the test bed of recall
(docs/milestones/2-feedback/recall-test.md). Its one agent step, rate,
reads one CVE, its id, its title and its text, and the lessons of the slot
recall, and stores the severity that it gives in rating.json. A person
corrects that severity as feedback.

The model gives its answer with one call of the tool answer, a function of
this object, so the answer has a JSON Schema, as in the choice workflow. The
step binds the module's client for itself with
`with_tools(..., except_=NOT_TOOLS)`, so its model sees only `answer`.

The function run takes the bundle and returns the envelope as a JSON string
(docs/program-design.md); the kernel calls it. The step itself is in step.py, so that its
tests run without Dagger. After a change of the function list, run
`dagger generate -y` twice: the list that Dagger reads is generated, and the
module's client for itself is one generation behind.
"""

from __future__ import annotations

import json

from dagger import function, object_type
from dagger_clients.core import File
from dagger_clients.cve_rate import cve_rate as this_module
from loom_role.chat import Chat

from . import step


@object_type
class CveRate:
    @function
    def answer(self, severity: str, reason: str) -> str:
        """Give your rating of the CVE. severity is one of low, moderate, important and critical. reason says why you give this severity, in one to three sentences."""
        # The step reads the arguments from the model's call, and checks them
        # there.
        return "The answer is received. The step checks it before it counts."

    @function(cache="never")
    async def run(self, bundle: File) -> str:
        """Rate the severity of the CVE of the run, and store it in rating.json."""
        return await step.rate(json.loads(await bundle.contents()), Chat, this_module())
