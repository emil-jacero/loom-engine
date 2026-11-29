"""Run with: python3 -m unittest discover -s modules/choice/tests

The step decide asks the model for a choice and a reason, checks the reply,
sends a failed reply back once, and returns the envelope with answer.json
(spec choice-workflow of the change add-choice-workflow). The chat is a
stand-in that gives canned replies, as in modules/research/tests/test_role.py.
"""

import copy
import json
import re
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src" / "choice"))

import step  # noqa: E402

SAMPLE = json.loads((Path(__file__).parents[3] / "cmd" / "loom" / "testdata" / "sample-bundle.json").read_text())

QUESTION = "Where does the kernel keep the state of a run?"
THREE = {
    "a": "In one SQLite file under the home folder.",
    "b": "In a JSON file next to each artifact.",
    "c": "In the memory of the serve process only.",
}
TWO = {"a": THREE["a"], "b": THREE["b"]}
REASON = "Each artifact is stored once, so its state sits next to it."

# Design A4 of the change.
MODEL = "claude-sonnet-5-5"
EFFORT = "high"


def bundle_with(options):
    """Return the sample bundle with a question object of these options as its question, and no slot."""
    bundle = copy.deepcopy(SAMPLE)
    bundle["input"] = {"question": json.dumps({"question": QUESTION, "options": options})}
    del bundle["slots"]
    return bundle


def reply(choice, reason=REASON):
    return json.dumps({"choice": choice, "reason": reason})


class FakeChat:
    """Gives its replies in order, and None once they are used up.

    It keeps the model and the settings it was made with, and records each
    prompt and each reply as the messages of its conversation.
    """

    def __init__(self, replies, model, system, settings):
        self.replies, self.model, self.system, self.settings = list(replies), model, system, settings
        self.prompts, self.messages = [], []
        self.stopped = "the cap on model calls was reached"

    async def send(self, prompt):
        self.prompts.append(prompt)
        self.messages.append({"role": "user", "content": [{"kind": "text", "text": prompt}]})
        if not self.replies:
            return None
        text = self.replies.pop(0)
        self.messages.append({"role": "assistant", "content": [{"kind": "text", "text": text}]})
        return text

    async def conversation(self, name=""):
        record = {"model": self.model, "system": self.system, "tools": [], "messages": list(self.messages), "usage": {}}
        return {"name": name, **record} if name else record


class Chats:
    """The function that makes the chat: it hands out one FakeChat with the canned replies, and keeps it."""

    def __init__(self, *replies):
        self.replies, self.made = replies, []

    def __call__(self, model, system, **settings):
        chat = FakeChat(self.replies, model, system, settings)
        self.made.append(chat)
        return chat

    @property
    def chat(self):
        assert len(self.made) == 1, f"the step made {len(self.made)} chats, not one"
        return self.made[0]


async def run(options, *replies):
    chats = Chats(*replies)
    envelope = json.loads(await step.decide(bundle_with(options), chats))
    return envelope, chats


def names_letter(message, letter):
    """Tell whether the message names the letter as a word of its own."""
    return re.search(rf"(?<![\w-]){letter}(?![\w-])", message) is not None


def answer_json(envelope):
    found = [a for a in envelope["artifacts"] if a["name"] == "answer.json"]
    assert len(found) == 1, f"the envelope holds {len(found)} artifacts answer.json"
    return found[0]


