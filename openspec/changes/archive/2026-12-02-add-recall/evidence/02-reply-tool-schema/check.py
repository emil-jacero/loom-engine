#!/usr/bin/env python3
"""PROTOTYPE, throwaway. Run: python3 -I check.py [scenario ...]

It starts a fake Messages API on the Docker bridge, points Dagger's model
calls at it with a stand-in key, calls the function probe of the prototype
module for each scenario, and prints what the fake server got and what the
function saw. No request reaches a real model: the only model address in the
environment of the dagger subprocess is the fake server, and the key is a
stand-in that no real API accepts.

A scenario whose name starts with "gen-" makes no model call at all. It
writes one file of odd/cases as the source of the module of the workspace
ws-odd, runs dagger generate there twice, and records what Dagger said.
"""

import http.server
import json
import os
import pathlib
import re
import shutil
import socket
import subprocess
import sys
import tempfile
import threading
import time

HERE = pathlib.Path(__file__).resolve().parent
MODULE = HERE / "ws" / "modules" / "proto"
OUT = HERE / "out"
ODD = HERE / "ws-odd"  # a second workspace, for argument types that may not generate
CASES = HERE / "odd-cases"
SHELF_TOOLS = ("files", "read", "search")
BRIDGE = "172.17.0.1"  # docker0: the address that the local Dagger engine can reach
KEY = "a-key-for-the-stand-in"
# The variables that would route Dagger's model calls elsewhere (internal/kernel/dagger.go, modelEnv).
DROP = ("ANTHROPIC_", "OPENAI_", "OPENROUTER_", "GEMINI_", "LOCAL_API_KEY=", "LOCAL_BASE_URL=", "LOCAL_MODEL=", "LOCAL_SMALL_MODEL=", "LOCAL_API_COMPAT=")


def use(tool, **arguments):
    """One tool_use block of a reply of the fake model."""
    return {"tool": tool, "input": arguments}


def say(text):
    """One text block of a reply of the fake model."""
    return {"text": text}


DONE = [say("Done.")]
ENTRY = {"lesson": "lesson-1", "decision": "keep"}
FLAT = "keep,change,drop,newLesson,link,setAside"
# One reply of the distiller in the flat form: eight tool calls in one message.
FLAT_REPLY = [
    use("keep", lesson="lesson-1"),
    use("change", lesson="lesson-2", reason="The team moved to pnpm.", text="Use pnpm, never npm."),
    use("drop", lesson="lesson-3", reason="The tool is gone."),
    use("newLesson", observed="The build broke twice.", why="The lock file was stale.", scope="every repo",
        records=["f-12", "f-14"], text="Refresh the lock file first.", expects="No stale lock file."),
    use("newLesson", observed="A second thing.", why="A second cause.", scope="one repo",
        records=["f-15"], text="A second lesson.", expects="A second check.", id="lesson-9"),
    use("link", record="f-13", lesson="lesson-1"),
    use("keep", lesson="lesson-4"),
    use("setAside", record="f-16", reason="It says nothing new."),
]


def with_entry_id(requests):
    """The reply after makeEntry: hand the text of its tool result to byObject and oneObject as the entry."""
    results = [b for m in requests[-1]["body"]["messages"] for b in m["content"]
               if isinstance(b, dict) and b.get("type") == "tool_result"]
    content = results[-1]["content"]
    text = content if isinstance(content, str) else "".join(c.get("text", "") for c in content)
    return [use("byObject", entries=[text]), use("oneObject", entry=text)]


def nested_reply(requests):
    """The whole reply as one call of the tool of the MCP server, by the name that Dagger gave the tool."""
    name = next(t["name"] for t in requests[-1]["body"]["tools"] if "reply" in t["name"].lower())
    return [use(
        name,
        decisions=[{"lesson": "lesson-1", "decision": "keep"},
                   {"lesson": "lesson-2", "decision": "change", "reason": "The team moved to pnpm.", "text": "Use pnpm, never npm."}],
        new_lessons=[{"observed": "The build broke twice.", "why": "The lock file was stale.", "scope": "every repo",
                      "records": ["f-12", "f-14"], "text": "Refresh the lock file first.", "expects": "No stale lock file."}],
        links=[{"record": "f-13", "lesson": "lesson-1"}],
        set_aside=[{"record": "f-16", "reason": "It says nothing new."}],
    )]


