"""The model API as the lesson test uses it: one request, streamed, with the bill, the retries and the stops.

The address and the key come from ANTHROPIC_BASE_URL and ANTHROPIC_API_KEY, as for loom. The
form of a request is the one that Dagger sends for a step of Loom (tests/loom/requests.json).
"""

from __future__ import annotations

import http.client
import json
import os
import threading
import time
import urllib.error
import urllib.request
from pathlib import Path

PRICES = Path(__file__).resolve().parents[2] / "internal" / "kernel" / "prices.json"
AGAIN = {408, 409, 429, 500, 502, 503, 504, 529}  # a later try can go through
TRIES = 9  # with the waits between them more than eight minutes, so that a short fault does not end a run


class Stop(Exception):
    """A reason to start no further call. What is on disk stays, and the same command goes on from there."""


class SignIn(Stop):
    """The API does not take the key. No case may count as wrong for that."""


class Budget(Stop):
    """The bill has reached the limit of the run."""


class Refused(Stop):
    """The API refused one request for good."""


class Bill:
    """What the calls of a run cost at the list price, against a limit in dollars."""

    def __init__(self, limit: float, spent: float = 0.0):
        self.limit, self.spent, self.lock = limit, spent, threading.Lock()
        self.models = json.loads(PRICES.read_text())["models"]

    def cost(self, model: str, usage: dict) -> float:
        price = self.models[model]
        sent = usage["input"] + usage["cache_read"] + usage["cache_write"]
        if "long_prompt" in price and sent > price["long_prompt"]["over_tokens"]:
            price = price["long_prompt"]
        parts = (("input", "input"), ("output", "output"), ("cache_read", "cache_read"), ("cache_write", "cache_write_5m"))
        return sum(usage[name] * price[key] for name, key in parts) / 1_000_000

    def check(self) -> None:
        with self.lock:
            if self.spent >= self.limit:
                raise Budget(f"the bill is ${self.spent:.2f}, and the limit of this run is ${self.limit:.2f}")

    def add(self, cost: float) -> None:
        with self.lock:
            self.spent += cost


class Model:
    """Calls the model API. After a Stop in one thread, no other thread starts a call."""

    def __init__(self, bill: Bill, base: str | None = None, key: str | None = None, wait: float = 2.0):
        self.base = (base or os.environ.get("ANTHROPIC_BASE_URL") or "https://api.anthropic.com").rstrip("/")
        self.key = key or os.environ.get("ANTHROPIC_API_KEY") or ""
        self.bill, self.wait = bill, wait
        self.stopped: Stop | None = None

    def call(self, *, model: str, system: str, messages: list, tools: list, effort: str, max_tokens: int) -> dict:
        """Return the reply: its content as the API gives it, stop_reason, usage, cost and seconds."""
        body = request(model=model, system=system, messages=messages, tools=tools, effort=effort, max_tokens=max_tokens)
        for left in range(TRIES - 1, -1, -1):
            if self.stopped:
                raise self.stopped
            try:
                self.bill.check()
                begun = time.monotonic()
                reply = self._post(body)
            except Stop as stop:
                self.stopped = stop
                raise
            except (OSError, http.client.HTTPException, _Later) as err:  # URLError and a timeout are OSErrors
                if not left:
                    self.stopped = Stop(f"the model API did not answer after {TRIES} tries: {err}")
                    raise self.stopped from None
                until = time.monotonic() + self.wait * 2 ** (TRIES - 1 - left)
                while not self.stopped and (rest := until - time.monotonic()) > 0:
                    time.sleep(min(rest, 0.5))
                continue
            reply["seconds"] = round(time.monotonic() - begun, 2)
            reply["cost"] = self.bill.cost(model, reply["usage"])
            self.bill.add(reply["cost"])
            return reply
        raise AssertionError("unreachable")

    def _post(self, body: dict) -> dict:
        headers = {"content-type": "application/json", "anthropic-version": "2023-06-01", "x-api-key": self.key}
        req = urllib.request.Request(f"{self.base}/v1/messages", json.dumps(body).encode(), headers)
        try:
            with urllib.request.urlopen(req, timeout=600) as answer:
                return read_stream(answer)
        except urllib.error.HTTPError as err:
            with err:
                text = err.read().decode(errors="replace")[:300]
            if err.code in (401, 403):
                raise SignIn(f"the model API does not take the key ({err.code}): {text}") from None
            if err.code in AGAIN:
                raise _Later(f"{err.code}: {text}") from None
            raise Refused(f"{err.code}: {text}") from None


class _Later(Exception):
    """An answer of the API that a later try can turn into a reply."""


def request(*, model: str, system: str, messages: list, tools: list, effort: str, max_tokens: int) -> dict:
    """The body of a request. The marks for the cache stand on the system prompt and on the last block."""
    last = messages[-1]
    marked = {**last, "content": [*last["content"][:-1], {**last["content"][-1], "cache_control": {"type": "ephemeral"}}]}
    return {
        "model": model,
        "max_tokens": max_tokens,
        "stream": True,
        "system": [{"type": "text", "text": system, "cache_control": {"type": "ephemeral"}}],
        "thinking": {"type": "adaptive", "display": "summarized"},
        "output_config": {"effort": effort},
        "tools": tools,
        "messages": [*messages[:-1], marked],
    }


def read_stream(lines) -> dict:
    """Put the streamed events of one reply together."""
    blocks: dict[int, dict] = {}
    partial: dict[int, str] = {}
    usage = {"input": 0, "output": 0, "cache_read": 0, "cache_write": 0}
    names = {"input_tokens": "input", "output_tokens": "output", "cache_read_input_tokens": "cache_read", "cache_creation_input_tokens": "cache_write"}
    stop, ended = None, False

    def count(given: dict | None) -> None:
        for name, ours in names.items():
            if isinstance((given or {}).get(name), int):
                usage[ours] = given[name]

    for raw in lines:
        line = raw.decode() if isinstance(raw, bytes) else raw
        if not line.startswith("data:"):
            continue
        event = json.loads(line[5:])
        kind = event["type"]
        if kind == "error":
            raise _Later(json.dumps(event.get("error")))
        if kind == "message_start":
            count(event["message"].get("usage"))
        elif kind == "content_block_start":
            blocks[event["index"]] = dict(event["content_block"])
        elif kind == "content_block_delta":
            block, delta = blocks[event["index"]], event["delta"]
            if delta["type"] == "input_json_delta":
                partial[event["index"]] = partial.get(event["index"], "") + delta["partial_json"]
            else:
                field = {"text_delta": "text", "thinking_delta": "thinking", "signature_delta": "signature"}.get(delta["type"])
                if field:
                    block[field] = block.get(field, "") + delta[field]
        elif kind == "message_delta":
            stop = event["delta"].get("stop_reason") or stop
            count(event.get("usage"))
        elif kind == "message_stop":
            ended = True
    if not ended:
        raise _Later("the reply broke off")
    for index, text in partial.items():
        try:
            blocks[index]["input"] = json.loads(text or "{}")
        except json.JSONDecodeError:  # a cut-off call
            blocks[index]["input"] = {}
    content = [blocks[i] for i in sorted(blocks)]
    return {"content": [b for b in content if b.get("type") != "text" or b.get("text")], "stop_reason": stop, "usage": usage}
