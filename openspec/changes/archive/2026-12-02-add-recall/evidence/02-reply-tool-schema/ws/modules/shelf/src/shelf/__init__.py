"""PROTOTYPE, throwaway. A stand-in for modules/snapshot of loom-engine.

A second module whose object takes a folder and has three functions with
the signatures of files, read and search of the snapshot tools.
"""

from __future__ import annotations

from dagger import function, object_type
from dagger_clients.core import Directory


@object_type
class Shelf:
    folder: Directory

    @function
    async def files(self, start: int = 0) -> str:
        """List the files of the folder."""
        return "\n".join(await self.folder.entries())

    @function
    async def read(self, path: str, start: int = 0) -> str:
        """Read one file of the folder."""
        return (await self.folder.file(path).contents())[start:]

    @function
    async def search(self, text: str, path: str = "", start: int = 0) -> str:
        """Find where a text stands in the files of the folder."""
        return f"searched {text!r} in {path!r} from {start}"
