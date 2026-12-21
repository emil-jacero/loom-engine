"""Run with: python3 -m unittest discover -s workflows/cve/modules/rate/tests

The step rate offers the model the tool answer, takes the arguments of the
model's call of that tool as the answer, checks the answer, sends a failed
reply back once, and returns the envelope with rating.json (spec
cve-workflow of the change cve-recall-test, design A2 and A4). The chat is a
stand-in whose model gives canned tool calls, as in the tests of the choice
module.

The suite reads the step module rate of the workflow folder workflows/cve
(change migrate-workflows-to-manifests). It finds the Python package of the
module as the one folder under src that holds step.py, and it reads the shared
package loom_role from modules/role.
"""

import ast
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
    import step  # noqa: E402
else:
    step = None

SAMPLE = json.loads((REPO / "cmd" / "loom" / "testdata" / "sample-bundle.json").read_text())


class RateCase(unittest.IsolatedAsyncioTestCase):
    """A test of the step module rate: it fails at once when the module is missing."""

    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)


ID = "CVE-2026-1234"
TITLE = "libexample: heap overflow in the parser of chunked replies"
TEXT = "A flaw was found in libexample. A server that sends a crafted chunked reply can overflow a heap buffer in the client."
CVE = {"id": ID, "title": TITLE, "text": TEXT}
REASON = "A remote server can crash the client, but code execution needs a rare build of the library."

# The four severities on the scale of Red Hat (spec cve-workflow).
SEVERITIES = ["low", "moderate", "important", "critical"]

# Design A3 of the change: the model and the effort of the pilot.
MODEL = "claude-sonnet-5-5"
EFFORT = "high"


def bundle_with(question=None):
    """Return the sample bundle with a CVE object as its question, and no memory.

    question is the object or the raw text of the question (default: CVE).
    """
    bundle = copy.deepcopy(SAMPLE)
    if question is None:
        question = CVE
    bundle["input"] = {"question": question if isinstance(question, str) else json.dumps(question)}
    del bundle["memory"]
    return bundle


class Module:
    """A stand-in for the module's client for itself: the object whose functions the model may call.

    Its functions are the two of the spec: run, which the kernel calls, and the tool answer.
    """

    functions = ("run", "answer")


MODULE = Module()

# What the model says in a reply with no tool call.
PLAIN_TEXT = "The severity is moderate, because the attacker needs a server of their own."

# A reply of the model with no tool call.
NO_CALL = []


def answer(severity, reason=REASON):
    """A reply of the model with one call of the tool answer."""
    return [("answer", {"severity": severity, "reason": reason})]


class FakeChat:
    """A stand-in for chat.Chat, with a model that gives canned replies.

    A reply is the tool calls of one model call, as pairs (name, arguments).
    An empty list is a reply of text with no tool call. Once the replies are
    used up, the budget ran out: the chat gives None, and stopped says why.

    asked holds the text that went to the model with each model call, so its
    length is the number of model calls. offered holds the functions of the
    tool object that the model may call. messages holds the conversation as
    Dagger keeps it: Dagger runs a tool itself, so a tool result follows each
    tool call.
    """

    def __init__(self, replies, model, system, *, effort, max_steps, max_tokens, tools=None, hide=(), tool_names=(), wrap_up="", reserve=0):
        self.replies, self.model, self.system, self.effort = [list(r) for r in replies], model, system, effort
        self.offered = [name for name in getattr(tools, "functions", ()) if name not in hide]
        self.tool_names = list(tool_names)
        self.asked, self.messages = [], []
        self.stopped = ""

    def _ask(self, text):
        """Make one model call with text. Return the tool calls of its reply, or None when the budget ran out."""
        self.asked.append(text)
        if not self.replies:
            self.stopped = "the cap on model calls was reached"
            return None
        calls = self.replies.pop(0)
        if not calls:
            self.messages.append({"role": "assistant", "content": [{"kind": "text", "text": PLAIN_TEXT}]})
            return []
        first = sum(len(m["content"]) for m in self.messages)
        ids = [f"toolu_{first + n}" for n in range(len(calls))]
        self.messages.append({
            "role": "assistant",
            "content": [{"kind": "tool_call", "tool": name, "arguments": dict(arguments), "call_id": i} for i, (name, arguments) in zip(ids, calls)],
        })
        self.messages.append({"role": "user", "content": [{"kind": "tool_result", "call_id": i, "errored": False, "text": ""} for i in ids]})
        return [(name, dict(arguments)) for name, arguments in calls]

    def _prompt(self, prompt):
        self.messages.append({"role": "user", "content": [{"kind": "text", "text": prompt}]})

    async def call(self, prompt):
        """As chat.Chat.call: one model call, and the tool calls of its reply."""
        self._prompt(prompt)
        return self._ask(prompt)

    async def send(self, prompt):
        """As chat.Chat.send: the model is called until a reply holds no tool call, and the text of that reply comes back.

        An answer through the tool costs a second model call here, which only hands the tool result back.
        """
        self._prompt(prompt)
        calls = self._ask(prompt)
        while calls:
            calls = self._ask("")  # only the tool results go to the model
        return None if calls is None else PLAIN_TEXT

    async def conversation(self, name=""):
        record = {"model": self.model, "system": self.system, "tools": list(self.tool_names), "messages": list(self.messages), "usage": {}}
        return {"name": name, **record} if name else record


