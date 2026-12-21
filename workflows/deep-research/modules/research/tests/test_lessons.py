"""Run with: python3 -m unittest discover -s workflows/deep-research/modules/research/tests

The role research reads the lesson texts of the memory recall (spec lesson-reading).
The bundle is the sample bundle file of the kernel tests,
cmd/loom/testdata/sample-bundle.json, whose field memory holds the memory
recall. The roles scope,
research and write each test their own prompt, in the suite of their own
step module.

The suite reads the step module research of the workflow folder
workflows/deep-research (change migrate-workflows-to-manifests). It finds the
Python package of the module as the one folder under src that holds
prompts.py, and it reads the shared package loom_role from modules/role.
"""

import copy
import json
import sys
import unittest
from pathlib import Path

TESTS = Path(__file__).resolve().parent
STEP = TESTS.parent  # workflows/deep-research/modules/research
ROOT = TESTS.parents[4]


def package_folder(source):
    """Return the folder of the Python package of the step module: the one folder under src that holds this source file, or None."""
    found = sorted((STEP / "src").glob(f"*/{source}"))
    return found[0].parent if len(found) == 1 else None


PACKAGE = package_folder("prompts.py")
MISSING = f"the step module {STEP.relative_to(ROOT)} holds no Python package with prompts.py under src"

sys.path.insert(0, str(ROOT / "modules" / "role" / "src"))  # the shared package loom_role (design A2 of add-recall)
if PACKAGE:
    sys.path.insert(0, str(PACKAGE))
    import prompts  # noqa: E402
else:
    prompts = None

SAMPLE = json.loads((ROOT / "cmd" / "loom" / "testdata" / "sample-bundle.json").read_text())
TODAY = "2026-11-28"
FIRST = "Name the source of each claim."
SECOND = "Prefer a primary source to a summary of it."
# The fields of the lessons of the sample bundle other than text.
OTHER_FIELDS = [
    "The reviewer could not check two claims of the report on heat pumps.",
    "A summary of a study gave a number that the study does not hold.",
    "deep-research",
    "f-3",
    "f-4",
    "f-7",
]


def with_content(content):
    """Return the sample bundle with this text as the content of the memory recall."""
    bundle = copy.deepcopy(SAMPLE)
    bundle["memory"]["recall"]["content"] = content
    return bundle


def with_lessons(lessons):
    return with_content(json.dumps({"lessons": lessons}))


def without_memory():
    bundle = copy.deepcopy(SAMPLE)
    del bundle["memory"]
    return bundle


def role_prompt(bundle):
    """Return the prompt of the role research for this bundle."""
    angle = bundle["outputs"]["scope"]["angles"][0]
    return prompts.research(bundle, angle, TODAY)


class RoleCase(unittest.TestCase):
    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)


class TheRoleReadsTheLessonTexts(RoleCase):
    # Done when: the prompt of each role, built from the sample bundle file, holds each lesson text.
    def test_the_prompt_holds_both_texts_the_first_before_the_second(self):
        # Scenario: The prompt of each role holds the lesson texts
        # Fails when: the role does not read the lessons from the bundle field
        # memory, so its prompt holds neither text.
        prompt = role_prompt(SAMPLE)
        self.assertIn(FIRST, prompt)
        self.assertIn(SECOND, prompt)
        self.assertLess(prompt.index(FIRST), prompt.index(SECOND))

    # Requirement: one section that names the texts as lessons from feedback on earlier runs.
    def test_the_prompt_names_the_texts_as_lessons_from_feedback(self):
        # Scenario: The deep-research roles still read the lessons
        # Fails when: the prompt has no section of lessons from feedback for
        # the memory recall of the sample bundle.
        prompt = role_prompt(SAMPLE)
        self.assertIn("lesson", prompt.lower())
        self.assertIn("feedback", prompt.lower())

    # Done when: ... and no other field of a lesson.
    def test_the_prompt_holds_no_other_field_of_a_lesson(self):
        # Scenario: The prompt holds no other field of a lesson
        # Fails when: the prompt holds no text of the memory recall, or holds
        # another field of a lesson.
        prompt = role_prompt(SAMPLE)
        self.assertIn(FIRST, prompt)
        for value in OTHER_FIELDS:
            with self.subTest(field=value):
                self.assertNotIn(value, prompt)

    def test_a_lesson_with_no_text_is_left_out(self):
        # Scenario: A lesson with no text is left out
        # Fails when: the prompt holds no text of the memory recall, or holds
        # a field of the lesson with no text.
        other = {"why": "The plan had one angle too many.", "scope": "coverage", "records": ["f-9"]}
        mixed = role_prompt(with_lessons([{"text": FIRST}, other]))
        alone = role_prompt(with_lessons([{"text": FIRST}]))
        self.assertIn(FIRST, mixed)
        self.assertNotIn("The plan had one angle too many.", mixed)
        self.assertNotIn("f-9", mixed)
        self.assertEqual(mixed, alone)

    # The prompt with no memory that it compares to is pinned in test_prompts.py.
    def test_an_empty_list_of_lessons_leaves_the_prompt_as_with_no_memory(self):
        # Scenario: A list with no lesson leaves the prompt as it is
        # Fails when: an empty list of lessons in the memory recall changes
        # the research prompt.
        # Guard: before the rename the role finds no memory and builds the same prompt.
        self.assertEqual(role_prompt(with_lessons([])), role_prompt(without_memory()))

    # Requirement: with no lesson text, the prompt is the same as with no memory.
    def test_lessons_with_no_text_leave_the_prompt_as_with_no_memory(self):
        # Scenario: A lesson with no text is left out
        # Fails when: lessons with no text in the memory recall change the
        # research prompt.
        # Guard: before the rename the role finds no memory and builds the same prompt.
        no_text = role_prompt(with_lessons([{"why": "The plan had one angle too many.", "records": ["f-9"]}]))
        self.assertEqual(no_text, role_prompt(without_memory()))


class ContentThatCannotBeRead(RoleCase):
    # The cases that call the reader itself are in modules/role/tests/test_lessons.py.

    # Requirement: a role SHALL NOT go on with no lessons.
    def test_building_the_prompt_fails_on_content_that_is_not_json(self):
        # Scenario: Content that is not JSON is refused
        # Fails when: content of the memory recall that is not JSON does not
        # stop the prompt, or the error does not name the memory recall.
        with self.assertRaises(ValueError) as caught:
            role_prompt(with_content("Name the source of each claim."))
        self.assertIn("memory recall", str(caught.exception))


if __name__ == "__main__":
    unittest.main()
