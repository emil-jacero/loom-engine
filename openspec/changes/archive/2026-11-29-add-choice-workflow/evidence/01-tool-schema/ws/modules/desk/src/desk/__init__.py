"""PROTOTYPE, throwaway. A tool object in a module of its own."""

from __future__ import annotations

import enum
import json

from dagger import enum_type, function, object_type


@enum_type
class DeskLetter(enum.Enum):
    """The letter of an option."""

    # Member names in lower case, to see which of name and value reaches the schema.
    a = "a"
    b = "b"
    c = "c"
    d = "d"


@object_type
class Desk:
    @function
    def answer(self, choice: DeskLetter, reason: str) -> str:
        """Give your answer: the letter of the option you pick, and why."""
        return json.dumps({"tool_ran": True, "choice": choice.value, "reason": reason})
