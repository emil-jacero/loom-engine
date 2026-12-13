"""Run with: python3 -m unittest discover -s workflows/deep-research/modules/scope/tests

The check of the plan that the model of the step scope writes.

The suite reads the step module scope of the workflow folder
workflows/deep-research (change migrate-workflows-to-manifests). It finds the
Python package of the module as the one folder under src that holds
checks.py.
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


PACKAGE = package_folder("checks.py")
MISSING = f"the step module {STEP.relative_to(ROOT)} holds no Python package with checks.py under src"

if PACKAGE:
    sys.path.insert(0, str(PACKAGE))
    from checks import check_plan  # noqa: E402
else:
    check_plan = None


def plan(*angles):
    return {"angles": list(angles)}


def angle(question="What does it cost?", why="The report compares cost."):
    return {"question": question, "why": why}


class CheckPlan(unittest.TestCase):
    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)

    def test_a_plan_with_distinct_angles_is_valid(self):
        self.assertEqual(check_plan(plan(angle("What does A cost?"), angle("What does B cost?"))), [])

    def test_a_value_that_is_no_plan_is_named(self):
        self.assertEqual(check_plan(["an angle"]), ["the plan is not a JSON object"])
        self.assertEqual(check_plan({"angle": []}), ['"angles" is missing or is not a list'])

    def test_too_few_and_too_many_angles_are_named(self):
        self.assertEqual(check_plan(plan(angle())), ["the plan has 1 angles, and it must have 2 to 6"])
        seven = plan(*[angle(f"Question {n}?") for n in range(7)])
        self.assertEqual(check_plan(seven), ["the plan has 7 angles, and it must have 2 to 6"])

    def test_every_error_in_a_bad_plan_is_named(self):
        bad = plan(angle(), "not an object", {"question": " ", "why": 3}, angle("what does it  COST?"))
        self.assertEqual(
            check_plan(bad),
            [
                "angle 2 is not a JSON object",
                'angle 3: "question" is missing or empty',
                'angle 3: "why" is missing or empty',
                "angle 4 repeats the question of an earlier angle",
            ],
        )


if __name__ == "__main__":
    unittest.main()
