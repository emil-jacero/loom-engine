"""Run with: python3 -m unittest discover -s modules/tender/tests

The step sort ends as invalid, with no model call, on a question or a slot
content that it cannot read (spec tender-workflow of the change
recall-policy-test). The chat is a stand-in that keeps each model call and
fails the test on one.
"""

import copy
import json
import re
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src" / "tender"))
sys.path.insert(0, str(Path(__file__).parents[2] / "role" / "src"))  # the shared package loom_role

import step  # noqa: E402

SAMPLE = json.loads((Path(__file__).parents[3] / "cmd" / "loom" / "testdata" / "sample-bundle.json").read_text())

ID = "449445-2026"
TITLE = "Cleaning of the council offices in Galway"
TEXT = "Galway County Council seeks a supplier for the cleaning of six office buildings for three years."
NOTICE = {"id": ID, "title": TITLE, "text": TEXT, "fields": {"country": "IRL", "value-eur": 75000}}


def bundle_with(notice=None, content=None):
    """Return the sample bundle with a notice object as its question.

    notice is the object or the raw text of the question (default: NOTICE).
    With content, the bundle holds the slot recall with that content, and
    otherwise no slot.
    """
    bundle = copy.deepcopy(SAMPLE)
    if notice is None:
        notice = NOTICE
    bundle["input"] = {"question": notice if isinstance(notice, str) else json.dumps(notice)}
    if content is None:
        del bundle["slots"]
    else:
        bundle["slots"]["recall"]["content"] = content
    return bundle


class NoModel:
    """A stand-in for the function that makes the chat. Its chat keeps each model call and fails it."""

    def __init__(self):
        self.calls = []

    def __call__(self, model, system, **settings):
        return self

    async def call(self, prompt):
        self.calls.append(prompt)
        raise AssertionError("the step asked the model")

    async def send(self, prompt):
        self.calls.append(prompt)
        raise AssertionError("the step asked the model")

    async def conversation(self, name=""):
        return {"model": "", "system": "", "tools": [], "messages": [], "usage": {}}


async def run(bundle):
    """Run the step sort on the bundle. Return the envelope and the chat stand-in."""
    chats = NoModel()
    envelope = json.loads(await step.sort(bundle, chats, None))
    return envelope, chats


def names_word(message, word):
    """Tell whether the message names the word as a word of its own."""
    return re.search(rf"(?<![\w-]){re.escape(word)}(?![\w-])", message) is not None


class TheAgentRefusesAQuestionThatItCannotRead(unittest.IsolatedAsyncioTestCase):
    async def assertInvalid(self, bundle):
        """Assert that the step ends as invalid with no model call. Return its error."""
        envelope, chats = await run(bundle)
        self.assertEqual(chats.calls, [], "the step asked the model")
        self.assertEqual(envelope["outcome"], "invalid")
        return envelope["error"]

    # Scenario: A question that is not JSON is refused.
    async def test_a_question_that_is_a_plain_sentence_ends_the_step_as_invalid(self):
        error = await self.assertInvalid(bundle_with("Which bin does the notice for the cleaning of the offices in Galway go to?"))
        self.assertIn("not a JSON object", error)

    # Scenario: A notice with no text is refused.
    async def test_a_notice_with_an_empty_text_ends_the_step_as_invalid(self):
        error = await self.assertInvalid(bundle_with({**NOTICE, "text": ""}))
        self.assertTrue(names_word(error, "text"), f"the error does not name the field text: {error}")

    # Scenario: A field that holds a list is refused.
    async def test_a_field_that_holds_a_list_ends_the_step_as_invalid(self):
        error = await self.assertInvalid(bundle_with({**NOTICE, "fields": {"country": ["IRL", "NOR"], "value-eur": 75000}}))
        self.assertTrue(names_word(error, "country"), f"the error does not name the field country: {error}")


class TheAgentReadsTheTextsOfTheLessons(unittest.IsolatedAsyncioTestCase):
    # Scenario: Lessons that are not JSON end the step as invalid.
    async def test_lessons_that_are_not_json_end_the_step_as_invalid_with_no_model_call(self):
        envelope, chats = await run(bundle_with(content="A notice for works from Norway goes to maple."))
        self.assertEqual(chats.calls, [], "the step asked the model")
        self.assertEqual(envelope["outcome"], "invalid")


if __name__ == "__main__":
    unittest.main()
