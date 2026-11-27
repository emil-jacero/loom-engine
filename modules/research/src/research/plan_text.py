"""The text of the artifact plan.md, rendered from the plan's angles.

This file imports nothing from the package, so its tests run without Dagger.
"""

from __future__ import annotations


def render_plan(plan: dict) -> str:
    """Return plan.md for the output of `scope`: {"angles": [{"question", "why"}]}."""
    raise NotImplementedError("render_plan")
