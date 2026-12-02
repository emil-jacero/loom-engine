"""Run with: python3 -m unittest discover -s modules/role/tests

The check of a reply, the envelope and the reader of the lesson texts load and
run in a Python process with no Dagger SDK, and loading the package does not
load the conversation with the model (spec role-package of the change
add-recall). The process is a fresh one, in which every import of dagger fails.
"""

import json
import subprocess
import sys
import textwrap
import unittest
from pathlib import Path

SRC = Path(__file__).parent.parent / "src"
SAMPLE = Path(__file__).parents[3] / "cmd" / "loom" / "testdata" / "sample-bundle.json"

SCRIPT = textwrap.dedent(
    """
    import asyncio, importlib.abc, json, sys

    class NoDagger(importlib.abc.MetaPathFinder):
        def find_spec(self, name, path=None, target=None):
            if name == "dagger" or name.startswith("dagger."):
                raise ImportError("no Dagger SDK in this process")
            return None

    sys.meta_path.insert(0, NoDagger())
    sys.path.insert(0, sys.argv[1])

    import loom_role
    from loom_role import lessons, role

    class Chat:
        stopped = "no reply"
        async def send(self, prompt):
            return '{"x": 1}'

    bundle = json.loads(open(sys.argv[2]).read())
    print(json.dumps({
        "checked": list(asyncio.run(role.checked(Chat(), "go", role.json_reader(lambda value: [])))),
        "envelope": json.loads(role.envelope("done"))["outcome"],
        "lessons": lessons.lessons(bundle),
        "section": bool(lessons.lessons_section(bundle)),
        "chat_loaded": "loom_role.chat" in sys.modules,
        "dagger_loaded": any(m == "dagger" or m.startswith("dagger.") for m in sys.modules),
    }))
    """
)


class TheSharedCodeRunsWithNoDaggerSDK(unittest.TestCase):
    # Scenario: The tests of the package run with no Dagger SDK.
    def test_the_check_the_envelope_and_the_reader_run_with_no_dagger_sdk(self):
        done = subprocess.run(
            [sys.executable, "-I", "-c", SCRIPT, str(SRC), str(SAMPLE)], capture_output=True, text=True, timeout=60
        )
        self.assertEqual(done.returncode, 0, done.stderr)
        self.assertEqual(
            json.loads(done.stdout),
            {
                "checked": ["done", {"x": 1}, ""],
                "envelope": "done",
                "lessons": ["Name the source of each claim.", "Prefer a primary source to a summary of it."],
                "section": True,
                "chat_loaded": False,
                "dagger_loaded": False,
            },
        )


if __name__ == "__main__":
    unittest.main()
