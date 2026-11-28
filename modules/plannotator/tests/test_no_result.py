"""The tests of a review that leaves no result that the module can read.

serve.run runs Plannotator, reads its result file and hands in the result
of a page. These tests replace the module's own names: subprocess with a
fake Plannotator that writes the result file or not, RESULT_FILE with a file
in a temporary folder, and post with a function that keeps the result. No
test runs Plannotator, Dagger or a network call.
"""

import io
import os
import sys
import tempfile
import types
import unittest
from contextlib import redirect_stderr
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).parent.parent / "src" / "plannotator"))

import serve  # noqa: E402


def fake_subprocess(result_file, content):
    """A stand-in for the subprocess module. Its Popen is a Plannotator that
    exits with 1 at once, and writes content to the result file unless
    content is None."""

    class Popen:
        returncode = 1

        def __init__(self, args, **kwargs):
            if content is not None:
                with open(result_file, "w", encoding="utf-8") as f:
                    f.write(content)

        def poll(self):
            return self.returncode

        def wait(self):
            return self.returncode

    return types.SimpleNamespace(Popen=Popen, DEVNULL=-3)


class NoReadableResult(unittest.TestCase):
    """The Plannotator module turns a review into the result of a page."""

    def handed_in(self, content):
        """Run the page with a Plannotator that leaves content as its result
        file, or no file for None, and return the one result it hands in."""
        with tempfile.TemporaryDirectory() as tmp:
            artifact = os.path.join(tmp, "plan.md")
            with open(artifact, "w", encoding="utf-8") as f:
                f.write("# Plan\n\nOne angle.\n")
            result_file = os.path.join(tmp, "result.json")
            handed = []

            def post(result):
                handed.append(result)
                return 0

            env = {"LOOM_ARTIFACT": artifact, "LOOM_NAME": "plan.md"}
            with (
                mock.patch.dict(os.environ, env),
                mock.patch.object(serve, "RESULT_FILE", result_file),
                mock.patch.object(serve, "subprocess", fake_subprocess(result_file, content)),
                mock.patch.object(serve, "post", post),
                redirect_stderr(io.StringIO()),
            ):
                os.environ.pop("LOOM_COMMENTS", None)
                try:
                    serve.run()
                except Exception as e:  # noqa: BLE001
                    self.fail(f"the page handed in no result: {e!r}")
        self.assertEqual(len(handed), 1, handed)
        return handed[0]

    def assert_none_with_a_reason(self, result):
        self.assertEqual(result["result"], "none", result)
        self.assertIsInstance(result["comment"], str)
        self.assertTrue(result["comment"].strip(), "the text gives no reason")
        self.assertEqual(result["records"], [])

    def test_a_review_that_leaves_no_result_file_gives_none(self):
        """Scenario: A review with no readable result gives none (no file)."""
        self.assert_none_with_a_reason(self.handed_in(None))

    def test_a_review_whose_result_does_not_parse_gives_none(self):
        """Scenario: A review with no readable result gives none (a result
        that does not parse)."""
        self.assert_none_with_a_reason(self.handed_in("this is not Plannotator's result"))


if __name__ == "__main__":
    unittest.main()