class TheReplyIsCheckedBeforeItCounts(unittest.IsolatedAsyncioTestCase):
    # Scenario: A reply with an offered letter passes.
    # Done when: the role ends as done with an offered letter.
    async def test_a_reply_with_an_offered_letter_ends_the_step_as_done(self):
        envelope, chats = await run(THREE, reply("b"))
        self.assertEqual(envelope["outcome"], "done")
        self.assertEqual(envelope["error"], "")
        self.assertEqual(len(chats.chat.prompts), 1)

    async def test_the_output_holds_the_choice_and_the_reason(self):
        envelope, _ = await run(THREE, reply("b"))
        self.assertEqual(envelope["output"]["choice"], "b")
        self.assertEqual(envelope["output"]["reason"], REASON)

    # Scenario: A letter that was not offered goes back once.
    # Done when: the role asks the model twice after a letter that was not offered.
    async def test_a_letter_that_was_not_offered_goes_back_once(self):
        envelope, chats = await run(TWO, reply("e"), reply("b"))
        self.assertEqual(len(chats.chat.prompts), 2)
        self.assertEqual(envelope["outcome"], "done")
        self.assertEqual(envelope["output"]["choice"], "b")

    async def test_the_second_request_names_the_offered_letters(self):
        _, chats = await run(TWO, reply("e"), reply("b"))
        second = chats.chat.prompts[1]
        # The letter a is also an English word, so only b shows that the
        # offered letters are named; c and d are not offered.
        self.assertTrue(names_letter(second, "b"), f"the second request names no letter b:\n{second}")
        for letter in ("c", "d"):
            with self.subTest(letter=letter):
                self.assertFalse(names_letter(second, letter), f"the second request names the letter {letter}, which is not offered:\n{second}")

    # A letter of the four that the question does not offer fails too.
    async def test_a_letter_outside_the_options_of_the_question_goes_back(self):
        envelope, chats = await run(TWO, reply("c"), reply("a"))
        self.assertEqual(len(chats.chat.prompts), 2)
        self.assertEqual((envelope["outcome"], envelope["output"]["choice"]), ("done", "a"))

    # Scenario: A reply with no reason is refused.
    async def test_a_reply_with_an_empty_reason_goes_back_with_the_reason_named(self):
        envelope, chats = await run(THREE, reply("a", ""), reply("a"))
        self.assertEqual(len(chats.chat.prompts), 2)
        self.assertIn("reason", chats.chat.prompts[1])
        self.assertEqual((envelope["outcome"], envelope["output"]["reason"]), ("done", REASON))

    async def test_a_reason_of_only_spaces_is_refused(self):
        envelope, _ = await run(THREE, reply("a", "   "), reply("a", "  "))
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertIn("reason", envelope["error"])

    # Scenario: Two failed replies end the step as invalid.
    # Done when: the role ends as invalid after two failed replies.
    async def test_two_failed_replies_end_the_step_as_invalid(self):
        envelope, chats = await run(TWO, reply("e"), reply("a", ""), reply("a"))
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertEqual(len(chats.chat.prompts), 2)  # the third reply is never asked for

    async def test_the_error_of_an_invalid_step_says_what_failed(self):
        envelope, _ = await run(THREE, reply("a", ""), reply("b", ""))
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertIn("reason", envelope["error"])

    async def test_an_invalid_step_returns_no_artifact(self):
        envelope, _ = await run(THREE, "no JSON here", reply("e"))
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertEqual(envelope["artifacts"], [])


class ARunStoresItsAnswerAsOneItem(unittest.IsolatedAsyncioTestCase):
    # Scenario: The answer is one item with the letter and the reason.
    # Done when: the envelope holds answer.json with one item.
    async def test_answer_json_holds_one_item_with_the_letter_and_the_reason(self):
        envelope, _ = await run(THREE, reply("b"))
        content = json.loads(answer_json(envelope)["content"])
        self.assertEqual(content, {"answers": [{"id": "choice", "choice": "b", "reason": REASON}]})

    async def test_answer_json_is_the_only_artifact(self):
        envelope, _ = await run(THREE, reply("b"))
        self.assertEqual([a["name"] for a in envelope["artifacts"]], ["answer.json"])

    # Scenario: The artifact has a why.
    # Done when: the envelope holds answer.json with a why.
    async def test_answer_json_has_a_why(self):
        envelope, _ = await run(THREE, reply("b"))
        why = answer_json(envelope).get("why")
        self.assertIsInstance(why, str)
        self.assertTrue(why.strip(), "the why of answer.json is empty")

    # Scenario: The envelope holds the conversation.
    # Done when: the envelope holds the conversation.
    async def test_the_envelope_holds_one_conversation_with_the_model_and_its_messages(self):
        envelope, chats = await run(THREE, reply("b"))
        self.assertEqual(len(envelope["conversations"]), 1)
        conversation = envelope["conversations"][0]
        self.assertEqual(conversation["model"], MODEL)
        self.assertEqual(conversation["messages"], chats.chat.messages)
        self.assertEqual([m["role"] for m in conversation["messages"]], ["user", "assistant"])

    # Design A4: the role asks Sonnet 5.5 at the effort high.
    async def test_the_chat_is_made_for_the_model_at_the_effort_high(self):
        _, chats = await run(THREE, reply("b"))
        self.assertEqual((chats.chat.model, chats.chat.settings.get("effort")), (MODEL, EFFORT))


if __name__ == "__main__":
    unittest.main()
