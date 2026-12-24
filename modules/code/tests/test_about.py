"""Run with: python3 -m unittest discover -s modules/code/tests

What a person writes about a repo, and which files belong to its tests.
"""

import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src"))

from loom_code import about  # noqa: E402

SHOP = {"repo": "me/shop", "image": "python:3.14", "test": "pytest"}


def bundle(**more):
    """Return a bundle whose memory repo says this, without the keys that are None."""
    said = {key: value for key, value in {**SHOP, **more}.items() if value is not None}
    return {"memory": {"repo": {"content": json.dumps(said)}}}


class ReadTest(unittest.TestCase):
    def test_what_is_left_out_has_a_default(self):
        self.assertEqual(about.read(bundle()), about.Repo("me/shop", "python:3.14", "pytest"))

    def test_lists_are_read(self):
        repo = about.read(bundle(hosts=["pypi.org"], test_files=["checks/**"], branch=" next "))
        self.assertEqual((repo.hosts, repo.test_files, repo.branch), (("pypi.org",), ("checks/**",), "next"))

    def test_an_error_names_what_is_wrong(self):
        for more, want in [
            ({"image": None}, "does not say image"),
            ({"test": " "}, "does not say test"),
            ({"tests": "pytest"}, "unknown key 'tests'"),
            ({"test": ["pytest"]}, "test is not a text"),
            ({"hosts": "pypi.org"}, "hosts is not a list"),
            ({"branch": "--upload-pack=x"}, "no name of a branch"),
        ]:
            with self.subTest(more), self.assertRaisesRegex(ValueError, want):
                about.read(bundle(**more))

    def test_a_repo_is_one_owner_and_one_name(self):
        for repo in ("me", "me/*", "me/shop#main", "me/shop/api", "me/..", "../shop", "/shop", "me/", "me/sh op", "https://a/b"):
            with self.subTest(repo), self.assertRaisesRegex(ValueError, "written owner/name"):
                about.read(bundle(repo=repo))
        self.assertEqual(about.read(bundle(repo="me/.github")).repo, "me/.github")

    def test_a_memory_that_says_nothing(self):
        for given, want in [
            ({}, "bound to nothing"),
            ({"memory": {"repo": {"content": "x"}}}, "not JSON"),
            ({"memory": {"repo": {"content": "[]"}}}, "not a JSON object"),
        ]:
            with self.subTest(given), self.assertRaisesRegex(ValueError, want):
                about.read(given)


class TestFilesTest(unittest.TestCase):
    def test_the_files_of_the_tests(self):
        repo = about.read(bundle(test_files=["checks", "*.golden"]))
        for path in (
            "tests/a.py", "src/tests/data/x.json", "test_a.py", "a/b_test.go", "conftest.py",
            "web/a.spec.ts", "tox.ini", "checks/one.sh", "a.golden",
        ):  # fmt: skip
            self.assertTrue(repo.is_test(path), path)
        self.assertTrue(about.read(bundle(test="sh ./scripts/test.sh -q")).is_test("scripts/test.sh"))
        for path in ("src/shop.py", "latest/a.py", "contest.py", "mytests.py", "src/checks/one.sh", "a/b.golden", "README.md"):
            self.assertFalse(repo.is_test(path), path)


if __name__ == "__main__":
    unittest.main()
