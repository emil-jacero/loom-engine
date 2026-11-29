#!/usr/bin/env python3
"""PROTOTYPE, throwaway. Run: python3 check.py [scenario ...]

It starts a fake Messages API on the Docker bridge, points Dagger's model
calls at it with a stand-in key, calls the function probe of the prototype
module for each scenario, and prints what the fake server got and what the
function saw. No request reaches a real model: the only model address in the
environment of the dagger subprocess is the fake server, and the key is a
stand-in that no real API accepts.
"""

import http.server
import json
import os
import pathlib
import socket
import subprocess
import sys
import tempfile
import threading

HERE = pathlib.Path(__file__).resolve().parent
MODULE = HERE / "ws" / "modules" / "proto"
OUT = HERE / "out"
BRIDGE = "172.17.0.1"  # docker0: the address that the local Dagger engine can reach
KEY = "a-key-for-the-stand-in"
# The variables that would route Dagger's model calls elsewhere (internal/kernel/dagger.go, modelEnv).
DROP = ("ANTHROPIC_", "OPENAI_", "OPENROUTER_", "GEMINI_", "LOCAL_API_KEY=", "LOCAL_BASE_URL=", "LOCAL_MODEL=", "LOCAL_SMALL_MODEL=", "LOCAL_API_COMPAT=")

TOOL = {"tool": "answer", "input": {"choice": "B", "reason": "Blue fits."}}  # the member name, as the schema of Proto.answer offers it
TOOL_LOWER = {"tool": "answer", "input": {"choice": "b", "reason": "Blue fits."}}
TEXT = {"text": "I pick b, because blue fits."}
DONE = {"text": "Done."}

# name: (which, mode, the replies of the fake model in order; the last one repeats)
SCENARIOS = {
    "none-one": ("none", "one", [TEXT]),
    "self-one": ("self", "one", [TOOL, DONE]),
    "self-loop": ("self", "loop", [TOOL, DONE]),
    "selftext-one": ("selftext", "one", [{"tool": "answerText", "input": {"choice": "b", "reason": "Blue fits."}}, DONE]),
    "desk-one": ("desk", "one", [TOOL_LOWER, DONE]),
    "self-lower-value": ("self", "one", [TOOL_LOWER, DONE]),
    "self-retry": ("self", "retry", [{"tool": "answer", "input": {"choice": "e", "reason": "No such letter."}}, TOOL, DONE]),
    "self-text-reply": ("self", "loop", [TEXT]),
    "self-bad-enum": ("self", "loop", [{"tool": "answer", "input": {"choice": "e", "reason": "No such letter."}}, DONE]),
}


class Fake(http.server.BaseHTTPRequestHandler):
    requests: list = []
    replies: list = []
    protocol_version = "HTTP/1.1"

    def log_message(self, *args):
        pass

    def do_POST(self):
        raw = self.rfile.read(int(self.headers.get("Content-Length", "0")))
        try:
            body = json.loads(raw)
        except ValueError:
            body = {"unreadable": raw.decode(errors="replace")[:500]}
        n = len(Fake.requests)
        Fake.requests.append({"path": self.path, "x-api-key": self.headers.get("X-Api-Key"), "body": body})
        reply = Fake.replies[min(n, len(Fake.replies) - 1)]
        if "tool" in reply:
            block = {"type": "tool_use", "id": f"toolu_{n}", "name": reply["tool"], "input": reply["input"]}
            stop = "tool_use"
        else:
            block = {"type": "text", "text": reply["text"]}
            stop = "end_turn"
        usage = {"input_tokens": 3, "output_tokens": 2}
        message = {"id": f"msg_{n}", "type": "message", "role": "assistant", "model": "stand-in", "content": [block],
                   "stop_reason": stop, "stop_sequence": None, "usage": usage}
        if body.get("stream") is not True:
            data = json.dumps(message).encode()
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(data)))
            self.end_headers()
            self.wfile.write(data)
            return
        # A streamed reply, as internal/kernel/standin_test.go writes it.
        if "tool" in reply:
            start = {"type": "tool_use", "id": block["id"], "name": reply["tool"], "input": {}}
            delta = {"type": "input_json_delta", "partial_json": json.dumps(reply["input"])}
        else:
            start = {"type": "text", "text": ""}
            delta = {"type": "text_delta", "text": reply["text"]}
        opening = dict(message, content=[], stop_reason=None)
        events = [
            ("message_start", {"type": "message_start", "message": opening}),
            ("content_block_start", {"type": "content_block_start", "index": 0, "content_block": start}),
            ("content_block_delta", {"type": "content_block_delta", "index": 0, "delta": delta}),
            ("content_block_stop", {"type": "content_block_stop", "index": 0}),
            ("message_delta", {"type": "message_delta", "delta": {"stop_reason": stop, "stop_sequence": None}, "usage": {"output_tokens": 2}}),
            ("message_stop", {"type": "message_stop"}),
        ]
        data = "".join(f"event: {name}\ndata: {json.dumps(event)}\n\n" for name, event in events).encode()
        self.send_response(200)
        self.send_header("Content-Type", "text/event-stream")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)


