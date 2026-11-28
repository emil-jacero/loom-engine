"""The pure functions of the Plannotator module.

page_result turns the result file of Plannotator 0.28.32 into the result of
a page of the kind annotate (ADR 0009): one result, one text and one comment
record for each item of Plannotator's feedback text. shown_comments turns the
comments that the kernel hands the page into Plannotator's comments from
outside. check_sha256 checks the binary against its pin.

The file imports nothing outside the standard library. The page's container
runs it with plain Python after Plannotator exits, and the tests import it
with plain python3.
"""

from __future__ import annotations

import hashlib
import json
import re

# Plannotator's decisions and the results of a page that they give.
RESULTS = {"approved": "approve", "annotated": "feedback", "dismissed": "none"}

# Plannotator's sentence for a review with no feedback
# (ANNOTATE_NO_FEEDBACK_SENTENCE in packages/editor/annotateSubmission.ts).
NO_FEEDBACK = "User reviewed the document and has no feedback."

PERSON = {"kind": "person"}

# The source that Plannotator shows for a comment that the page posts.
SOURCE = "loom"

# A line that opens or closes a fenced block.
FENCE = re.compile(r"^(`{3,}|~{3,})")
# The heading of a numbered item: "## 1. " for one file, "### 1. " in a group.
ITEM = re.compile(r"^#{2,3} \d+\. ")
# The line label of an item: "(line 5) " or "(lines 3–4) ".
LABEL = re.compile(r"^\((lines? \d+(?:\s*[–-]\s*\d+)?)\) ")
LINES = re.compile(r"lines? (\d+)(?:\s*[–-]\s*(\d+))?")
GENERAL = re.compile(r"^General feedback about the [^\n]*(?:\n(?P<body>.*))?$", re.S)
# A comment on a selection, with an optional quick label or "[In diff content]".
SELECTION = re.compile(r'^(?:\[[^\]\n]*\] )?Feedback on: "(?P<quote>.*?)"(?:\n(?P<body>>.*)|\s*)$', re.S)
DELETION = re.compile(r"^Remove this\n(?P<fence>`{3,})\n(?P<quote>.*?)\n(?P=fence)(?:\n(?P<body>.*))?$", re.S)

# What a deletion's record says before the person's note.
REMOVE = "Remove this passage."

# The id of a record that the page showed again, in brackets at the start of
# a comment's text, such as "[f-12] " (assumption A21).
SHOWN_ID = re.compile(r"\[(f-\d+)\]\s*")


def page_result(plannotator_result: str, source: str, name: str) -> dict:
    """Turn Plannotator's result file into the result of a page.

    plannotator_result is the JSON that `plannotator annotate --gate --json
    --result-file` writes. source is the text of the reviewed file, and name
    is its name in the run. The returned dict has the keys result, comment
    and records, without the token. It raises ValueError for a result that
    is not Plannotator's.
    """
    try:
        data = json.loads(plannotator_result)
    except ValueError as e:
        raise ValueError(f"Plannotator's result is not JSON: {e}") from None
    if not isinstance(data, dict):
        raise ValueError("Plannotator's result is not a JSON object")
    decision = data.get("decision")
    if decision not in RESULTS:
        raise ValueError(f"Plannotator's decision {decision!r} is not one of {', '.join(RESULTS)}")
    feedback = data.get("feedback") or ""
    if not isinstance(feedback, str):
        raise ValueError("Plannotator's feedback is not a text")
    records = [] if decision == "dismissed" else feedback_records(feedback, source, name)
    return {"result": RESULTS[decision], "comment": feedback, "records": records}


def feedback_records(feedback: str, source: str, name: str) -> list[dict]:
    """Turn each item of Plannotator's feedback text into one comment record.

    The text holds sections that start with a heading of level 1. A section
    with numbered items gives a record for each item. A section with none,
    such as the direct edits with their diff, gives one record on the whole
    file. Text before the first section gives one record too, unless it is
    the sentence that says that there is no feedback.
    """
    records = []
    for heading, lines in sections(feedback):
        items = split_items(lines)
        if items:
            for item in items:
                rec = item_record(item, source, name)
                if rec is not None:
                    records.append(rec)
            continue
        text = "\n".join(([heading] if heading else []) + lines)
        text = strip_rules(text)
        if text and text != NO_FEEDBACK:
            records.append(record(name, None, text))
    return records


def sections(feedback: str) -> list[tuple[str, list[str]]]:
    """Split the text at each heading of level 1 outside a fenced block."""
    out: list[tuple[str, list[str]]] = [("", [])]
    fence = None
    for line in feedback.split("\n"):
        fence = next_fence(fence, line)
        if fence is None and line.startswith("# ") and not FENCE.match(line):
            out.append((line, []))
        else:
            out[-1][1].append(line)
    return out


