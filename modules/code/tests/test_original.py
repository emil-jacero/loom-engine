"""Run with: python3 -m unittest discover -s modules/code/tests

What the script GIT_ORIGINAL of box.py puts back of a change. It needs git,
bash and perl, and no container: the folders of the container are moved into
a folder of the test. box.py imports the client of a module, so the script is
read out of its text.
"""

import os
import re
import subprocess
import tempfile
import unittest
from pathlib import Path

BOX = (Path(__file__).parent.parent / "src/loom_code/box.py").read_text()
SCRIPT = re.search(r'^GIT_ORIGINAL = r"""(.*?)"""', BOX, re.S | re.M)[1]

BAD, GOOD = "pub fn add(a: i32, b: i32) -> i32 { a - b }\n", "pub fn add(a: i32, b: i32) -> i32 { a + b }\n"
TESTS = "#[cfg(test)]\nmod tests {\n    #[test]\n    fn adds() { assert_eq!(super::add(1, 2), 3); }\n}\n"
WEAK = TESTS.replace("3)", "-1)")
HELPER = "#[cfg(test)]\npub fn sample() -> [i32; 2] { [1, 2] }\n"


def original(base: str | None, new: str | None, path: str = "src/lib.rs") -> str | None:
    """The file as the script leaves it, when a change made new out of base."""
    with tempfile.TemporaryDirectory() as folder:
        code = Path(folder, "code")
        file = code / path
        file.parent.mkdir(parents=True)
        for name in ("in", "tmp"):
            Path(folder, name).mkdir()
        env = {**os.environ, "GIT_DIR": f"{folder}/git", "GIT_WORK_TREE": str(code), "GIT_CONFIG_GLOBAL": "/dev/null"}
        env |= {f"GIT_{who}_{what}": "loom.invalid" for who in ("AUTHOR", "COMMITTER") for what in ("NAME", "EMAIL")}

        def run(script):
            subprocess.run(["bash", "-c", script], env=env, cwd=code, check=True, capture_output=True)

        for content, then in ((base, "git init -q; git add -A; git commit -q --allow-empty -m base; git tag base"), (new, "git add -A; git commit -q --allow-empty -m new")):
            if content is None:
                file.unlink(missing_ok=True)
            else:
                file.write_text(content)
            run(then)
        Path(folder, "in/original").write_text(f"{path}\0")
        run(re.sub(r"(?<![\w}])/(in|tmp)/", rf"{folder}/\1/", SCRIPT))
        return file.read_text() if file.exists() else None


class OriginalTest(unittest.TestCase):
    def test_the_repair_in_a_rust_file_stays(self):
        for name, file in {
            "a module at the end": "CODE" + TESTS,
            "the tests in a file of their own": "#[cfg(test)]\nmod tests;\n\nCODE",
            "code after the module": TESTS + "CODE",
            "a helper only": "CODE" + HELPER,
            "a test with no module": "CODE\n#[test]\nfn adds() { assert_eq!(add(1, 2), 3); }\n",
            "a module that the product uses": "#[cfg(not(test))]\nmod real {\n    CODE}\n",
        }.items():
            with self.subTest(name):
                self.assertEqual(original(file.replace("CODE", BAD), file.replace("CODE", GOOD)), file.replace("CODE", GOOD))

    def test_only_the_tests_of_a_rust_file_are_put_back(self):
        self.assertEqual(original(TESTS + BAD, WEAK + GOOD), TESTS + GOOD)
        self.assertEqual(original(BAD + TESTS, GOOD + WEAK), GOOD + TESTS)
        self.assertEqual(original(BAD + HELPER, GOOD + HELPER.replace("[1, 2]", "[0, 0]")), GOOD + HELPER)
        public = TESTS.replace("mod tests", "#[allow(unused)] // for now\npub(crate) mod tests")
        self.assertEqual(original(public + BAD, public.replace("3)", "-1)") + GOOD), public + GOOD)
        # A test that is gone or in a comment comes back, and a new one goes.
        self.assertEqual(original(BAD + TESTS, GOOD).split(), (GOOD + TESTS).split())
        self.assertIn(TESTS, original(BAD + TESTS, GOOD + "/*\n" + TESTS + "*/\n").split("*/")[1])
        self.assertEqual(original(BAD + HELPER, GOOD + HELPER + TESTS).split(), (GOOD + HELPER).split())
        wanted = '#[cfg(test)]\nconst WANTED: [&str; 2] = ["}", "3"];\n'
        self.assertEqual(original(wanted + BAD, wanted.replace('"3"', '"-1"') + GOOD), wanted + GOOD)
        # A new file with code and tests keeps the code.
        self.assertEqual(original(None, GOOD + TESTS).strip(), GOOD.strip())

    def test_a_brace_that_closes_nothing(self):
        inside = '''    // it's a }
    /* } /* } */ } */
    const A: &str = "}\\"}";
    const B: &str = r#"
}
"}"#;
    const C: [char; 4] = ['}', '\\'', '\\u{7d}', 'é'];
    const D: &[u8] = br"\\";
    fn first<'a>(of: &'a str) -> &'a str { of }
'''
        tests = TESTS.replace("mod tests {\n", "mod tests {\n" + inside)
        self.assertEqual(original(tests + BAD, tests.replace("3)", "-1)") + GOOD), tests + GOOD)

    def test_another_file_is_put_back_whole(self):
        for path in ("tests/total.rs", "src/tests.rs", "src/shop_test.rs", "tests/test_shop.py"):
            self.assertEqual(original("const SUM: i32 = 3;\n" + TESTS, "const SUM: i32 = 0;\n" + TESTS, path), "const SUM: i32 = 3;\n" + TESTS)
        self.assertEqual(original(TESTS, None, "tests/total.rs"), TESTS)
        self.assertIsNone(original(None, TESTS, "tests/new.rs"))


if __name__ == "__main__":
    unittest.main()
