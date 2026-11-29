"""The check of the reply of the distiller.

The reply is one JSON object with the lists decisions, new_lessons, links
and set_aside (assumption A10 of the change add-recall). A new lesson names
an id only to keep the id that the earlier draft of the same run gave (A12).

This file imports nothing of Dagger, so its tests run without an engine.
"""

from __future__ import annotations

from collections.abc import Collection


def check(
    reply: object,
    earlier: dict,
    frozen: Collection[str],
    new: Collection[str],
    draft: Collection[str],
) -> list[str]:
    """Return every error of the reply, each naming the lesson or the record it is about; an empty list when it passes.

    earlier is the dict that earlier.earlier_lessons returns, frozen the ids
    of the records of the frozen file, new the ids of the new records, and
    draft the ids that the earlier draft of the same run gave to its new
    lessons (empty in a first draft).
    """
    raise NotImplementedError
