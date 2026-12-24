"""The envelope of a step that calls no model."""

from __future__ import annotations

import json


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