# name: (bind, shelf_at, mode, the replies of the fake model in order; the last one repeats).
# A reply is a list of blocks, or a function that makes one from the requests so far.
SCENARIOS = {
    # Part 1
    "lists": ("tags,grid", "", "one", [[
        use("tags", records=["f-12", "f-14"]),
        use("grid", rows=[["a", "b"], ["c"]], counts=[1, 2], flags=[True, False], letters=["A", "B"]),
    ]]),
    # Part 2
    "object-nested": ("byObject,oneObject,makeEntry", "", "one", [[
        use("byObject", entries=[ENTRY]),
        use("oneObject", entry=ENTRY),
    ]]),
    "object-by-id": ("byObject,oneObject,makeEntry", "", "loop", [
        [use("makeEntry", lesson="lesson-1", decision="keep")],
        with_entry_id,
        DONE,
    ]),
    "json": ("byJson,byJsonList", "", "one", [[
        use("byJson", entries=json.dumps([ENTRY])),      # a text that holds JSON
        use("byJson", entries=[ENTRY]),                  # the list itself
        use("byJson", entries=ENTRY),                    # one object
        use("byJsonList", entries=[json.dumps(ENTRY)]),  # a list of texts that hold JSON
        use("byJsonList", entries=[ENTRY]),              # a list of objects
    ]]),
    # Part 2, outside the Python SDK: a tool of an MCP server, beside the tools of the second module.
    "mcp-nested": ("mcp", "before", "one", [nested_reply]),
    "mcp-outside-schema": ("mcp", "before", "one", [[  # no links, no set_aside, a decision outside the enum, a field too many
        use("reply", decisions=[{"lesson": "lesson-1", "decision": "maybe", "extra": 1}], new_lessons="none"),
    ]]),
    # Part 3
    "optional": ("opt", "", "one", [[
        use("opt", lesson="lesson-1"),
        use("opt", lesson="lesson-1", reason="r", text="t", count=7, flag=True, records=["f-1"], letter="B"),
        use("opt", lesson="lesson-1", text=None, records=None, letter=None),
        use("opt", reason="no lesson"),
    ]]),
    # Part 4
    "shelf-only": ("", "only", "one", [[use("read", path="a.txt")]]),
    "two-shelf-first": (FLAT, "before", "loop", [[use("read", path="a.txt")], [use("keep", lesson="lesson-1")], DONE]),
    "two-own-first": (FLAT, "after", "loop", [[use("read", path="a.txt")], [use("keep", lesson="lesson-1")], DONE]),
    # Part 5
    "flat-one-call": (FLAT, "before", "one", [FLAT_REPLY]),
    "flat-loop": (FLAT, "before", "loop", [[use("files"), use("read", path="a.txt")], FLAT_REPLY, DONE]),
    "flat-mixed": (FLAT, "before", "one", [[
        say("I read one more file and then decide."),
        use("read", path="a.txt"),
        use("keep", lesson="lesson-1"),
        use("drop", lesson="lesson-3"),                           # the required reason is missing
        use("nope", lesson="lesson-4"),                           # no such tool
        use("probe"),                                             # a function that except_ hides
        use("keep", lesson="lesson-5", extra="not in the schema"),
        use("setAside", record="f-16", reason="It says nothing new."),
    ]]),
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
        if callable(reply):
            reply = reply(Fake.requests)
        blocks = [
            {"type": "tool_use", "id": f"toolu_{n}_{i}", "name": b["tool"], "input": b["input"]} if "tool" in b
            else {"type": "text", "text": b["text"]}
            for i, b in enumerate(reply)
        ]
        stop = "tool_use" if any(b["type"] == "tool_use" for b in blocks) else "end_turn"
        usage = {"input_tokens": 3, "output_tokens": 2}
        message = {"id": f"msg_{n}", "type": "message", "role": "assistant", "model": "stand-in", "content": blocks,
                   "stop_reason": stop, "stop_sequence": None, "usage": usage}
        Fake.requests[-1]["reply"] = blocks
        if body.get("stream") is not True:
            data = json.dumps(message).encode()
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(data)))
            self.end_headers()
            self.wfile.write(data)
            return
        # A streamed reply, as internal/kernel/standin_test.go writes it, with one content block after the other.
        opening = dict(message, content=[], stop_reason=None)
        events = [("message_start", {"type": "message_start", "message": opening})]
        for i, block in enumerate(blocks):
            if block["type"] == "tool_use":
                start = dict(block, input={})
                delta = {"type": "input_json_delta", "partial_json": json.dumps(block["input"])}
            else:
                start = {"type": "text", "text": ""}
                delta = {"type": "text_delta", "text": block["text"]}
            events += [
                ("content_block_start", {"type": "content_block_start", "index": i, "content_block": start}),
                ("content_block_delta", {"type": "content_block_delta", "index": i, "delta": delta}),
                ("content_block_stop", {"type": "content_block_stop", "index": i}),
            ]
        events += [
            ("message_delta", {"type": "message_delta", "delta": {"stop_reason": stop, "stop_sequence": None}, "usage": {"output_tokens": 2}}),
            ("message_stop", {"type": "message_stop"}),
        ]
        data = "".join(f"event: {name}\ndata: {json.dumps(event)}\n\n" for name, event in events).encode()
        self.send_response(200)
        self.send_header("Content-Type", "text/event-stream")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)


