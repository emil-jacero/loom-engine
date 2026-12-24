"""The tools of a research role: search and fetch.

A model calls `search` and `fetch`. The step that ran the model then calls
`search_record` and `fetch_record` with the same arguments, and gets what
lies behind each result: Brave's answer, the small model's conversation, and
the page as it came.

Every function is cached for the session, and a launch is one session. So a
record is the one the tool used, and a page that two researchers fetch is
requested once. Without `cache="session"` Dagger keeps a result across runs.

The step binds this object with `with_tools(..., except_=NOT_TOOLS)`, so its
model sees only `search` and `fetch`. After a change of the function list,
run `dagger generate -y` twice: the module's client for itself is one
generation behind.
"""

from __future__ import annotations

import asyncio
import http.client
import json
import urllib.parse

from dagger import QueryError, function, object_type
from dagger_clients.core import Secret, core
from dagger_clients.tools import tools

from . import web

BRAVE = "https://api.search.brave.com/res/v1/web/search"
SEARCH_MODEL = "claude-haiku-5-5"  # the model of the baselines' search (docs/milestones/1-mvp/decisions.md)
RESULTS = 10  # per search. Tuned in MVP step 4.
PAGE = 20_000  # characters of a page that one fetch returns
PAGE_BYTES = 40_000  # and bytes. Dagger cuts a tool result at 48 KiB
SEARCH_TOKENS = 4096  # for one summary. Haiku 5.5 thinks by default, and thinking counts

SEARCH_SYSTEM = """\
You read web search results for a researcher and write a short summary of what they say about the query.

- Use only the titles and snippets you are given. Add nothing from memory.
- Put the number of the result in brackets after each statement, like [3].
- Keep numbers, names, versions and dates exactly as the snippets give them.
- Say which results look like primary sources (official documentation, a paper, a regulator's page) and which are commentary.
- If the results do not answer the query, say so in one sentence.
- At most 150 words, and no preamble."""

TEXT_TYPES = ("application/xhtml+xml", "application/json", "application/xml")


