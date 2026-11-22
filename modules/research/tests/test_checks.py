"""Run with: python3 -m unittest discover -s modules/research/tests"""

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src" / "research"))

from checks import check_plan  # noqa: E402


def plan(*angles):
    return {"angles": list(angles)}


def angle(question="What does it cost?", why="The report compares cost."):
    return {"question": question, "why": why}


class CheckPlan(unittest.TestCase):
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
