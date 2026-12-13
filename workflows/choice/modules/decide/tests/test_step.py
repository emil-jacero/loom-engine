"""Run with: python3 -m unittest discover -s workflows/choice/modules/decide/tests

The step decide offers the model the tool answer, takes the arguments of the
model's call of that tool as the answer, checks the answer, sends a failed
reply back once, and returns the envelope with answer.json (spec
choice-workflow of the change add-choice-workflow). The chat is a stand-in
whose model gives canned tool calls (design V1 of the change).

The suite reads the step module decide of the workflow folder workflows/choice
(change migrate-workflows-to-manifests). The module exposes run(bundle) and
the tool answer(choice, reason), and it hides run from the model (spec
choice-workflow, "The model answers through a tool with a schema"). The suite
finds the Python package of the module as the one folder under src that holds
step.py, and it reads the shared package loom_role from modules/role.
"""

import ast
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
    import step  # noqa: E402
else:
    step = None

SAMPLE = json.loads((REPO / "cmd" / "loom" / "testdata" / "sample-bundle.json").read_text())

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


class Module:
    """A stand-in for the module's client for itself: the object whose functions the model may call (design V1).

    Its functions are the two of the spec: run, which the kernel calls, and the tool answer.
    """

    functions = ("run", "answer")


MODULE = Module()

# What the model says in a reply with no tool call. It holds no JSON object.
PLAIN_TEXT = "I pick the first option, because it is the simplest one."

# A reply of the model with no tool call.
NO_CALL = []


def answer(choice, reason=REASON):
    """A reply of the model with one call of the tool answer."""
    return [("answer", {"choice": choice, "reason": reason})]


