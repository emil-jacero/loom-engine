"""The checks of each step's output.

A check returns the errors it found, and an empty list means the value is
valid. A check looks at shape only. Whether a plan is a good plan is for the
person at the gate.

This file imports nothing from the package, so its tests run without Dagger.
"""

from __future__ import annotations

import re

MIN_ANGLES = 2
MAX_ANGLES = 6  # each angle is one researcher, so this caps the cost of `research`


def check_plan(plan: object) -> list[str]:
    """Check the output of `scope`: {"angles": [{"question", "why"}]}."""
    if not isinstance(plan, dict):
        return ["the plan is not a JSON object"]
    angles = plan.get("angles")
    if not isinstance(angles, list):
        return ['"angles" is missing or is not a list']

    errors = []
    if not MIN_ANGLES <= len(angles) <= MAX_ANGLES:
        errors.append(f"the plan has {len(angles)} angles, and it must have {MIN_ANGLES} to {MAX_ANGLES}")
    seen = set()
    for n, angle in enumerate(angles, 1):
        if not isinstance(angle, dict):
            errors.append(f"angle {n} is not a JSON object")
            continue
        for key in ("question", "why"):
            value = angle.get(key)
            if not isinstance(value, str) or not value.strip():
                errors.append(f'angle {n}: "{key}" is missing or empty')
        question = angle.get("question")
        if isinstance(question, str) and question.strip():
            key = " ".join(question.lower().split())
            if key in seen:
                errors.append(f"angle {n} repeats the question of an earlier angle")
            seen.add(key)
    return errors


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


MIN_WORDS = 200  # fewer is not a report
ADDRESS = re.compile(r"https?://[^\s<>\"]+")


def check_report(report: str, urls: set[str]) -> list[str]:
    """Return what is wrong with a report. An empty list means it passes.

    urls are the addresses of the findings. The check is of shape only: a
    title, some length, and no address that is not a finding's. Whether the
    report is good is for a reader to say.
    """
    errors = []
    lines = report.strip().splitlines()
    if not lines or not lines[0].startswith("# ") or not lines[0][2:].strip():
        errors.append('the first line is not the title, which starts with "# "')
    if len(report.split()) < MIN_WORDS:
        errors.append(f"the report has fewer than {MIN_WORDS} words")
    linked, unknown = report_links(report, urls)
    if not linked and not unknown:
        errors.append("the report links to no finding")
    errors += [
        f"{url} is not the address of a finding. Link only to the address of a finding, copied exactly"
        for url in unknown[:10]
    ]
    return errors


def report_links(report: str, urls: set[str]) -> tuple[list[str], list[str]]:
    """Return the findings' addresses that the report links to, and the other addresses in it."""
    linked, rest = [], report
    # The longest first, so that an address inside a longer one is not taken for it.
    for url in sorted(urls, key=len, reverse=True):
        if f"]({url})" in rest:
            linked.append(url)
            rest = rest.replace(f"]({url})", "]")
    keys = {page_key(url): url for url in urls}
    unknown = []
    for found in ADDRESS.findall(rest):
        url = found.rstrip(").,;:!?'*_")
        if page_key(url) in keys:  # a finding's address with a fragment, or not written as a link
            linked.append(keys[page_key(url)])
        elif url not in unknown:
            unknown.append(url)
    return sorted(set(linked)), unknown


def title(report: str) -> str:
    """Return the report's title, without the "# "."""
    return report.strip().splitlines()[0][2:].strip()


LINK_ADDRESS = re.compile(r"\]\([^)\s]*(?:\([^)]*\))?[^)\s]*\)")
TABLE_RULE = re.compile(r"^\s*\|?[\s:|-]+\|?\s*$", re.MULTILINE)
WORD = re.compile(r"[^\W_][\w'’./%-]*")


def words(text: str) -> int:
    """Count the words as a reader does: a link's address and a table's rule are not words."""
    return len(WORD.findall(TABLE_RULE.sub("", LINK_ADDRESS.sub("]", text))))


def opening(report: str) -> str:
    """Return the part that a reader meets first: the text under the title, or the first section if there is none."""
    parts = re.split(r"^## .*$", report.strip(), flags=re.MULTILINE)
    top = "\n".join(parts[0].splitlines()[1:])
    return top if words(top) >= 5 or len(parts) < 2 else parts[1]


# A figure stands on its own: not part of a name such as H100, GPT-4 or v1.2.
_FIGURE = re.compile(r"(?<![\w.,])(?<![A-Za-z]-)(\d{1,3}(?:,\d{3})+|\d+)(\.\d+)?(\s?%|\s?percent\b)?")
_NAME = re.compile(r"\b[A-Z][\w-]* $")
_DATE = re.compile(r"\b\d{4}-\d{2}-\d{2}\b")
_LIST_MARK = re.compile(r"^\s*(?:#+\s*)?\d+\.\s", re.MULTILINE)
_SENTENCE_END = re.compile(r"(?<=[.!?])\s+|\n+")


def figures(text: str) -> list[str]:
    """Return the figures in text, in one form: 1,000 is 1000, 90 % and 90 percent are 90%.

    A year alone, a date, the number of a list item and a version after a name
    are not figures.
    """
    text = _LIST_MARK.sub("", _DATE.sub("", _LINK.sub(r"\1", text)))
    found = []
    for match in _FIGURE.finditer(text):
        whole, fraction, percent = match.groups()
        if not percent and _NAME.search(text, 0, match.start()):
            continue  # a version in a name, such as Gemini 2.5
        number = whole.replace(",", "") + (fraction.rstrip("0").rstrip(".") if fraction else "")
        if not percent and not fraction and len(number) == 4 and 1900 <= int(number) <= 2099:
            continue
        figure = number + ("%" if percent else "")
        if figure not in found:
            found.append(figure)
    return found


def check_figures(report: str, findings: list[dict]) -> list[dict]:
    """Return each sentence with a figure that no finding of its linked pages holds.

    A figure passes when the claim or the quote of a finding from a page that
    the sentence links to holds it. A bare number also matches the same
    number as a percentage, as in "75 to 90%". A sentence with no link to a
    finding is not checked: check_report names an address that is no finding's.
    """
    urls = {f["url"] for f in findings}
    by_page: dict[str, set[str]] = {}
    for f in findings:
        by_page.setdefault(page_key(f["url"]), set()).update(figures(f["claim"] + "\n" + f["quote"]))
    wrong = []
    for sentence in (s.strip() for s in _SENTENCE_END.split(report)):
        linked, _ = report_links(sentence, urls)
        if not sentence or not linked:
            continue
        held = set().union(*(by_page[page_key(url)] for url in linked))
        missing = [x for x in figures(sentence) if x not in held and x + "%" not in held]
        if missing:
            wrong.append({"sentence": sentence, "urls": linked, "figures": missing})
    return wrong
