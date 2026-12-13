"""The artifacts that the step research returns, each with its why.

The why says why the step wrote this revision. The code of the step writes it:
no model is asked for it.

This file imports nothing, so its tests run without Dagger.
"""

from __future__ import annotations

ENDINGS = {"text/html": "html", "application/json": "json"}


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
