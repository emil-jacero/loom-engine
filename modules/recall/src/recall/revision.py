"""The next revision of the recall artifact, and the id of each new lesson.

Code builds the next revision from the earlier lessons and the checked reply
(assumptions A6 and A11 of the change add-recall), and gives each new lesson
an id that no revision and no earlier draft used (A12).

This file imports nothing of Dagger, so its tests run without an engine.
"""

from __future__ import annotations

from collections.abc import Callable


def new_ids(
    new_lessons: list[dict],
    frozen: dict,
    artifact: str,
    read_file: Callable[[str], str],
    used: int = 0,
) -> list[str]:
    """Return the id of each new lesson of the reply, in the order of the reply.

    frozen is the frozen file, artifact the name of the project artifact
    that the run bound to the slot recall, read_file a function that reads
    one file of the snapshot folder by its path, and used the highest number
    that the earlier draft of the same run used (0 in a first draft).
    """
    raise NotImplementedError


def next_revision(earlier: dict, reply: dict, ids: list[str]) -> str:
    """Return the JSON text of the next revision of the recall artifact.

    earlier is the dict that earlier.earlier_lessons returns, reply the
    checked reply, and ids the id of each new lesson of the reply, in its
    order, as new_ids returns them.
    """
    raise NotImplementedError
