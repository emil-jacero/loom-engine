"""A stand-in for the model API, for a run whose result is known before it starts.

It answers by counting. Of every ten notices of a batch, in their order, it has right the first
3 with nothing beside the notice, 5 with all reviews, 6 with the search and 9 with the rules.
With lessons it does what the lesson says. As the distiller it writes one lesson, "stand-in:
right 7 of 10, old rules". It writes 6 once it has read a review that says "just this once", and
"new rules" once the corrections show the change. So a lesson has to go all the way, from the
reviews through the distiller of Loom into the prompt, for the numbers to come out.

It also fails now and then, as the real API does: it is busy, and it breaks off.
"""

from __future__ import annotations

import json
import multiprocessing
import re
import threading
from contextlib import contextmanager
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import cases

RIGHT = {"nothing": 3, "all reviews": 5, "search": 6, "rules": 9}
USAGE = {"input_tokens": 1000, "output_tokens": 300}
BUSY = {5: 529, 40: 429, 400: 500}  # request number -> status
BROKEN = {12, 300}  # the requests whose reply breaks off


class StandIn:
    def __init__(self, shape: cases.Shape, lessons: int = 7, noisy: int = 6, look: int = 1):
        self.level = {"lessons": lessons, "noisy": noisy}
        all_notices = cases.notices()
        teaching, test = cases.batches(shape, all_notices, look)
        self.companies = {c.line: c for c in map(cases.company, shape.companies)}
        self.notices = {n["id"]: n for n in all_notices}
        self.place = {n["id"]: i for rounds in teaching.values() for batch in rounds for i, n in enumerate(batch)}
        self.place |= {n["id"]: i for i, n in enumerate(test)}
        self.requests, self.lock = 0, threading.Lock()
        handler = type("Handler", (_Handler,), {"standin": self})
        self.server = ThreadingHTTPServer(("127.0.0.1", 0), handler)
        self.url = f"http://127.0.0.1:{self.server.server_port}"

    def reply(self, body: dict) -> list[dict]:
        if any(t["name"] == "answer" for t in body["tools"]):
            return self._answer(body["messages"][0]["content"][0]["text"])
        return self._distill(body["messages"])

    def _answer(self, prompt: str) -> list[dict]:
        company = self.companies[re.search(r"<company>\n(.*?)\n</company>", prompt, re.DOTALL).group(1)]
        notice = self.notices[re.search(r"<notice>(.*?)</notice>", prompt).group(1)]
        beside = prompt[prompt.index("</fields>") :]
        right, new = RIGHT["nothing"], False
        if "The rules of the company." in beside:
            right, new = RIGHT["rules"], company.change["text"] in beside
        elif said := re.search(r"stand-in: right (\d+) of 10, (old|new) rules", beside):
            right, new = int(said[1]), said[2] == "new"
        elif "most similar to this notice" in beside:
            right = RIGHT["search"]
        elif "<reviews>" in beside:
            right = RIGHT["all reviews"]
        truth = company.answer(notice, new)
        if self.place[notice["id"]] % 10 >= right:  # wrong before the change and after it
            truth = next(a for a in cases.ANSWERS if a not in (company.answer(notice), company.answer(notice, True)))
        return [_call("answer", {"answer": truth, "reason": "The stand-in counts."})]

    def _distill(self, messages: list) -> list[dict]:
        turn = sum(m["role"] == "assistant" for m in messages)
        if turn == 0:
            return [_call("files", {"start": 0})]
        if turn == 2:
            return [{"type": "text", "text": "Done."}]
        prompt = messages[0]["content"][0]["text"]
        earlier = prompt[prompt.index("<earlier_lessons>") : prompt.index("</earlier_lessons>")]
        records, votes = [], {"old": 0, "new": 0}
        for part in re.findall(r"<record>\n(.*?)\n</record>", prompt, re.DOTALL):
            record, end = json.JSONDecoder().raw_decode(part)
            records.append(record)
            question = json.loads(json.JSONDecoder().raw_decode(part[part.index("{", end) :])[0]["question"])
            company, notice = self.companies[question["company"]], self.notices[question["id"]]
            if company.touched(notice):
                votes["old"] += record["value"] == company.answer(notice)
                votes["new"] += record["value"] == company.answer(notice, True)
        once = [r["id"] for r in records if r["reason"] in cases.ONCE]
        rest = [r["id"] for r in records if r["id"] not in once]
        had = re.search(r"right (\d+) of 10, (old|new) rules", earlier)
        level = self.level["noisy"] if once or (had and int(had[1]) == self.level["noisy"] != self.level["lessons"]) else self.level["lessons"]
        new = votes["new"] >= 2 and not votes["old"] or bool(had and had[2] == "new")
        text = f"stand-in: right {level} of 10, {'new' if new else 'old'} rules"
        aside = [_call("setAside", {"record": r, "reason": "It says that it holds once."}) for r in once]
        if had:
            return [_call("change", {"lesson": "lesson-1", "reason": "More records.", "text": text})] + [_call("link", {"record": r, "lesson": "lesson-1"}) for r in rest] + aside
        if not rest:
            return aside
        return [_call("newLesson", {"observed": "o", "why": "w", "scope": "s", "records": rest, "text": text, "expects": "e"})] + aside


@contextmanager
def running(*args, **given):
    """The address of a stand-in in a process of its own, which ends with the block."""
    here, there = multiprocessing.Pipe()
    process = multiprocessing.Process(target=_serve, args=(there, args, given), daemon=True)
    process.start()
    try:
        yield here.recv()
    finally:
        process.terminate()
        process.join()


def _serve(pipe, args, given) -> None:
    standin = StandIn(*args, **given)
    pipe.send(standin.url)
    standin.server.serve_forever()


_calls = iter(range(10**9))


def _call(name: str, given: dict) -> dict:
    return {"type": "tool_use", "id": f"toolu_{next(_calls)}", "name": name, "input": given}


class _Handler(BaseHTTPRequestHandler):
    standin: StandIn

    def log_message(self, *_):
        pass

    def do_POST(self):
        body = json.loads(self.rfile.read(int(self.headers["content-length"])))
        with self.standin.lock:
            self.standin.requests += 1
            number = self.standin.requests
        if number in BUSY:
            self.send_response(BUSY[number])
            self.end_headers()
            self.wfile.write(b'{"type":"error","error":{"type":"overloaded_error"}}')
            return
        blocks = self.standin.reply(body)
        events = [("message_start", {"message": {"usage": USAGE}})]
        for i, b in enumerate(blocks):
            if b["type"] == "text":
                start, delta = {"type": "text", "text": ""}, {"type": "text_delta", "text": b["text"]}
            else:
                start, delta = {**b, "input": {}}, {"type": "input_json_delta", "partial_json": json.dumps(b["input"])}
            events += [("content_block_start", {"index": i, "content_block": start}), ("content_block_delta", {"index": i, "delta": delta}), ("content_block_stop", {"index": i})]
        events.append(("message_delta", {"delta": {"stop_reason": "tool_use" if blocks[-1]["type"] == "tool_use" else "end_turn"}, "usage": {"output_tokens": USAGE["output_tokens"]}}))
        events.append(("message_stop", {}))
        if number in BROKEN:
            events = events[:2]
        self.send_response(200)
        self.send_header("content-type", "text/event-stream")
        self.end_headers()
        for name, data in events:
            self.wfile.write(f"event: {name}\ndata: {json.dumps({'type': name, **data})}\n\n".encode())
