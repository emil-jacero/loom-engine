"""Run with: python3 -m unittest discover -s modules/code/tests

How many tests ran, by what the common runners print, and what the runs of
the tests say about a change.
"""

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src"))

from loom_code.proof import FAILED, PASSED, WEAKENED, Run, Tests, count, judge, notes  # noqa: E402

SOURCE, TEST = {"shop.py": "M"}, {"shop.py": "M", "tests/test_shop.py": "M"}
MAKE = {"shop.py": "M", "Makefile": "M"}


def of_tests(files):
    return {path: how for path, how in files.items() if path.startswith(("tests/", "scripts/"))}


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
            "=== RUN   TestA\n--- FAIL: TestA (0.00s)\nFAIL": Tests(1, 1, 0),
            "--- FAIL: TestA (0.00s)\n    a_test.go:6: got 3\nFAIL\nFAIL\tshop\t0.002s\nok  \tshop/other\t0.001s": None,  # without -v
            "Tests:       50 passed, 50 total\n=== 1 failed, 9 passed in 0.12s ===": Tests(60, 1, 0),  # npm test && pytest
            "ok  \tshop/internal\t0.004s": None,
            "all is well, 5 tests or so": None,
        }.items():
            with self.subTest(said):
                self.assertEqual(count(said), want)


