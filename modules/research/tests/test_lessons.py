"""Run with: python3 -m unittest discover -s modules/research/tests

The roles scope, research and write read the lesson texts of the slot recall
(spec lesson-reading of the change add-project-artifacts). The bundle is the
sample bundle file of the kernel tests, cmd/loom/testdata/sample-bundle.json.
"""

import copy
import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src" / "research"))

import prompts  # noqa: E402

SAMPLE = json.loads((Path(__file__).parents[3] / "cmd" / "loom" / "testdata" / "sample-bundle.json").read_text())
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
    """Return the sample bundle with this text as the content of the slot recall."""
    bundle = copy.deepcopy(SAMPLE)
    bundle["slots"]["recall"]["content"] = content
    return bundle


def with_lessons(lessons):
    return with_content(json.dumps({"lessons": lessons}))


def without_slots():
    bundle = copy.deepcopy(SAMPLE)
    del bundle["slots"]
    return bundle


def role_prompts(bundle):
    """Return the prompt of each of the three roles for this bundle, by role."""
    angle = bundle["outputs"]["scope"]["angles"][0]
    return {
        "scope": prompts.scope(bundle, TODAY),
        "research": prompts.research(bundle, angle, TODAY),
        "write": prompts.write(bundle, TODAY),
    }


class RolesReadTheLessonTexts(unittest.TestCase):
    # Scenario: The prompt of each role holds the lesson texts.
    # Done when: the prompt of each role, built from the sample bundle file, holds each lesson text.
    def test_the_prompt_of_each_role_holds_both_texts_the_first_before_the_second(self):
        for role, prompt in role_prompts(SAMPLE).items():
            with self.subTest(role=role):
                self.assertIn(FIRST, prompt)
                self.assertIn(SECOND, prompt)
                self.assertLess(prompt.index(FIRST), prompt.index(SECOND))

    # Requirement: one section that names the texts as lessons from feedback on earlier runs.
    def test_the_prompt_of_each_role_names_the_texts_as_lessons_from_feedback(self):
        for role, prompt in role_prompts(SAMPLE).items():
            with self.subTest(role=role):
                self.assertIn("lesson", prompt.lower())
                self.assertIn("feedback", prompt.lower())

    # Scenario: The prompt holds no other field of a lesson.
    # Done when: ... and no other field of a lesson.
    def test_the_prompt_of_each_role_holds_no_other_field_of_a_lesson(self):
        for role, prompt in role_prompts(SAMPLE).items():
            with self.subTest(role=role, field="text"):
                self.assertIn(FIRST, prompt)
            for value in OTHER_FIELDS:
                with self.subTest(role=role, field=value):
                    self.assertNotIn(value, prompt)

    # Scenario: A lesson with no text is left out.
    def test_a_lesson_with_no_text_is_left_out(self):
        other = {"why": "The plan had one angle too many.", "scope": "coverage", "records": ["f-9"]}
        mixed = role_prompts(with_lessons([{"text": FIRST}, other]))
        alone = role_prompts(with_lessons([{"text": FIRST}]))
        for role, prompt in mixed.items():
            with self.subTest(role=role):
                self.assertIn(FIRST, prompt)
                self.assertNotIn("The plan had one angle too many.", prompt)
                self.assertNotIn("f-9", prompt)
                self.assertEqual(prompt, alone[role])

    # Guard. Scenario: A list with no lesson leaves the prompt as it is.
    # It passes before the change by design. The no-slot prompt it compares to is pinned in test_prompts.py.
    def test_an_empty_list_of_lessons_leaves_the_prompt_as_with_no_slot(self):
        empty = role_prompts(with_lessons([]))
        none = role_prompts(without_slots())
        for role, prompt in empty.items():
            with self.subTest(role=role):
                self.assertEqual(prompt, none[role])

    # Guard. Requirement: with no lesson text, the prompt is the same as with no slot.
    # It passes before the change by design.
    def test_lessons_with_no_text_leave_the_prompt_as_with_no_slot(self):
        no_text = role_prompts(with_lessons([{"why": "The plan had one angle too many.", "records": ["f-9"]}]))
        none = role_prompts(without_slots())
        for role, prompt in no_text.items():
            with self.subTest(role=role):
                self.assertEqual(prompt, none[role])


class ReadingTheLessons(unittest.TestCase):
    # Scenario: The prompt of each role holds the lesson texts (the reader at the seam).
    def test_the_texts_of_the_sample_bundle_are_read_in_the_order_of_the_list(self):
        self.assertEqual(prompts.lessons(SAMPLE), [FIRST, SECOND])

    # Scenario: A lesson with no text is left out (the reader at the seam).
    def test_a_lesson_with_no_text_gives_no_text(self):
        self.assertEqual(prompts.lessons(with_lessons([{"text": FIRST}, {"why": "No text here."}])), [FIRST])


class ContentThatCannotBeRead(unittest.TestCase):
    def refused(self, content):
        with self.assertRaises(ValueError) as caught:
            prompts.lessons(with_content(content))
        return str(caught.exception)

    # Scenario: Content that is not JSON is refused.
    def test_content_that_is_not_json_is_refused(self):
        self.assertIn("recall", self.refused("Name the source of each claim."))

    # Scenario: Content with no list of lessons is refused.
    def test_content_with_no_list_of_lessons_is_refused(self):
        message = self.refused(json.dumps({"items": [{"text": FIRST}]}))
        self.assertIn("recall", message)
        self.assertIn("lessons", message)

    # Scenario: A lesson that is not an object is refused.
    def test_a_lesson_that_is_not_an_object_is_refused(self):
        self.assertIn("recall", self.refused(json.dumps({"lessons": [FIRST]})))

    # Scenario: A text that is not a string is refused.
    def test_a_text_that_is_not_a_string_is_refused(self):
        message = self.refused(json.dumps({"lessons": [{"text": 3}]}))
        self.assertIn("recall", message)
        self.assertIn("text", message)

    # Scenario: Content that is not JSON is refused ("building the prompt of a role fails").
    # Requirement: a role SHALL NOT go on with no lessons.
    def test_building_the_prompt_of_each_role_fails_on_content_that_is_not_json(self):
        bundle = with_content("Name the source of each claim.")
        angle = bundle["outputs"]["scope"]["angles"][0]
        builders = {
            "scope": lambda: prompts.scope(bundle, TODAY),
            "research": lambda: prompts.research(bundle, angle, TODAY),
            "write": lambda: prompts.write(bundle, TODAY),
        }
        for role, build in builders.items():
            with self.subTest(role=role):
                with self.assertRaises(ValueError) as caught:
                    build()
                self.assertIn("recall", str(caught.exception))


if __name__ == "__main__":
    unittest.main()