class FakeChat:
    """A stand-in for chat.Chat, with a model that gives canned replies.

    A reply is the tool calls of one model call, as pairs (name, arguments).
    An empty list is a reply of text with no tool call. Once the replies are
    used up, the budget ran out: the chat gives None, and stopped says why.

    asked holds the text that went to the model with each model call, so its
    length is the number of model calls. offered holds the functions of the
    tool object that the model may call. messages holds the conversation as
    Dagger keeps it: Dagger runs a tool itself, so a tool result follows each
    tool call (evidence/01-tool-schema of the change).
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
        """As chat.Chat.call (design V1): one model call, and the tool calls of its reply."""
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


async def run(options, *replies):
    """Run the step decide on a question with these options, with a model that gives these replies."""
    chats = Chats(*replies)
    envelope = json.loads(await step.decide(bundle_with(options), chats, MODULE))
    return envelope, chats


def output(envelope):
    """Return the output of the envelope, or an empty object for a step that gave none."""
    return envelope["output"] or {}


def names_letter(message, letter):
    """Tell whether the message names the letter as a word of its own."""
    return re.search(rf"(?<![\w-]){letter}(?![\w-])", message) is not None


def answer_json(envelope):
    found = [a for a in envelope["artifacts"] if a["name"] == "answer.json"]
    assert len(found) == 1, f"the envelope holds {len(found)} artifacts answer.json"
    return found[0]


def decorator_name(decorator):
    """Return the name of a decorator, with or without its arguments: function for @function and @function(cache="never")."""
    node = decorator.func if isinstance(decorator, ast.Call) else decorator
    return node.attr if isinstance(node, ast.Attribute) else getattr(node, "id", None)


def module_functions():
    """Return the functions of the Dagger object of the step module decide, by name.

    They are the methods that carry the mark function, in the one class of
    __init__.py that carries the mark object_type. The file is read, not
    imported, so the test runs without Dagger.
    """
    tree = ast.parse((PACKAGE / "__init__.py").read_text())
    objects = [n for n in tree.body if isinstance(n, ast.ClassDef) and any(decorator_name(d) == "object_type" for d in n.decorator_list)]
    assert len(objects) == 1, f"__init__.py of the step module decide holds {len(objects)} classes marked object_type, not one"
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


class StepCase(unittest.IsolatedAsyncioTestCase):
    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)

    def second_request(self, chats):
        """Return the text of the second model call, of a step that asked the model twice."""
        asked = chats.chat.asked
        self.assertEqual(len(asked), 2, f"the model was asked {len(asked)} times, not twice")
        return asked[1]


class TheModelAnswersThroughATool(StepCase):
    # Requirement: The role SHALL expose run(bundle) and offer the model one
    # tool, answer(choice, reason), both required texts.
    def test_the_module_exposes_run_and_answer_and_no_other_function(self):
        self.assertEqual(sorted(module_functions()), ["answer", "run"])

    def test_run_takes_the_bundle(self):
        run_function = module_functions().get("run")
        self.assertIsNotNone(run_function, "the step module decide has no function run")
        self.assertEqual([name for name, _, _ in parameters(run_function)], ["bundle"])

    def test_answer_takes_choice_and_reason_as_required_texts(self):
        answer_function = module_functions().get("answer")
        self.assertIsNotNone(answer_function, "the step module decide has no function answer")
        self.assertEqual(parameters(answer_function), [("choice", "str", False), ("reason", "str", False)])

    # The role SHALL hide run so the model sees no other function of the module.
    def test_the_functions_that_the_role_hides_leave_only_answer(self):
        hidden = tuple(step.NOT_TOOLS)
        self.assertEqual([name for name in sorted(module_functions()) if name not in hidden], ["answer"])

    # Scenario: The role offers the tool answer.
    # Done when: the role offers the tool answer.
    async def test_the_conversation_offers_the_module_without_run(self):
        _, chats = await run(THREE, answer("b"))
        self.assertEqual(chats.chat.offered, ["answer"])

    async def test_the_record_of_the_conversation_names_the_tool_answer(self):
        envelope, _ = await run(THREE, answer("b"))
        self.assertEqual([c["tools"] for c in envelope["conversations"]], [["answer"]])

    # Scenario: One model call is enough.
    # Done when: the role ends as done after one model call with an offered letter.
    async def test_one_model_call_is_enough(self):
        envelope, chats = await run(THREE, answer("b"))
        self.assertEqual((len(chats.chat.asked), envelope["outcome"]), (1, "done"))


class TheAnswerIsCheckedBeforeItCounts(StepCase):
    # Scenario: An answer with an offered letter passes.
    async def test_an_answer_with_an_offered_letter_ends_the_step_as_done(self):
        envelope, _ = await run(THREE, answer("b"))
        self.assertEqual((envelope["outcome"], envelope["error"]), ("done", ""))

    async def test_the_output_holds_the_choice_and_the_reason(self):
        envelope, _ = await run(THREE, answer("b"))
        self.assertEqual((output(envelope).get("choice"), output(envelope).get("reason")), ("b", REASON))

    # Scenario: A letter that was not offered goes back once.
    # Done when: the role asks the model twice after a letter that was not offered.
    async def test_a_letter_that_was_not_offered_goes_back_once(self):
        envelope, chats = await run(TWO, answer("e"), answer("b"))
        self.assertEqual(len(chats.chat.asked), 2)
        self.assertEqual((envelope["outcome"], output(envelope).get("choice")), ("done", "b"))

    async def test_the_second_request_names_the_offered_letters(self):
        _, chats = await run(TWO, answer("e"), answer("b"))
        second = self.second_request(chats)
        # The letter a is also an English word, so only b shows that the
        # offered letters are named; c and d are not offered.
        self.assertTrue(names_letter(second, "b"), f"the second request names no letter b:\n{second}")
        for letter in ("c", "d"):
            with self.subTest(letter=letter):
                self.assertFalse(names_letter(second, letter), f"the second request names the letter {letter}, which is not offered:\n{second}")

    # A letter of the four that the question does not offer fails too.
    async def test_a_letter_outside_the_options_of_the_question_goes_back(self):
        envelope, chats = await run(TWO, answer("c"), answer("a"))
        self.assertEqual(len(chats.chat.asked), 2)
        self.assertEqual((envelope["outcome"], output(envelope).get("choice")), ("done", "a"))

    # Scenario: An answer with no reason is refused.
    async def test_an_answer_with_an_empty_reason_goes_back_with_the_reason_named(self):
        envelope, chats = await run(THREE, answer("a", ""), answer("a"))
        self.assertIn("reason", self.second_request(chats))
        self.assertEqual((envelope["outcome"], output(envelope).get("reason")), ("done", REASON))

    async def test_a_reason_of_only_spaces_is_refused(self):
        envelope, _ = await run(THREE, answer("a", "   "), answer("a", "  "))
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertIn("reason", envelope["error"])

    # Scenario: A reply with no call of the tool goes back once.
    # Done when: the role asks the model twice after a reply with no call of the tool.
    async def test_a_reply_with_no_call_of_the_tool_goes_back_once(self):
        envelope, chats = await run(TWO, NO_CALL, answer("b"))
        self.assertEqual(len(chats.chat.asked), 2)
        self.assertEqual((envelope["outcome"], output(envelope).get("choice")), ("done", "b"))

    async def test_the_second_request_names_the_tool_answer(self):
        _, chats = await run(TWO, NO_CALL, answer("b"))
        self.assertRegex(self.second_request(chats), r"\banswer\b")

    # An answer is a call of the tool answer: a call of another tool is none.
    async def test_a_call_of_another_tool_is_no_answer(self):
        other = [("listSkills", {"choice": "a", "reason": REASON})]
        envelope, chats = await run(TWO, other, answer("b"))
        self.assertEqual(len(chats.chat.asked), 2)
        self.assertEqual((envelope["outcome"], output(envelope).get("choice")), ("done", "b"))

    # Scenario: Two failed replies end the step as invalid.
    # Done when: the role ends as invalid after two failed replies.
    async def test_two_failed_replies_end_the_step_as_invalid(self):
        envelope, chats = await run(TWO, answer("e"), answer("a", ""), answer("a"))
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertEqual(len(chats.chat.asked), 2)  # the third reply is never asked for

    async def test_the_error_of_an_invalid_step_says_what_failed(self):
        envelope, _ = await run(THREE, answer("a", ""), answer("b", ""))
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertIn("reason", envelope["error"])

    async def test_two_replies_with_no_call_of_the_tool_end_the_step_as_invalid(self):
        envelope, _ = await run(THREE, NO_CALL, NO_CALL)
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertRegex(envelope["error"], r"\banswer\b")

    async def test_an_invalid_step_returns_no_artifact(self):
        envelope, _ = await run(THREE, NO_CALL, answer("e"))
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertEqual(envelope["artifacts"], [])


class ARunStoresItsAnswerAsOneItem(StepCase):
    # Scenario: The answer is one item with the letter and the reason.
    # Done when: the envelope holds answer.json with one item.
    async def test_answer_json_holds_one_item_with_the_letter_and_the_reason(self):
        envelope, _ = await run(THREE, answer("b"))
        content = json.loads(answer_json(envelope)["content"])
        self.assertEqual(content, {"answers": [{"id": "choice", "choice": "b", "reason": REASON}]})

    async def test_answer_json_is_the_only_artifact(self):
        envelope, _ = await run(THREE, answer("b"))
        self.assertEqual([a["name"] for a in envelope["artifacts"]], ["answer.json"])

    # Scenario: The artifact has a why.
    # Done when: the envelope holds answer.json with a why.
    async def test_answer_json_has_a_why(self):
        envelope, _ = await run(THREE, answer("b"))
        why = answer_json(envelope).get("why")
        self.assertIsInstance(why, str)
        self.assertTrue(why.strip(), "the why of answer.json is empty")

    # Scenario: The envelope holds the conversation.
    # Done when: the envelope holds the conversation.
    async def test_the_envelope_holds_one_conversation_with_the_model_and_its_messages(self):
        envelope, chats = await run(THREE, answer("b"))
        # The scenario is a step that ends after one reply of the model.
        self.assertEqual(len(chats.chat.asked), 1, "the step did not end after one reply of the model")
        self.assertEqual(len(envelope["conversations"]), 1)
        conversation = envelope["conversations"][0]
        self.assertEqual(conversation["model"], MODEL)
        self.assertEqual(conversation["messages"], chats.chat.messages)
        # The prompt, the model's call of the tool, and the result of the tool, which Dagger adds.
        self.assertEqual([m["role"] for m in conversation["messages"]], ["user", "assistant", "user"])

    # Design A4: the role asks Sonnet 5.5 at the effort high.
    async def test_the_chat_is_made_for_the_model_at_the_effort_high(self):
        _, chats = await run(THREE, answer("b"))
        self.assertEqual((chats.chat.model, chats.chat.effort), (MODEL, EFFORT))


if __name__ == "__main__":
    unittest.main()
