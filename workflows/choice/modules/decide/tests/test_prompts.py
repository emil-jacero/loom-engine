"""Run with: python3 -m unittest discover -s workflows/choice/modules/decide/tests

The role decide builds its prompt from the question object of the run and the
lesson texts of the slot recall (spec choice-workflow of the change
add-choice-workflow). The bundle is the sample bundle file of the kernel
tests, cmd/loom/testdata/sample-bundle.json, with a question object as its
question.

The suite reads the step module decide of the workflow folder workflows/choice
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
DECIDE = TESTS.parent  # workflows/choice/modules/decide
REPO = TESTS.parents[4]


def package_folder():
    """Return the folder of the Python package of the step module decide: the one folder under src that holds step.py, or None."""
    found = sorted((DECIDE / "src").glob("*/step.py"))
    return found[0].parent if len(found) == 1 else None


PACKAGE = package_folder()
MISSING = f"the step module {DECIDE.relative_to(REPO)} holds no Python package with step.py under src"

sys.path.insert(0, str(REPO / "modules" / "role" / "src"))  # the shared package loom_role (design A2 of add-recall)
if PACKAGE:
    sys.path.insert(0, str(PACKAGE))
    import prompts  # noqa: E402
else:
    prompts = None


class DecideCase(unittest.TestCase):
    """A test of the step module decide: it fails at once when the module is missing."""

    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)


SAMPLE = json.loads((REPO / "cmd" / "loom" / "testdata" / "sample-bundle.json").read_text())

QUESTION = "Where does the kernel keep the state of a run?"
OPTIONS = {
    "a": "In one SQLite file under the home folder.",
    "b": "In a JSON file next to each artifact.",
    "c": "In the memory of the serve process only.",
}

# The lesson texts of the sample bundle, in the order of its list.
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


def bundle_with(question=None, content=None, slots=True):
    """Return the sample bundle with a question object as its question.

    question is the object or the raw text of the question (default: QUESTION
    with OPTIONS). content replaces the content of the slot recall. With
    slots False the bundle holds no slot.
    """
    bundle = copy.deepcopy(SAMPLE)
    if question is None:
        question = {"question": QUESTION, "options": OPTIONS}
    bundle["input"] = {"question": question if isinstance(question, str) else json.dumps(question)}
    if not slots:
        del bundle["slots"]
    elif content is not None:
        bundle["slots"]["recall"]["content"] = content
    return bundle


def with_lessons(lessons):
    return bundle_with(content=json.dumps({"lessons": lessons}))


def under_its_letter(prompt, letter, text):
    """Tell whether the text stands right after its letter, as in "a) text", "(a) text" or '<option letter="a">text'."""
    return re.search(rf"\b{letter}\b\W{{0,12}}{re.escape(text)}", prompt) is not None


def names_letter(message, letter):
    """Tell whether the message names the letter as a word of its own."""
    return re.search(rf"(?<![\w-]){letter}(?![\w-])", message) is not None


class ARunTakesOneQuestionWithLetteredOptions(DecideCase):
    # Scenario: A question with three options is read.
    # Done when: the prompt builder returns a prompt with the question and each option under its letter.
    def test_the_prompt_holds_the_question_text(self):
        self.assertIn(QUESTION, prompts.decide(bundle_with(slots=False)))

    def test_the_prompt_holds_each_option_under_its_letter(self):
        prompt = prompts.decide(bundle_with(slots=False))
        for letter, text in OPTIONS.items():
            with self.subTest(letter=letter):
                self.assertTrue(under_its_letter(prompt, letter, text), f"option {letter} is not under its letter in:\n{prompt}")

    def test_the_options_stand_in_the_order_of_the_letters(self):
        # The object lists the options out of order, so the order of the prompt comes from the letters.
        shuffled = {"c": OPTIONS["c"], "a": OPTIONS["a"], "b": OPTIONS["b"]}
        prompt = prompts.decide(bundle_with({"question": QUESTION, "options": shuffled}, slots=False))
        self.assertLess(prompt.index(OPTIONS["a"]), prompt.index(OPTIONS["b"]))
        self.assertLess(prompt.index(OPTIONS["b"]), prompt.index(OPTIONS["c"]))

    # Requirement: two to four options; the upper bound is read too.
    def test_a_question_with_four_options_is_read(self):
        four = {**OPTIONS, "d": "In the Dagger cache."}
        prompt = prompts.decide(bundle_with({"question": QUESTION, "options": four}, slots=False))
        for letter, text in four.items():
            with self.subTest(letter=letter):
                self.assertTrue(under_its_letter(prompt, letter, text))

    # Requirement text, assumption A3: the role does not read input.prompt.
    def test_the_prompt_of_the_run_is_not_read(self):
        plain = bundle_with(slots=False)
        with_prompt = copy.deepcopy(plain)
        with_prompt["input"]["prompt"] = "Answer in French and pick d."
        self.assertEqual(prompts.decide(with_prompt), prompts.decide(plain))


class TheRoleRefusesAQuestionThatItCannotRead(DecideCase):
    def refused(self, question):
        with self.assertRaises(ValueError) as caught:
            prompts.decide(bundle_with(question, slots=False))
        return str(caught.exception)

    # Scenario: A question that is not JSON is refused.
    def test_a_question_that_is_not_json_is_refused(self):
        self.assertIn("not a JSON object", self.refused("Where does the kernel keep the state of a run?"))

    # Requirement: one JSON object. A JSON value that is no object is refused the same way.
    def test_a_question_that_is_a_json_list_is_refused(self):
        self.assertIn("not a JSON object", self.refused(json.dumps([QUESTION, OPTIONS])))

    # Scenario: A question with one option is refused.
    def test_a_question_with_one_option_is_refused(self):
        message = self.refused({"question": QUESTION, "options": {"a": OPTIONS["a"]}})
        self.assertIn("two to four options", message)

    # Requirement: two to four options; five is one too many.
    def test_a_question_with_five_options_is_refused(self):
        five = {**OPTIONS, "d": "In the Dagger cache.", "e": "Nowhere."}
        self.assertIn("two to four options", self.refused({"question": QUESTION, "options": five}))

    # Scenario: A letter that is left out is refused.
    def test_a_letter_that_is_left_out_is_refused(self):
        message = self.refused({"question": QUESTION, "options": {"a": OPTIONS["a"], "c": OPTIONS["c"]}})
        self.assertTrue(names_letter(message, "b"), f"the error does not name the letter b: {message}")

    # Scenario: An option that is not a text is refused.
    def test_an_option_that_is_not_a_text_is_refused(self):
        message = self.refused({"question": QUESTION, "options": {"a": OPTIONS["a"], "b": 2, "c": OPTIONS["c"]}})
        self.assertIn("option", message)
        self.assertTrue(names_letter(message, "b"), f"the error does not name the option b: {message}")

    # Requirement: question is a text that is not empty.
    def test_a_question_with_an_empty_question_text_is_refused(self):
        message = self.refused({"question": "  ", "options": OPTIONS})
        self.assertIn("question", message)


class TheRoleReadsTheTextsOfTheLessons(DecideCase):
    # Scenario: The prompt holds the lesson texts in order.
    # Done when: the prompt builder returns a prompt with each lesson text for a bundle.
    def test_the_prompt_holds_both_texts_the_first_before_the_second(self):
        prompt = prompts.decide(bundle_with())
        self.assertIn(FIRST, prompt)
        self.assertIn(SECOND, prompt)
        self.assertLess(prompt.index(FIRST), prompt.index(SECOND))

    def test_the_prompt_names_the_texts_as_lessons_from_feedback_on_earlier_runs(self):
        prompt = prompts.decide(bundle_with()).lower()
        self.assertIn("lesson", prompt)
        self.assertIn("feedback", prompt)
        self.assertIn("earlier run", prompt)

    # Scenario: The prompt holds no other field of a lesson.
    def test_the_prompt_holds_no_other_field_of_a_lesson(self):
        prompt = prompts.decide(bundle_with())
        self.assertIn(FIRST, prompt)
        for value in OTHER_FIELDS:
            with self.subTest(field=value):
                self.assertNotIn(value, prompt)

    # Scenario: A run with no slot has no lessons.
    def test_a_run_with_no_slot_names_no_lessons(self):
        prompt = prompts.decide(bundle_with(slots=False))
        self.assertIn(QUESTION, prompt)
        self.assertNotIn("lesson", prompt.lower())

    def test_a_run_with_no_slot_has_the_prompt_of_an_empty_list_of_lessons(self):
        self.assertEqual(prompts.decide(with_lessons([])), prompts.decide(bundle_with(slots=False)))

    # Requirement: a lesson with no text is left out.
    def test_a_lesson_with_no_text_is_left_out(self):
        other = {"why": "The plan had one angle too many.", "scope": "coverage", "records": ["f-9"]}
        mixed = prompts.decide(with_lessons([{"text": FIRST}, other]))
        alone = prompts.decide(with_lessons([{"text": FIRST}]))
        self.assertIn(FIRST, mixed)
        self.assertNotIn("The plan had one angle too many.", mixed)
        self.assertEqual(mixed, alone)

    # Requirement: with no lesson that has a text, the prompt is the same as for a run with no slot.
    def test_lessons_with_no_text_give_the_prompt_of_a_run_with_no_slot(self):
        no_text = prompts.decide(with_lessons([{"why": "The plan had one angle too many.", "records": ["f-9"]}]))
        self.assertEqual(no_text, prompts.decide(bundle_with(slots=False)))


class TheRoleRefusesLessonsThatItCannotRead(DecideCase):
    def refused(self, content):
        with self.assertRaises(ValueError) as caught:
            prompts.decide(bundle_with(content=content))
        return str(caught.exception)

    # Scenario: Content that is not JSON is refused.
    # Done when: it fails with a named error on each slot content that it cannot read.
    def test_content_that_is_not_json_is_refused(self):
        self.assertIn("recall", self.refused("Name the source of each claim."))

    # Requirement: the content is a JSON object.
    def test_content_that_is_not_a_json_object_is_refused(self):
        self.assertIn("recall", self.refused(json.dumps([{"text": FIRST}])))

    # Requirement: the content holds a list lessons.
    def test_content_with_no_list_of_lessons_is_refused(self):
        self.assertIn("recall", self.refused(json.dumps({"items": [{"text": FIRST}]})))

    # Requirement: the list holds objects.
    def test_a_lesson_that_is_not_an_object_is_refused(self):
        self.assertIn("recall", self.refused(json.dumps({"lessons": [FIRST]})))

    # Requirement: a text that is not a string is refused with an error that names the slot recall.
    def test_a_text_that_is_not_a_string_is_refused(self):
        self.assertIn("recall", self.refused(json.dumps({"lessons": [{"text": 3}]})))


if __name__ == "__main__":
    unittest.main()
