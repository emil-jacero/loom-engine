"""The stub workflow module: the real topology with canned envelopes.

It calls no model and no network, so the integration test and the restart
test are fast, free and repeatable. After a change here, run
`dagger generate -y`: the function list that Dagger reads is generated.

A question of the form "sleep N" makes `scope` wait N seconds first. The
stop test uses it to have a step that is still running when the kernel stops.

`page` is the stand-in page: it keeps the contract of the kind annotate
(ADR 0009) with no page program. A toy topology names it, and the
integration test of `loom open` asks it to send a canned result.

`probe` is the one function that calls a model. The topology does not name
it, so a run of the stub calls none. The integration test of the model proxy
calls it (ADR 0007).

`read_snapshot` reads the snapshot folder that the kernel hands a step
(docs/snapshots.md). The stub's own topology has no `snapshot` block and no step
names the function: with a block, every run of the stub would have to name
a workflow as its question. A toy topology names it, and the integration
test of the snapshot folder calls it. It calls no model.
"""

from __future__ import annotations

import asyncio
import json

from dagger import function, object_type
from dagger_clients.core import Directory, File, Service, core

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
        {"id": "research", "kind": "agent", "function": "research"},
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
    # A run reads one revision of a project artifact through this slot,
    # bound with --slot recall=<project artifact> at loom start (the spec workflow-slots).
    "slots": {
        "recall": {"description": "The lessons of earlier runs, as the deep-research workflow reads them. The stub makes no use of the content."},
    },
}


def envelope(step: str, output: dict, artifacts: list[dict] | None = None) -> str:
    """Return a canned envelope that ends as done."""
    conversation = {
        "model": "stub",
        "system": f"You are the canned {step} step.",
        "tools": [],
        "messages": [
            {"role": "user", "content": "The bundle."},
            {"role": "assistant", "content": json.dumps(output)},
        ],
        "usage": {"input": 0, "output": 0, "cache_read": 0, "cache_write": 0},
    }
    return json.dumps(
        {
            "outcome": "done",
            "output": output,
            "artifacts": artifacts or [],
            "conversations": [conversation],
            "tool_calls": {"search": 0, "fetch": 0},
            "error": "",
        }
    )


# The server of the stand-in page. It shows the artifact at GET /. A
# POST /send with the body {"result", "comment", "records"} makes it add its
# token and post the body to /result of the kernel's listener. It answers
# with the listener's status.
PAGE_SERVER = r"""
import html, http.server, json, os, urllib.error, urllib.request

CALLBACK = os.environ["LOOM_CALLBACK"]
TOKEN = os.environ["LOOM_TOKEN"]
NAME = os.environ["LOOM_NAME"]
ARTIFACT = open("/page/artifact", encoding="utf-8", errors="replace").read()


class Page(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        body = "<h1>%s</h1><pre>%s</pre>" % (html.escape(NAME), html.escape(ARTIFACT))
        self.reply(200, body.encode(), "text/html; charset=utf-8")

    def do_POST(self):
        if self.path != "/send":
            self.reply(404, b"only POST /send\n")
            return
        try:
            result = json.loads(self.rfile.read(int(self.headers.get("Content-Length") or 0)))
        except ValueError as e:
            self.reply(400, ("the body is not JSON: %s\n" % e).encode())
            return
        if not isinstance(result, dict):
            self.reply(400, b"the body is not a JSON object\n")
            return
        result["token"] = TOKEN
        request = urllib.request.Request(
            CALLBACK, data=json.dumps(result).encode(), method="POST",
            headers={"Content-Type": "application/json"},
        )
        try:
            with urllib.request.urlopen(request, timeout=30) as resp:
                status, text = resp.status, resp.read()
        except urllib.error.HTTPError as e:
            status, text = e.code, e.read()
        except OSError as e:
            status, text = 502, ("the listener: %s\n" % e).encode()
        self.reply(status, text)

    def reply(self, status, body, media_type="text/plain; charset=utf-8"):
        self.send_response(status)
        self.send_header("Content-Type", media_type)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass


http.server.ThreadingHTTPServer(("0.0.0.0", 8080), Page).serve_forever()
"""


def render_plan(plan: dict) -> str:
    """Return plan.md: each angle's question, and its reason after it.

    The stub cannot import the research package, so it renders its own.
    """
    lines = ["# The plan", ""]
    for n, angle in enumerate(plan["angles"], 1):
        question = " ".join(angle["question"].split())  # a heading holds one line
        lines += [f"## {n}. {question}", "", f"Why: {angle['why']}", ""]
    return "\n".join(lines)


