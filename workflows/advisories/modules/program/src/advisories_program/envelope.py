"""What both steps use: the envelope of a step that calls no model, and a text as one plain line."""

from __future__ import annotations

import json
import unicodedata


def envelope(outcome: str, output: dict | None = None, artifacts: list[dict] | None = None, error: str = "") -> str:
    """Return the envelope as JSON, with no conversation, because no model took part."""
    return json.dumps(
        {
            "outcome": outcome,
            "output": output,
            "artifacts": artifacts or [],
            "conversations": [],
            "tool_calls": {},
            "error": error,
        }
    )


def plain(text: object, longest: int = 0) -> str:
    """Return a text on one line with no control characters: a person reads it in a terminal, too."""
    letters = (" " if unicodedata.category(c).startswith("Z") or c in "\t\r\n" else c for c in (text if isinstance(text, str) else ""))
    line = " ".join("".join(c for c in letters if not unicodedata.category(c).startswith("C")).split())
    return line[: longest - 1] + "…" if longest and len(line) > longest else line