class JudgeTest(unittest.TestCase):
    def verdict(self, want, files, before, after, original=None, reason="", settings=None):
        verdict, said = judge(files, of_tests(files), before, after, original, settings)
        self.assertEqual(verdict, want, said)
        self.assertIn(reason, said)

    def test_a_good_change(self):
        self.verdict(PASSED, SOURCE, pytest(4, 1), pytest(5), reason="5 ran, 0 failed")
        self.verdict(PASSED, {**SOURCE, "tests/test_new.py": "A"}, pytest(5), pytest(6), pytest(5))

    def test_a_runner_that_says_only_what_failed(self):
        # go test without -v names the tests that fail, and no other.
        before = Run(1, "--- FAIL: TestAdd (0.00s)\n    add_test.go:6: got 3\nFAIL\nFAIL\tshop\t0.002s\nFAIL\n")
        after = Run(0, "ok  \tshop\t0.002s\n")
        self.verdict(PASSED, {"add.go": "M"}, before, after, reason="the tests pass with the change")
        self.assertIn("nobody counted", " ".join(notes({"add.go": "M"}, {}, before, after)))
        self.verdict(WEAKENED, TEST, before, after, before, "tests/test_shop.py")

    def test_two_runners_of_which_the_first_stopped_the_second(self):
        def jest(passed, failed=0, skipped=0):
            return f"Tests:       {f'{failed} failed, ' if failed else ''}{f'{skipped} skipped, ' if skipped else ''}{passed} passed, 60 total\n"

        self.verdict(PASSED, SOURCE, Run(1, jest(49, 1)), Run(0, jest(50) + pytest(10, skipped=2).said), reason="60 ran")
        self.verdict(PASSED, SOURCE, pytest(9, 1), Run(0, pytest(10).said + jest(50, skipped=2)))
        # Each runner is held to what itself ran before.
        self.verdict(WEAKENED, SOURCE, Run(1, jest(49, 1)), Run(0, jest(45) + pytest(10).said), reason="50 tests of jest or vitest ran before the change, and only 45")
        self.verdict(WEAKENED, SOURCE, Run(1, jest(50) + pytest(9, 1).said), Run(0, pytest(10).said), reason="only 0")

    def test_a_runner_that_stops_at_the_first_part_that_fails(self):
        # cargo test then starts neither the next binary nor the examples of the documentation.
        line = "test result: {}. {} passed; {} failed; {} ignored; 0 measured; 0 filtered out\n"
        before, after = Run(101, line.format("FAILED", 4, 1, 0)), Run(0, line.format("ok", 5, 0, 0) + line.format("ok", 0, 0, 2))
        self.verdict(PASSED, SOURCE, before, after)
        self.assertIn("2 tests are left out", " ".join(notes(SOURCE, {}, before, after)))
        self.verdict(WEAKENED, SOURCE, before, Run(0, line.format("ok", 5, 0, 1)), reason="1 with it")

    def test_a_change_that_fails(self):
        self.verdict(FAILED, SOURCE, pytest(5), pytest(4, 1), reason="with the code 1")
        self.verdict(FAILED, SOURCE, pytest(3, 2), pytest(4, 1), reason="(5 ran, 1 failed, 0 left out). Without the change, 2 failed")
        self.verdict(FAILED, SOURCE, pytest(5), Run(124, "...", stopped=360), reason="did not end within 360 seconds")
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

    def test_a_setting_that_leaves_out_a_failing_test(self):
        # Another test runs in its place, so the number is the same.
        self.verdict(WEAKENED, MAKE, pytest(4, 1), pytest(5), settings=pytest(4, 1), reason="the change did to Makefile,")
        self.verdict(WEAKENED, {"Makefile": "M"}, Run(1, "bad"), Run(0, "good"), settings=Run(1, "bad"), reason="Makefile")
        new = {**MAKE, "tests/test_new.py": "A"}
        self.verdict(WEAKENED, new, pytest(4, 1), pytest(5), pytest(4), "only 4 run with it when the files of the tests are as they were", Run(2, "make: no rule"))
        self.verdict(WEAKENED, new, pytest(5), pytest(5), pytest(4), "Makefile", pytest(5))

    def test_a_setting_that_a_change_needs(self):
        # The old file names no such package, or names a file that is gone.
        for old in (Run(2, "== 1 error in 0.1s =="), Run(1, "no such package", setup_failed=True), Run(2, "make: no rule")):
            self.verdict(PASSED, MAKE, pytest(4, 1), pytest(5), settings=old)
            self.assertIn("no program can tell", " ".join(notes(MAKE, {}, pytest(4, 1), pytest(5), old)))
        self.verdict(PASSED, MAKE, Run(2, "make: no rule"), pytest(5), settings=Run(2, "make: no rule"))
        # A new test and the line that names it: the line fails alone.
        new = {**MAKE, "tests/test_new.py": "A"}
        self.verdict(PASSED, new, pytest(4, 1), pytest(6), Run(2, "no such file"), settings=pytest(5))
        self.verdict(PASSED, new, pytest(4, 1), pytest(6), Run(2, "no such file"), settings=Run(2, "undefined symbol"))
        self.verdict(WEAKENED, new, pytest(4, 1), pytest(6), pytest(4, 1), "tests/test_new.py", settings=Run(2, "undefined symbol"))

    def test_a_weakened_test_when_the_code_did_not_build_before(self):
        def cargo(passed, failed=0):
            return Run(101 if failed else 0, f"test result: {'FAILED' if failed else 'ok'}. {passed} passed; {failed} failed; 0 ignored; 0 measured; 0 filtered out")

        files = {"Cargo.toml": "M", "src/lib.rs": "M", "tests/total.rs": "M"}
        broken = Run(101, "error[E0432]: unresolved import\nerror: could not compile `shop`")
        self.verdict(WEAKENED, files, broken, cargo(5), cargo(4, 1), "tests/total.rs", settings=cargo(4, 1))
        # Also when a new test makes up the number, or the old settings do not build.
        self.verdict(WEAKENED, files, broken, cargo(6), cargo(4, 1), "tests/total.rs", settings=cargo(4, 1))
        self.verdict(WEAKENED, files, broken, cargo(6), cargo(4, 1), "tests/total.rs", settings=broken)
        self.verdict(WEAKENED, files, broken, cargo(1), cargo(0, 1), "tests/total.rs", settings=cargo(0, 1))
        # A new package: the old settings cannot build the new code, or some tests miss it, and the old tests pass.
        self.verdict(PASSED, files, broken, cargo(6), cargo(5), settings=broken)
        self.verdict(PASSED, MAKE, broken, pytest(5), settings=Run(2, "== 1 error in 0.1s =="))
        self.verdict(PASSED, MAKE, broken, pytest(50), settings=pytest(47, 3))
        self.assertIn("could not be counted before", " ".join(notes(MAKE, {}, broken, pytest(50), pytest(47, 3))))
        # Without a new test the line that names it finds no file.
        new = {**MAKE, "tests/test_new.py": "A"}
        self.verdict(PASSED, new, broken, pytest(6), Run(1, "Ran 6 tests in 0.1s\n\nFAILED (errors=1)"), settings=broken)
        # The old tests do not build either, so a person has to read them.
        self.verdict(PASSED, files, broken, cargo(6), broken, settings=broken)
        self.assertIn("tests/total.rs as they were", " ".join(notes(files, of_tests(files), broken, cargo(6), broken, broken)))

    def test_an_output_with_a_hole_is_not_counted(self):
        before, after = (Run(0, pytest(n).said, cut=True) for n in (5, 4))
        self.verdict(PASSED, SOURCE, before, after)
        self.assertIn("left out", " ".join(notes(SOURCE, {}, before, after)))

    def test_what_a_person_should_know(self):
        def said(files, before, after):
            return " ".join(notes(files, of_tests(files), before, after))

        self.assertIn("Makefile", said({"Makefile": "M"}, pytest(4, 1), pytest(5)))
        self.assertIn("no test shows", said(SOURCE, pytest(5), pytest(5)))
        self.assertIn("nobody counted", said(SOURCE, Run(1, ""), Run(0, "")))
        self.assertIn("works at all", said(SOURCE, Run(127, "sh: pytest: not found"), Run(127, "sh: pytest: not found")))
        self.assertEqual(said(SOURCE, pytest(4, 1), pytest(5)), "")
        for path in ("fixtures/total.json", "shop/golden/out.txt", "out.golden"):
            self.assertIn(f"touches {path}, which looks like data of the tests", said({path: "M"}, pytest(4, 1), pytest(5)))

    def test_an_example_in_the_code_that_may_run_as_a_test(self):
        def said(path, *lines):
            diff = f"diff --git a/{path} b/{path}\n--- a/{path}\n+++ b/{path}\n@@ -1,4 +1,4 @@\n" + "\n".join(lines) + "\n"
            diff = diff.replace("+++ b/caf\u00e9.py", '+++ "b/caf\\303\\251.py"').replace("+++ b/my shop.py", "+++ b/my shop.py\t")
            return " ".join(notes({path: "M"}, {}, pytest(4, 1), pytest(5), diff=diff))

        for path in ("shop.py", "caf\u00e9.py", "my shop.py"):
            self.assertIn(f"in {path}, which", said(path, "     >>> add(1, 2)", "-    3", "+    -1"))
        self.assertIn("src/lib.rs", said("src/lib.rs", "-/// assert_eq!(shop::add(1, 2), 3);", "+/// assert_eq!(shop::add(1, 2), -1);"))
        self.assertEqual(said("src/lib.rs", " /// Adds.", "-a - b", "+a + b"), "")
        self.assertEqual(said("Shop.cs", "+/// <summary>"), "")


if __name__ == "__main__":
    unittest.main()