async def read(bundle: File) -> dict:
    return json.loads(await bundle.contents())


@object_type
class Stub:
    @function
    def workflow(self) -> str:
        """Return the topology as JSON."""
        return json.dumps(TOPOLOGY)

    @function(cache="never")
    async def scope(self, bundle: File) -> str:
        """Return a canned plan for the bundle's question, and plan.md."""
        b = await read(bundle)
        question = b["input"]["question"]
        if question.startswith("sleep "):
            await asyncio.sleep(float(question.removeprefix("sleep ")))
        angle = {"question": f"What is known about: {question}", "why": "It is the question."}
        answer = b.get("answer") or {}
        if answer.get("answer") == "revise":
            angle["why"] = f"Revised after the comment: {answer.get('comment', '')}"
        plan = {"angles": [angle]}
        return envelope(
            "scope",
            plan,
            [
                {
                    "name": "plan.md",
                    "media_type": "text/markdown",
                    "content": render_plan(plan),
                    "why": "The stub workflow writes a canned plan.",
                }
            ],
        )

    @function(cache="never")
    async def research(self, bundle: File) -> str:
        """Return one canned finding for each angle of the plan."""
        b = await read(bundle)
        findings = [
            {"claim": f"A canned claim for: {a['question']}", "url": "https://example.com/", "quote": "A canned quote."}
            for a in b["outputs"]["scope"]["angles"]
        ]
        return envelope("research", {"findings": findings})

    @function(cache="never")
    async def write(self, bundle: File) -> str:
        """Return a canned report built from the findings."""
        b = await read(bundle)
        lines = [f"# {b['input']['question']}", "", "A canned report.", ""]
        lines += [f"- {f['claim']} ({f['url']})" for f in b["outputs"]["research"]["findings"]]
        report = "\n".join(lines) + "\n"
        return envelope(
            "write",
            {"title": b["input"]["question"]},
            [
                {
                    "name": "report.md",
                    "media_type": "text/markdown",
                    "content": report,
                    "why": "The stub workflow writes a canned report.",
                }
            ],
        )

    @function
    def page(
        self,
        artifact: File,
        name: str,
        callback: Service,
        callback_port: int,
        token: str,
        comments: File | None = None,
    ) -> Service:
        """Serve the stand-in page of the artifact on port 8080.

        It keeps the contract of the kind annotate: callback is the kernel's
        listener, and the page posts its one result to /result there, with
        the token. It sends a canned result when a POST /send asks it to.
        comments, the file of the marked comments to show again, is kept at
        /page/comments.json and shown nowhere.
        """
        ctr = core().container().from_("python:3-slim")
        if comments is not None:
            ctr = ctr.with_file("/page/comments.json", comments)
        return (
            ctr
            .with_file("/page/artifact", artifact)
            .with_new_file("/page/server.py", PAGE_SERVER)
            .with_env_variable("LOOM_CALLBACK", f"http://callback:{callback_port}/result")
            .with_env_variable("LOOM_TOKEN", token)
            .with_env_variable("LOOM_NAME", name)
            .with_service_binding("callback", callback)
            .with_exposed_port(8080)
            .as_service(args=["python", "/page/server.py"])
        )

    @function(cache="never")
    async def read_snapshot(self, bundle: File, records: Directory) -> str:
        """Return the workflow and the feedback ids of the snapshot folder.

        records is the snapshot folder of the run. The function reads the
        frozen file, snapshot.json, in it. The output holds the name of the
        workflow to learn from, and the id of each feedback record in the
        order of the file. The kernel hands every step the bundle, and this
        function makes no use of it.
        """
        snapshot = json.loads(await records.file("snapshot.json").contents())
        output = {
            "workflow": snapshot["workflow"],
            "feedback": [record["id"] for record in snapshot["feedback"]],
        }
        return envelope("read_snapshot", output)

    @function(cache="never")
    async def probe(self, bundle: File) -> str:
        """Ask the model the bundle's question and return what it did."""
        b = await read(bundle)
        llm = core().llm(model="claude-haiku-5-5").without_default_system_prompt().with_prompt(b["input"]["question"])
        steps = 0
        while await llm.has_pending() and steps < 4:
            llm = await llm.step().sync()
            steps += 1
        calls = [
            await block.tool_name()
            for message in await llm.messages()
            for block in await message.content()
            if "TOOL_CALL" in str(await block.kind())
        ]
        return envelope("probe", {"reply": await llm.last_reply(), "steps": steps, "calls": calls})