class Chats:
    """The function that makes the chat: it hands out one FakeChat with the canned replies, and keeps it."""

    def __init__(self, *replies):
        self.replies, self.made = replies, []

    def __call__(self, model, system, **settings):
        chat = FakeChat(self.replies, model, system, **settings)
        self.made.append(chat)
        return chat

    @property
    def chat(self):
        assert len(self.made) == 1, f"the step made {len(self.made)} chats, not one"
        return self.made[0]

    @property
    def model_calls(self):
        """The number of model calls over every chat that the step made."""
        return sum(len(c.asked) for c in self.made)


async def run(*replies, question=None):
    """Run the step rate on the CVE of the run, with a model that gives these replies."""
    chats = Chats(*replies)
    envelope = json.loads(await step.rate(bundle_with(question), chats, MODULE))
    return envelope, chats


def output(envelope):
    """Return the output of the envelope, or an empty object for a step that gave none."""
    return envelope["output"] or {}


def names_word(message, word):
    """Tell whether the message names the word as a word of its own."""
    return re.search(rf"(?<![\w-]){re.escape(word)}(?![\w-])", message) is not None


def rating_json(envelope):
    found = [a for a in envelope["artifacts"] if a["name"] == "rating.json"]
    assert len(found) == 1, f"the envelope holds {len(found)} artifacts rating.json"
    return found[0]



def decorator_name(decorator):
    """Return the name of a decorator, with or without its arguments: function for @function and @function(cache="never")."""
    node = decorator.func if isinstance(decorator, ast.Call) else decorator
    return node.attr if isinstance(node, ast.Attribute) else getattr(node, "id", None)


def module_functions():
    """Return the functions of the Dagger object of the step module rate, by name.

    They are the methods that carry the mark function, in the one class of
    __init__.py that carries the mark object_type. The file is read, not
    imported, so the test runs without Dagger.
    """
    tree = ast.parse((PACKAGE / "__init__.py").read_text())
    objects = [n for n in tree.body if isinstance(n, ast.ClassDef) and any(decorator_name(d) == "object_type" for d in n.decorator_list)]
    assert len(objects) == 1, f"__init__.py of the step module rate holds {len(objects)} classes marked object_type, not one"
    return {
        n.name: n
        for n in objects[0].body
        if isinstance(n, (ast.FunctionDef, ast.AsyncFunctionDef)) and any(decorator_name(d) == "function" for d in n.decorator_list)
    }


def parameters(function):
    """Return the parameters of a method after self, as (name, annotation, has a default)."""
    args = function.args.args[1:]
    defaults = [None] * (len(args) - len(function.args.defaults)) + list(function.args.defaults)
    return [(a.arg, ast.unparse(a.annotation) if a.annotation else None, d is not None) for a, d in zip(args, defaults)]


class StepCase(RateCase):
    def second_request(self, chats):
        """Return the text of the second model call, of a step that asked the model twice."""
        asked = chats.chat.asked
        self.assertEqual(len(asked), 2, f"the model was asked {len(asked)} times, not twice")
        return asked[1]


class TheRoleRefusesAQuestionThatItCannotRead(StepCase):
    # Scenario: A question that the role cannot read costs no model call.
    async def test_a_question_that_is_a_plain_sentence_ends_the_step_as_invalid_with_no_model_call(self):
        envelope, chats = await run(answer("moderate"), question="What is the severity of the heap overflow in libexample?")
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertEqual(chats.model_calls, 0, "the step asked the model")

    async def test_the_error_says_that_the_question_is_not_a_json_object(self):
        envelope, _ = await run(answer("moderate"), question="What is the severity of the heap overflow in libexample?")
        self.assertIn("not a JSON object", envelope["error"])