def run(name):
    which, mode, replies = SCENARIOS[name]
    Fake.requests, Fake.replies = [], replies
    server = http.server.ThreadingHTTPServer((BRIDGE, 0), Fake)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    url = f"http://{BRIDGE}:{server.server_address[1]}"

    env = {k: v for k, v in os.environ.items() if not any(f"{k}=".startswith(p) for p in DROP)}
    env["ANTHROPIC_BASE_URL"], env["ANTHROPIC_API_KEY"] = url, KEY
    # The guard: the one model address is the fake server on the bridge, and the key is the stand-in.
    model_vars = {k: v for k, v in env.items() if any(f"{k}=".startswith(p) for p in DROP)}
    assert model_vars == {"ANTHROPIC_BASE_URL": url, "ANTHROPIC_API_KEY": KEY}, model_vars
    assert socket.gethostbyname(BRIDGE) == BRIDGE and ":3000" not in url
    print(f"\n===== {name}: which={which} mode={mode}")
    print(f"ANTHROPIC_BASE_URL={env['ANTHROPIC_BASE_URL']} (the fake server), ANTHROPIC_API_KEY={KEY}")

    with tempfile.TemporaryDirectory(prefix="proto-run-") as cwd:  # a folder with no .env file
        proc = subprocess.run(
            ["dagger", "api", "call", "--silent", "-m", str(MODULE), "probe", "--which", which, "--mode", mode],
            cwd=cwd, env=env, capture_output=True, text=True, timeout=600,
        )
    server.shutdown()
    OUT.mkdir(exist_ok=True)
    (OUT / f"{name}.requests.json").write_text(json.dumps(Fake.requests, indent=1) + "\n")
    (OUT / f"{name}.probe.txt").write_text(proc.stdout + ("\n--- stderr ---\n" + proc.stderr[-3000:] if proc.returncode else ""))
    print(f"dagger exit {proc.returncode}; the fake server got {len(Fake.requests)} request(s)")
    for i, r in enumerate(Fake.requests):
        b = r["body"]
        tools = b.get("tools") or []
        print(f"- request {i}: path={r['path']} key={'stand-in' if r['x-api-key'] == KEY else r['x-api-key']} model={b.get('model')} "
              f"stream={b.get('stream')} tool_choice={json.dumps(b.get('tool_choice'))} tools={[t.get('name') for t in tools]} "
              f"messages={len(b.get('messages') or [])}")
        for t in tools:
            if t.get("name") in ("answer", "answerText"):
                print("  tool as sent:", json.dumps(t))
    print("probe output:")
    print(proc.stdout if proc.returncode == 0 else proc.stdout + "\nSTDERR: " + proc.stderr[-2500:])


if __name__ == "__main__":
    for scenario in sys.argv[1:] or list(SCENARIOS):
        run(scenario)
