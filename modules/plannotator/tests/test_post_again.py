"""The tests of the post of the result to the kernel's listener (the
requirement "The module sends its result again when the listener is not
reached" of the change add-gate-ui).

serve.post sends the result of a page to /result of the kernel's listener.
These tests replace the module's own names: urllib.request.urlopen with a
fake listener that is not reached, or answers, as each test says, and
time.sleep with a function that keeps the wait and does not wait. No test
makes a network call or a real wait.
"""

import io
import json
import os
import sys
import unittest
import urllib.error
from contextlib import redirect_stderr
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).parent.parent / "src" / "plannotator"))

import serve  # noqa: E402

CALLBACK = "http://127.0.0.1:9999/result"
TOKEN = "the-token"
RESULT = {"result": "approve", "comment": "", "records": []}


class FakeListener:
    """A stand-in for urlopen. Each item of answers is what one post gets:
    "unreached" for a listener that is not reached, or an HTTP status. It
    keeps the body of each post that the listener gets."""

    def __init__(self, answers):
        self.answers = list(answers)
        self.posts = 0
        self.received = []

    def urlopen(self, request, timeout=None):
        self.posts += 1
        answer = self.answers.pop(0) if self.answers else "unreached"
        if answer == "unreached":
            raise urllib.error.URLError(ConnectionRefusedError(111, "Connection refused"))
        self.received.append(json.loads(request.data.decode()))
        if answer >= 400:
            raise urllib.error.HTTPError(request.full_url, answer, "refused", {}, io.BytesIO(b"a second result"))
        return FakeResponse(answer)


class FakeResponse:
    def __init__(self, status):
        self.status = status

    def read(self):
        return b""

    def __enter__(self):
        return self

    def __exit__(self, *exc):
        return False


class PostAgain(unittest.TestCase):
    """The module sends its result again when the listener is not reached."""

    def post(self, answers):
        """Post RESULT to a fake listener with these answers. Return the
        listener, the exit status of serve.post and the waits."""
        listener = FakeListener(answers)
        waits = []
        env = {"LOOM_CALLBACK": CALLBACK, "LOOM_TOKEN": TOKEN}
        with (
            mock.patch.dict(os.environ, env),
            mock.patch.object(serve.urllib.request, "urlopen", listener.urlopen),
            mock.patch.object(serve.time, "sleep", waits.append),
            redirect_stderr(io.StringIO()),
        ):
            status = serve.post(dict(RESULT))
        return listener, status, waits

    def test_a_result_that_does_not_reach_the_listener_at_once_is_sent_again(self):
        """Scenario: A result that does not reach the listener at once is
        sent again."""
        listener, status, _ = self.post(["unreached", 200])
        self.assertEqual(listener.posts, 2, "the result is not sent again")
        self.assertEqual(listener.received, [{"token": TOKEN, **RESULT}], "the listener does not get the result once")
        self.assertEqual(status, 0, "the module ends with an error")

    def test_a_result_that_the_listener_refuses_is_not_sent_again(self):
        """Scenario: A result that the listener refuses is not sent again."""
        listener, status, _ = self.post([409, 200])
        self.assertEqual(listener.posts, 1, "a refused result is sent again")
        self.assertNotEqual(status, 0, "the module ends with no error")

    def test_a_listener_that_is_never_reached_gets_five_tries_with_longer_waits(self):
        """Requirement: up to five tries in all, with a longer wait before
        each new try."""
        listener, status, waits = self.post(["unreached"] * 10)
        self.assertEqual(listener.posts, 5, "the module does not stop after five tries")
        self.assertNotEqual(status, 0, "the module ends with no error")
        before_each_new_try = waits[:4]
        self.assertEqual(len(before_each_new_try), 4, waits)
        for shorter, longer in zip(before_each_new_try, before_each_new_try[1:]):
            self.assertGreater(longer, shorter, f"the waits do not grow: {waits}")


if __name__ == "__main__":
    unittest.main()
