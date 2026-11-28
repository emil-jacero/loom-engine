"""The tests of a comment that is shown again (design.md, A16 and A21, of the
change add-gate-ui).

The kernel hands the page the marked comments of the run as a file,
{"records": [...]}, each record with its id. The module posts each one to
Plannotator's endpoint for comments from outside, POST
/api/external-annotations (evidence/03-plannotator-research/preload.md), as
a general comment whose text starts with the id in brackets. The test of
the post uses a fake server: a local HTTP server, no Dagger, no web. In the
result, a comment on a selection whose text holds such an id names it in
repeats, and a general comment that still holds one is left out.
"""

import io
import json
import sys
import threading
import unittest
from contextlib import redirect_stderr
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).parent.parent / "src" / "plannotator"))
sys.path.insert(0, str(Path(__file__).parent))

import review  # noqa: E402
import serve  # noqa: E402
from test_review import file_feedback, general, on_selection, plannotator  # noqa: E402

ENDPOINT = "/api/external-annotations"

# The artifact of the second review. "see the pricing page" is in it once.
SOURCE = "# Report\n\nFor the prices, see the pricing page of each provider.\n"

# The file that the kernel hands the page: one marked record, f-12.
HANDED = json.dumps(
    {
        "records": [
            {
                "id": "f-12",
                "target": {"artifact": "report.md", "selector": {"quote": "see the pricing page"}},
                "kind": "comment",
                "value": "this figure is old",
                "author": {"kind": "person"},
                "failed": 'quote "see the pricing page" is not in the artifact',
            }
        ]
    }
)


class FakePlannotator:
    """A local HTTP server that takes posts as Plannotator's annotate server
    does: 201 with the ids of the stored comments. It keeps each post."""

    def __init__(self):
        self.posts = []
        fake = self

        class Handler(BaseHTTPRequestHandler):
            def do_POST(self):
                body = self.rfile.read(int(self.headers.get("Content-Length") or 0))
                fake.posts.append((self.path, body))
                try:
                    data = json.loads(body)
                except ValueError:
                    data = None
                n = len(data["annotations"]) if isinstance(data, dict) and isinstance(data.get("annotations"), list) else 1
                reply = json.dumps({"ids": [f"id-{len(fake.posts)}-{i}" for i in range(n)]}).encode()
                self.send_response(201)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(reply)))
                self.end_headers()
                self.wfile.write(reply)

            def log_message(self, *args):
                pass

        self.server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.url = f"http://127.0.0.1:{self.server.server_address[1]}"
        self.thread = threading.Thread(target=self.server.serve_forever, daemon=True)

    def __enter__(self):
        self.thread.start()
        return self

    def __exit__(self, *exc):
        self.server.shutdown()
        self.server.server_close()

    def annotations(self, test):
        """Every comment posted to the endpoint, one at a time or as a batch."""
        out = []
        for path, body in self.posts:
            test.assertEqual(path.split("?")[0], ENDPOINT, f"a post went to {path}")
            data = json.loads(body)
            out += data["annotations"] if "annotations" in data else [data]
        return out


class ShownAgain(unittest.TestCase):
    """A handed comment is shown with its id."""

    def test_a_handed_comment_is_posted_as_a_general_comment_with_its_id(self):
        with FakePlannotator() as fake:
            serve.post_comments(fake.url, HANDED)
        annotations = fake.annotations(self)
        self.assertEqual(len(annotations), 1, annotations)
        comment = annotations[0]
        # A comment with no type is a general comment in Plannotator.
        self.assertEqual(comment.get("type", "GLOBAL_COMMENT"), "GLOBAL_COMMENT")
        self.assertIsInstance(comment.get("source"), str)
        self.assertTrue(comment["source"], "Plannotator needs a source")
        text = comment["text"]
        self.assertTrue(text.startswith("[f-12]"), text)
        self.assertIn("see the pricing page", text)
        self.assertIn("this figure is old", text)
        # The id, then the quote, then the text.
        self.assertLess(text.index("see the pricing page"), text.index("this figure is old"), text)


class RefusingPlannotator(FakePlannotator):
    """A fake Plannotator that refuses every post with 500. It keeps each
    post."""

    def __init__(self):
        super().__init__()
        fake = self

        class Handler(BaseHTTPRequestHandler):
            def do_POST(self):
                body = self.rfile.read(int(self.headers.get("Content-Length") or 0))
                fake.posts.append((self.path, body))
                reply = b"refused"
                self.send_response(500)
                self.send_header("Content-Length", str(len(reply)))
                self.end_headers()
                self.wfile.write(reply)

            def log_message(self, *args):
                pass

        self.server.RequestHandlerClass = Handler


class RunningReview:
    """A stand-in for Plannotator's process that has not exited."""

    returncode = None

    def poll(self):
        return None


class NotPosted(unittest.TestCase):
    """A comment that is shown again names its first record."""

    def test_a_comment_that_cannot_be_posted_leaves_the_review_open(self):
        """Scenario: A comment that cannot be posted leaves the review open."""
        errors = io.StringIO()
        with RefusingPlannotator() as fake:
            port = fake.server.server_address[1]
            with mock.patch.object(serve, "PORT", port), redirect_stderr(errors):
                try:
                    serve.show_again(RunningReview(), HANDED)
                except Exception as e:  # noqa: BLE001
                    self.fail(f"the review stopped on a refused post: {e!r}")
        self.assertEqual(len(fake.posts), 1, "the page did not try to post the comment")
        self.assertIn("not shown", errors.getvalue())


class AttachedAgain(unittest.TestCase):
    """A comment that is shown again names its first record."""

    def test_a_comment_that_is_attached_again_names_the_first_record(self):
        feedback = file_feedback(on_selection("line 3", "see the pricing page", "[f-12] this figure is old"))
        page = review.page_result(plannotator("annotated", feedback), SOURCE, "report.md")
        self.assertEqual(len(page["records"]), 1, page["records"])
        record = page["records"][0]
        self.assertEqual(record.get("repeats"), "f-12", record)
        self.assertEqual(record["value"], "this figure is old")
        self.assertEqual(record["target"]["selector"]["quote"], "see the pricing page")

    def test_a_shown_comment_that_is_not_attached_is_left_out(self):
        feedback = file_feedback(
            general('[f-12] "see the pricing page" this figure is old'),
            general("A new remark."),
        )
        page = review.page_result(plannotator("annotated", feedback), SOURCE, "report.md")
        self.assertEqual([r["value"] for r in page["records"]], ["A new remark."])


if __name__ == "__main__":
    unittest.main()
