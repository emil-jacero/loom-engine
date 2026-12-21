"""Run with: python3 -m unittest discover -s workflows/tender/modules/sort/tests

The step sort builds its prompt from the notice of the run, its id, its
title, its text and its fields, and from the lesson texts of the memory recall
(spec tender-workflow of the change recall-policy-test). The bundle is the
sample bundle file of the kernel tests, cmd/loom/testdata/sample-bundle.json,
with a notice object as its question.

The suite reads the step module sort of the workflow folder workflows/tender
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
SORT = TESTS.parent  # workflows/tender/modules/sort
REPO = TESTS.parents[4]


def package_folder():
    """Return the folder of the Python package of the step module sort: the one folder under src that holds step.py, or None."""
    found = sorted((SORT / "src").glob("*/step.py"))
    return found[0].parent if len(found) == 1 else None


PACKAGE = package_folder()
MISSING = f"the step module {SORT.relative_to(REPO)} holds no Python package with step.py under src"

sys.path.insert(0, str(REPO / "modules" / "role" / "src"))  # the shared package loom_role
if PACKAGE:
    sys.path.insert(0, str(PACKAGE))
    import prompts  # noqa: E402
else:
    prompts = None

SAMPLE = json.loads((REPO / "cmd" / "loom" / "testdata" / "sample-bundle.json").read_text())


class SortCase(unittest.TestCase):
    """A test of the step module sort: it fails at once when the module is missing."""

    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)


ID = "449445-2026"
TITLE = "Cleaning of the council offices in Galway"
TEXT = "Galway County Council seeks a supplier for the cleaning of six office buildings for three years."
FIELDS = {"country": "IRL", "value-eur": 75000}
NOTICE = {"id": ID, "title": TITLE, "text": TEXT, "fields": FIELDS}

# Two lesson texts of the memory recall, in the order of its list.
FIRST = "A notice for works from Norway goes to maple."
SECOND = "A framework agreement for services goes to alder."
LESSONS = json.dumps({"lessons": [{"text": FIRST, "why": "Two notices of works were sorted wrong."}, {"text": SECOND}]})


def bundle_with(notice=None, content=None, memory=False):
    """Return the sample bundle with a notice object as its question.

    notice is the object or the raw text of the question (default: NOTICE).
    With memory True the bundle holds the memory recall, and content replaces
    its content. With memory False (the default) the bundle holds no memory.
    """
    bundle = copy.deepcopy(SAMPLE)
    if notice is None:
        notice = NOTICE
    bundle["input"] = {"question": notice if isinstance(notice, str) else json.dumps(notice)}
    if not memory:
        del bundle["memory"]
    elif content is not None:
        bundle["memory"]["recall"]["content"] = content
    return bundle


def names_word(message, word):
    """Tell whether the message names the word as a word of its own."""
    return re.search(rf"(?<![\w-]){re.escape(word)}(?![\w-])", message) is not None


def field_lines(prompt, name):
    """Return the lines of the prompt that name the field."""
    return [line for line in prompt.splitlines() if names_word(line, name)]


def notice_end(prompt):
    """Return the place in the prompt after the last of the values of NOTICE."""
    ends = []
    for value in (ID, TITLE, TEXT, "IRL", "75000"):
        found = prompt.find(value)
        assert found >= 0, f"the prompt does not hold {value}:\n{prompt}"
        ends.append(found + len(value))
    return max(ends)


class PromptCase(SortCase):
    def assertFieldHolds(self, prompt, name, value):
        """Assert that one line of the prompt names the field and its value."""
        lines = field_lines(prompt, name)
        self.assertTrue(
            any(names_word(line, value) for line in lines),
            f"no line of the prompt names the field {name} with {value}:\n{prompt}",
        )


class ARunTakesOneNotice(PromptCase):
    # Scenario: A notice is read.
    # Done when: the prompt builder returns a prompt with the id, the title, the text and each field.
    def test_the_prompt_holds_the_id_the_title_and_the_text(self):
        prompt = prompts.sort(bundle_with())
        for name, value in (("id", ID), ("title", TITLE), ("text", TEXT)):
            with self.subTest(part=name):
                self.assertIn(value, prompt)

    def test_the_prompt_holds_country_with_irl(self):
        self.assertFieldHolds(prompts.sort(bundle_with()), "country", "IRL")

    def test_the_prompt_holds_value_eur_with_75000(self):
        self.assertFieldHolds(prompts.sort(bundle_with()), "value-eur", "75000")

    # Requirement: the name and the value of each field, in the order of the object.
    def test_the_fields_stand_in_the_order_of_the_object(self):
        for order in (["country", "value-eur"], ["value-eur", "country"]):
            with self.subTest(order=order):
                prompt = prompts.sort(bundle_with({**NOTICE, "fields": {name: FIELDS[name] for name in order}}))
                first, second = (prompt.index(field_lines(prompt, name)[0]) for name in order)
                self.assertLess(first, second, prompt)

    # Scenario: A field with no value is shown as none.
    def test_a_field_with_no_value_is_shown_as_none(self):
        prompt = prompts.sort(bundle_with({**NOTICE, "fields": {"country": "IRL", "value-eur": None}}))
        self.assertFieldHolds(prompt, "value-eur", "none")

    # Scenario: Another key of the object is not read.
    def test_another_key_and_its_value_are_not_in_the_prompt(self):
        prompt = prompts.sort(bundle_with({**NOTICE, "bin": "cedar"}))
        self.assertIn(TEXT, prompt)
        self.assertFalse(names_word(prompt, "bin"), f"the prompt holds the key bin:\n{prompt}")
        self.assertFalse(names_word(prompt, "cedar"), f"the prompt holds the value cedar:\n{prompt}")

    # Requirement: the agent reads no other key of the object.
    def test_another_key_leaves_the_prompt_as_it_is(self):
        self.assertEqual(prompts.sort(bundle_with({**NOTICE, "bin": "cedar"})), prompts.sort(bundle_with()))


class TheAgentRefusesAQuestionThatItCannotRead(SortCase):
    def refused(self, notice):
        with self.assertRaises(ValueError) as caught:
            prompts.sort(bundle_with(notice))
        return str(caught.exception)

    # Scenario: A question that is not JSON is refused.
    # Done when: the prompt builder fails with a named error on each question that it cannot read.
    def test_a_question_that_is_not_json_is_refused(self):
        message = self.refused("Which bin does the notice for the cleaning of the offices in Galway go to?")
        self.assertIn("not a JSON object", message)

    # Requirement: a question that is no JSON object is refused.
    def test_a_question_that_is_a_json_list_is_refused(self):
        self.assertIn("not a JSON object", self.refused(json.dumps([ID, TITLE, TEXT])))

    # Scenario: A notice with no text is refused.
    def test_a_notice_with_an_empty_text_is_refused(self):
        message = self.refused({**NOTICE, "text": ""})
        self.assertTrue(names_word(message, "text"), f"the error does not name the field text: {message}")
        # The error names this field, and not another one or the plain refusal of a question.
        self.assertFalse(names_word(message, "title"), message)
        self.assertNotIn("not a JSON object", message)

    # Requirement: the id and the title are each a text that is not empty.
    def test_a_notice_with_no_id_is_refused(self):
        notice = {key: value for key, value in NOTICE.items() if key != "id"}
        self.assertTrue(names_word(self.refused(notice), "id"))

    def test_a_title_that_is_not_a_text_is_refused(self):
        message = self.refused({**NOTICE, "title": 449445})
        self.assertTrue(names_word(message, "title"), f"the error does not name the field title: {message}")
        self.assertNotIn("not a JSON object", message)

    # Scenario: A field that holds a list is refused.
    def test_a_field_that_holds_a_list_is_refused(self):
        message = self.refused({**NOTICE, "fields": {"country": ["IRL", "NOR"], "value-eur": 75000}})
        self.assertTrue(names_word(message, "country"), f"the error does not name the field country: {message}")
        self.assertFalse(names_word(message, "value-eur"), message)

    # Requirement: a field whose value is an object is refused.
    def test_a_field_that_holds_an_object_is_refused(self):
        message = self.refused({**NOTICE, "fields": {"country": "IRL", "value-eur": {"amount": 75000}}})
        self.assertTrue(names_word(message, "value-eur"), f"the error does not name the field value-eur: {message}")

    # Requirement: fields is an object.
    def test_fields_that_are_no_object_are_refused(self):
        message = self.refused({**NOTICE, "fields": ["IRL", 75000]})
        self.assertTrue(names_word(message, "fields"), f"the error does not name fields: {message}")


class TheAgentReadsTheTextsOfTheLessons(SortCase):
    # Done when: the prompt builder returns a prompt with each lesson text for a bundle.
    def test_the_prompt_holds_both_lesson_texts(self):
        # Scenario: The lessons stand in the prompt
        # Fails when: the step does not read the lessons from the bundle field
        # memory, so the prompt holds neither text.
        prompt = prompts.sort(bundle_with(content=LESSONS, memory=True))
        for text in (FIRST, SECOND):
            with self.subTest(lesson=text):
                self.assertIn(text, prompt)

    def test_the_lessons_stand_after_the_notice(self):
        # Scenario: The lessons stand in the prompt
        # Fails when: the texts of the memory recall are not in the prompt
        # after the notice.
        prompt = prompts.sort(bundle_with(content=LESSONS, memory=True))
        end = notice_end(prompt)
        for text in (FIRST, SECOND):
            with self.subTest(lesson=text):
                self.assertGreater(prompt.find(text), end, prompt)

    def test_a_run_with_no_memory_ends_with_the_notice(self):
        # Scenario: A run with no memory has no part for lessons
        # Fails when: the prompt of a bundle with no field memory goes on
        # after the notice.
        # Guard: before the rename a bundle with neither field ends with the notice.
        prompt = prompts.sort(bundle_with())
        # After the last value of the notice, only markup may follow: closing tags, marks and space.
        tail = re.sub(r"<[^>]*>", "", prompt[notice_end(prompt):])
        self.assertIsNone(re.search(r"\w", tail), f"the prompt goes on after the notice:\n{prompt}")

    def test_a_run_with_no_memory_names_no_lessons(self):
        # Scenario: A run with no memory has no part for lessons
        # Fails when: the tender sort prompt of a bundle with no field memory
        # names lessons.
        # Guard: before the rename a bundle with neither field names no lessons.
        self.assertNotIn("lesson", prompts.sort(bundle_with()).lower())

    # Done when: the prompt builder fails with a named error on each memory content that it cannot read.
    def test_content_that_is_not_json_is_refused_with_an_error_that_names_the_memory(self):
        # Scenario: Lessons that are not JSON end the step as invalid
        # Fails when: content of the memory recall that is not JSON does not
        # stop the prompt, or the error does not name the memory recall.
        with self.assertRaises(ValueError) as caught:
            prompts.sort(bundle_with(content=FIRST, memory=True))
        self.assertIn("memory recall", str(caught.exception))

    def test_content_with_no_list_of_lessons_is_refused_with_an_error_that_names_the_memory(self):
        # Scenario: Lessons that are not JSON end the step as invalid
        # Fails when: content of the memory recall with no list lessons does
        # not stop the prompt, or the error does not name the memory recall.
        with self.assertRaises(ValueError) as caught:
            prompts.sort(bundle_with(content=json.dumps({"items": [{"text": FIRST}]}), memory=True))
        self.assertIn("memory recall", str(caught.exception))


if __name__ == "__main__":
    unittest.main()
