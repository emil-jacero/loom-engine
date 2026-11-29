from dagger import function, object_type
from dagger_clients.core import Directory

@object_type
class Recs:
    records: Directory

    @function(cache="session")
    async def snippet(self, name: str, word: str) -> str:
        """Read one record file and return a cut of at most 40,000 bytes around the first hit of the search word."""
        text = await self.records.file(name).contents()
        i = text.find(word)
        if i < 0:
            return f"no hit for {word!r} in {name} ({len(text)} chars)"
        a = max(0, i - 5000)
        piece = text[a : a + 20000]
        while len(piece.encode()) > 40_000:
            piece = piece[: len(piece) * 3 // 4]
        return f"{name}: {len(text)} chars, hit at {i}\n{piece[:200]}...({len(piece)} chars cut)"

    @function(cache="session")
    async def names(self) -> str:
        """List the record files."""
        return "\n".join(await self.records.entries())
