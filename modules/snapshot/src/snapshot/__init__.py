"""The snapshot tools: files, read and search over one folder (the spec snapshot-tools).

A model calls the three functions to read a snapshot folder. They know no
workflow, no journal format and no layout of a snapshot, so they read any
folder the same way. The object reads the folder through the Dagger API and
calls the plain functions in folder.py, which the unit tests call with no
engine. After a change here, run `dagger generate -y`: the function list
that Dagger reads is generated.
"""

from __future__ import annotations

import asyncio

from dagger import function, object_type
from dagger_clients.core import Directory

from . import folder as plain


async def paths(folder: Directory, under: str = "") -> list[str]:
    """The path of each file of the folder and of its sub-folders, from the top of the folder."""
    found: list[str] = []
    for entry in await folder.entries(path=under or None):
        path = f"{under}/{entry}" if under else entry
        if path.endswith("/"):
            found.extend(await paths(folder, path.rstrip("/")))
        else:
            found.append(path)
    return found


@object_type
class Snapshot:
    folder: Directory

    @function
    async def files(self, start: int = 0) -> str:
        """List the files of the snapshot folder. Each line gives the size of one file in bytes and its path from the top of the folder, sorted by path. The first line says how many files the folder holds. One call lists at most 300 files, from the file number "start" on. When more files follow, the last line names the start of the next call."""
        listed = await paths(self.folder)
        sizes = await asyncio.gather(*(self.folder.file(path).size() for path in listed))
        return plain.files(dict(zip(listed, sizes, strict=True)), start)

    @function
    async def read(self, path: str, start: int = 0) -> str:
        """Read one file of the snapshot folder. "path" is the path from the top of the folder, as files lists it. One call returns at most 20,000 characters, from the character "start" on. The first lines name the path, which characters this call returned and how many characters the file has. When the file goes on, they name the start of the next call. A path that is no file of the folder gives a text that says so."""
        inner = plain.inside(path)
        texts = {}
        if inner is not None and inner in await paths(self.folder):
            texts[inner] = await self.folder.file(inner).contents()
        return plain.read(texts, path, start)

    @function
    async def search(self, text: str, path: str = "", start: int = 0) -> str:
        """Find where a text stands in the files of the snapshot folder. The text is plain, with no pattern language, and upper and lower case do not matter. "path" names one file, or a folder whose files are searched; with no path, every file is searched. Each line gives one place: the path, the position in characters, which read takes as its start, and up to 80 characters on each side. One call gives at most 50 places, from the place number "start" on. The first line says how many places there are. When more places follow, the last line names the start of the next call."""
        listed = await paths(self.folder)
        contents = await asyncio.gather(*(self.folder.file(p).contents() for p in listed))
        return plain.search(dict(zip(listed, contents, strict=True)), text, path, start)
