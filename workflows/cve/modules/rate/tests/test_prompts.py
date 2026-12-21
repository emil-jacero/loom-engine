"""Run with: python3 -m unittest discover -s workflows/cve/modules/rate/tests

The role rate builds its prompt from the CVE object of the run, its id, its
title and its text, and from the lesson texts of the memory recall (spec
cve-workflow). The bundle is the sample bundle file of the kernel tests,
cmd/loom/testdata/sample-bundle.json, with a CVE object as its question; its
field memory holds the memory recall.

The suite reads the step module rate of the workflow folder workflows/cve
(change migrate-workflows-to-manifests). It finds the Python package of the
module as the one folder under src that holds step.py, and it reads the shared
package loom_role from modules/role.
"""

import copy
import json
import re
import sys
import unittest
from pathlib import Path

TESTS = Path(__file__).resolve().parent
RATE = TESTS.parent  # workflows/cve/modules/rate
REPO = TESTS.parents[4]


def package_folder():
    """Return the folder of the Python package of the step module rate: the one folder under src that holds step.py, or None."""
    found = sorted((RATE / "src").glob("*/step.py"))
    return found[0].parent if len(found) == 1 else None


PACKAGE = package_folder()
MISSING = f"the step module {RATE.relative_to(REPO)} holds no Python package with step.py under src"

sys.path.insert(0, str(REPO / "modules" / "role" / "src"))  # the shared package loom_role
if PACKAGE:
    sys.path.insert(0, str(PACKAGE))
    import prompts  # noqa: E402
else:
    prompts = None

SAMPLE = json.loads((REPO / "cmd" / "loom" / "testdata" / "sample-bundle.json").read_text())


class RateCase(unittest.TestCase):
    """A test of the step module rate: it fails at once when the module is missing."""

    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)


ID = "CVE-2026-1234"
TITLE = "libexample: heap overflow in the parser of chunked replies"
TEXT = "A flaw was found in libexample. A server that sends a crafted chunked reply can overflow a heap buffer in the client."
CVE = {"id": ID, "title": TITLE, "text": TEXT}

# The lesson texts of the sample bundle, in the order of its list.
FIRST = "Name the source of each claim."
SECOND = "Prefer a primary source to a summary of it."
# The values of the fields of the lessons of the sample bundle other than text.
OTHER_FIELDS = [
    "The reviewer could not check two claims of the report on heat pumps.",
    "A summary of a study gave a number that the study does not hold.",
    "deep-research",
    "f-3",
    "f-4",
    "f-7",
]


def bundle_with(cve=None, content=None, memory=True):
    """Return the sample bundle with a CVE object as its question.

    cve is the object or the raw text of the question (default: CVE).
    content replaces the content of the memory recall. With memory False the
    bundle holds no memory.
    """
    bundle = copy.deepcopy(SAMPLE)
    if cve is None:
        cve = CVE
    bundle["input"] = {"question": cve if isinstance(cve, str) else json.dumps(cve)}
    if not memory:
        del bundle["memory"]
    elif content is not None:
        bundle["memory"]["recall"]["content"] = content
    return bundle


def with_lessons(lessons):
    return bundle_with(content=json.dumps({"lessons": lessons}))


def names_word(message, word):
    """Tell whether the message names the word as a word of its own."""
    return re.search(rf"(?<![\w-]){re.escape(word)}(?![\w-])", message) is not None


