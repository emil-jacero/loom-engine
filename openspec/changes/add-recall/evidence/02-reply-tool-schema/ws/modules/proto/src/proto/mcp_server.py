"""PROTOTYPE, throwaway. A minimal MCP server over stdio with one tool, reply.

The tool's inputSchema is the reply of the distiller as one nested JSON
Schema: four lists of objects. The server only echoes the arguments back.
It speaks JSON-RPC, one message on each line, and uses the standard library
only. The module proto runs this file in a container as a Dagger service.
"""

import json
import sys

TEXT = {"type": "string"}


def entry(required, **optional):
    names = {**dict.fromkeys(required, TEXT), **optional}
    return {"type": "array", "items": {"type": "object", "properties": names, "required": list(required), "additionalProperties": False}}


TOOL = {
    "name": "reply",
    "description": "Give your whole reply: the four lists.",
    "inputSchema": {
        "type": "object",
        "properties": {
            "decisions": entry(["lesson", "decision"], decision={"type": "string", "enum": ["keep", "change", "drop"]},
                               reason=TEXT, observed=TEXT, why=TEXT, scope=TEXT, text=TEXT, expects=TEXT),
            "new_lessons": entry(["observed", "why", "scope", "records", "text", "expects"],
                                 records={"type": "array", "items": TEXT, "minItems": 1}, id=TEXT),
            "links": entry(["record", "lesson"]),
            "set_aside": entry(["record", "reason"]),
        },
        "required": ["decisions", "new_lessons", "links", "set_aside"],
        "additionalProperties": False,
    },
}

for line in sys.stdin:
    if not line.strip():
        continue
    message = json.loads(line)
    method, call = message.get("method"), message.get("id")
    if call is None:  # a notification takes no answer
        continue
    if method == "initialize":
        result = {"protocolVersion": message["params"].get("protocolVersion", "2025-06-18"),
                  "capabilities": {"tools": {}}, "serverInfo": {"name": "reply", "version": "0"}}
    elif method == "tools/list":
        result = {"tools": [TOOL]}
    elif method == "tools/call":
        said = json.dumps({"tool_ran": True, "arguments": message["params"].get("arguments")})
        result = {"content": [{"type": "text", "text": said}], "isError": False}
    else:
        result = {}
    print(json.dumps({"jsonrpc": "2.0", "id": call, "result": result}), flush=True)
