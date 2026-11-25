"""Tests of factcheck.py: python3 -m unittest discover -s eval -p 'test_*.py'"""

import unittest

import factcheck


class Prompt(unittest.TestCase):
    def test_the_brief_comes_first_then_the_question_then_each_report_by_letter(self):
        prompt = factcheck.prompt_for("The brief.\n", "The question?", {"B": "# Two\n", "A": "# One\n"})
        self.assertEqual(prompt, "The brief.\n\n# The question\n\nThe question?\n\n# Report A\n\n# One\n\n# Report B\n\n# Two\n")

    def test_the_prompt_names_no_arm(self):
        prompt = factcheck.prompt_for(factcheck.BRIEF.read_text(), "Q?", {"A": "# x", "B": "# y", "C": "# z"})
        for arm in ("loom", "Loom", "baseline", "harness"):
            self.assertNotIn(arm, prompt)


if __name__ == "__main__":
    unittest.main()