@object_type
class Tools:
    search_key: Secret
    search_url: str = BRAVE
    private_hosts: bool = False  # a test fetches from a local server
    gateway_proxy: Secret | None = None  # the address of Loom's gateway, for every request

    def me(self):
        """This object through the Dagger API, so that a call lands in the session's cache."""
        return tools(
            self.search_key,
            search_url=self.search_url,
            private_hosts=self.private_hosts,
            gateway_proxy=self.gateway_proxy,
        )

    async def get(self, url: str, headers: dict[str, str] | None = None) -> tuple[int, str, str, bytes]:
        """GET url through the gateway, or directly when the step was given none."""
        proxy = await self.gateway_proxy.plaintext() if self.gateway_proxy else ""
        return await asyncio.to_thread(web.get, url, headers, private=self.private_hosts, proxy=proxy)

    @function(cache="session")
    async def search(self, query: str) -> str:
        """Search the web. Returns a summary of what the results say about the query, and then the title and address of each result. "source" is the digest that the search service's answer is stored under. A small model wrote the summary from the results' snippets, with the number of the result in brackets. A summary is not a source: fetch a page before you rely on it."""
        record = json.loads(await self.me().search_record(query))
        if "error" in record:
            return f"search failed for {query!r}: {record['error']}"
        links = "\n".join(f"[{n}] {link['title']}\n    {link['url']}" for n, link in enumerate(record["links"], 1))
        head = f"query: {query}\nsource: {record['source']}"
        return web.wrap(f"{head}\n\nsummary:\n{record['summary']}\n\nresults:\n{links}")

    @function(cache="session")
    async def fetch(self, url: str, start: int = 0) -> str:
        """Fetch a web page and return its text. The first lines give the page's address, its title, which characters of the page this call returned, and the digest that the page is stored under. One call returns at most 20,000 characters from character "start" on, so call again with a higher start to read on. A link is kept as [text](address). A PDF file cannot be read."""
        record = json.loads(await self.me().fetch_record(url))
        if "error" in record:
            return f"fetch failed for {url}: {record['error']}"
        text, start = record["text"], max(start, 0)
        piece = text[start : start + PAGE]
        while len(piece.encode()) > PAGE_BYTES:
            piece = piece[: len(piece) * 3 // 4]
        end = start + len(piece)
        more = f"\n\n[The page goes on. Call fetch with start={end} to read on.]" if end < len(text) else ""
        return (
            f"url: {record['final_url']}\ntitle: {record['title']}\n"
            f"characters: {start} to {end} of {len(text)}\nsource: {record['source']}\n\n{piece}{more}"
        )

    @function(cache="session")
    async def search_record(self, query: str) -> str:
        """Not a tool. One search in full: Brave's answer as it came, the links, and the small model's summary with its conversation."""
        key = await self.search_key.plaintext()
        url = f"{self.search_url}?{urllib.parse.urlencode({'q': query, 'count': RESULTS})}"
        headers = {"X-Subscription-Token": key, "Accept": "application/json"}
        try:
            status, _, _, body = await self.get(url, headers)
            if status == 429:  # Brave allows a number of searches per second
                await asyncio.sleep(1.1)
                status, _, _, body = await self.get(url, headers)
        except (OSError, ValueError, http.client.HTTPException) as err:
            return json.dumps({"query": query, "error": f"the search failed: {err}"})
        raw = body.decode("utf-8", errors="replace")
        if status != 200:
            return json.dumps({"query": query, "error": f"the search service answered {status}", "raw": raw})
        try:
            results = web.brave_results(raw)
        except ValueError:
            return json.dumps({"query": query, "error": "the search service's answer is not JSON", "raw": raw})

        record = {
            "query": query,
            "links": [{"title": r["title"], "url": r["url"]} for r in results],
            "summary": "The search found no results.",
            "source": web.digest(raw),
            "raw": raw,
        }
        if not results:
            return json.dumps(record)

        listed = "\n".join(
            f"[{n}] {r['title']}\n    {r['url']}\n    {r['age'] or 'no date'}\n    {r['description']}"
            for n, r in enumerate(results, 1)
        )
        prompt = f"Query: {query}\n\nResults:\n{listed}"
        llm = core().llm(model=SEARCH_MODEL).without_default_system_prompt().with_system_prompt(SEARCH_SYSTEM)
        try:
            llm = await llm.with_prompt(prompt).step(max_tokens=SEARCH_TOKENS).sync()
            record["summary"] = await llm.last_reply()
        except QueryError as err:
            # The links are still worth having.
            record["summary"] = "No summary: the small model's call failed."
            # The call was made and paid for, so it goes on record with its error.
            record["conversation"] = {
                "model": SEARCH_MODEL,
                "system": SEARCH_SYSTEM,
                "tools": [],
                "messages": [{"role": "user", "content": [{"kind": "text", "text": prompt}]}],
                "usage": {"input": 0, "output": 0, "cache_read": 0, "cache_write": 0},
                "error": str(err),
            }
            return json.dumps(record)
        usage = llm.token_usage()
        tokens = await asyncio.gather(
            usage.input_tokens(), usage.output_tokens(), usage.cached_token_reads(), usage.cached_token_writes()
        )
        record["conversation"] = {
            "model": SEARCH_MODEL,
            "system": SEARCH_SYSTEM,
            "tools": [],
            "messages": [
                {"role": "user", "content": [{"kind": "text", "text": prompt}]},
                {"role": "assistant", "content": [{"kind": "text", "text": record["summary"]}]},
            ],
            "usage": dict(zip(("input", "output", "cache_read", "cache_write"), tokens, strict=True)),
        }
        return json.dumps(record)

    @function(cache="session")
    async def fetch_record(self, url: str) -> str:
        """Not a tool. One page in full: as it came ("raw") and as text."""
        try:
            status, final_url, content_type, body = await self.get(url)
        except (OSError, ValueError, http.client.HTTPException) as err:
            return json.dumps({"url": url, "error": f"the page could not be fetched: {err}"})
        media_type = content_type.split(";")[0].strip().lower()
        if status >= 400:
            return json.dumps({"url": url, "error": f"the server answered {status}"})
        if media_type == "application/pdf" or body.startswith(b"%PDF-"):
            return json.dumps({"url": url, "error": "it is a PDF file, which fetch cannot read. Look for the same text as a web page."})
        if media_type and not media_type.startswith("text/") and media_type not in TEXT_TYPES:
            return json.dumps({"url": url, "error": f"it is {media_type}, which is not text"})
        raw = web.decode(body, content_type)
        is_html = "html" in media_type or raw.lstrip()[:15].lower().startswith(("<!doctype html", "<html"))
        title, text = web.html_to_text(raw, final_url) if is_html else ("", raw)
        text = web.wrap(text)  # the text as fetch returns it, and as a quote is checked against
        return json.dumps(
            {
                "url": url,
                "final_url": final_url,
                "title": title,
                "text": text,
                "raw": raw,
                "media_type": media_type or "text/plain",
                "source": web.digest(raw),
            }
        )
