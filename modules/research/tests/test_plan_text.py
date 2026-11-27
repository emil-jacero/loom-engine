"""Run with: python3 -m unittest discover -s modules/research/tests"""

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src" / "research"))

from plan_text import render_plan  # noqa: E402

FIRST = {"question": "What does a heat pump cost to install?", "why": "The report compares the cost of each option."}
SECOND = {"question": "How long does a heat pump last?", "why": "A short life raises the cost over the years."}


class RenderPlan(unittest.TestCase):
    # Scenario: The plan of the deep-research workflow names each angle.
    def test_the_plan_names_each_question_with_its_reason(self):
        text = render_plan({"angles": [FIRST, SECOND]})
        self.assertIsInstance(text, str)
        first, second = text.find(FIRST["question"]), text.find(SECOND["question"])
        self.assertGreaterEqual(first, 0, f"plan.md does not name the first question:\n{text}")
        self.assertGreaterEqual(second, 0, f"plan.md does not name the second question:\n{text}")
        # Each reason stands after its own question and before the next one.
        ends = {first: second if second > first else len(text), second: first if first > second else len(text)}
        for angle, start in ((FIRST, first), (SECOND, second)):
            self.assertIn(angle["why"], text[start:ends[start]], f"plan.md does not give the reason with {angle['question']!r}:\n{text}")


if __name__ == "__main__":
    unittest.main()
