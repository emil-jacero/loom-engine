"""Tests of blind.py on a made-up round: python3 -m unittest discover -s eval -p 'test_*.py'"""

import hashlib
import json
import pathlib
import random
import subprocess
import sys
import tempfile
import unittest

import blind

SCRIPT = pathlib.Path(blind.__file__)


def round_in(root, leave_out=()):
    """Write a report for every arm and question. Each one names its arm after the title."""
    for arm, questions in blind.ARMS.items():
        (root / arm).mkdir()
        for n in questions:
            name = f"{arm}/q{n:02d}.md"
            if name not in leave_out:
                (root / name).write_text(f"Here is the report.\n\n# Report {n}\n\nwritten by {arm}\n")


def run(root, *args):
    return subprocess.run([sys.executable, str(SCRIPT), "--root", str(root), *args], capture_output=True, text=True)


class Blind(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = pathlib.Path(tmp.name)

    def test_the_key_names_the_arm_of_every_copy(self):
        round_in(self.root)
        self.assertEqual(run(self.root).returncode, 0)
        key = json.loads((self.root / "round/key.json").read_text())
        self.assertEqual(sorted(key), [f"q{n:02d}" for n in range(1, 11)])
        for label, letters in key.items():
            n = int(label[1:])
            self.assertEqual(sorted(letters), ["A", "B", "C"] if n >= 7 else ["A", "B"])
            self.assertEqual(sorted(letters.values()), sorted(a for a, q in blind.ARMS.items() if n in q))
            for letter, arm in letters.items():
                text = (self.root / "round" / label / f"{letter}.md").read_text()
                self.assertEqual(text, f"# Report {n}\n\nwritten by {arm}\n")

    def test_the_output_and_the_folder_do_not_say_which_report_is_which(self):
        round_in(self.root)
        done = run(self.root)
        for arm in blind.ARMS:
            self.assertNotIn(arm, done.stdout + done.stderr)
        names = sorted(p.name for p in (self.root / "round/q07").iterdir())
        self.assertEqual(names, ["A.md", "B.md", "C.md"])
        self.assertNotIn("loom", (self.root / "round/verdicts.md").read_text())

    def test_the_verdicts_file_holds_the_hash_of_the_key(self):
        round_in(self.root)
        run(self.root)
        key_sha256 = hashlib.sha256((self.root / "round/key.json").read_bytes()).hexdigest()
        verdicts = (self.root / "round/verdicts.md").read_text()
        self.assertIn(key_sha256, verdicts)
        self.assertEqual(verdicts.count("- **Verdict:**"), 10)

    def test_a_question_after_ten_is_blinded_from_loom_and_the_baseline_alone(self):
        for arm in ("baseline", "loom"):
            (self.root / arm).mkdir()
            (self.root / arm / "q11.md").write_text(f"# Report 11\n\nwritten by {arm}\n")
        result = run(self.root, "--only", "11")
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        key = json.loads((self.root / "round/key.json").read_text())
        self.assertEqual(sorted(key), ["q11"])
        self.assertEqual(sorted(key["q11"].values()), ["baseline", "loom"])

    def test_each_question_has_a_look_and_feel_line_for_each_copy_and_an_arm_guess(self):
        round_in(self.root)
        run(self.root)
        verdicts = (self.root / "round/verdicts.md").read_text()
        self.assertEqual(verdicts.count("- **Look and feel A:**"), 10)
        self.assertEqual(verdicts.count("- **Look and feel C:**"), 4)
        self.assertEqual(verdicts.count("- **Arm guess:**"), 10)

    def test_a_round_is_not_blinded_twice(self):
        round_in(self.root)
        run(self.root)
        key = (self.root / "round/key.json").read_text()
        again = run(self.root)
        self.assertNotEqual(again.returncode, 0)
        self.assertEqual((self.root / "round/key.json").read_text(), key)

    def test_a_missing_report_stops_the_blinding(self):
        round_in(self.root, leave_out=("loom/q03.md",))
        done = run(self.root)
        self.assertNotEqual(done.returncode, 0)
        self.assertIn("loom/q03.md", done.stdout)
        self.assertFalse((self.root / "round").exists())

    def test_the_order_comes_from_the_shuffle(self):
        round_in(self.root)
        orders = set()
        for seed in range(20):
            _, key, _, _ = blind.blind(self.root, random.Random(seed).shuffle)
            orders.add(tuple(key["q01"].values()))
        self.assertEqual(orders, {("baseline", "loom"), ("loom", "baseline")})

    def test_a_report_without_a_title_is_kept_whole(self):
        self.assertEqual(blind.from_title("no title here\nmore\n"), ("no title here\nmore\n", False))
        self.assertEqual(blind.from_title("\n\nintro\n# T\nbody\n\n"), ("# T\nbody\n", True))


if __name__ == "__main__":
    unittest.main()
