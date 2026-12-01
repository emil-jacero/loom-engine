"""The recall workflow module: it distills the feedback of one workflow into lessons (ADR 0012).

A person starts a run with `loom start modules/recall <workflow> --slot
recall=<project artifact>`. The question names the workflow to learn from,
and the kernel hands the step its snapshot folder. The step distill reads
the earlier lessons through the slot recall and writes the next revision.

The step itself stands in the plain file step.py, so that its tests run
without Dagger. The Dagger function distill wires it to the engine: it reads
the bundle, copies the snapshot folder into the module's own file system
through the Dagger API, so that the step reads one file at a time by its
path, and binds the snapshot tools of modules/snapshot to the same folder as
the tools of the chat. The topology stands in topology.py. After a change of
the function list, run `dagger generate -y`: the list that Dagger reads is
generated.
"""

from __future__ import annotations

import json
import posixpath
import tempfile
from collections.abc import Callable
from pathlib import Path

from dagger import function, object_type
from dagger_clients.core import Directory, File
from dagger_clients.snapshot import snapshot
from loom_role.chat import Chat

from . import step
from .topology import TOPOLOGY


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
class Recall:
    @function
    def workflow(self) -> str:
        """Return the topology as JSON."""
        return json.dumps(TOPOLOGY)

    @function(cache="never")
    async def distill(self, bundle: File, folder: Directory) -> str:
        """Distill the feedback of the snapshot folder into the next revision of the lessons."""
        data = json.loads(await bundle.contents())
        with tempfile.TemporaryDirectory() as top:
            await folder.export(top)
            return await step.distill(data, reader(Path(top)), Chat, snapshot(folder))
