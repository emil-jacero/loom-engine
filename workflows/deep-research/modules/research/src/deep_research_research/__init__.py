"""The step module research of the deep-research workflow: one researcher for each angle, all at once.

run takes the bundle and the search key, and returns the envelope as a JSON
string (docs/program-design.md). After a change of the function list, run
`dagger generate -y`: the list that Dagger reads is generated.
"""

from __future__ import annotations

import asyncio
import datetime
import json

from dagger import function, object_type
from dagger_clients.core import File, Secret
from dagger_clients.tools import tools
from loom_role import role
from loom_role.chat import Chat

from . import checks, prompts
from .artifacts import source_artifacts

# The model and effort of both baselines (docs/milestones/1-mvp/questions.md).
MODEL = "claude-opus-5-5"
EFFORT = "high"

# One researcher's budget: its model calls, and how many of them are left
# when it is told to stop using tools and reply.
RESEARCH_STEPS = 24
RESEARCH_RESERVE = 4
RESEARCH_TOKENS = 32000  # for one reply, thinking included. 16,000 cut off a reply with 20 findings
# The functions of the tools module that are not for a model.
NOT_TOOLS = ("searchRecord", "fetchRecord")


async def read(bundle: File) -> dict:
    return json.loads(await bundle.contents())


async def research_angle(desk, bundle: dict, n: int, angle: dict, today: str) -> tuple[str, dict | None, str, Chat]:
    """Run one researcher. Returns the outcome, its findings, the error and the conversation."""
    chat = Chat(
        MODEL,
        prompts.RESEARCH_SYSTEM,
        effort=EFFORT,
        max_steps=RESEARCH_STEPS,
        max_tokens=RESEARCH_TOKENS,
        tools=desk,
        hide=NOT_TOOLS,
        tool_names=("search", "fetch"),
        wrap_up=prompts.RESEARCH_WRAP_UP,
        reserve=RESEARCH_RESERVE,
    )

    async def pages() -> dict[str, dict]:
        """The record of every page the researcher fetched, by address."""
        urls = {arguments["url"] for tool, arguments in await chat.tool_calls() if tool == "fetch" and "url" in arguments}
        found = {}
        for record in await asyncio.gather(*[source_record(desk, "fetch", url) for url in urls]):
            if "text" in record:
                found[checks.page_key(record["url"])] = found[checks.page_key(record["final_url"])] = record
        return found

    async def read_reply(reply: str, *, keep_what_passed: bool = False) -> tuple[object, list[str]]:
        value, errors = role.json_reader(checks.check_findings)(reply)
        if errors:
            return value, errors
        fetched = await pages()
        wrong = checks.check_quotes(value["findings"], {key: record["text"] for key, record in fetched.items()})
        if wrong and not keep_what_passed:
            return value, [f"finding {i}: {reason}" for i, reason in wrong.items()] + [
                "Correct these findings from the pages you fetched, or leave them out. Keep the findings that passed."
            ]
        # A finding that passed names the stored page that holds its quote.
        kept = [
            {**finding(f), "source": fetched[checks.page_key(f["url"])]["source"]}
            for i, f in enumerate(value["findings"], 1)
            if i not in wrong
        ]
        dropped = [{**f, "reason": wrong[i]} for i, f in enumerate(value["findings"], 1) if i in wrong]
        if not kept:
            return value, ["no finding has a quote that is on its page"]
        return {"findings": kept, "gaps": value.get("gaps", []), "dropped": dropped}, []

    outcome, value, error = await role.checked(
        chat, prompts.research(bundle, angle, today), read_reply, lambda reply: read_reply(reply, keep_what_passed=True)
    )
    return outcome, value, error, chat


def finding(f: dict) -> dict:
    """Only the fields of the contract go on, whatever else the model added."""
    return {key: f[key].strip() for key in ("claim", "url", "quote")}


async def source_record(desk, tool: str, key: str) -> dict:
    """Return the tools' own record of one call (modules/tools)."""
    return json.loads(await (desk.fetch_record(key) if tool == "fetch" else desk.search_record(key)))

@object_type
class DeepResearchResearch:
    @function(cache="never")
    async def run(
        self,
        bundle: File,
        search_key: Secret,
        search_url: str = "",
        private_hosts: bool = False,
        gateway_proxy: Secret | None = None,
    ) -> str:
        """Research the approved plan: one researcher for each angle, all at once.

        gateway_proxy is the way to the web that the grant of the step opens.

        search_url and private_hosts are for tests, which have a search
        service and pages of their own on a local address.
        """
        b = await read(bundle)
        given = {"search_url": search_url, "private_hosts": private_hosts} if search_url else {}
        desk = tools(search_key, gateway_proxy=gateway_proxy, **given)
        today = datetime.date.today().isoformat()
        angles = b["outputs"]["scope"]["angles"]
        done = await asyncio.gather(*[research_angle(desk, b, n, angle, today) for n, angle in enumerate(angles, 1)])

        output: dict = {"findings": [], "gaps": [], "dropped": []}
        conversations, calls, sources, errors = [], {"search": 0, "fetch": 0}, {}, []
        for n, (outcome, value, error, chat) in enumerate(done, 1):
            conversations.append(await chat.conversation(f"research, angle {n}"))
            for tool, arguments in await chat.tool_calls():
                calls[tool] = calls.get(tool, 0) + 1
                sources[(tool, arguments.get("url") or arguments.get("query"))] = None
            if outcome != "done":
                errors.append((outcome, error))
                output["gaps"].append({"angle": n, "text": f"This angle was not researched: {error}."})
                continue
            output["findings"] += [{"angle": n, **f} for f in value["findings"]]
            output["gaps"] += [{"angle": n, "text": gap} for gap in value["gaps"]]
            output["dropped"] += [{"angle": n, **f} for f in value["dropped"]]

        # What lies behind each tool call: the session's cache gives the
        # records that the tools used, so nothing is requested twice.
        records = await asyncio.gather(*[source_record(desk, tool, key) for tool, key in sources if key])
        for record in records:
            if "conversation" in record:
                conversations.append({"name": f"search: {record['query']}", **record["conversation"]})
        artifacts = source_artifacts(records)

        if not output["findings"]:
            # No angle gave a finding. limit comes first: more budget may have helped.
            outcome = "limit" if any(o == "limit" for o, _ in errors) else "invalid"
            return role.envelope(
                outcome, conversations=conversations, tool_calls=calls, artifacts=artifacts,
                error="no angle gave a finding: " + "; ".join(e for _, e in errors),
            )  # fmt: skip
        return role.envelope("done", output, conversations=conversations, tool_calls=calls, artifacts=artifacts)
