"""Run with: python3 -m unittest discover -s modules/role/tests

The reader of the lesson texts of the slot recall, and the part of a prompt
that holds them (spec role-package of the change add-recall). The bundle is
the sample bundle file of the kernel tests, cmd/loom/testdata/sample-bundle.json.
The cases that call the reader itself moved here from
modules/research/tests/test_lessons.py (design A2 of the change).
"""

import copy
import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src"))

from loom_role import lessons  # noqa: E402

SAMPLE = json.loads((Path(__file__).parents[3] / "cmd" / "loom" / "testdata" / "sample-bundle.json").read_text())
FIRST = "Name the source of each claim."
SECOND = "Prefer a primary source to a summary of it."


def with_content(content):
    """Return the sample bundle with this text as the content of the slot recall."""
    bundle = copy.deepcopy(SAMPLE)
    bundle["slots"]["recall"]["content"] = content
    return bundle


def with_lessons(lessons_list):
    return with_content(json.dumps({"lessons": lessons_list}))


def without_slots():
    bundle = copy.deepcopy(SAMPLE)
    del bundle["slots"]
    return bundle


def with_unfilled_slot():
    """The slot as the kernel writes it for a name with no revision (bundleSlot in internal/kernel/sqlite.go)."""
    bundle = copy.deepcopy(SAMPLE)
    bundle["slots"]["recall"] = {"artifact": "team-lessons", "revision": 0, "digest": "", "content": ""}
    return bundle


class ReadingTheLessons(unittest.TestCase):
    # Scenario: The texts are read in the order of the list.
    def test_the_texts_of_the_sample_bundle_are_read_in_the_order_of_the_list(self):
        self.assertEqual(lessons.lessons(SAMPLE), [FIRST, SECOND])

    # Scenario: A lesson with no text gives none.
    def test_a_lesson_with_no_text_gives_no_text(self):
        self.assertEqual(lessons.lessons(with_lessons([{"text": FIRST}, {"why": "No text here."}])), [FIRST])

    # Scenario: A slot with no content gives no text.
    def test_a_slot_with_no_revision_and_no_content_gives_no_text(self):
        self.assertEqual(lessons.lessons(with_unfilled_slot()), [])

    def test_a_bundle_with_no_filled_slot_gives_no_text(self):
        self.assertEqual(lessons.lessons(without_slots()), [])

    # Scenario: The lists beside the lessons are not read.
    # The content is the form of the recall artifact in design A6 of the change.
    def test_the_lists_beside_the_lessons_are_not_read(self):
        content = {
            "lessons": [
                {"id": "lesson-1", "observed": "What was observed.", "why": "Why, as the distiller reads it.",
                 "scope": "Where the lesson applies.", "records": ["f-3", "f-4"], "text": FIRST,
                 "expects": "What the text is expected to change."},
                {"id": "lesson-2", "records": ["f-7"], "text": SECOND},
            ],
            "links": [{"record": "f-9", "lesson": "lesson-1"}],
            "set_aside": [
                {"record": "f-5", "reason": "It fits one result only."},
                {"record": "f-1", "reason": "The reason of the drop.", "lesson": "lesson-3"},
            ],
        }
        self.assertEqual(lessons.lessons(with_content(json.dumps(content, indent=2) + "\n")), [FIRST, SECOND])


class ContentThatCannotBeRead(unittest.TestCase):
    def refused(self, content):
        with self.assertRaises(ValueError) as caught:
            lessons.lessons(with_content(content))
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


class ThePartOfAPrompt(unittest.TestCase):
    # Scenario: The part holds the texts in order.
    def test_the_part_holds_both_texts_the_first_before_the_second(self):
        part = lessons.lessons_section(SAMPLE)
        self.assertIn(FIRST, part)
        self.assertIn(SECOND, part)
        self.assertLess(part.index(FIRST), part.index(SECOND))

    def test_the_part_names_the_texts_as_lessons_from_feedback_on_earlier_runs(self):
        self.assertIn("lessons from feedback on earlier runs", lessons.lessons_section(SAMPLE).lower())

    # Scenario: With no lesson text the part is empty.
    def test_with_no_filled_slot_the_part_is_empty(self):
        self.assertEqual(lessons.lessons_section(without_slots()), "")

    def test_with_an_empty_list_of_lessons_the_part_is_empty(self):
        self.assertEqual(lessons.lessons_section(with_lessons([])), "")


if __name__ == "__main__":
    unittest.main()
