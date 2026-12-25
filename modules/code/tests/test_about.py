"""Run with: python3 -m unittest discover -s modules/code/tests

What a person writes about a repo, and which files belong to its tests.
"""

import json
import subprocess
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
            "web/a.spec.ts", "tox.ini", "checks/one.sh", "a.golden", "shop/tests.py", "src/shop_tests.py", "t/price.t",
            "Shop.Tests/Price.cs", "Tests/ShopTests/Price.swift", "src/PriceTest.php", "e2e/shop.py",
        ):  # fmt: skip
            self.assertTrue(repo.is_test(path), path)
        self.assertTrue(about.read(bundle(test="sh ./scripts/test.sh -q")).is_test("scripts/test.sh"))
        for path in ("src/shop.py", "latest/a.py", "contest.py", "mytests.py", "src/Latest.java", "src/checks/one.sh", "a/b.golden", "README.md"):
            self.assertFalse(repo.is_test(path), path)


    def test_a_person_says_that_a_file_is_no_test(self):
        repo = about.read(bundle(test_files=["!shop/spec", "checks"], test="sh shop/spec/run.sh"))
        self.assertFalse(repo.is_test("shop/spec/a.py"))
        self.assertFalse(repo.is_test("shop/spec/a.py", holds_tests=True))
        self.assertTrue(repo.is_test("other/spec/a.py"))
        self.assertTrue(repo.is_test("shop/spec/run.sh"))  # the test command names it
        self.assertTrue(repo.is_test("shop.py", holds_tests=True))
        self.assertTrue(about.read(bundle(test="cc shop.c check.c -o t && ./t")).is_test("shop.c"))
        repo = about.read(bundle(test="cc shop.c check.c -o t && ./t", test_files=["!shop.c"]))
        self.assertEqual((repo.is_test("shop.c"), repo.is_test("check.c")), (False, True))

    def test_a_file_is_known_by_what_is_in_it(self):
        def holds(line):
            return subprocess.run(["grep", "-qE", about.TEST_CODE], input=f"x\n{line}\n", text=True).returncode == 0

        for line in (
            "import unittest", "from pytest import raises", "#[cfg(test)]", "    #[tokio::test]", "  @Test", "    [Fact]",
            "func TestTotal(t *testing.T) {", "describe('total', () => {", '  it.only("adds", () => {', "RSpec.describe Shop do",
            "class PriceTest extends TestCase", "use Test::More;", "TEST(Shop, Total) {",
        ):  # fmt: skip
            self.assertTrue(holds(line), line)
        for line in ("import shop", "def test(x):", "const a = it.next()", "split('x')", "@Tested", "#[derive(Debug)]", "assert total == 3", "test (1)"):
            self.assertFalse(holds(line), line)


if __name__ == "__main__":
    unittest.main()
