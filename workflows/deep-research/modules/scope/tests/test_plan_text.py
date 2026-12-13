"""Run with: python3 -m unittest discover -s workflows/deep-research/modules/scope/tests

The text of plan.md, which the step scope renders from its plan.

The suite reads the step module scope of the workflow folder
workflows/deep-research (change migrate-workflows-to-manifests). It finds the
Python package of the module as the one folder under src that holds
plan_text.py.
"""

import sys
import unittest
from pathlib import Path

TESTS = Path(__file__).resolve().parent
STEP = TESTS.parent  # workflows/deep-research/modules/scope
ROOT = TESTS.parents[4]


def package_folder(source):
    """Return the folder of the Python package of the step module: the one folder under src that holds this source file, or None."""
    found = sorted((STEP / "src").glob(f"*/{source}"))
    return found[0].parent if len(found) == 1 else None


PACKAGE = package_folder("plan_text.py")
MISSING = f"the step module {STEP.relative_to(ROOT)} holds no Python package with plan_text.py under src"

if PACKAGE:
    sys.path.insert(0, str(PACKAGE))
    from plan_text import render_plan  # noqa: E402
else:
    render_plan = None

FIRST = {"question": "What does a heat pump cost to install?", "why": "The report compares the cost of each option."}
SECOND = {"question": "How long does a heat pump last?", "why": "A short life raises the cost over the years."}


class RenderPlan(unittest.TestCase):
    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)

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
