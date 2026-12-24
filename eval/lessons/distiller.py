"""Loom's distiller, run without the engine: its real code, a snapshot folder as the kernel writes it, and a chat with the model API.

The step distill of workflows/recall imports nothing of Dagger, and takes its chat and its tools
as arguments. So the test hands it a chat of its own and changes nothing in it. tools.json holds
the tools as Dagger offers them to the model, recorded from a real loom run. tests/ compares
every request of an exchange with the requests of that run.
"""

from __future__ import annotations

import asyncio
import hashlib
import importlib
import json
import re
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[1]
STEP = REPO / "workflows" / "recall" / "modules" / "distill" / "src" / "recall_distill"
SNAPSHOT = REPO / "modules" / "snapshot" / "src" / "snapshot"
for folder in (REPO / "modules" / "role" / "src", SNAPSHOT, STEP):
    if str(folder) not in sys.path:
        sys.path.append(str(folder))

step = importlib.import_module("step")  # the distiller of Loom
snapshot_tools = importlib.import_module("folder")  # its tools files, read and search
RECEIVED = json.loads(re.search(r'^RECEIVED = (".*")$', (STEP / "__init__.py").read_text(), re.MULTILINE).group(1))
TOOLS = json.loads((HERE / "tools.json").read_text())

ARTIFACT = "lessons"  # the name of the project artifact that holds the lessons
WORKFLOW = "bid-desk"
STEP_NAME = "decide"


# --- the snapshot folder -------------------------------------------------------


def _sha(text: str) -> str:
    return hashlib.sha256(text.encode()).hexdigest()


def _json(value) -> str:
    return json.dumps(value, ensure_ascii=False, separators=(",", ":"))


def snapshot(answers: list[dict], revisions: list[dict]) -> dict[str, str]:
    """The files of the snapshot folder, by path, in the form of internal/kernel/snapshot.go.

    Each answer holds run, question, answer, reason, conversation, revision (the number of the
    lessons that it had, 0 for none) and review (or None). Each revision holds number, text,
    run and why. The times count up in seconds and mean nothing.
    """
    files, runs, records, seq = {}, [], [], 0

    def time() -> str:
        return f"2027-01-01T{seq // 3600 % 24:02}:{seq // 60 % 60:02}:{seq % 60:02}Z"

    bound = {r["number"]: {"artifact": ARTIFACT, "revision": r["number"], "digest": _sha(r["text"])} for r in revisions}
    for a in answers:
        content = _json({"answers": [{"id": "answer", "answer": a["answer"], "reason": a["reason"]}]})
        digest = _sha(content)
        given = {"question": a["question"]}
        memory = {"recall": bound[a["revision"]]} if a["revision"] else {}
        done = {"artifacts": [{"name": "answer.json", "media_type": "application/json", "digest": digest, "revision": 1,
                               "why": f"The answer that the model gave for the notice of the run: {a['answer']}."}],
                "conversations": [a["conversation"]]}
        events = (
            ("loom.run.start", {"workflow": WORKFLOW}, {"input": given, "memory": memory}),
            ("loom.step.start", {"launch": 1}, {"run": a["run"], "step": STEP_NAME, "input": given}),
            ("loom.step.end", {"outcome": "done" if a["answer"] else "invalid", "tool_calls": {}}, done if a["answer"] else {"conversations": [a["conversation"]]}),
            ("loom.run.end", {"status": "delivered" if a["answer"] else "abandoned"}, {}),
        )
        lines, created = [], None
        for event, attrs, body in events:
            seq += 1
            created = created or time()
            lines.append(_json({"seq": seq, "time": time(), "event": event, "step": STEP_NAME, "attrs": attrs, "body": body}))
        files[f"journals/{a['run']}.jsonl"] = "\n".join(lines) + "\n"
        runs.append({"id": a["run"], "status": events[-1][1]["status"], "module_digest": _sha(WORKFLOW), "input": given,
                     "created": created, "memory": memory, "journal_end": seq})
        if a["review"]:
            files[f"artifacts/{digest}"] = content
            records.append(_record(len(records) + 1, time(), a, digest))
    listed = []
    for r in revisions:
        files[f"artifacts/{_sha(r['text'])}"] = r["text"]
        listed.append({"revision": r["number"], "digest": _sha(r["text"]), "maker": f"{r['run']}/distill", "time": time(), "why": r["why"]})
    frozen = {"workflow": WORKFLOW, "runs": runs, "feedback": records, "revisions": {ARTIFACT: listed}}
    files["snapshot.json"] = json.dumps(frozen, indent=2, ensure_ascii=False) + "\n"
    return files


def _record(number: int, time: str, answer: dict, digest: str) -> dict:
    said = answer["review"]
    record = {"id": f"f-{number}", "time": time, "run": answer["run"], "step": STEP_NAME, "target": {"artifact": f"sha256:{digest}"}, "kind": said["kind"]}
    if said["kind"] == "correction":
        record["target"]["selector"] = {"item": "answer", "field": "answer"}
        record |= {"value": said["right"], "reason": said["reason"]}
    return record | {"author": {"kind": "person"}}


# --- the chat --------------------------------------------------------------------


