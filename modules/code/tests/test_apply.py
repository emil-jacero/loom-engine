"""Run with: python3 -m unittest discover -s modules/code/tests

How the script GIT_APPLY of box.py puts a change on the code. It needs git and
bash, and no container: the folders of the container are moved into a folder
of the test. box.py imports the client of a module, so the script is read out
of its text.
"""

import os
import re
import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path

BOX = (Path(__file__).parent.parent / "src/loom_code/box.py").read_text()
SCRIPT = re.search(r'^GIT_APPLY = """(.*?)"""', BOX, re.S | re.M)[1]

# Stands in for git, and does what the engine may do at any moment for another run that has the same file: it gives
# each file one more hard link. Here that comes right before the change is put on, and in another second than what git
# knows, because many builds of git compare whole seconds.
LINKS = """#!/bin/bash
if [ "$1" = apply ]; then
	sleep 1.1
	find "$GIT_WORK_TREE" -type f | while IFS= read -r file; do ln "$file" "$LINKED/$(basename "$file").$RANDOM$RANDOM"; done
fi
exec {git} "$@"
"""


class ApplyTest(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.top = Path(folder.name)
        self.code = self.top / "code"
        for name in ("code", "in", "linked", "bin"):
            (self.top / name).mkdir()
        self.env = {**os.environ, "GIT_DIR": f"{self.top}/git", "GIT_WORK_TREE": str(self.code), "GIT_CONFIG_GLOBAL": "/dev/null", "LINKED": f"{self.top}/linked"}
        self.env |= {f"GIT_{who}_{what}": "loom.invalid" for who in ("AUTHOR", "COMMITTER") for what in ("NAME", "EMAIL")}
        (self.code / "lib.rs").write_text("// adds is 2\nfn adds() {}\n")
        (self.code / "gone.txt").write_text("x\n")
        (self.code / "run.sh").write_text("true\n")
        (self.code / "picture.bin").write_bytes(b"\0\1\2")
        (self.code / ".gitignore").write_text("built/\n")
        (self.code / "out").symlink_to(self.top / "linked")
        for path in self.code.iterdir():  # older than the index, or git would read the file in any case
            os.utime(path, (1_700_000_000, 1_700_000_000), follow_symlinks=False)
        self.git("init", "-q", "-b", "work")
        self.git("add", "-A", ".")
        self.git("commit", "-q", "-m", "base")
        self.git("tag", "base")

    def git(self, *args):
        return subprocess.run(["git", *args], env=self.env, cwd=self.code, check=True, capture_output=True).stdout

    def apply(self, patch: bytes, path: str = "") -> subprocess.CompletedProcess:
        (self.top / "in/change.patch").write_bytes(b"Loom-Repo: me/shop\nLoom-Commit: 1\n\n" + patch)
        script = re.sub(r"(?<![\w}])/in/", f"{self.top}/in/", SCRIPT)
        env = {**self.env, "PATH": path + os.environ["PATH"]}
        return subprocess.run(["bash", "-c", script], env=env, cwd=self.top, capture_output=True, text=True)

    def test_a_link_of_another_run_refuses_no_change(self):
        stand_in = self.top / "bin/git"
        stand_in.write_text(LINKS.replace("{git}", shutil.which("git")))
        stand_in.chmod(0o755)
        done = self.apply(b"--- a/lib.rs\n+++ b/lib.rs\n@@ -1,2 +1,2 @@\n-// adds is 2\n+// adds is 3\n fn adds() {}\n", path=f"{self.top}/bin:")
        self.assertTrue(list((self.top / "linked").iterdir()))
        self.assertEqual((done.returncode, done.stderr), (0, ""))
        self.assertEqual(self.git("diff", "--name-status", "base", "HEAD"), b"M\tlib.rs\n")

    def test_every_kind_of_change_is_put_on(self):
        (self.code / "lib.rs").write_text("// adds is 3\nfn adds() {}\n")
        (self.code / "gone.txt").unlink()
        (self.code / "run.sh").chmod(0o755)
        (self.code / "picture.bin").write_bytes(b"\0\2\1")
        (self.code / "built").mkdir()
        (self.code / "built/kept.txt").write_text("ignored, and a part of the change\n")
        (self.code / "a b").mkdir()
        (self.code / "a b/ü.txt").write_text("trailing \n")
        (self.code / "link").symlink_to("lib.rs")
        self.git("add", "-A", "-f", ".")
        patch, tree = self.git("diff", "--cached", "--binary", "--full-index", "--no-renames", "base"), self.git("write-tree")
        self.git("reset", "-q", "--hard", "base")
        done = self.apply(patch)
        self.assertEqual((done.returncode, done.stderr), (0, ""))
        self.assertEqual(self.git("rev-parse", "HEAD^{tree}"), tree)
        self.assertEqual(self.git("status", "--porcelain"), b"")

    def test_a_change_that_does_not_fit_is_refused(self):
        new = "--- /dev/null\n+++ b/{}\n@@ -0,0 +1 @@\n+x\n"
        for name, patch in {
            "another line": "--- a/lib.rs\n+++ b/lib.rs\n@@ -1,2 +1,2 @@\n-// adds is 7\n+// adds is 3\n fn adds() {}\n",
            "a file that is there": new.format("lib.rs"),
            "a path outside the folder": new.format("../outside.txt"),
            "a path behind a link": new.format("out/behind.txt"),
            "the folder of git": new.format(".git/config"),
        }.items():
            with self.subTest(name):
                self.assertNotEqual(self.apply(patch.encode()).returncode, 0)
                self.assertEqual(self.git("status", "--porcelain"), b"")
                self.assertEqual(self.git("rev-parse", "HEAD"), self.git("rev-parse", "base"))
        self.assertFalse((self.top / "outside.txt").exists() or (self.top / "linked/behind.txt").exists())


if __name__ == "__main__":
    unittest.main()
