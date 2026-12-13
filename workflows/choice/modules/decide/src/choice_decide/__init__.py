"""The step module decide of the choice workflow: one question with lettered options, one answer.

The workflow is the folder workflows/choice. Its one agent step, decide, reads
the question and the lessons of the slot recall, and stores the letter it picks
in answer.json. A person corrects that letter as feedback.

The model gives its answer with one call of the tool answer, a function of
this object, so the answer has a JSON Schema (design V1 of the change
add-choice-workflow). The step binds the module's client for itself with
`with_tools(..., except_=NOT_TOOLS)`, so its model sees only `answer`.

The function run takes the bundle and returns the envelope as a JSON string
(docs/program-design.md); the kernel calls it. The step itself is in step.py,
so that its tests run without Dagger. After a change of the function list, run
`dagger generate -y` twice: the list that Dagger reads is generated, and the
module's client for itself is one generation behind.
"""

from __future__ import annotations

import json

from dagger import function, object_type
from dagger_clients.choice_decide import choice_decide as this_module
from dagger_clients.core import File
from loom_role.chat import Chat

from . import step


@object_type
class ChoiceDecide:
    @function
    def answer(self, choice: str, reason: str) -> str:
        """Give your answer to the question. choice is the letter of the option you pick, one of the letters that the question offers. reason says why you pick this option, in one to three sentences."""
        # The step reads the arguments from the model's call, and checks them
        # there: this function cannot know which letters the question offers.
        return "The answer is received. The step checks it before it counts."

    @function(cache="never")
    async def run(self, bundle: File) -> str:
        """Pick one option of the question of the run, and store it in answer.json."""
        return await step.decide(json.loads(await bundle.contents()), Chat, this_module())
