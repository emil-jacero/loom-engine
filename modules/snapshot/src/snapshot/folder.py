"""The three snapshot tools as plain functions: files, read and search.

Nothing here imports Dagger or the package, so the unit tests run without
them. The functions take the folder as plain values: a mapping from the path
of each file, from the top of the folder, to its size in bytes or to its
text. The object in __init__.py reads the folder through the Dagger API and
calls them.

Each result is a text that a model reads, and it stays under the limit of a
tool result: Dagger cuts a longer one at 48 KiB. A wrong path or an empty
text gives a text that says what is wrong, and never an error.
"""

from __future__ import annotations

import posixpath
import re
from collections.abc import Mapping

FILES = 300  # files that one call of files lists
CUT = 20_000  # characters of a file that one call of read returns
CUT_BYTES = 40_000  # and bytes, as the fetch tool cuts a page
PLACES = 50  # places that one call of search gives
AROUND = 80  # characters on each side of a place
LINES_BYTES = 44_000  # of the lines of one result of files or search
QUOTE = 200  # characters of a path or a text that a result repeats
PLACE_BYTES = 800  # of the text around one place

# Every character that str.splitlines takes as a line break.
BREAKS = str.maketrans({c: " " for c in "\n\r\v\f\x1c\x1d\x1e\x85  "})


def files(sizes: Mapping[str, int], start: int = 0) -> str:
    """List the files of the folder with their sizes, at most 300 from the file number start on."""
    paths = sorted(sizes)
    start = max(start, 0)
    lines = _fit([f"{sizes[path]} {_one_line(path)}" for path in paths[start : start + FILES]])
    end = start + len(lines)
    count = f"The folder holds {len(paths)} {'file' if len(paths) == 1 else 'files'}."
    if not lines:
        if paths:
            return f"{count} This call lists no file: the start {start} is past the last file."
        return count
    out = [f"{count} This call lists the files {start} to {end - 1}, sorted by path, each as its size in bytes and its path.", *lines]
    if end < len(paths):
        out.append(f"More files follow. Call files with the start {end} to list on.")
    return "\n".join(out)


def read(texts: Mapping[str, str], path: str, start: int = 0) -> str:
    """Return a cut of the file at path, from the character start on."""
    inner = inside(path)
    if inner is None or inner == "." or inner not in texts:
        return no_file(path)
    text = texts[inner]
    start = max(start, 0)
    piece = text[start : start + CUT]
    if len(piece.encode()) > CUT_BYTES:
        # Cut at the last whole character within the bytes.
        piece = piece.encode()[:CUT_BYTES].decode(errors="ignore")
    first = min(start, len(text))
    end = first + len(piece)
    head = [f"path: {_quote(path)}", f"characters {first} to {end} of {len(text)}"]
    if start > len(text):
        head.append(f"The start {start} is past the end of the file.")
    elif end < len(text):
        head.append(f"The file goes on. Call read with the start {end} to read on.")
    return "\n".join(head) + "\n\n" + piece


def search(texts: Mapping[str, str], text: str, path: str = "", start: int = 0) -> str:
    """Name each place where text stands in the files, at most 50 from the place number start on."""
    if not text:
        return "A search needs a text. Call search with the text to find."
    within = ""
    paths = sorted(texts)
    if path:
        inner = inside(path)
        if inner is None:
            return no_file(path)
        if inner != ".":
            within = f" under {_quote(path)}"
            paths = [p for p in paths if p == inner or p.startswith(inner + "/")]
            if not paths:
                return f"The folder holds no file or folder {_quote(path)}. Call files to list the files."
    start = max(start, 0)
    pattern = re.compile(re.escape(text), re.IGNORECASE)
    count, shown = 0, []
    for p in paths:
        content = texts[p]
        for found in pattern.finditer(content):
            if start <= count < start + PLACES:
                shown.append(f"{_one_line(p)}:{found.start()}: {_around(content, found.start(), found.end())}")
            count += 1
    quoted = f'"{_quote(text)}"'
    if not count:
        return f"No file holds the text {quoted}{within}."
    places = f"The text {quoted} stands at {count} {'place' if count == 1 else 'places'}{within}."
    lines = _fit(shown)
    if not lines:
        return f"{places} This call gives no place: the start {start} is past the last place."
    end = start + len(lines)
    out = [
        f"{places} This call gives the places {start} to {end - 1}, each as the path, the position in characters"
        " and the text around it. Call read with the path and the position to read there.",
        *lines,
    ]
    if end < count:
        out.append(f"More places follow. Call search with the start {end} to read on.")
    return "\n".join(out)


def inside(path: str) -> str | None:
    """Return path from the top of the folder, or None when it leaves the folder.

    "." is the top of the folder itself.
    """
    if path.startswith("/"):
        return None
    inner = posixpath.normpath(path or ".")
    if inner == ".." or inner.startswith("../"):
        return None
    return inner


def no_file(path: str) -> str:
    """The text of read for a path that is no file of the folder."""
    return f"path: {_quote(path)}\nThe folder holds no such file. Call files to list the files."


def _around(content: str, first: int, end: int) -> str:
    """The text around a place, up to 80 characters on each side, on one line."""
    around = content[max(first - AROUND, 0) : end + AROUND].translate(BREAKS)
    if len(around.encode()) > PLACE_BYTES:
        around = around.encode()[:PLACE_BYTES].decode(errors="ignore") + " ..."
    return around


def _fit(lines: list[str]) -> list[str]:
    """The first lines that fit into the bytes of one result."""
    total = 0
    for n, line in enumerate(lines):
        total += len(line.encode()) + 1
        if total > LINES_BYTES:
            return lines[:n]
    return lines


def _one_line(path: str) -> str:
    return path.translate(BREAKS)


def _quote(value: str) -> str:
    """A path or a text as a result repeats it: on one line, and cut when it is long."""
    value = value.translate(BREAKS)
    return value if len(value) <= QUOTE else value[:QUOTE] + " ..."
