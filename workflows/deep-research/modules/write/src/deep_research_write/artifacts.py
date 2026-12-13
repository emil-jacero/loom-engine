"""The artifact that the step write returns, with its why.

The why says why the step wrote this revision. The code of the step writes it:
no model is asked for it.

This file imports nothing, so its tests run without Dagger.
"""

from __future__ import annotations


def report_artifacts(report: str, findings: list[dict]) -> list[dict]:
    """Return the artifacts of `write`: report.md, with a why."""
    count = len(findings)
    why = f"The report, written from {count} finding{'' if count == 1 else 's'} of the research."
    return [{"name": "report.md", "media_type": "text/markdown", "content": report, "why": why}]
