"""The three snapshot tools as plain functions: files, read and search.

A compile-only stub of the tests of slice S2 of the change add-recall. The
code writer replaces each body (design A3 of the change). The functions take
the folder as plain values, so the tests run without Dagger: a mapping from
the path of each file, from the top of the folder, to its size in bytes, or
to its text.
"""

from __future__ import annotations

from collections.abc import Mapping


def files(sizes: Mapping[str, int], start: int = 0) -> str:
    """List the files of the folder with their sizes, at most 300 from the file number start on."""
    raise NotImplementedError("files")


def read(texts: Mapping[str, str], path: str, start: int = 0) -> str:
    """Return a cut of the file at path, from the character start on."""
    raise NotImplementedError("read")


def search(texts: Mapping[str, str], text: str, path: str = "", start: int = 0) -> str:
    """Name each place where text stands in the files, at most 50 from the place number start on."""
    raise NotImplementedError("search")
