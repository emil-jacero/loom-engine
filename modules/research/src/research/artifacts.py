"""The artifacts that the steps scope, research and write return, each with its why.

The why says why the step wrote this revision. The code of the step writes it:
no model is asked for it.

This file imports only plan_text, which needs no Dagger, so its tests run
without Dagger.
"""

from __future__ import annotations

try:
    from .plan_text import render_plan
except ImportError:  # the tests load this file on its own, outside the package
    from plan_text import render_plan

# The ending of a source file's name, by its media type.
ENDINGS = {"text/html": "html", "application/json": "json"}


def plan_artifacts(output: dict, answer: dict | None) -> list[dict]:
    """Return the artifacts of `scope`: plan.md for its output, with a why.

    answer is the bundle's gate answer, {"step", "answer", "comment"}, or None.
    """
    if answer and answer.get("answer") == "revise":
        comment = (answer.get("comment") or "").strip()
        why = f"The plan, revised after the answer revise at the gate {answer.get('step') or 'plan'}"
        why += f", with the comment: {comment}" if comment else ", with no comment."
    else:
        why = "The first plan for the question."
    # The plan as a text for a person, rendered here and not by the model, so
    # that a page can show it at the gate plan.
    return [{"name": "plan.md", "media_type": "text/markdown", "content": render_plan(output), "why": why}]


def source_artifacts(records: list[dict]) -> list[dict]:
    """Return one source file for each tool record that holds a page or an answer, with a why.

    A record is the tools' own record of one call: a search record has
    "query", a fetch record has "url" (modules/tools). Records with the same
    source give one file, and its why names each call that returned it.
    """
    files: dict[str, dict] = {}
    calls: dict[str, list[str]] = {}
    for record in records:
        if "raw" not in record or "source" not in record:
            continue
        media_type = record.get("media_type", "application/json")
        source = record["source"]
        files[source] = {
            "name": f"sources/{source[:16]}.{ENDINGS.get(media_type, 'txt')}",
            "media_type": media_type,
            "content": record["raw"],
        }
        call = f"the search for the query {record['query']}" if "query" in record else f"the fetch of the address {record['url']}"
        if call not in calls.setdefault(source, []):
            calls[source].append(call)
    return [{**file, "why": f"Returned by {', and by '.join(calls[source])}."} for source, file in files.items()]


def report_artifacts(report: str, findings: list[dict]) -> list[dict]:
    """Return the artifacts of `write`: report.md, with a why."""
    count = len(findings)
    why = f"The report, written from {count} finding{'' if count == 1 else 's'} of the research."
    return [{"name": "report.md", "media_type": "text/markdown", "content": report, "why": why}]
