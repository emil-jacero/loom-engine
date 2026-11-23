"""Run with: python3 -m unittest discover -s modules/research/tests"""

import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src" / "research"))

import role  # noqa: E402


class FakeChat:
    """Gives its replies in order, and None once they are used up."""

    def __init__(self, *replies):
        self.replies, self.prompts, self.stopped = list(replies), [], "the cap on model calls was reached"

    async def send(self, prompt):
        self.prompts.append(prompt)
        return self.replies.pop(0) if self.replies else None


def must_have_x(value):
    return [] if "x" in value else ['"x" is missing']


READ = role.json_reader(must_have_x)


class Checked(unittest.IsolatedAsyncioTestCase):
    async def test_a_reply_that_passes_ends_the_step_as_done(self):
        chat = FakeChat('{"x": 1}')
        self.assertEqual(await role.checked(chat, "plan it", READ), ("done", {"x": 1}, ""))
        self.assertEqual(chat.prompts, ["plan it"])

    async def test_a_failed_check_goes_back_to_the_model_once(self):
        chat = FakeChat('{"y": 1}', '{"x": 2}')
        self.assertEqual(await role.checked(chat, "plan it", READ), ("done", {"x": 2}, ""))
        self.assertEqual(len(chat.prompts), 2)
        self.assertIn('- "x" is missing', chat.prompts[1])

    async def test_a_second_failed_check_ends_the_step_as_invalid(self):
        chat = FakeChat('{"y": 1}', "no JSON here", '{"x": 3}')
        outcome, value, error = await role.checked(chat, "plan it", READ)
        self.assertEqual((outcome, value), ("invalid", None))
        self.assertIn("the reply is not JSON", error)
        self.assertEqual(len(chat.prompts), 2)  # the third reply is never asked for

    async def test_a_budget_that_runs_out_ends_the_step_as_limit(self):
        outcome, value, _ = await role.checked(FakeChat(), "plan it", READ)
        self.assertEqual((outcome, value), ("limit", None))
        outcome, _, _ = await role.checked(FakeChat('{"y": 1}'), "plan it", READ)
        self.assertEqual(outcome, "limit")


class CheckedWithItsOwnReaders(unittest.IsolatedAsyncioTestCase):
    async def test_a_read_may_be_a_coroutine(self):
        async def read(reply):
            return reply.upper(), []

        self.assertEqual(await role.checked(FakeChat("ok"), "go", read), ("done", "OK", ""))

    async def test_the_second_reply_is_read_by_final(self):
        def keep_what_passed(reply):
            return {"kept": reply}, []

        chat = FakeChat('{"y": 1}', '{"y": 2}')
        self.assertEqual(await role.checked(chat, "go", READ, keep_what_passed), ("done", {"kept": '{"y": 2}'}, ""))
        # A first reply that passes is never read by final.
        self.assertEqual(await role.checked(FakeChat('{"x": 1}'), "go", READ, keep_what_passed), ("done", {"x": 1}, ""))


class ParseJSON(unittest.TestCase):
    def test_text_around_the_object_is_dropped(self):
        self.assertEqual(role.parse_json('Here it is:\n```json\n{"x": {"y": 1}}\n```\n'), {"x": {"y": 1}})

    def test_a_reply_without_an_object_is_an_error(self):
        for reply in ("", "no braces", "} {", '{"x": '):
            with self.assertRaises(ValueError):
                role.parse_json(reply)


class Envelope(unittest.TestCase):
    def test_it_has_every_field_of_the_contract(self):
        got = json.loads(role.envelope("invalid", error="why"))
        self.assertEqual(
            got,
            {"outcome": "invalid", "output": None, "artifacts": [], "conversations": [], "tool_calls": {}, "error": "why"},
        )


if __name__ == "__main__":
    unittest.main()
