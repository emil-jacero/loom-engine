import json
from dagger import function, object_type
from dagger_clients.core import Directory, core
from dagger_clients.recs import recs

@object_type
class Distill:
    @function(cache="never")
    async def h1(self, records: Directory, name: str = "") -> str:
        entries = await records.entries()
        out = {"n": len(entries), "first": entries[:3]}
        if name:
            t = await records.file(name).contents()
            out["read"] = {"len": len(t), "head": t[:40]}
        return json.dumps(out)

    @function(cache="never")
    async def h3(self, records: Directory, name: str, word: str) -> str:
        desk = recs(records)
        return await desk.snippet(name, word)

    @function(cache="never")
    async def h5(self, records: Directory) -> str:
        desk = recs(records)
        llm = core().llm(model="claude-opus-5-5").with_tools(desk)
        out = {}
        for m in ("tools",):
            try:
                out[m] = await getattr(llm, m)()
            except Exception as e:
                out[m] = f"ERR {type(e).__name__}: {str(e)[:600]}"
        return json.dumps(out, default=str)
