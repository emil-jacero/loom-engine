"""The recall workflow module: it distills the feedback of one workflow into lessons (ADR 0012).

A person starts a run with `loom start modules/recall <workflow> --slot
recall=<project artifact>`. The question names the workflow to learn from,
and the kernel hands the step its snapshot folder. The step distill reads
the earlier lessons through the slot recall and writes the next revision.

The step itself stands in the plain file step.py. The Dagger function distill
does not call it yet: it returns the outcome invalid and calls no model. The
topology stands in topology.py, so that its tests run without Dagger. After a change of the function list, run `dagger generate -y`: the
list that Dagger reads is generated.
"""

from __future__ import annotations

import json

from dagger import function, object_type
from dagger_clients.core import Directory, File
from loom_role.role import envelope

from .topology import TOPOLOGY


@object_type
class Recall:
    @function
    def workflow(self) -> str:
        """Return the topology as JSON."""
        return json.dumps(TOPOLOGY)

    @function(cache="never")
    async def distill(self, bundle: File, folder: Directory) -> str:
        """Distill the feedback of the snapshot folder into the next revision of the lessons."""
        return envelope("invalid", error="the step distill is not built yet")
