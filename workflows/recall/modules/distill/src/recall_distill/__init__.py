"""The step module distill of the recall workflow: it distills the feedback of one workflow into lessons (ADR 0012).

The workflow is the folder workflows/recall. A person starts a run with
`loom start recall <workflow> --memory recall=<project artifact>`. The question names the workflow to learn from,
and the kernel hands the step its snapshot folder. The step distill reads
the earlier lessons through the memory recall and writes the next revision.

The model gives its reply as calls of the six reply tools keep, change,
drop, newLesson, link and setAside, which are functions of this object, so
each entry of the reply has a JSON Schema (design V1 of the change
add-recall). A reply tool changes nothing: the step reads the arguments from
the calls of the conversation and checks the reply whole.

The step itself stands in the plain file step.py, so that its tests run
without Dagger. The Dagger function run wires it to the engine: it reads
the bundle, copies the snapshot folder into the module's own file system
through the Dagger API, so that the step reads one file at a time by its
path, and gives the chat two tool objects: the snapshot tools of
modules/snapshot over the same folder, and the module's client for itself,
which holds the reply tools. The kernel calls run and the role hides it from
the model (step.NOT_TOOLS). The topology is the manifest
workflows/recall/workflow.json. After a
change of the function list, run `dagger generate -y` twice: the list that
Dagger reads is generated, and the module's client for itself is one
generation behind.
"""

from __future__ import annotations

import json
import posixpath
import tempfile
from collections.abc import Callable
from pathlib import Path

from dagger import function, object_type
from dagger_clients.core import Directory, File
from dagger_clients.recall_distill import recall_distill as this_module
from dagger_clients.snapshot import snapshot
from loom_role.chat import Chat

from . import step

# What each reply tool answers. The step reads the arguments from the model's
# call, and checks them there with the whole reply: one call cannot know the
# other calls, the earlier lessons or the records of the frozen file.
RECEIVED = "The call is received. Code checks it with your whole reply when you end your turn."


def reader(top: Path) -> Callable[[str], str]:
    """Return a function that reads one file of the folder at top by its path from the top of the folder.

    It raises FileNotFoundError for a path that leaves the folder or that
    names no file of it, as the step expects of a file that is missing.
    """

    def read_file(path: str) -> str:
        inner = posixpath.normpath(path)
        if path.startswith("/") or inner == "." or inner == ".." or inner.startswith("../"):
            raise FileNotFoundError(f"{path}: the snapshot folder holds no such file")
        try:
            return (top / inner).read_text(encoding="utf-8")
        except IsADirectoryError:
            raise FileNotFoundError(f"{path}: the snapshot folder holds no such file") from None

    return read_file


@object_type
class RecallDistill:
    @function
    def keep(self, lesson: str) -> str:
        """Keep an earlier lesson as it is. lesson is the id of the earlier lesson."""
        return RECEIVED

    @function
    def change(
        self,
        lesson: str,
        reason: str,
        observed: str = "",
        why: str = "",
        scope: str = "",
        text: str = "",
        expects: str = "",
    ) -> str:
        """Change an earlier lesson. lesson is the id of the earlier lesson, and reason says why you change it. Give the new value of one or more of observed, why, scope, text and expects, and leave out each one that stays as it is. The lesson keeps its id and its records."""
        return RECEIVED

    @function
    def drop(self, lesson: str, reason: str) -> str:
        """Drop an earlier lesson, so that no later run reads it. lesson is the id of the earlier lesson, and reason says why you drop it."""
        return RECEIVED

    @function
    def new_lesson(
        self,
        observed: str,
        why: str,
        scope: str,
        records: list[str],
        text: str,
        expects: str,
        id: str = "",  # noqa: A002 - the spec recall-workflow names the argument
    ) -> str:
        """Make a new lesson. observed says what the feedback shows. why is your guess about the cause. scope says where the lesson applies. records holds the id of each record of the frozen file that the lesson rests on, at least one. text is the text that the roles of the workflow read in every later run. expects is your prediction of what the text will change. Leave id out: code gives the lesson its id. Only after a revise, give the id that the earlier draft gave to this lesson, so that the lesson keeps it."""
        return RECEIVED

    @function
    def link(self, record: str, lesson: str) -> str:
        """Link a record to an earlier lesson that you do not drop: the record is one more case of that lesson. record is the id of a record of the frozen file, and lesson is the id of the earlier lesson."""
        return RECEIVED

    @function
    def set_aside(self, record: str, reason: str) -> str:
        """Set a record aside, so that no lesson is made of it. record is the id of a record of the frozen file, and reason says why, for example that the record fits one result only."""
        return RECEIVED

    @function(cache="never")
    async def run(self, bundle: File, folder: Directory) -> str:
        """Distill the feedback of the snapshot folder into the next revision of the lessons."""
        data = json.loads(await bundle.contents())
        with tempfile.TemporaryDirectory() as top:
            await folder.export(top)
            return await step.distill(data, reader(Path(top)), Chat, snapshot(folder), this_module())