def split_items(lines: list[str]) -> list[str]:
    """Return the numbered items of a section, each without its number."""
    items: list[list[str]] = []
    fence = None
    for line in lines:
        opened = fence
        fence = next_fence(fence, line)
        if opened is None and ITEM.match(line):
            items.append([ITEM.sub("", line, count=1)])
        elif items:
            items[-1].append(line)
    return [strip_rules("\n".join(item)) for item in items]


def next_fence(fence: str | None, line: str) -> str | None:
    """Return the fence that is open after line, or None."""
    m = FENCE.match(line)
    if not m:
        return fence
    if fence is None:
        return m.group(1)
    if line.strip() == m.group(1) and m.group(1)[0] == fence[0] and len(m.group(1)) >= len(fence):
        return None
    return fence


def strip_rules(text: str) -> str:
    """Strip the blank lines and the rules (---) at both ends of a text."""
    lines = text.split("\n")
    while lines and lines[0].strip() in ("", "---"):
        lines.pop(0)
    while lines and lines[-1].strip() in ("", "---"):
        lines.pop()
    return "\n".join(lines)


def item_record(item: str, source: str, name: str) -> dict | None:
    """Turn one item of a section into a comment record.

    A comment on a selection whose text holds the id of a comment that the
    page showed again names that id in repeats, and the id leaves its text.
    A comment on no selection that holds such an id was not attached to a
    passage, and gives no record (assumption A21).
    """
    label = None
    m = LABEL.match(item)
    if m:
        label = m.group(1)
        item = item[m.end():]
    if g := GENERAL.match(item):
        body = unquote(g.group("body") or "")
        if SHOWN_ID.search(body):
            return None
        return record(name, None, body or item)
    if s := SELECTION.match(item):
        body, repeats = shown_id(unquote(s.group("body") or ""))
        return record(name, selector(source, s.group("quote"), label), body or item, repeats)
    if d := DELETION.match(item):
        note, repeats = shown_id(unquote(d.group("body") or ""))
        value = f"{REMOVE} {note}" if note else REMOVE
        return record(name, selector(source, d.group("quote"), label), value, repeats)
    # A kind of item that this parser does not know, such as a comment on an
    # image: the whole item becomes a comment on the whole file, so that the
    # person's text is kept. One that holds the id of a shown comment is
    # attached to no passage, and is left out.
    if SHOWN_ID.search(item):
        return None
    return record(name, None, item)


def shown_id(text: str) -> tuple[str, str | None]:
    """Take the first id of a shown comment out of a text, and return the
    text without it and the id, or the text and None."""
    m = SHOWN_ID.search(text)
    if not m:
        return text, None
    return (text[: m.start()] + text[m.end():]).strip(), m.group(1)


def unquote(body: str) -> str:
    """Take the quote marks (> ) off the lines of an item's text."""
    lines = []
    for line in body.split("\n"):
        if line.startswith("> "):
            line = line[2:]
        elif line == ">":
            line = ""
        lines.append(line)
    return "\n".join(lines).strip()


def record(name: str, sel: dict | None, value: str, repeats: str | None = None) -> dict:
    target: dict = {"artifact": name}
    if sel is not None:
        target["selector"] = sel
    rec = {"target": target, "kind": "comment", "value": value, "author": dict(PERSON)}
    if repeats:
        rec["repeats"] = repeats
    return rec


def selector(source: str, selection: str, label: str | None) -> dict | None:
    """Return the selector of a selection: a span of the source that is in
    it exactly once, with text before or after it where it needs that.

    A selection that is in the source is sent as it is, or with context. A
    selection that is not is searched for in the paragraph that the label
    names, with the Markdown syntax taken out and runs of spaces as one
    (assumption A4). A selection that no search finds is sent as it is, and
    the kernel marks its record.
    """
    if not selection.strip():
        return None
    para = paragraph(source, label)
    starts = occurrences(source, selection)
    if starts:
        inside = [i for i in starts if para[0] <= i and i + len(selection) <= para[1]]
        start = (inside or starts)[0]
        return with_context(source, start, start + len(selection), para)
    span = tolerant_search(source, selection, para)
    if span is None:
        return {"quote": selection}
    return with_context(source, span[0], span[1], para)


def paragraph(source: str, label: str | None) -> tuple[int, int]:
    """Return the span of the source lines that the label names.

    Plannotator names the first and the last line of the block that holds
    the selection, counted from 1. With no label, or a label outside the
    source, the span is the whole source.
    """
    m = LINES.fullmatch(label or "")
    if not m:
        return (0, len(source))
    first = int(m.group(1))
    last = int(m.group(2) or first)
    lines = source.split("\n")
    if first < 1 or first > len(lines) or last < first:
        return (0, len(source))
    last = min(last, len(lines))
    start = sum(len(line) + 1 for line in lines[: first - 1])
    end = start + sum(len(line) + 1 for line in lines[first - 1 : last]) - 1
    return (start, end)