def clean_env():
    """The environment of a dagger subprocess with every model variable taken out."""
    return {k: v for k, v in os.environ.items() if not any(f"{k}=".startswith(p) for p in DROP)}


def run(name):
    bind, shelf_at, mode, replies = SCENARIOS[name]
    mcp, bind = bind == "mcp", "" if bind == "mcp" else bind
    Fake.requests, Fake.replies = [], replies
    server = http.server.ThreadingHTTPServer((BRIDGE, 0), Fake)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    url = f"http://{BRIDGE}:{server.server_address[1]}"

    env = clean_env()
    env["ANTHROPIC_BASE_URL"], env["ANTHROPIC_API_KEY"] = url, KEY
    # The guard: the one model address is the fake server on the bridge, and the key is the stand-in.
    model_vars = {k: v for k, v in env.items() if any(f"{k}=".startswith(p) for p in DROP)}
    assert model_vars == {"ANTHROPIC_BASE_URL": url, "ANTHROPIC_API_KEY": KEY}, model_vars
    assert socket.gethostbyname(BRIDGE) == BRIDGE and ":3000" not in url
    print(f"\n===== {name}: bind={bind!r} shelf_at={shelf_at!r} mode={mode} mcp={mcp}")
    print(f"ANTHROPIC_BASE_URL={env['ANTHROPIC_BASE_URL']} (the fake server), ANTHROPIC_API_KEY={KEY}")

    started = time.monotonic()
    with tempfile.TemporaryDirectory(prefix="proto-run-") as cwd:  # a folder with no .env file
        proc = subprocess.run(
            ["dagger", "api", "call", "--silent", "-m", str(MODULE), "probe", "--bind", bind, "--shelf-at", shelf_at, "--mode", mode,
             *(["--mcp"] if mcp else [])],
            cwd=cwd, env=env, capture_output=True, text=True, timeout=600,
        )
    server.shutdown()
    OUT.mkdir(exist_ok=True)
    (OUT / f"{name}.requests.json").write_text(json.dumps(Fake.requests, indent=1) + "\n")
    (OUT / f"{name}.probe.txt").write_text(proc.stdout + ("\n--- stderr ---\n" + proc.stderr[-3000:] if proc.returncode else ""))
    print(f"dagger exit {proc.returncode} after {time.monotonic() - started:.0f} s; the fake server got {len(Fake.requests)} request(s)")
    ours = set(bind.split(",")) | set(SHELF_TOOLS) | {"probe"}
    sent = set()
    for i, r in enumerate(Fake.requests):
        b = r["body"]
        tools = b.get("tools") or []
        print(f"- request {i}: path={r['path']} key={'stand-in' if r['x-api-key'] == KEY else r['x-api-key']} model={b.get('model')} "
              f"stream={b.get('stream')} tool_choice={json.dumps(b.get('tool_choice'))} tools={[t.get('name') for t in tools]} "
              f"messages={len(b.get('messages') or [])}")
        for t in tools:
            # A tool of ours is printed once for each form in which it was sent.
            if (t.get("name") in ours or "reply" in t.get("name", "").lower()) and json.dumps(t, sort_keys=True) not in sent:
                sent.add(json.dumps(t, sort_keys=True))
                print("  tool as sent:", json.dumps(t))
        print("  the fake model replied:", json.dumps(r.get("reply")))
    if proc.returncode:
        print("probe failed:\n" + proc.stdout + "\nSTDERR: " + proc.stderr[-2500:])
        return
    probe = json.loads(proc.stdout)
    print(f"probe: steps={probe['steps']} last_reply={probe['last_reply']!r}")
    for seen in probe["seen"]:
        if "error" in seen:
            print(f"- after step {seen['step']}: ERROR {seen['error']}")
            continue
        print(f"- after step {seen['step']}: has_pending={seen['has_pending']} messages={len(seen['messages'])}")
        if seen is probe["seen"][-1]:  # the messages of the last step hold those of every step before
            for message in seen["messages"]:
                for block in message["content"]:
                    print(f"    {message['role']:9} {json.dumps(block)}")
    print("the tool calls as the role reads them, in order:")
    for tool, arguments in probe["tool_calls_in_order"]:
        print(f"    {tool} {json.dumps(arguments)}")


