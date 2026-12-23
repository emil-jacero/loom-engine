"""Run with: python3 -m unittest discover -s modules/tools/tests"""

import base64
import http.server
import json
import sys
import threading
import unittest
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).parent.parent / "src" / "tools"))

import web  # noqa: E402

PAGE = """<!doctype html><html><head><title> A   page </title><style>p {color: red}</style>
<script>var x = "<p>not text</p>";</script></head><body>
<nav><a href="/home">Home</a></nav>
<h1>Start&nbsp;times</h1>
<p>gVisor starts in <b>150&nbsp;ms</b>, says
   <a href="/docs/perf#boot">the performance guide</a>.</p>
<ul><li>First</li><li>Second <a href="#top">up</a></li></ul>
<table><tr><th>Runtime</th><th>Start</th></tr><tr><td>runc</td><td>50 ms</td></tr></table>
<pre>line 1
  line 2</pre>
<footer>Copyright</footer></body></html>"""


class HTMLToText(unittest.TestCase):
    def test_a_page_becomes_its_title_and_text(self):
        title, text = web.html_to_text(PAGE, "https://example.org/a/page")
        self.assertEqual(title, "A page")
        self.assertEqual(
            text,
            "# Start times\n\n"
            "gVisor starts in 150 ms, says [the performance guide](https://example.org/docs/perf#boot).\n\n"
            "- First\n- Second up\n\n"
            "Runtime | Start\nrunc | 50 ms\n\n"
            "line 1\nline 2",
        )

    def test_scripts_styles_and_navigation_are_left_out(self):
        _, text = web.html_to_text(PAGE, "https://example.org/a/page")
        for absent in ("not text", "color", "Home", "Copyright"):
            self.assertNotIn(absent, text)


class Decode(unittest.TestCase):
    def test_the_header_names_the_charset(self):
        self.assertEqual(web.decode("Å".encode("latin-1"), "text/html; charset=ISO-8859-1"), "Å")

    def test_the_page_names_the_charset(self):
        body = b'<html><head><meta charset="windows-1252"></head>\x80</html>'
        self.assertIn("€", web.decode(body, "text/html"))

    def test_the_default_is_utf8_and_bad_bytes_do_not_raise(self):
        self.assertEqual(web.decode("Å".encode(), ""), "Å")
        self.assertEqual(web.decode(b"\xff", "text/html; charset=no-such-charset"), "�")


class Blocked(unittest.TestCase):
    def test_only_http_to_a_public_address_passes(self):
        self.assertEqual(web.blocked("https://1.1.1.1/"), "")
        self.assertEqual(web.blocked("file:///etc/passwd"), "it is not an http or https address")
        for url in ("http://127.0.0.1:3000/", "http://172.17.0.1/", "http://169.254.169.254/latest", "http://[::1]/"):
            self.assertEqual(web.blocked(url), "its host is not a public address", url)

    def test_behind_a_proxy_a_name_is_not_looked_up_and_an_address_is_still_checked(self):
        with mock.patch("socket.getaddrinfo", side_effect=AssertionError("it was looked up")):
            self.assertEqual(web.blocked("https://no-such-name.example/", look_up=False), "")
            for url in ("http://127.0.0.1:3000/", "http://169.254.169.254/latest", "http://[::1]/"):
                self.assertEqual(web.blocked(url, look_up=False), "its host is not a public address", url)


class Get(unittest.TestCase):
    def test_every_request_goes_through_the_proxy_also_after_a_redirect(self):
        asked = []

        class Proxy(http.server.BaseHTTPRequestHandler):
            def do_GET(self):
                asked.append((self.path, self.headers.get("Proxy-Authorization")))
                if self.path == "http://a.example/":
                    self.send_response(302)
                    self.send_header("Location", "http://b.example/page")
                    self.end_headers()
                    return
                self.send_response(200)
                self.end_headers()
                self.wfile.write(b"the page")

            def log_message(self, *args):
                pass

        server = http.server.HTTPServer(("127.0.0.1", 0), Proxy)
        self.addCleanup(server.server_close)
        threading.Thread(target=server.serve_forever, daemon=True).start()
        self.addCleanup(server.shutdown)
        status, address, _, body = web.get("http://a.example/", proxy=f"http://loom:token@127.0.0.1:{server.server_port}")
        self.assertEqual((status, address, body), (200, "http://b.example/page", b"the page"))
        login = "Basic " + base64.b64encode(b"loom:token").decode()
        self.assertEqual(asked, [("http://a.example/", login), ("http://b.example/page", login)])


class BraveResults(unittest.TestCase):
    def test_the_web_results_are_read(self):
        raw = json.dumps(
            {
                "web": {
                    "results": [
                        {"title": "The <strong>Guide</strong>", "url": "https://a.example/", "description": "Fast &amp; small", "age": "May 3, 2026"},
                        {"title": "No address"},
                        {"title": "Bare", "url": "https://b.example/"},
                    ]
                }
            }
        )
        self.assertEqual(
            web.brave_results(raw),
            [
                {"title": "The Guide", "url": "https://a.example/", "description": "Fast & small", "age": "May 3, 2026"},
                {"title": "Bare", "url": "https://b.example/", "description": "", "age": ""},
            ],
        )

    def test_an_answer_without_web_results_gives_none(self):
        self.assertEqual(web.brave_results('{"type": "search"}'), [])


class Wrap(unittest.TestCase):
    def test_a_long_line_is_broken_at_a_space(self):
        line = " ".join(["word"] * 1000)  # 4,999 bytes
        wrapped = web.wrap(line)
        self.assertTrue(all(len(part.encode()) <= web.LINE_BYTES for part in wrapped.split("\n")))
        self.assertEqual(wrapped.split(), line.split())

    def test_a_short_line_and_an_empty_line_are_kept(self):
        self.assertEqual(web.wrap("one\n\ntwo  spaces"), "one\n\ntwo  spaces")

    def test_a_line_without_spaces_is_cut_between_characters(self):
        wrapped = web.wrap("å" * 2000, limit=1801)  # 4,000 bytes, and 1,801 is inside a character
        self.assertEqual([len(part) for part in wrapped.split("\n")], [900, 900, 200])


class Digest(unittest.TestCase):
    def test_it_is_the_sha256_of_the_text(self):
        self.assertEqual(web.digest(""), "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")


if __name__ == "__main__":
    unittest.main()