def occurrences(text: str, sub: str) -> list[int]:
    """Every start of sub in text, overlapping ones included, as the kernel
    counts them."""
    out = []
    i = text.find(sub)
    while i != -1:
        out.append(i)
        i = text.find(sub, i + 1)
    return out


def with_context(source: str, start: int, end: int, para: tuple[int, int]) -> dict:
    """Return the selector of the span start:end, with the shortest text
    before or after it that makes it unique in the source.

    The context stays inside the paragraph if it can, and else uses the
    whole source. A span that no context makes unique is sent with none.
    """
    quote = source[start:end]
    if len(occurrences(source, quote)) == 1:
        return {"quote": quote}
    bounds = [para] if para[0] <= start and end <= para[1] else []
    for lo, hi in bounds + [(0, len(source))]:
        for k in range(1, max(start - lo, hi - end) + 1):
            prefix = source[max(lo, start - k) : start]
            suffix = source[end : min(hi, end + k)]
            for p, s in ((prefix, ""), ("", suffix), (prefix, suffix)):
                if (p or s) and len(occurrences(source, p + quote + s)) == 1:
                    sel = {"quote": quote}
                    if p:
                        sel["prefix"] = p
                    if s:
                        sel["suffix"] = s
                    return sel
    return {"quote": quote}


# Markdown syntax at the start of a line: a heading, a quote, a list marker.
LINE_SYNTAX = re.compile(r"^[ \t]*(?:#{1,6}[ \t]+|>[ \t]?|[-*+][ \t]+|\d+[.)][ \t]+)")
# The target of a link or an image: "](url)" or "](url "title")".
LINK_TARGET = re.compile(r"\]\([^)\n]*\)")
# Characters of inline syntax: emphasis, strike, code and link brackets.
INLINE_SYNTAX = set("*_~`[]!")


def tolerant_search(source: str, selection: str, para: tuple[int, int]) -> tuple[int, int] | None:
    """Find the selection in the paragraph with the Markdown syntax taken
    out and runs of spaces as one, and return its span in the source."""
    chars: list[tuple[str, int]] = []
    text = source[para[0] : para[1]]
    line_start = 0
    for line in text.split("\n"):
        offset = para[0] + line_start
        skip = LINE_SYNTAX.match(line)
        i = skip.end() if skip else 0
        targets = [(m.start(), m.end()) for m in LINK_TARGET.finditer(line)]
        while i < len(line):
            t = next((t for t in targets if t[0] == i), None)
            if t:
                i = t[1]
                continue
            if line[i] not in INLINE_SYNTAX:
                chars.append((line[i], offset + i))
            i += 1
        chars.append(("\n", offset + len(line)))
        line_start += len(line) + 1
    plain, index = collapse(chars)
    needle, _ = collapse([(c, 0) for c in selection if c not in INLINE_SYNTAX])
    needle = needle.strip()
    if not needle:
        return None
    at = plain.find(needle)
    if at == -1:
        return None
    return (index[at], index[at + len(needle) - 1] + 1)


def collapse(chars: list[tuple[str, int]]) -> tuple[str, list[int]]:
    """Turn each run of white space into one space, and keep for each
    character its index in the source."""
    out: list[str] = []
    index: list[int] = []
    for c, i in chars:
        if c.isspace():
            if out and out[-1] == " ":
                continue
            c = " "
        out.append(c)
        index.append(i)
    return "".join(out), index


def shown_comments(handed: str) -> list[dict]:
    """Turn the file of --comments, {"records": [...]}, into one general
    comment of Plannotator for each record (assumption A21). Its text starts
    with the record's id in brackets, then the first quote and the first
    text."""
    data = json.loads(handed)
    out = []
    for rec in data.get("records") or []:
        value = rec.get("value")
        text = value if isinstance(value, str) else json.dumps(value, ensure_ascii=False)
        quote = ((rec.get("target") or {}).get("selector") or {}).get("quote")
        parts = [f"[{rec['id']}]"]
        if quote:
            parts.append(json.dumps(quote, ensure_ascii=False))
        if text:
            parts.append(text)
        out.append({"source": SOURCE, "type": "GLOBAL_COMMENT", "text": " ".join(parts)})
    return out


def check_sha256(data: bytes, pinned: str) -> None:
    """Refuse a binary whose SHA-256 is not the pinned one."""
    got = hashlib.sha256(data).hexdigest()
    if got != pinned.lower():
        raise ValueError(f"the Plannotator binary has the SHA-256 {got}, and the pin is {pinned}")