class ARunTakesOneCveWithItsIdItsTitleAndItsText(RateCase):
    # Scenario: A CVE is read.
    # Done when: the prompt builder returns a prompt with the id, the title and the text.
    def test_the_prompt_holds_the_id_the_title_and_the_text(self):
        prompt = prompts.rate(bundle_with(memory=False))
        for name, value in (("id", ID), ("title", TITLE), ("text", TEXT)):
            with self.subTest(field=name):
                self.assertIn(value, prompt)

    # Design A3: the prompt of a run has the three parts of the prompt of the pilot
    # (evidence/01-severity-pilot/pilot.py). With no lessons it is that prompt.
    def test_with_no_lessons_the_prompt_is_the_prompt_of_the_pilot(self):
        pilot = f"<cve>{ID}</cve>\n\n<title>\n{TITLE}\n</title>\n\n<text>\n{TEXT}\n</text>"
        self.assertEqual(prompts.rate(bundle_with(memory=False)), pilot)

    # Scenario: Another field of the object does not reach the prompt.
    def test_another_field_of_the_object_does_not_reach_the_prompt(self):
        statement = "This flaw needs a server that the attacker controls, so Red Hat rates it lower."
        prompt = prompts.rate(bundle_with({**CVE, "severity": "important", "statement": statement}, memory=False))
        self.assertIn(TEXT, prompt)
        self.assertNotIn("important", prompt)
        self.assertNotIn(statement, prompt)

    # Requirement: the role reads no other field of the object.
    def test_another_field_leaves_the_prompt_as_it_is(self):
        extra = {**CVE, "severity": "important", "statement": "Red Hat rates it lower."}
        self.assertEqual(prompts.rate(bundle_with(extra, memory=False)), prompts.rate(bundle_with(memory=False)))


class TheRoleRefusesAQuestionThatItCannotRead(RateCase):
    def refused(self, cve):
        with self.assertRaises(ValueError) as caught:
            prompts.rate(bundle_with(cve, memory=False))
        return str(caught.exception)

    # Scenario: A question that is not JSON is refused.
    # Done when: it fails with a named error on each question that it cannot read.
    def test_a_question_that_is_not_json_is_refused(self):
        message = self.refused("What is the severity of the heap overflow in libexample?")
        self.assertIn("not a JSON object", message)

    # Requirement: one JSON object. A JSON value that is no object is refused the same way.
    def test_a_question_that_is_a_json_list_is_refused(self):
        self.assertIn("not a JSON object", self.refused(json.dumps([ID, TITLE, TEXT])))

    # Scenario: A CVE with no text is refused.
    def test_a_cve_with_no_text_is_refused(self):
        message = self.refused({"id": ID, "title": TITLE, "text": ""})
        self.assertTrue(names_word(message, "text"), f"the error does not name the field text: {message}")
        # The error names this field, and not another one or the plain refusal of a question.
        self.assertFalse(names_word(message, "title"), message)
        self.assertNotIn("not a JSON object", message)

    # Scenario: A title that is not a text is refused.
    def test_a_title_that_is_not_a_text_is_refused(self):
        message = self.refused({"id": ID, "title": 1234, "text": TEXT})
        self.assertTrue(names_word(message, "title"), f"the error does not name the field title: {message}")
        self.assertNotIn("not a JSON object", message)

    # Requirement: the id is a text that is not empty.
    def test_a_cve_with_no_id_is_refused(self):
        message = self.refused({"title": TITLE, "text": TEXT})
        self.assertTrue(names_word(message, "id"), f"the error does not name the field id: {message}")

    # Requirement: the text is a text that is not empty; a missing field is refused like an empty one.
    def test_a_cve_with_the_field_text_left_out_is_refused(self):
        message = self.refused({"id": ID, "title": TITLE})
        self.assertTrue(names_word(message, "text"), f"the error does not name the field text: {message}")
        self.assertFalse(names_word(message, "title"), message)


