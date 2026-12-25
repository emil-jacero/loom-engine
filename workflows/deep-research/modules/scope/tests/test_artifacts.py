"""Run with: python3 -m unittest discover -s workflows/deep-research/modules/scope/tests

The artifact that the step scope returns, plan.md, with its why. The why
says why the step wrote this revision. The code of the step writes it: no
model is asked for it.

The suite reads the step module scope of the workflow folder
workflows/deep-research (change migrate-workflows-to-manifests). It finds the
Python package of the module as the one folder under src that holds
artifacts.py. The artifacts of research and write are tested in the suites
of their own step modules.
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


PACKAGE = package_folder("artifacts.py")
MISSING = f"the step module {STEP.relative_to(ROOT)} holds no Python package with artifacts.py under src"

if PACKAGE:
    sys.path.insert(0, str(PACKAGE))
    from artifacts import plan_artifacts, plan_question  # noqa: E402
    from plan_text import render_plan  # noqa: E402
else:
    plan_artifacts = plan_question = render_plan = None

PLAN = {
    "angles": [
        {"question": "What does a heat pump cost to install?", "why": "The report compares the cost of each option."},
        {"question": "How long does a heat pump last?", "why": "A short life raises the cost over the years."},
    ]
}
COMMENT = "Add the pricing angle"


def only(artifacts, name):
    named = [a for a in artifacts if a["name"] == name]
    if len(named) != 1:
        raise AssertionError(f"expected one artifact named {name!r}, got {artifacts!r}")
    return named[0]


class ScopeCase(unittest.TestCase):
    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)


class PlanQuestion(ScopeCase):
    # Scenario: The gate asks about the plan.
    def test_the_question_names_what_is_asked_and_what_each_answer_does(self):
        asks = plan_question("Is a heat pump worth it?", PLAN)
        self.assertEqual(sorted(asks), ["text", "title"])
        self.assertEqual(asks["title"], "Is this research plan right?")
        for words in ("The question: Is a heat pump worth it?", "2 angles", "plan.md", '"approve" starts the research', "costs money", '"revise"', "your comment", "at most three plans"):
            with self.subTest(words=words):
                self.assertIn(words, asks["text"])

    def test_one_angle_is_one(self):
        self.assertIn("1 angle,", plan_question("Why?", {"angles": PLAN["angles"][:1]})["text"])


class PlanArtifacts(ScopeCase):
    # Scenario: The first plan says that it is the first.
    def test_the_first_plan_says_that_it_is_the_first(self):
        plan = only(plan_artifacts(PLAN, None), "plan.md")
        self.assertIn("first", plan["why"].lower(), f"the why of the first plan does not say first: {plan['why']!r}")

    # Scenario: A revised plan names the comment.
    def test_a_revised_plan_says_it_was_revised_and_holds_the_comment(self):
        answer = {"step": "plan", "answer": "revise", "comment": COMMENT}
        why = only(plan_artifacts(PLAN, answer), "plan.md")["why"]
        self.assertIn("revise", why.lower(), f"the why of a revised plan does not say revised: {why!r}")
        self.assertIn(COMMENT, why)

    # Scenario: A revised plan names the comment (it is not called the first plan).
    def test_a_revised_plan_does_not_say_that_it_is_the_first(self):
        answer = {"step": "plan", "answer": "revise", "comment": COMMENT}
        why = only(plan_artifacts(PLAN, answer), "plan.md")["why"]
        self.assertNotIn("first", why.lower(), f"the why of a revised plan calls it the first: {why!r}")

    # Done when: plan.md keeps the envelope form of today, plus why.
    def test_plan_md_keeps_its_name_type_and_content(self):
        plan = only(plan_artifacts(PLAN, None), "plan.md")
        self.assertEqual(
            {k: v for k, v in plan.items() if k != "why"},
            {"name": "plan.md", "media_type": "text/markdown", "content": render_plan(PLAN)},
        )


class EveryArtifactHasAWhy(ScopeCase):
    # Done when: the function of scope returns each artifact with a why.
    def test_every_artifact_of_scope_has_a_why_that_is_not_empty(self):
        returned = {
            "scope, first": plan_artifacts(PLAN, None),
            "scope, revised": plan_artifacts(PLAN, {"step": "plan", "answer": "revise", "comment": COMMENT}),
        }
        for step, artifacts in returned.items():
            with self.subTest(step=step):
                self.assertTrue(artifacts, f"{step} returned no artifact")
                for artifact in artifacts:
                    why = artifact.get("why")
                    self.assertIsInstance(why, str, f"{artifact['name']} has no why")
                    self.assertTrue(why.strip(), f"{artifact['name']} has an empty why")


if __name__ == "__main__":
    unittest.main()