def generate(name):
    """Give the module of ws-odd the source odd-cases/<case>.py, run dagger generate twice, and record what Dagger said."""
    case = name.removeprefix("gen-")
    source = ODD / "modules" / "odd" / "src" / "odd" / "__init__.py"
    types = ODD / "modules" / "odd" / "sdk" / "entrypoint" / "types.dang"
    shutil.copy(CASES / "base.py", source)
    shutil.copy(CASES / "base.types.dang", types)  # a types.dang that loads, so that each case starts alike
    shutil.copy(CASES / f"{case}.py", source)
    env = clean_env()
    assert not {k for k in env if any(f"{k}=".startswith(p) for p in DROP)}  # no model variable at all
    print(f"\n===== {name}: dagger generate -y in ws-odd, twice, with odd-cases/{case}.py as the module")
    log = []
    for attempt in (1, 2):
        proc = subprocess.run(["dagger", "generate", "-y"], cwd=ODD, env=env, capture_output=True, text=True, timeout=600)
        text = re.sub(r"\x1b\[[0-9;]*m", "", proc.stdout + proc.stderr)
        errors = sorted({line.strip().lstrip("! ") for line in text.splitlines() if "Error: " in line and line.strip().startswith("!")})
        log.append(f"--- generate {attempt}: exit {proc.returncode}\n{text[-6000:]}")
        print(f"- generate {attempt}: exit {proc.returncode}")
        for line in errors[:6]:
            print("   ", line[:700])
    written = [line.strip() for line in types.read_text().splitlines() if "entries" in line]
    print("  types.dang, the argument entries:", written or "(none)")
    # Does the module load after the two runs? ping makes no model call, and no model variable is set.
    with tempfile.TemporaryDirectory(prefix="proto-run-") as cwd:
        proc = subprocess.run(["dagger", "api", "call", "--silent", "-m", str(ODD / "modules" / "odd"), "ping"],
                              cwd=cwd, env=env, capture_output=True, text=True, timeout=600)
    text = re.sub(r"\x1b\[[0-9;]*m", "", proc.stdout + proc.stderr).strip()
    said = text if proc.returncode == 0 else next((line.strip() for line in text.splitlines() if line.strip().startswith("!")), text[-700:])
    print(f"- dagger api call ping: exit {proc.returncode}: {said[:700]}")
    log.append(f"--- dagger api call ping: exit {proc.returncode}\n{text[-3000:]}")
    OUT.mkdir(exist_ok=True)
    (OUT / f"{name}.generate.txt").write_text("\n".join(log) + "\n--- types.dang, the argument entries\n" + "\n".join(written) + "\n")
    shutil.copy(CASES / "base.py", source)
    shutil.copy(CASES / "base.types.dang", types)


GENERATE = ["gen-" + path.stem for path in sorted(CASES.glob("*.py")) if path.stem != "base"]

if __name__ == "__main__":
    for scenario in sys.argv[1:] or [*SCENARIOS, *GENERATE]:
        generate(scenario) if scenario.startswith("gen-") else run(scenario)
