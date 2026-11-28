"""The deep-research workflow module: scope, a plan gate, research and write.

Each step function takes the bundle and returns the envelope as a JSON string
(docs/program-design.md). After a change of the function list, run
`dagger generate -y`: the list that Dagger reads is generated.
"""

from __future__ import annotations

import asyncio
import datetime
import json

from dagger import function, object_type
from dagger_clients.core import File, Secret
from dagger_clients.tools import tools

from . import checks, prompts, role
from .chat import Chat
from .plan_text import render_plan

# The model and effort of both baselines (eval/questions.md).
MODEL = "claude-opus-5-5"
EFFORT = "high"

# One researcher's budget: its model calls, and how many of them are left
# when it is told to stop using tools and reply.
RESEARCH_STEPS = 24
RESEARCH_RESERVE = 4
RESEARCH_TOKENS = 32000  # for one reply, thinking included. 16,000 cut off a reply with 20 findings
WRITE_TOKENS = 32000  # for the report, thinking included
# The functions of the tools module that are not for a model.
NOT_TOOLS = ("searchRecord", "fetchRecord")

TOPOLOGY = {
    "name": "deep-research",
    "steps": [
        {"id": "scope", "kind": "agent", "function": "scope", "max_visits": 3},
        {
            "id": "plan",
            "kind": "gate",
            "answers": ["approve", "revise"],
            "continue_on": "approve",
            "jumps": [{"on": "revise", "to": "scope"}],
            # A person answers the plan on the command line, or on a page
            # that shows plan.md (modules/plannotator).
            "methods": [
                {"kind": "command"},
                {
                    "kind": "annotate",
                    "module": "plannotator",
                    "function": "annotate",
                    "inputs": ["plan.md"],
                    "results": {"approve": "approve", "feedback": "revise"},
                },
            ],
        },
        {"id": "research", "kind": "agent", "function": "research", "secrets": {"search_key": "BRAVE_API_KEY"}},
        {"id": "write", "kind": "agent", "function": "write"},
    ],
    "feedback": {
        "scopes": {
            "sources": "Which sources the report uses, and how it cites them.",
            "style": "How the report is written and laid out.",
            "coverage": "Which parts of the question the report answers, and which it misses.",
        },
        "artifacts": {
            "report.md": {
                "ratings": {"overall": {"scale": [1, 5], "pass": 4}, "useful": "thumbs"},
                "methods": [{"kind": "command"}, {"kind": "annotate", "module": "plannotator", "function": "annotate"}],
            }
        },
    },
}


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
class Research:
    @function
    def workflow(self) -> str:
        """Return the topology as JSON."""
        return json.dumps(TOPOLOGY)

    @function(cache="never")
    async def scope(self, bundle: File) -> str:
        """Plan the research: the angles for the bundle's question, and plan.md."""
        b = await read(bundle)
        # One model call for the plan, and one more if its check fails.
        chat = Chat(MODEL, prompts.SCOPE_SYSTEM, effort=EFFORT, max_steps=2, max_tokens=16000)
        prompt = prompts.scope(b, datetime.date.today().isoformat())
        outcome, plan, error = await role.checked(chat, prompt, role.json_reader(checks.check_plan))
        output, artifacts = None, []
        if outcome == "done":
            # Only the fields of the contract go on, whatever else the model added.
            output = {"angles": [{"question": a["question"].strip(), "why": a["why"].strip()} for a in plan["angles"]]}
            # The plan as a text for a person, rendered here and not by the
            # model, so that a page can show it at the gate plan.
            artifacts = [{"name": "plan.md", "media_type": "text/markdown", "content": render_plan(output)}]
        return role.envelope(outcome, output, artifacts=artifacts, conversations=[await chat.conversation()], error=error)

    @function(cache="never")
    async def research(self, bundle: File, search_key: Secret, search_url: str = "", private_hosts: bool = False) -> str:
        """Research the approved plan: one researcher for each angle, all at once.

        search_url and private_hosts are for tests, which have a search
        service and pages of their own on a local address.
        """
        b = await read(bundle)
        desk = tools(search_key, search_url=search_url, private_hosts=private_hosts) if search_url else tools(search_key)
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
        artifacts = {}
        for record in await asyncio.gather(*[source_record(desk, tool, key) for tool, key in sources if key]):
            if "conversation" in record:
                conversations.append({"name": f"search: {record['query']}", **record["conversation"]})
            if "raw" in record and "source" in record:
                ending = {"text/html": "html", "application/json": "json"}.get(record.get("media_type", "application/json"), "txt")
                artifacts[record["source"]] = {
                    "name": f"sources/{record['source'][:16]}.{ending}",
                    "media_type": record.get("media_type", "application/json"),
                    "content": record["raw"],
                }

        if not output["findings"]:
            # No angle gave a finding. limit comes first: more budget may have helped.
            outcome = "limit" if any(o == "limit" for o, _ in errors) else "invalid"
            return role.envelope(
                outcome, conversations=conversations, tool_calls=calls, artifacts=list(artifacts.values()),
                error="no angle gave a finding: " + "; ".join(e for _, e in errors),
            )  # fmt: skip
        return role.envelope("done", output, conversations=conversations, tool_calls=calls, artifacts=list(artifacts.values()))

    @function(cache="never")
    async def write(self, bundle: File) -> str:
        """Write the report from the findings."""
        b = await read(bundle)
        findings = b["outputs"]["research"]["findings"]
        urls = {f["url"] for f in findings}
        # One model call for the report, one more if its check fails, one for
        # its length, and one in case a reply is cut off.
        chat = Chat(MODEL, prompts.WRITE_SYSTEM, effort=EFFORT, max_steps=4, max_tokens=WRITE_TOKENS)

        def read_report(reply: str) -> tuple[object, list[str]]:
            report = reply.strip() + "\n"
            return report, checks.check_report(report, urls)

        def read_report_and_figures(reply: str) -> tuple[object, list[str]]:
            report, errors = read_report(reply)
            for m in checks.check_figures(report, findings):
                pages = {checks.page_key(url) for url in m["urls"]}
                errors.append(prompts.figure_error(m, [f for f in findings if checks.page_key(f["url"]) in pages]))
            return report, errors

        # A figure that no finding of its page holds goes back once, like an
        # address. A second report with such a figure is kept, and the output
        # lists the figures, because the rest of the report may serve.
        prompt = prompts.write(b, datetime.date.today().isoformat())
        outcome, report, error = await role.checked(chat, prompt, read_report_and_figures, read_report)
        if outcome != "done":
            return role.envelope(outcome, conversations=[await chat.conversation()], error=error)

        # A request may set word limits, and a model counts badly. So the
        # step counts, and the writer compares the numbers with the request.
        # A shorter report is taken if it passes the same check and has no
        # more unmatched figures.
        unmatched = checks.check_figures(report, findings)
        reply = await chat.send(prompts.length(checks.words(report), checks.words(checks.opening(report))))
        shortened = False
        if reply is not None and reply.strip().rstrip(".").upper() != "OK":
            shorter, errors = read_report(reply)
            shorter_unmatched = checks.check_figures(shorter, findings)
            if not errors and len(shorter_unmatched) <= len(unmatched):
                report, unmatched, shortened = shorter, shorter_unmatched, True

        linked, _ = checks.report_links(report, urls)
        output = {
            "title": checks.title(report),
            "words": checks.words(report),
            "sources": len(linked),
            "shortened": shortened,
        }
        if unmatched:
            output["unmatched_figures"] = unmatched
        artifact = {"name": "report.md", "media_type": "text/markdown", "content": report}
        return role.envelope("done", output, artifacts=[artifact], conversations=[await chat.conversation()])
