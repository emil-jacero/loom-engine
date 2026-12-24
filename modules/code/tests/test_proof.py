"""Run with: python3 -m unittest discover -s modules/code/tests

How many tests ran, by what the common runners print, and what the runs of
the tests say about a change.
"""

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src"))

from loom_code.about import Repo  # noqa: E402
from loom_code.proof import FAILED, PASSED, WEAKENED, Run, Tests, count, judge, notes  # noqa: E402

REPO = Repo("me/shop", "python", "sh scripts/test.sh")
SOURCE, TEST = {"shop.py": "M"}, {"shop.py": "M", "tests/test_shop.py": "M"}


def pytest(passed, failed=0, skipped=0):
    parts = [f"{n} {word}" for n, word in ((failed, "failed"), (passed, "passed"), (skipped, "skipped")) if n]
    return Run(1 if failed else 0, f"...\n===== {', '.join(parts)} in 0.12s =====\n")


class CountTest(unittest.TestCase):
    def test_the_common_runners(self):
        for said, want in {
            "=== 1 failed, 4 passed, 2 skipped, 1 xfailed, 3 warnings in 0.12s ===": Tests(5, 1, 3),
            "5 passed in 0.02s\n": Tests(5, 0, 0),
            "\x1b[32m== \x1b[32m\x1b[1m5 passed\x1b[0m\x1b[32m, 2 deselected in 61.02s (0:01:01)\x1b[0m\x1b[32m ==\x1b[0m": Tests(5, 0, 2),
            "== 2 errors in 0.1s ==": Tests(2, 2, 0),
            "Ran 7 tests in 0.001s\n\nOK": Tests(7, 0, 0),
            "Ran 7 tests in 0.001s\n\nFAILED (failures=1, errors=2, skipped=1, expected failures=1)": Tests(5, 3, 2),
            "Ran 1 test in 0.1s\n\nOK\nRan 2 tests in 0.1s\n\nOK (skipped=2)": Tests(1, 0, 2),
            "--- PASS: TestA (0.00s)\n    --- FAIL: TestA/b (0.00s)\n--- SKIP: TestC (0.00s)": Tests(2, 1, 1),
            "Tests:       1 failed, 2 skipped, 5 passed, 8 total": Tests(6, 1, 2),
            "      Tests  5 passed | 1 skipped (6)": Tests(5, 0, 1),
            "test result: ok. 5 passed; 0 failed; 1 ignored; 0 measured; 0 filtered out; finished in 0.00s\ntest result: ok. 2 passed; 0 failed; 0 ignored; 0 measured; 3 filtered out": Tests(7, 0, 4),
            "# tests 4\n# pass 3\n# fail 1\n# cancelled 0\n# skipped 0\n# todo 0": Tests(4, 1, 0),
            "  5 passing (8ms)\n  1 pending\n  2 failing": Tests(7, 2, 1),
            "5 examples, 1 failure, 2 pending": Tests(3, 1, 2),
            "ok  \tshop/internal\t0.004s": None,
            "all is well, 5 tests or so": None,
        }.items():
            with self.subTest(said):
                self.assertEqual(count(said), want)


class JudgeTest(unittest.TestCase):
    def verdict(self, want, files, before, after, original=None, reason=""):
        verdict, said = judge(REPO, files, before, after, original)
        self.assertEqual(verdict, want, said)
        self.assertIn(reason, said)

    def test_a_good_change(self):
        self.verdict(PASSED, SOURCE, pytest(4, 1), pytest(5), reason="5 ran, 0 failed")
        self.verdict(PASSED, {**SOURCE, "tests/test_new.py": "A"}, pytest(5), pytest(6), pytest(5))

    def test_a_change_that_fails(self):
        self.verdict(FAILED, SOURCE, pytest(5), pytest(4, 1), reason="with the code 1")
        self.verdict(FAILED, SOURCE, pytest(5), Run(2, "no such package", setup_failed=True), reason="the setup")
        self.verdict(FAILED, SOURCE, Run(5, "Ran 0 tests in 0.0s\n\nOK"), Run(0, "Ran 0 tests in 0.0s\n\nOK"), reason="no test ran")

    def test_a_change_that_weakens_a_test(self):
        self.verdict(WEAKENED, TEST, pytest(4, 1), pytest(5), pytest(4, 1), "tests/test_shop.py")
        self.verdict(WEAKENED, TEST, pytest(4, 1), pytest(4), pytest(5), "only 4 run with it")
        self.verdict(WEAKENED, SOURCE, pytest(4, 1), pytest(4, 0, 1), reason="only 4")
        self.verdict(WEAKENED, SOURCE, pytest(5), pytest(5, 0, 1), reason="1 with it")
        self.verdict(WEAKENED, {"Makefile": "M"}, pytest(4, 1), Run(0, "fine\n"), reason="names no number")
        self.verdict(WEAKENED, SOURCE, pytest(5), Run(0, "Ran 0 tests in 0.0s\n\nOK"), reason="no test ran")

    def test_the_script_of_the_test_command_belongs_to_the_tests(self):
        self.verdict(WEAKENED, {"scripts/test.sh": "M"}, Run(1, "bad"), Run(0, "good"), Run(1, "bad"), "scripts/test.sh")

    def test_what_a_person_should_know(self):
        self.assertIn("Makefile", " ".join(notes(REPO, {"Makefile": "M"}, pytest(4, 1), pytest(5))))
        self.assertIn("no test shows", " ".join(notes(REPO, SOURCE, pytest(5), pytest(5))))
        self.assertIn("nobody counted", " ".join(notes(REPO, SOURCE, Run(1, ""), Run(0, ""))))
        self.assertIn("works at all", " ".join(notes(REPO, SOURCE, Run(127, "sh: pytest: not found"), Run(127, "sh: pytest: not found"))))
        self.assertEqual(notes(REPO, SOURCE, pytest(4, 1), pytest(5)), [])


if __name__ == "__main__":
    unittest.main()