class TheModelAnswersThroughATool(StepCase):
    # Requirement: The role SHALL expose run(bundle) and offer the model one
    # tool, answer(severity, reason), both required texts.
    def test_the_module_exposes_run_and_answer_and_no_other_function(self):
        self.assertEqual(sorted(module_functions()), ["answer", "run"])

    def test_run_takes_the_bundle(self):
        run_function = module_functions().get("run")
        self.assertIsNotNone(run_function, "the step module rate has no function run")
        self.assertEqual([name for name, _, _ in parameters(run_function)], ["bundle"])

    def test_answer_takes_severity_and_reason_as_required_texts(self):
        answer_function = module_functions().get("answer")
        self.assertIsNotNone(answer_function, "the step module rate has no function answer")
        self.assertEqual(parameters(answer_function), [("severity", "str", False), ("reason", "str", False)])

    # The role SHALL hide run so the model sees no other function of the module.
    def test_the_functions_that_the_role_hides_leave_only_answer(self):
        hidden = tuple(step.NOT_TOOLS)
        self.assertEqual([name for name in sorted(module_functions()) if name not in hidden], ["answer"])

    # Scenario: The role offers the tool answer.
    async def test_the_conversation_offers_the_module_without_run(self):
        _, chats = await run(answer("moderate"))
        self.assertEqual(chats.chat.offered, ["answer"])

    async def test_the_record_of_the_conversation_names_the_tool_answer(self):
        envelope, _ = await run(answer("moderate"))
        self.assertEqual([c["tools"] for c in envelope["conversations"]], [["answer"]])

    # Scenario: One model call is enough.
    # Done when: the step ends as done after one model call with one of the four severities.
    async def test_one_model_call_is_enough(self):
        envelope, chats = await run(answer("moderate"))
        self.assertEqual((len(chats.chat.asked), envelope["outcome"]), (1, "done"))

    async def test_each_of_the_four_severities_ends_the_step_as_done_after_one_model_call(self):
        for severity in SEVERITIES:
            with self.subTest(severity=severity):
                envelope, chats = await run(answer(severity))
                self.assertEqual((len(chats.chat.asked), envelope["outcome"], output(envelope).get("severity")), (1, "done", severity))

    # Design A3: the role asks Sonnet 5.5 at the effort high.
    async def test_the_chat_is_made_for_the_model_at_the_effort_high(self):
        _, chats = await run(answer("moderate"))
        self.assertEqual((chats.chat.model, chats.chat.effort), (MODEL, EFFORT))


