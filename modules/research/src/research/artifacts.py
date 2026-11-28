"""The artifacts that the steps scope, research and write return, each with its why.

This file imports nothing from the package, so its tests run without Dagger.
"""

from __future__ import annotations


def plan_artifacts(output: dict, answer: dict | None) -> list[dict]:
    """Return the artifacts of `scope`: plan.md for its output, with a why.

    answer is the bundle's gate answer, {"step", "answer", "comment"}, or None.
    """
    raise NotImplementedError


def source_artifacts(records: list[dict]) -> list[dict]:
    """Return one source file for each tool record that holds a page or an answer, with a why.

    A record is the tools' own record of one call: a search record has
    "query", a fetch record has "url" (modules/tools).
    """
    raise NotImplementedError


def report_artifacts(report: str, findings: list[dict]) -> list[dict]:
    """Return the artifacts of `write`: report.md, with a why."""
    raise NotImplementedError
