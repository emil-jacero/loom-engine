"""Run with: python3 -m unittest discover -s modules/code/tests

The text of a change, and what a step finds of it in its bundle.
"""

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src"))

from loom_code import change  # noqa: E402

BASE = {"repo": "me/shop", "branch": "", "commit": "a" * 40}
SOURCE = {"path": "fetch/source.tar.gz"}


def bundle(*changes, bases=1):
    files = {"fetch": {change.SOURCE: SOURCE}}
    files |= {f"build{i}": {change.NAME: {"content": text}} for i, text in enumerate(changes)}
    return {"outputs": {f"fetch{i}": {change.BASE: BASE} for i in range(bases)}, "files": files}


class ChangeTest(unittest.TestCase):
    def test_a_change_says_where_it_belongs(self):
        self.assertEqual(change.read(change.write(BASE, "diff --git a/x b/x\n")), ("me/shop", "a" * 40))

    def test_a_diff_alone_is_refused(self):
        with self.assertRaisesRegex(ValueError, "which repo and which commit"):
            change.read("diff --git a/x b/x\n")

    def test_the_step_begins_from_the_change_before(self):
        text = change.write(BASE, "diff")
        self.assertEqual(change.given(bundle()), (BASE, SOURCE, ""))
        self.assertEqual(change.given(bundle(text)), (BASE, SOURCE, text))

    def test_what_does_not_belong_together_is_refused(self):
        text = change.write(BASE, "diff")
        for given, want in [
            (bundle(change.write({**BASE, "commit": "b" * 40}, "diff")), "the change belongs to"),
            (bundle(text, text), "more than one change.patch"),
            (bundle(bases=0), "takes no base"),
            (bundle(bases=2), "or more than one"),
        ]:
            with self.subTest(want), self.assertRaisesRegex(ValueError, want):
                change.given(given)

    def test_an_empty_change(self):
        self.assertEqual(change.diff(change.write(BASE, "")), "")
        self.assertEqual(change.diff(change.write(BASE, "diff --git a/x b/x\n")), "diff --git a/x b/x\n")

    def test_the_files_of_a_change(self):
        self.assertEqual(change.files("M\0a b\0D\0c\0"), {"a b": "M", "c": "D"})
        self.assertEqual(change.files(""), {})


if __name__ == "__main__":
    unittest.main()