class Chat:
    """A conversation with the model API that behaves as loom_role.chat.Chat does, over Dagger."""

    def __init__(self, call, files: dict[str, str], model, system, *, effort, max_steps, max_tokens, tool_names=(), wrap_up="", reserve=0, **_objects):
        self.call_model, self.files = call, files
        self.model, self.system, self.effort = model, system, effort
        self.steps_left, self.max_tokens, self.cap = max_steps, max_tokens, max_tokens
        self.tool_names, self.wrap_up, self.reserve = list(tool_names), wrap_up, reserve
        self.stopped, self.api, self.bills = "", [], []

    async def send(self, prompt: str) -> str | None:
        self.api.append({"role": "user", "content": [{"type": "text", "text": prompt}]})
        first = True
        while True:
            if self.steps_left == 0:
                self.stopped = "the cap on model calls was reached"
                return None
            if not first and self.wrap_up and self.steps_left <= self.reserve:
                self.api[-1]["content"].append({"type": "text", "text": self.wrap_up})
                self.wrap_up = ""
            first = False
            self.steps_left -= 1
            reply = self.call_model(model=self.model, system=self.system, messages=self.api, tools=TOOLS, effort=self.effort, max_tokens=self.max_tokens)
            self.bills.append({"usage": reply["usage"], "cost": reply["cost"], "seconds": reply["seconds"]})
            if reply["stop_reason"] in ("max_tokens", "model_context_window_exceeded"):
                # Once more with twice the room, and only once.
                if reply["stop_reason"] != "max_tokens" or self.max_tokens > self.cap or self.steps_left == 0:
                    self.stopped = f"a reply was cut off ({reply['stop_reason']})"
                    return None
                self.max_tokens *= 2
                continue
            if reply["stop_reason"] == "refusal":
                self.stopped = "the model refused"
                return None
            if reply["content"]:
                self.api.append({"role": "assistant", "content": reply["content"]})
            calls = [b for b in reply["content"] if b["type"] == "tool_use"]
            if not calls:
                return "".join(b["text"] for b in reply["content"] if b["type"] == "text")
            self.api.append({"role": "user", "content": [self._result(c) for c in calls]})

    def _result(self, call: dict) -> dict:
        text, failed = self._tool(call["name"], call["input"])
        return {"type": "tool_result", "tool_use_id": call["id"], "is_error": failed, "content": [{"type": "text", "text": text}]}

    def _tool(self, name: str, given: dict) -> tuple[str, bool]:
        tool = next((t for t in TOOLS if t["name"] == name), None)
        if tool is None:
            return f"unknown tool: {name}", True
        schema = tool["input_schema"]
        missing = [f'missing required argument: "{k}"' for k in schema.get("required", []) if k not in given]
        kinds = {"string": str, "integer": int, "array": list}
        wrong = [f'argument "{k}": want {p["type"]}' for k, p in schema["properties"].items() if k in given and not isinstance(given[k], kinds[p["type"]])]
        wrong += [f'unknown argument: "{k}"' for k in given if k not in schema["properties"]]
        if missing or wrong:
            return "; ".join(missing + wrong), True
        if name == "files":
            return snapshot_tools.files({p: len(t.encode()) for p, t in self.files.items()}, **given), False
        if name in ("read", "search"):
            return getattr(snapshot_tools, name)(self.files, **given), False
        return RECEIVED, False

    async def messages(self) -> list[dict]:
        return [{"role": m["role"], "content": [_block(b) for b in m["content"]]} for m in self.api]

    async def conversation(self, name: str = "") -> dict:
        usage = {k: sum(b["usage"][k] for b in self.bills) for k in ("input", "output", "cache_read", "cache_write")}
        record = {"model": self.model, "system": self.system, "tools": self.tool_names, "messages": await self.messages(), "usage": usage}
        return {"name": name, **record} if name else record


def _block(block: dict) -> dict:
    """A block of the API in the form in which a step of Loom records it."""
    if block["type"] == "tool_use":
        return {"kind": "tool_call", "tool": block["name"], "arguments": block["input"], "call_id": block["id"]}
    if block["type"] == "tool_result":
        return {"kind": "tool_result", "call_id": block["tool_use_id"], "errored": block["is_error"], "text": block["content"][0]["text"]}
    return {"kind": block["type"], "text": block.get("text") or block.get("thinking") or ""}


# --- one run ---------------------------------------------------------------------


def distill(call, files: dict[str, str], earlier: dict | None, workflow: str = WORKFLOW, artifact: str = ARTIFACT) -> dict:
    """Run the distiller once. earlier is the revision that counts now, or None.

    Return outcome, error, text (the next revision, or None), why, review and bills. Every draft
    counts as it is: nobody answers the review.
    """
    def read_file(path: str) -> str:
        if path not in files:
            raise FileNotFoundError(f"{path}: the snapshot folder holds no such file")
        return files[path]

    chats = []

    def new_chat(model, system, **given):
        chats.append(Chat(call, files, model, system, **given))
        return chats[-1]

    memory = {"artifact": artifact, "revision": earlier["number"] if earlier else 0, "content": earlier["text"] if earlier else ""}
    bundle = {"input": {"question": workflow}, "memory": {"recall": memory}}
    envelope = json.loads(asyncio.run(step.distill(bundle, read_file, new_chat, None, None)))
    given = {a["name"]: a for a in envelope["artifacts"]}
    lessons = given.get("lessons.json", {})
    said = (envelope["output"] or {}).get("says", "")  # with nothing new there is no error, and the step says so
    return {
        "outcome": envelope["outcome"], "error": envelope["error"] or said, "text": lessons.get("content"), "why": lessons.get("why", ""),
        "review": given.get("review.md", {}).get("content"), "bills": [b for c in chats for b in c.bills],
        "conversations": envelope["conversations"],
    }