class TheRoleReadsTheTextsOfTheLessons(RateCase):
    # Done when: the prompt builder returns a prompt with each lesson text for a bundle.
    def test_the_prompt_holds_both_texts_the_first_before_the_second(self):
        # Scenario: The prompt holds the lesson texts in order
        # Fails when: the role does not read the lessons from the bundle field
        # memory, so the prompt holds neither text.
        prompt = prompts.rate(bundle_with())
        self.assertIn(FIRST, prompt)
        self.assertIn(SECOND, prompt)
        self.assertLess(prompt.index(FIRST), prompt.index(SECOND))

    def test_the_prompt_names_the_texts_as_lessons_from_feedback_on_earlier_runs(self):
        # Scenario: The prompt holds the lesson texts in order
        # Fails when: the prompt names no lessons from feedback on earlier runs
        # for the memory recall of the sample bundle.
        prompt = prompts.rate(bundle_with()).lower()
        self.assertIn("lesson", prompt)
        self.assertIn("feedback", prompt)
        self.assertIn("earlier run", prompt)

    def test_the_prompt_with_lessons_still_holds_the_cve(self):
        prompt = prompts.rate(bundle_with())
        for value in (ID, TITLE, TEXT):
            with self.subTest(value=value):
                self.assertIn(value, prompt)

    def test_the_prompt_holds_no_other_field_of_a_lesson(self):
        # Scenario: The prompt holds no other field of a lesson
        # Fails when: the prompt holds no text of the memory recall, or holds
        # another field of a lesson.
        prompt = prompts.rate(bundle_with())
        self.assertIn(FIRST, prompt)
        for value in OTHER_FIELDS:
            with self.subTest(field=value):
                self.assertNotIn(value, prompt)

    def test_a_run_with_no_memory_names_no_lessons(self):
        # Scenario: A run with no memory has no lessons
        # Fails when: the cve rate prompt of a bundle with no field memory
        # names lessons.
        # Guard: before the rename a bundle with neither field names no lessons.
        prompt = prompts.rate(bundle_with(memory=False))
        self.assertIn(TEXT, prompt)
        self.assertNotIn("lesson", prompt.lower())

    def test_a_run_with_no_memory_has_the_prompt_of_an_empty_list_of_lessons(self):
        # Scenario: A run with no memory has no lessons
        # Fails when: an empty list of lessons in the memory recall gives
        # another prompt than a bundle with no memory.
        # Guard: before the rename the role finds no memory in either bundle.
        self.assertEqual(prompts.rate(with_lessons([])), prompts.rate(bundle_with(memory=False)))

    # Requirement: with no lesson that has a text, the prompt is the same as for a run with no memory.
    def test_lessons_with_no_text_give_the_prompt_of_a_run_with_no_memory(self):
        # Scenario: A run with no memory has no lessons
        # Fails when: the cve rate prompt of a memory recall whose lessons
        # have no text differs from the cve rate prompt of a run with no memory.
        no_text = prompts.rate(with_lessons([{"why": "The rating missed the attack vector.", "records": ["f-9"]}]))
        self.assertEqual(no_text, prompts.rate(bundle_with(memory=False)))


class TheRoleRefusesLessonsThatItCannotRead(RateCase):
    def refused(self, content):
        with self.assertRaises(ValueError) as caught:
            prompts.rate(bundle_with(content=content))
        return str(caught.exception)

    # Done when: it fails with a named error on each memory content that it cannot read.
    def test_content_that_is_not_json_is_refused(self):
        # Scenario: Content that is not JSON is refused
        # Fails when: content of the memory recall that is not JSON does not
        # stop the prompt, or the error does not name the memory recall.
        self.assertIn("memory recall", self.refused("Name the source of each claim."))

    # Requirement: the content is a JSON object.
    def test_content_that_is_not_a_json_object_is_refused(self):
        self.assertIn("memory recall", self.refused(json.dumps([{"text": FIRST}])))

    # Requirement: the content holds a list lessons.
    def test_content_with_no_list_of_lessons_is_refused(self):
        self.assertIn("memory recall", self.refused(json.dumps({"items": [{"text": FIRST}]})))

    # Requirement: the list holds objects.
    def test_a_lesson_that_is_not_an_object_is_refused(self):
        self.assertIn("memory recall", self.refused(json.dumps({"lessons": [FIRST]})))

    # Requirement: a lesson with a text that is not a string is refused with an error that names the memory recall.
    def test_a_text_that_is_not_a_string_is_refused(self):
        self.assertIn("memory recall", self.refused(json.dumps({"lessons": [{"text": 3}]})))


if __name__ == "__main__":
    unittest.main()
