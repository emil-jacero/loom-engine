"""Run with: python3 -m unittest discover -s modules/role/tests

The check of a reply and the envelope of a step (spec role-package of the
change add-recall). The chat is a stand-in for the model. Moved here from
modules/research/tests/test_role.py (design A2 of the change).
"""

import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src"))

from loom_role import role  # noqa: E402


class FakeChat:
    """Gives its replies in order, and None once they are used up."""

    def __init__(self, *replies):
        self.replies, self.prompts, self.stopped = list(replies), [], "the cap on model calls was reached"

    async def send(self, prompt):
        self.prompts.append(prompt)
        return self.replies.pop(0) if self.replies else None


def must_have_x(value):
    return [] if "x" in value else ['"x" is missing']


def must_have_x_and_z(value):
    return [f'"{key}" is missing' for key in ("x", "z") if key not in value]


def read():
    return role.json_reader(must_have_x)


class Today(unittest.TestCase):
    def test_the_day_is_the_input_of_the_run(self):
        self.assertEqual(role.today({"input": {"question": "why?", "today": "2001-02-03"}}), "2001-02-03")

    def test_a_run_from_before_the_input_gets_the_day_of_the_launch(self):
        for bundle in ({"input": {"question": "why?"}}, {}):
            self.assertRegex(role.today(bundle), r"^20\d\d-\d\d-\d\d$")


class Checked(unittest.IsolatedAsyncioTestCase):
    # Scenario: A reply that passes gives done.
    async def test_a_reply_that_passes_ends_the_step_as_done(self):
        chat = FakeChat('{"x": 1}')
        self.assertEqual(await role.checked(chat, "plan it", read()), ("done", {"x": 1}, ""))
        self.assertEqual(chat.prompts, ["plan it"])

    # Scenario: A failed check goes back to the model once.
    async def test_a_failed_check_goes_back_to_the_model_once(self):
        chat = FakeChat('{"y": 1}', '{"x": 2}')
        self.assertEqual(await role.checked(chat, "plan it", read()), ("done", {"x": 2}, ""))
        self.assertEqual(len(chat.prompts), 2)
        self.assertIn('- "x" is missing', chat.prompts[1])

    # Scenario: A failed check goes back to the model once ("the second request holds each error").
    async def test_the_second_request_holds_each_error_of_the_first_reply(self):
        chat = FakeChat('{"y": 1}', '{"x": 2, "z": 3}')
        reader = role.json_reader(must_have_x_and_z)
        self.assertEqual(await role.checked(chat, "plan it", reader), ("done", {"x": 2, "z": 3}, ""))
        self.assertIn('"x" is missing', chat.prompts[1])
        self.assertIn('"z" is missing', chat.prompts[1])

    # Scenario: A second failed check gives invalid.
    async def test_a_second_failed_check_ends_the_step_as_invalid(self):
        chat = FakeChat('{"y": 1}', "no JSON here", '{"x": 3}')
        outcome, value, error = await role.checked(chat, "plan it", read())
        self.assertEqual((outcome, value), ("invalid", None))
        self.assertIn("the reply is not JSON", error)
        self.assertEqual(len(chat.prompts), 2)  # the third reply is never asked for

    # Scenario: A budget that runs out gives limit.
    async def test_a_budget_that_runs_out_ends_the_step_as_limit(self):
        outcome, value, _ = await role.checked(FakeChat(), "plan it", read())
        self.assertEqual((outcome, value), ("limit", None))
        outcome, _, _ = await role.checked(FakeChat('{"y": 1}'), "plan it", read())
        self.assertEqual(outcome, "limit")

    # Scenario: A budget that runs out gives limit ("the error says why the conversation stopped").
    async def test_the_error_of_limit_says_why_the_conversation_stopped(self):
        chat = FakeChat()
        _, _, error = await role.checked(chat, "plan it", read())
        self.assertIn("the cap on model calls was reached", error)


class CheckedWithItsOwnReaders(unittest.IsolatedAsyncioTestCase):
    async def test_a_read_may_be_a_coroutine(self):
        async def upper(reply):
            return reply.upper(), []

        self.assertEqual(await role.checked(FakeChat("ok"), "go", upper), ("done", "OK", ""))

    # Scenario: The second reply is read by a reader of its own.
    async def test_the_second_reply_is_read_by_final(self):
        def keep_what_passed(reply):
            return {"kept": reply}, []

        chat = FakeChat('{"y": 1}', '{"y": 2}')
        self.assertEqual(await role.checked(chat, "go", read(), keep_what_passed), ("done", {"kept": '{"y": 2}'}, ""))
        # A first reply that passes is never read by final.
        self.assertEqual(await role.checked(FakeChat('{"x": 1}'), "go", read(), keep_what_passed), ("done", {"x": 1}, ""))


class ParseJSON(unittest.TestCase):
    # Scenario: Text around the object is dropped.
    def test_text_around_the_object_is_dropped(self):
        self.assertEqual(role.parse_json('Here it is:\n```json\n{"x": {"y": 1}}\n```\n'), {"x": {"y": 1}})

    def test_a_reply_without_an_object_is_an_error(self):
        for reply in ("", "no braces", "} {", '{"x": '):
            with self.subTest(reply=reply):
                with self.assertRaises(ValueError):
                    role.parse_json(reply)

    # Scenario: A reply with no object fails the check.
    def test_a_reply_with_no_object_fails_the_check_as_not_json(self):
        value, errors = read()("I could not find an answer.")
        self.assertIsNone(value)
        self.assertEqual(len(errors), 1)
        self.assertIn("the reply is not JSON", errors[0])


class Envelope(unittest.TestCase):
    # Scenario: An envelope with only an outcome holds every field.
    def test_it_has_every_field_of_the_contract(self):
        got = json.loads(role.envelope("invalid", error="why"))
        self.assertEqual(
            got,
            {"outcome": "invalid", "output": None, "artifacts": [], "conversations": [], "tool_calls": {}, "error": "why"},
        )


if __name__ == "__main__":
    unittest.main()
