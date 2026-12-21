"""Run with: python3 -m unittest discover -s workflows/tender/modules/sort/tests

The step sort ends as invalid, with no model call, on a question or a memory
content that it cannot read. For a notice that it can read, it offers the
model the tool answer, takes the arguments of the model's call of that tool
as the answer, checks the answer, sends a failed reply back once, and returns
the envelope with bin.json (spec tender-workflow of the change
recall-policy-test, design A2).

Two stand-ins make the chat. NoModel keeps each model call and fails the test
on one. Chats hands out a chat whose model gives canned tool calls, as in the
tests of the step module rate of workflows/cve.

The suite reads the step module sort of the workflow folder workflows/tender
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
    import step  # noqa: E402
else:
    step = None

SAMPLE = json.loads((REPO / "cmd" / "loom" / "testdata" / "sample-bundle.json").read_text())


class SortCase(unittest.IsolatedAsyncioTestCase):
    """A test of the step module sort: it fails at once when the module is missing."""

    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)


ID = "449445-2026"
TITLE = "Cleaning of the council offices in Galway"
TEXT = "Galway County Council seeks a supplier for the cleaning of six office buildings for three years."
NOTICE = {"id": ID, "title": TITLE, "text": TEXT, "fields": {"country": "IRL", "value-eur": 75000}}


def bundle_with(notice=None, content=None):
    """Return the sample bundle with a notice object as its question.

    notice is the object or the raw text of the question (default: NOTICE).
    With content, the bundle holds the memory recall with that content, and
    otherwise no memory.
    """
    bundle = copy.deepcopy(SAMPLE)
    if notice is None:
        notice = NOTICE
    bundle["input"] = {"question": notice if isinstance(notice, str) else json.dumps(notice)}
    if content is None:
        del bundle["memory"]
    else:
        bundle["memory"]["recall"]["content"] = content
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


class TheAgentRefusesAQuestionThatItCannotRead(SortCase):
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


class TheAgentReadsTheTextsOfTheLessons(SortCase):
    async def test_lessons_that_are_not_json_end_the_step_as_invalid_with_no_model_call(self):
        # Scenario: Lessons that are not JSON end the step as invalid
        # Fails when: the step does not read the bundle field memory, so it
        # asks the model with no lessons in place of ending as invalid.
        envelope, chats = await run(bundle_with(content="A notice for works from Norway goes to maple."))
        self.assertEqual(chats.calls, [], "the step asked the model")
        self.assertEqual(envelope["outcome"], "invalid")


# The four bins (spec tender-workflow, design A1).
BINS = ["alder", "birch", "cedar", "maple"]

# Design A2 and owner decision q3 of the change: the model and the effort of the step.
MODEL = "claude-haiku-5-5"
EFFORT = "high"

# The reason of the scenario "The envelope holds the bin".
REASON = "It is a notice for works."

# What the model says in a reply with no tool call.
PLAIN_TEXT = "The notice goes to cedar, because it is a notice for services."

# A reply of the model with no tool call.
NO_CALL = []


def answer(bin, reason=REASON):
    """A reply of the model with one call of the tool answer."""
    return [("answer", {"bin": bin, "reason": reason})]


class Module:
    """A stand-in for the module's client for itself: the object whose functions the model may call.

    Its functions are the two of the spec: run, which the kernel calls, and the tool answer.
    """

    functions = ("run", "answer")


MODULE = Module()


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


async def sort_with(*replies, notice=None):
    """Run the step sort on the notice of the run, with a model that gives these replies. Return the envelope and the chats."""
    chats = Chats(*replies)
    envelope = json.loads(await step.sort(bundle_with(notice), chats, MODULE))
    return envelope, chats


def output(envelope):
    """Return the output of the envelope, or an empty object for a step that gave none."""
    return envelope["output"] or {}


def bin_json(envelope):
    """Return the one artifact bin.json of the envelope."""
    found = [a for a in envelope["artifacts"] if a["name"] == "bin.json"]
    assert len(found) == 1, f"the envelope holds {len(found)} artifacts bin.json"
    return found[0]



def decorator_name(decorator):
    """Return the name of a decorator, with or without its arguments: function for @function and @function(cache="never")."""
    node = decorator.func if isinstance(decorator, ast.Call) else decorator
    return node.attr if isinstance(node, ast.Attribute) else getattr(node, "id", None)


def module_functions():
    """Return the functions of the Dagger object of the step module sort, by name.

    They are the methods that carry the mark function, in the one class of
    __init__.py that carries the mark object_type. The file is read, not
    imported, so the test runs without Dagger.
    """
    tree = ast.parse((PACKAGE / "__init__.py").read_text())
    objects = [n for n in tree.body if isinstance(n, ast.ClassDef) and any(decorator_name(d) == "object_type" for d in n.decorator_list)]
    assert len(objects) == 1, f"__init__.py of the step module sort holds {len(objects)} classes marked object_type, not one"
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


class StepCase(SortCase):
    def second_request(self, chats):
        """Return the text of the second model call, of a step that asked the model twice."""
        asked = chats.chat.asked
        self.assertEqual(len(asked), 2, f"the model was asked {len(asked)} times, not twice")
        return asked[1]


class AQuestionThatTheAgentCannotReadCostsNoModelCall(StepCase):
    # Scenario: A question that the agent cannot read costs no model call.
    # A guard test: the step of slice S2 already makes no model call here.
    async def test_a_plain_sentence_leaves_the_conversation_of_the_step_with_no_model_call(self):
        envelope, chats = await sort_with(answer("cedar"), notice="Which bin does the notice for the cleaning of the offices in Galway go to?")
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertEqual(chats.model_calls, 0, "the step asked the model")
        replies = [m for c in envelope["conversations"] for m in c["messages"] if m["role"] == "assistant"]
        self.assertEqual(replies, [], "the conversation of the step holds a reply of the model")


class TheModelAnswersThroughATool(StepCase):
    # Requirement: The role SHALL expose run(bundle) and offer the model one
    # tool, answer(bin, reason), both required texts.
    def test_the_module_exposes_run_and_answer_and_no_other_function(self):
        self.assertEqual(sorted(module_functions()), ["answer", "run"])

    def test_run_takes_the_bundle(self):
        run_function = module_functions().get("run")
        self.assertIsNotNone(run_function, "the step module sort has no function run")
        self.assertEqual([name for name, _, _ in parameters(run_function)], ["bundle"])

    def test_answer_takes_bin_and_reason_as_required_texts(self):
        answer_function = module_functions().get("answer")
        self.assertIsNotNone(answer_function, "the step module sort has no function answer")
        self.assertEqual(parameters(answer_function), [("bin", "str", False), ("reason", "str", False)])

    # The role SHALL hide run so the model sees no other function of the module.
    def test_the_functions_that_the_role_hides_leave_only_answer(self):
        hidden = tuple(step.NOT_TOOLS)
        self.assertEqual([name for name in sorted(module_functions()) if name not in hidden], ["answer"])

    # Scenario: The conversation is made for the model of the test.
    async def test_the_conversation_is_made_for_claude_haiku_5_5(self):
        _, chats = await sort_with(answer("cedar"))
        self.assertEqual(chats.chat.model, MODEL)

    # Interface sheet of change migrate-workflows-to-manifests: sort hides run from the model, as rate does.
    async def test_the_conversation_offers_the_tool_answer_and_no_other_function_of_the_module(self):
        _, chats = await sort_with(answer("cedar"))
        self.assertEqual(chats.chat.offered, ["answer"])

    async def test_the_record_of_the_conversation_names_the_tool_answer_and_no_other_tool(self):
        envelope, _ = await sort_with(answer("cedar"))
        self.assertEqual([c["tools"] for c in envelope["conversations"]], [["answer"]])

    # Design A2: the step asks the model at the effort high.
    async def test_the_chat_is_made_at_the_effort_high(self):
        _, chats = await sort_with(answer("cedar"))
        self.assertEqual(chats.chat.effort, EFFORT)

    # Scenario: One model call is enough.
    async def test_one_call_of_answer_with_cedar_ends_the_step_as_done_after_one_model_call(self):
        envelope, chats = await sort_with(answer("cedar"))
        self.assertEqual((envelope["outcome"], len(chats.chat.asked)), ("done", 1))

    # Done when: the step ends as done after one model call with one of the four bins.
    async def test_each_of_the_four_bins_ends_the_step_as_done_after_one_model_call(self):
        for name in BINS:
            with self.subTest(bin=name):
                envelope, chats = await sort_with(answer(name))
                self.assertEqual((envelope["outcome"], len(chats.chat.asked), output(envelope).get("bin")), ("done", 1, name))


class TheAnswerIsCheckedBeforeItCounts(StepCase):
    # Scenario: A bin in another letter case passes in lowercase.
    async def test_the_bin_cedar_in_another_letter_case_ends_the_step_as_done_with_cedar(self):
        envelope, chats = await sort_with(answer("Cedar"))
        self.assertEqual((envelope["outcome"], output(envelope).get("bin")), ("done", "cedar"))
        self.assertEqual(len(chats.chat.asked), 1)  # Cedar passes the check, so it costs no second model call

    async def test_bin_json_holds_a_bin_of_another_letter_case_in_lowercase(self):
        envelope, _ = await sort_with(answer("Cedar"))
        self.assertEqual(json.loads(bin_json(envelope)["content"])["bins"][0]["bin"], "cedar")

    # Scenario: A bin outside the four goes back once.
    # Done when: the step asks twice after a failed reply.
    async def test_a_bin_outside_the_four_goes_back_once_and_the_second_answer_counts(self):
        envelope, chats = await sort_with(answer("oak"), answer("birch"))
        self.assertEqual(len(chats.chat.asked), 2)
        self.assertEqual((envelope["outcome"], output(envelope).get("bin")), ("done", "birch"))

    async def test_the_second_request_names_the_four_bins(self):
        _, chats = await sort_with(answer("oak"), answer("birch"))
        second = self.second_request(chats)
        for name in BINS:
            with self.subTest(bin=name):
                self.assertTrue(names_word(second, name), f"the second request does not name the bin {name}:\n{second}")

    # Requirement: a reply that holds no call of answer goes back to the model once.
    async def test_a_reply_with_no_call_of_answer_goes_back_once(self):
        envelope, chats = await sort_with(NO_CALL, answer("alder"))
        self.assertEqual(len(chats.chat.asked), 2)
        self.assertEqual((envelope["outcome"], output(envelope).get("bin")), ("done", "alder"))

    # Requirement: a reply that holds more than one call of answer goes back to the model once.
    async def test_a_reply_with_two_calls_of_answer_goes_back_once(self):
        envelope, chats = await sort_with(answer("alder") + answer("maple"), answer("maple"))
        self.assertEqual(len(chats.chat.asked), 2)
        self.assertEqual((envelope["outcome"], output(envelope).get("bin")), ("done", "maple"))

    # Requirement: the reason is a text that is not empty.
    async def test_an_answer_with_an_empty_reason_goes_back_once_with_the_reason_named(self):
        envelope, chats = await sort_with(answer("cedar", ""), answer("cedar"))
        self.assertTrue(names_word(self.second_request(chats), "reason"), "the second request does not name the reason")
        self.assertEqual((envelope["outcome"], output(envelope).get("reason")), ("done", REASON))

    # Scenario: Two failed replies end the step as invalid.
    # Done when: the step ends as invalid after two failed replies.
    async def test_two_replies_with_no_call_of_answer_end_the_step_as_invalid(self):
        envelope, chats = await sort_with(NO_CALL, NO_CALL, answer("cedar"))
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertEqual(len(chats.chat.asked), 2)  # the third reply is never asked for

    async def test_the_error_says_that_the_reply_failed_its_check_twice(self):
        envelope, _ = await sort_with(NO_CALL, NO_CALL)
        error = envelope["error"]
        self.assertEqual(envelope["outcome"], "invalid")
        for word in ("check", "twice"):
            with self.subTest(word=word):
                self.assertTrue(names_word(error, word), f"the error does not say that the reply failed its check twice: {error}")

    # Scenario: A budget that runs out ends the step as limit.
    async def test_a_conversation_with_no_reply_for_its_budget_ends_the_step_as_limit(self):
        envelope, _ = await sort_with()
        self.assertEqual(envelope["outcome"], "limit")


class ARunStoresItsBinAsOneItem(StepCase):
    # Scenario: The envelope holds the bin.
    # Done when: the envelope holds bin.json with one item.
    async def test_bin_json_holds_one_item_with_the_id_bin_the_bin_maple_and_the_reason(self):
        envelope, _ = await sort_with(answer("maple", "It is a notice for works."))
        content = json.loads(bin_json(envelope)["content"])
        self.assertEqual(content, {"bins": [{"id": "bin", "bin": "maple", "reason": "It is a notice for works."}]})

    # Done when: the envelope holds bin.json with a why.
    async def test_the_why_of_bin_json_names_maple(self):
        envelope, _ = await sort_with(answer("maple", "It is a notice for works."))
        why = bin_json(envelope).get("why")
        self.assertIsInstance(why, str)
        self.assertTrue(names_word(why, "maple"), f"the why of bin.json does not name maple: {why}")

    # Scenario: The envelope holds the conversation.
    # Done when: the envelope holds the conversation.
    async def test_the_envelope_holds_one_conversation_with_the_request_and_the_reply(self):
        envelope, chats = await sort_with(answer("maple"))
        self.assertEqual(envelope["outcome"], "done")
        self.assertEqual(len(envelope["conversations"]), 1)
        conversation = envelope["conversations"][0]
        self.assertEqual(conversation["model"], MODEL)
        self.assertEqual(conversation["messages"], chats.chat.messages)
        # The request with the notice, the model's call of answer, and the result of the tool, which Dagger adds.
        self.assertEqual([m["role"] for m in conversation["messages"]], ["user", "assistant", "user"])
        self.assertIn(ID, conversation["messages"][0]["content"][0]["text"])


if __name__ == "__main__":
    unittest.main()
