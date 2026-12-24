"""The programs of the workflow advisories: they decide what needs no model.

It is the module of its process steps. The config of the step says which one
runs: match compares an advisory with what the project runs, and file writes
the score or asks a person first. The steps themselves are in files of their own, so that their tests run without Dagger.
After a change here, run `dagger generate -y`.
"""

from __future__ import annotations

import json

from dagger import function, object_type
from dagger_clients.core import File

from .file import file
from .match import match

STEPS = {"match": match, "file": file}


@object_type
class AdvisoriesProgram:
    @function(cache="never")
    async def run(self, bundle: File) -> str:
        """Run the program that the config of the step names."""
        b = json.loads(await bundle.contents())
        return STEPS[b["config"]["do"]](b)
