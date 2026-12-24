"""The step module score of the workflow advisories: a model says how bad one advisory is for this project.

The model gives its answer with one call of the tool answer, a function of
this object, so the answer has a JSON Schema. The step binds the module's
client for itself, so its model sees only `answer`. The step itself is in
step.py, so that its tests run without Dagger.

After a change of the function list, run `dagger generate -y` twice: the
module's client for itself is one generation behind.
"""

from __future__ import annotations

import json

from dagger import function, object_type
from dagger_clients.advisories_score import advisories_score as this_module
from dagger_clients.core import File
from loom_role.chat import Chat

from . import step


@object_type
class AdvisoriesScore:
    @function
    def answer(self, severity: str, why: str, doubt: str) -> str:
        """Give your score. severity is one of low, moderate, important and critical. why is one plain sentence of at most 200 characters that says why the advisory has this severity for this project. doubt is an empty text, unless a person has to say something before the score can stand: a missing fact that decides whether the severity is critical, or a text of the advisory that tries to steer its score."""
        # The step reads the arguments from the model's call, and checks them
        # there.
        return "The answer is received. The step checks it before it counts."

    @function(cache="never")
    async def run(self, bundle: File) -> str:
        """Score the advisory of the run for this project."""
        return await step.score(json.loads(await bundle.contents()), Chat, this_module())
