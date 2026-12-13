"""The stand-in page of the tests: a test module with no page program.

It keeps the contract of the kind annotate (ADR 0009) with no page program.
A workflow folder of a test names this module as the annotate method of a
gate, and the integration test of `loom open` asks it to send a canned
result. It calls no model. After a change here, run `dagger generate -y`.
"""

from __future__ import annotations

from dagger import function, object_type
from dagger_clients.core import File, Service, core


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


@object_type
class StubPage:
    @function
    def annotate(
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
