"""The checks of the step research output.

A check returns the errors it found, and an empty list means the value is
valid. A check looks at shape only.

This file imports nothing from the package, so its tests run without Dagger.
"""

from __future__ import annotations

import re

MAX_FINDINGS = 30  # of one researcher


def check_findings(reply: object) -> list[str]:
    """Check one researcher's reply: {"findings": [{"claim", "url", "quote"}], "gaps": ["..."]}."""
    if not isinstance(reply, dict):
        return ["the reply is not a JSON object"]
    findings, gaps = reply.get("findings"), reply.get("gaps", [])
    if not isinstance(findings, list):
        return ['"findings" is missing or is not a list']

    errors = []
    if not 1 <= len(findings) <= MAX_FINDINGS:
        errors.append(f"the reply has {len(findings)} findings, and it must have 1 to {MAX_FINDINGS}")
    for n, finding in enumerate(findings, 1):
        if not isinstance(finding, dict):
            errors.append(f"finding {n} is not a JSON object")
            continue
        for key in ("claim", "url", "quote"):
            value = finding.get(key)
            if not isinstance(value, str) or not value.strip():
                errors.append(f'finding {n}: "{key}" is missing or empty')
        url = finding.get("url")
        if isinstance(url, str) and url.strip() and not url.startswith(("http://", "https://")):
            errors.append(f'finding {n}: "url" is not a web address')
    if not isinstance(gaps, list) or not all(isinstance(g, str) for g in gaps):
        errors.append('"gaps" is not a list of strings')
    return errors


_LINK = re.compile(r"\[([^\]]*)\]\([^)]*\)")  # [text](address), as fetch writes a link
_CUT = re.compile(r"\[?(?:\.\.\.|\u2026)\]?")  # where a quote leaves words out
# Quote marks are dropped and dashes made alike, because a page and a model often differ in them.
_SAME = str.maketrans({"\u201c": None, "\u201d": None, "\u2018": None, "\u2019": None, '"': None, "'": None, "\u2013": "-", "\u2014": "-"})
MIN_QUOTE = 20  # characters. A shorter quote is on almost any page.


def plain(text: str) -> str:
    """Return text as a quote is compared: no link addresses, no quote marks, one kind of dash, single spaces, no case."""
    return " ".join(_LINK.sub(r"\1", text).translate(_SAME).split()).casefold()


def page_key(url: str) -> str:
    """Return an address as pages are looked up: without its fragment and a last slash."""
    return url.split("#")[0].rstrip("/")


def check_quotes(findings: list[dict], pages: dict[str, str]) -> dict[int, str]:
    """Return what is wrong with each finding's quote, by the finding's number.

    pages maps page_key(address) to the text that fetch returned for it. A
    quote passes when the page holds it word for word. Where the quote
    leaves words out with "...", each part has to be on the page.
    """
    wrong = {}
    for n, finding in enumerate(findings, 1):
        page = pages.get(page_key(finding["url"]))
        if page is None:
            wrong[n] = f"{finding['url']} was not fetched, so its quote cannot be checked"
            continue
        parts = [part for part in map(plain, _CUT.split(finding["quote"].strip(" \"'\u201c\u201d"))) if part]
        if sum(map(len, parts)) < MIN_QUOTE:
            wrong[n] = f"the quote is shorter than {MIN_QUOTE} characters"
        elif not all(part in plain(page) for part in parts):
            wrong[n] = f"the quote is not on the page at {finding['url']} word for word"
    return wrong
