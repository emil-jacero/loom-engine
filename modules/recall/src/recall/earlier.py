"""The earlier lessons of the slot recall, the new records of a frozen file, and the count of each lesson.

Compile-only stub of slice S4 of the change add-recall (assumptions A7, A8
and A9 of its design). It imports nothing of Dagger.
"""

from __future__ import annotations

from collections.abc import Callable
from typing import NamedTuple


class Count(NamedTuple):
    """The count of one lesson: of the reviewed runs that had it, how many have a linked record."""

    linked: int
    reviewed: int


def earlier_lessons(bundle: dict) -> dict:
    """Return the earlier lessons of the slot recall as a dict with the lists lessons, links and set_aside; raise ValueError on content it cannot read."""
    raise NotImplementedError


def new_records(frozen: dict, earlier: dict) -> list[str]:
    """Return the ids of the new records of the frozen file, in the order of the file."""
    raise NotImplementedError


def count(frozen: dict, earlier: dict, artifact: str, read_file: Callable[[str], str]) -> dict[str, Count]:
    """Return the count of each earlier lesson, by its id."""
    raise NotImplementedError
