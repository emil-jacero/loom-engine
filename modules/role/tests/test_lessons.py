"""Run with: python3 -m unittest discover -s modules/role/tests

The reader of the lesson texts of the memory recall, and the part of a
prompt that holds them (spec role-package). The bundle is the sample bundle
file of the kernel tests, cmd/loom/testdata/sample-bundle.json, whose field
memory holds the memory recall. The cases that call the reader itself moved
here from modules/research/tests/test_lessons.py (design A2 of the change
add-recall).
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
    """Return the sample bundle with this text as the content of the memory recall."""
    bundle = copy.deepcopy(SAMPLE)
    bundle["memory"]["recall"]["content"] = content
    return bundle


def with_lessons(lessons_list):
    return with_content(json.dumps({"lessons": lessons_list}))


def without_memory():
    bundle = copy.deepcopy(SAMPLE)
    del bundle["memory"]
    return bundle


def with_unfilled_memory():
    """The memory as the kernel writes it for a name with no revision (the bundle field memory in internal/kernel/sqlite.go)."""
    bundle = copy.deepcopy(SAMPLE)
    bundle["memory"]["recall"] = {"artifact": "team-lessons", "revision": 0, "digest": "", "content": ""}
    return bundle


def under_slots(bundle):
    """Return the bundle with its field memory moved to the old field slots."""
    bundle = copy.deepcopy(bundle)
    bundle["slots"] = bundle.pop("memory")
    return bundle


class ReadingTheLessons(unittest.TestCase):
    def test_the_texts_of_the_sample_bundle_are_read_in_the_order_of_the_list(self):
        # Scenario: The texts are read in the order of the list
        # Fails when: the reader does not read the bundle field memory, so it
        # returns no text, or returns the texts out of order.
        self.assertEqual(lessons.lessons(SAMPLE), [FIRST, SECOND])

    def test_the_old_field_slots_is_not_read(self):
        # Scenario: The texts are read in the order of the list
        # Fails when: the reader still reads the lessons from the old bundle
        # field slots.
        self.assertEqual(lessons.lessons(under_slots(SAMPLE)), [])

    def test_a_lesson_with_no_text_gives_no_text(self):
        # Scenario: A lesson with no text gives none
        # Fails when: the reader does not read the bundle field memory, or a
        # lesson with no text gives a text.
        self.assertEqual(lessons.lessons(with_lessons([{"text": FIRST}, {"why": "No text here."}])), [FIRST])

    def test_a_memory_with_no_revision_and_no_content_gives_no_text(self):
        # Scenario: A memory with no content gives no text
        # Fails when: a memory with an empty content gives a text or an error.
        # Guard: before the rename the reader finds no memory and gives no text.
        self.assertEqual(lessons.lessons(with_unfilled_memory()), [])

    def test_a_bundle_with_no_bound_memory_gives_no_text(self):
        # Scenario: A memory with no content gives no text
        # Fails when: a bundle with no field memory gives a text or an error.
        # Guard: a bundle with neither field gives no text before the rename.
        self.assertEqual(lessons.lessons(without_memory()), [])

    def test_the_lists_beside_the_lessons_are_not_read(self):
        # Scenario: The lists beside the lessons are not read
        # Fails when: the reader does not read the bundle field memory, or
        # returns a text from links or set_aside.
        # The content is the form of the recall artifact in design A6 of the change add-recall.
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

    def test_content_that_is_not_json_is_refused(self):
        # Scenario: Content that is not JSON is refused
        # Fails when: content under the bundle field memory that is not JSON
        # is not refused, or the error does not name the memory recall.
        self.assertIn("memory recall", self.refused("Name the source of each claim."))

    def test_content_with_no_list_of_lessons_is_refused(self):
        # Scenario: Content with no list of lessons is refused
        # Fails when: the error does not name the memory recall and the field
        # lessons.
        message = self.refused(json.dumps({"items": [{"text": FIRST}]}))
        self.assertIn("memory recall", message)
        self.assertIn("lessons", message)

    def test_a_lesson_that_is_not_an_object_is_refused(self):
        # Scenario: A lesson that is not an object is refused
        # Fails when: a plain string in the list is not refused, or the error
        # does not name the memory recall.
        self.assertIn("memory recall", self.refused(json.dumps({"lessons": [FIRST]})))

    def test_a_text_that_is_not_a_string_is_refused(self):
        # Scenario: A text that is not a string is refused
        # Fails when: the error does not name the memory recall and the field
        # text.
        message = self.refused(json.dumps({"lessons": [{"text": 3}]}))
        self.assertIn("memory recall", message)
        self.assertIn("text", message)


class ThePartOfAPrompt(unittest.TestCase):
    def test_the_part_holds_both_texts_the_first_before_the_second(self):
        # Scenario: The part holds the texts in order
        # Fails when: the part does not hold both texts of the bundle field
        # memory, the first before the second.
        part = lessons.lessons_section(SAMPLE)
        self.assertIn(FIRST, part)
        self.assertIn(SECOND, part)
        self.assertLess(part.index(FIRST), part.index(SECOND))

    def test_the_part_names_the_texts_as_lessons_from_feedback_on_earlier_runs(self):
        # Scenario: The part holds the texts in order
        # Fails when: the part is empty for the bundle field memory, or does
        # not name the texts as lessons from feedback on earlier runs.
        self.assertIn("lessons from feedback on earlier runs", lessons.lessons_section(SAMPLE).lower())

    def test_with_no_bound_memory_the_part_is_empty(self):
        # Scenario: With no lesson text the part is empty
        # Fails when: a bundle with no field memory gives a part.
        # Guard: a bundle with neither field gives no part before the rename.
        self.assertEqual(lessons.lessons_section(without_memory()), "")

    def test_with_an_empty_list_of_lessons_the_part_is_empty(self):
        # Scenario: With no lesson text the part is empty
        # Fails when: a memory with an empty list of lessons gives a part.
        # Guard: before the rename the reader finds no memory and gives no part.
        self.assertEqual(lessons.lessons_section(with_lessons([])), "")


if __name__ == "__main__":
    unittest.main()