class TheAnswerIsCheckedBeforeItCounts(StepCase):
    # Scenario: An answer with one of the four severities passes.
    async def test_an_answer_with_the_severity_important_ends_the_step_as_done(self):
        envelope, _ = await run(answer("important"))
        self.assertEqual((envelope["outcome"], envelope["error"]), ("done", ""))

    async def test_the_output_holds_the_severity_and_the_reason(self):
        envelope, _ = await run(answer("important"))
        self.assertEqual((output(envelope).get("severity"), output(envelope).get("reason")), ("important", REASON))

    # Scenario: A severity in another letter case passes in lowercase.
    async def test_a_severity_in_another_letter_case_passes_in_lowercase(self):
        envelope, chats = await run(answer("Moderate"))
        self.assertEqual((envelope["outcome"], output(envelope).get("severity")), ("done", "moderate"))
        self.assertEqual(len(chats.chat.asked), 1)  # design A2: Moderate costs no second model call

    # Scenario: A severity outside the four goes back once.
    # Done when: the step asks the model twice after a severity outside the four.
    async def test_a_severity_outside_the_four_goes_back_once(self):
        envelope, chats = await run(answer("high"), answer("important"))
        self.assertEqual(len(chats.chat.asked), 2)
        self.assertEqual((envelope["outcome"], output(envelope).get("severity")), ("done", "important"))

    async def test_the_second_request_names_the_four_severities(self):
        _, chats = await run(answer("high"), answer("important"))
        second = self.second_request(chats)
        for severity in SEVERITIES:
            with self.subTest(severity=severity):
                self.assertTrue(names_word(second, severity), f"the second request does not name the severity {severity}:\n{second}")

    # Scenario: An answer with no reason is refused.
    async def test_an_answer_with_an_empty_reason_goes_back_with_the_reason_named(self):
        envelope, chats = await run(answer("low", ""), answer("low"))
        self.assertTrue(names_word(self.second_request(chats), "reason"), "the second request does not name the reason")
        self.assertEqual((envelope["outcome"], output(envelope).get("reason")), ("done", REASON))

    async def test_an_error_of_an_empty_reason_names_the_reason(self):
        envelope, _ = await run(answer("low", ""), answer("low", "   "))
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertTrue(names_word(envelope["error"], "reason"), f"the error does not name the reason: {envelope['error']}")

    # Scenario: A reply with no call of the tool goes back once.
    # Done when: the step asks the model twice after a reply with no call of the tool.
    async def test_a_reply_with_no_call_of_the_tool_goes_back_once(self):
        envelope, chats = await run(NO_CALL, answer("critical"))
        self.assertEqual(len(chats.chat.asked), 2)
        self.assertEqual((envelope["outcome"], output(envelope).get("severity")), ("done", "critical"))

    async def test_the_second_request_names_the_tool_answer(self):
        _, chats = await run(NO_CALL, answer("critical"))
        self.assertTrue(names_word(self.second_request(chats), "answer"), "the second request does not name the tool answer")

    # Requirement: a reply with more than one call of the tool fails the check.
    async def test_a_reply_with_two_calls_of_the_tool_goes_back_once(self):
        two = answer("low") + answer("critical")
        envelope, chats = await run(two, answer("moderate"))
        self.assertEqual(len(chats.chat.asked), 2)
        self.assertEqual((envelope["outcome"], output(envelope).get("severity")), ("done", "moderate"))

    # Requirement: an answer is a call of the tool answer, so a call of another tool is none.
    async def test_a_call_of_another_tool_is_no_answer(self):
        other = [("listSkills", {"severity": "low", "reason": REASON})]
        envelope, chats = await run(other, answer("moderate"))
        self.assertEqual(len(chats.chat.asked), 2)
        self.assertEqual((envelope["outcome"], output(envelope).get("severity")), ("done", "moderate"))

    # Scenario: Two failed replies end the step as invalid.
    # Done when: the step ends as invalid after two failed replies.
    async def test_two_failed_replies_end_the_step_as_invalid(self):
        envelope, chats = await run(answer("high"), answer("severe"), answer("low"))
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertEqual(len(chats.chat.asked), 2)  # the third reply is never asked for

    async def test_the_error_of_an_invalid_step_says_what_failed(self):
        envelope, _ = await run(answer("high"), answer("severe"))
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertTrue(names_word(envelope["error"], "severity"), f"the error does not name the severity: {envelope['error']}")

    async def test_two_replies_with_no_call_of_the_tool_end_the_step_as_invalid(self):
        envelope, _ = await run(NO_CALL, NO_CALL)
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertTrue(names_word(envelope["error"], "answer"), f"the error does not name the tool answer: {envelope['error']}")

    async def test_an_invalid_step_returns_no_artifact(self):
        envelope, _ = await run(NO_CALL, answer("high"))
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertEqual(envelope["artifacts"], [])


class ARunStoresItsRatingAsOneItem(StepCase):
    # Scenario: The rating is one item with the severity and the reason.
    # Done when: the envelope holds rating.json with one item.
    async def test_rating_json_holds_one_item_with_the_severity_and_the_reason(self):
        envelope, _ = await run(answer("moderate"))
        content = json.loads(rating_json(envelope)["content"])
        self.assertEqual(content, {"ratings": [{"id": "rating", "severity": "moderate", "reason": REASON}]})

    async def test_rating_json_is_the_only_artifact(self):
        envelope, _ = await run(answer("moderate"))
        self.assertEqual([a["name"] for a in envelope["artifacts"]], ["rating.json"])

    # Design A2: the severity is stored in lowercase.
    async def test_rating_json_holds_a_severity_of_another_letter_case_in_lowercase(self):
        envelope, _ = await run(answer("CRITICAL"))
        content = json.loads(rating_json(envelope)["content"])
        self.assertEqual(content["ratings"][0]["severity"], "critical")

    # Scenario: The artifact has a why.
    # Done when: the envelope holds rating.json with a why.
    async def test_rating_json_has_a_why(self):
        envelope, _ = await run(answer("moderate"))
        why = rating_json(envelope).get("why")
        self.assertIsInstance(why, str)
        self.assertTrue(why.strip(), "the why of rating.json is empty")

    # Scenario: The envelope holds the conversation.
    # Done when: the envelope holds the conversation.
    async def test_the_envelope_holds_one_conversation_with_the_model_and_its_messages(self):
        envelope, chats = await run(answer("moderate"))
        # The scenario is a step that ends after one reply of the model.
        self.assertEqual(len(chats.chat.asked), 1, "the step did not end after one reply of the model")
        self.assertEqual(len(envelope["conversations"]), 1)
        conversation = envelope["conversations"][0]
        self.assertEqual(conversation["model"], MODEL)
        self.assertEqual(conversation["messages"], chats.chat.messages)
        # The prompt, the model's call of the tool, and the result of the tool, which Dagger adds.
        self.assertEqual([m["role"] for m in conversation["messages"]], ["user", "assistant", "user"])


if __name__ == "__main__":
    unittest.main()
