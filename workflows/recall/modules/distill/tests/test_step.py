"""Run with: python3 -m unittest discover -s workflows/recall/modules/distill/tests

The step distill (spec recall-workflow of the change add-recall, assumptions
A14 to A17 of its design). No test needs Dagger, and no test calls a model.

The step step.distill takes the bundle, a function that reads one file of
the snapshot folder by its path, a function that makes the chat, the object
of the snapshot tools, and the object of the reply tools. The model gives
its reply as calls of the six reply tools (design V1 of the change). The
chat is a stand-in whose model follows a script of turns, as Dagger keeps a
conversation with tool calls (evidence/02-reply-tool-schema of the change).
The folder is internal/kernel/testdata/sample-snapshot. It learns from
deep-research. Its project artifact team-lessons has two revisions:
revision 1 holds lesson-1 to lesson-4, revision 2 holds lesson-1 and
lesson-2, the link of f-10 to lesson-1, and f-6 set aside. Against revision
2 the new records are f-5, f-7, f-12, f-15 and f-16; against revision 1
they are f-10, f-12, f-15 and f-16. The highest id in use is lesson-4. The
bundle is a copy of cmd/loom/testdata/sample-bundle.json, changed in memory
to the bundle of a launch of distill. A test that needs another case
changes a copy of a file in memory.

The suite reads the step module distill of the workflow folder
workflows/recall (change migrate-workflows-to-manifests). It finds the Python
package of the module as the one folder under src that holds step.py, and it
reads the shared package loom_role from modules/role.
"""

import ast
import copy
import json
import re
import sys
import unittest
from pathlib import Path

TESTS = Path(__file__).resolve().parent
DISTILL = TESTS.parent  # workflows/recall/modules/distill
ROOT = TESTS.parents[4]


def package_folder():
    """Return the folder of the Python package of the step module distill: the one folder under src that holds step.py, or None."""
    found = sorted((DISTILL / "src").glob("*/step.py"))
    return found[0].parent if len(found) == 1 else None


PACKAGE = package_folder()
MISSING = f"the step module {DISTILL.relative_to(ROOT)} holds no Python package with step.py under src"

sys.path.insert(0, str(ROOT / "modules" / "role" / "src"))  # the shared package loom_role
if PACKAGE:
    sys.path.insert(0, str(PACKAGE))
    import step  # noqa: E402
else:
    step = None

FOLDER = ROOT / "internal" / "kernel" / "testdata" / "sample-snapshot"
MANIFEST = ROOT / "workflows" / "recall" / "workflow.json"
BUNDLE = json.loads((ROOT / "cmd" / "loom" / "testdata" / "sample-bundle.json").read_text())
FROZEN = json.loads((FOLDER / "snapshot.json").read_text())

WORKFLOW = "deep-research"
ARTIFACT = "team-lessons"
REVISION_1 = "5e8737e08c542990cf698d1e2e5ec230554595001b6c0db8ab90c7730891b0da"
REVISION_2 = "c23bb0848a54cb6b27c19f1b1fde329fd05b9b31c3d00f484bbf36def8a0a12b"
REVISION_1_TEXT = (FOLDER / "artifacts" / REVISION_1).read_text()
REVISION_2_TEXT = (FOLDER / "artifacts" / REVISION_2).read_text()

# The spec: the model of the distiller, its effort and its nine tools, by
# the names that Dagger shows the model.
MODEL = "claude-opus-5-5"
EFFORT = "high"
SNAPSHOT_TOOLS = ["files", "read", "search"]
REPLY_TOOLS = ["keep", "change", "drop", "newLesson", "link", "setAside"]
TOOLS = sorted(SNAPSHOT_TOOLS + REPLY_TOOLS)
MEMORY_FLAG = "--memory recall=<project artifact>"
COMMENT = "Merge the two lessons on the store"

# What the chat says when its budget ran out.
STOPPED = "the cap on model calls was reached"
# What the model says after its calls of the reply tools. It holds no JSON object.
CLOSING = "I gave my decisions with the reply tools."
# What the model says in a reply with no call of a reply tool.
PLAIN_TEXT = "I read the folder, and I see nothing to learn from it."
# The error of the spec for a reply with no call of a reply tool.
NO_CALL = "no call of a reply tool"
# What Dagger answers to a call of drop with no reason (evidence/02-reply-tool-schema).
MISSING_REASON = 'missing required argument: "reason"'


class SnapshotTools:
    """A stand-in for the object of modules/snapshot over the folder: its functions, by the names that Dagger shows the model."""

    functions = ("files", "read", "search")


class RecallModule:
    """A stand-in for the client of the step module distill for itself: its functions, by the names that Dagger shows the model.

    The six reply tools are functions of the module, beside run, which the
    kernel calls and which is not for the model (spec recall-workflow of the
    change migrate-workflows-to-manifests).
    """

    functions = ("run", "keep", "change", "drop", "newLesson", "link", "setAside")


TOOL_OBJECT = SnapshotTools()
REPLY_OBJECT = RecallModule()


def new_lesson(records, text="Say for which house a claim holds.", **extra):
    return {
        "observed": "Two comments said that a claim holds only for some houses.",
        "why": "The writer gave a claim without the house that it holds for.",
        "scope": "The step write of deep-research, for each claim on a house.",
        "records": list(records),
        "text": text,
        "expects": "No comment that a claim holds only for some houses.",
        **extra,
    }


ASIDE = "It fits one report only."

# A reply is written here as the object of assumption A10, with the four
# lists. The model gives it as calls of the reply tools (calls_of).
#
# A reply against revision 2 that deals with each new record: it keeps both
# lessons, makes one new lesson of f-12 and f-16, links f-15 to lesson-2 and
# sets f-5 and f-7 aside.
GOOD = {
    "decisions": [{"lesson": "lesson-1", "decision": "keep"}, {"lesson": "lesson-2", "decision": "keep"}],
    "new_lessons": [new_lesson(["f-12", "f-16"])],
    "links": [{"record": "f-15", "lesson": "lesson-2"}],
    "set_aside": [{"record": "f-5", "reason": ASIDE}, {"record": "f-7", "reason": ASIDE}],
}

# The same reply with the new correction f-15 left out.
NO_F15 = {**GOOD, "links": []}


def with_ids(reply, *ids):
    """Return the reply as the output of the step holds it: each new lesson with the id that code gave it."""
    lessons = [{"id": lesson_id, **item} for lesson_id, item in zip(ids, reply["new_lessons"], strict=True)]
    return {**reply, "new_lessons": lessons}


def calls_of(reply):
    """Return the tool calls that give a reply: one call of a reply tool for each entry of its lists.

    A call is a pair, the name of the tool and its arguments. A decision is
    a call of keep, change or drop, whose arguments are the other fields of
    the decision.
    """
    calls = [(entry["decision"], {key: value for key, value in entry.items() if key != "decision"}) for entry in reply.get("decisions", [])]
    calls += [("newLesson", dict(item)) for item in reply.get("new_lessons", [])]
    calls += [("link", dict(link)) for link in reply.get("links", [])]
    calls += [("setAside", dict(entry)) for entry in reply.get("set_aside", [])]
    return calls


def refused(name, arguments, error=MISSING_REASON):
    """A tool call that Dagger refused: its tool result is marked as errored, and holds the error."""
    return (name, arguments, error)


def turns_of(reply):
    """Return the turns of the model for one request of the step.

    A reply that is an object of A10 is given in one model call, as its
    calls of the reply tools, and the model then ends with a text. A reply
    that is a list is the turns themselves.
    """
    if isinstance(reply, dict):
        return [calls_of(reply), CLOSING]
    return list(reply)


def first_bundle(content=REVISION_2_TEXT, revision=2, digest=REVISION_2, workflow=WORKFLOW):
    """Return the bundle of a first launch of distill whose memory recall binds team-lessons with this content."""
    bundle = copy.deepcopy(BUNDLE)
    bundle["step"] = "distill"
    bundle["input"] = {"question": workflow}
    bundle["outputs"] = {}
    bundle.pop("answer", None)
    bundle["memory"]["recall"] = {"artifact": ARTIFACT, "revision": revision, "digest": digest, "content": content}
    return bundle


def revision_1_bundle():
    return first_bundle(REVISION_1_TEXT, 1, REVISION_1)


def new_name_bundle():
    """Return the bundle of a first launch whose memory recall names team-lessons with no revision.

    The memory is as the kernel writes it for a new name: a revision of 0, no
    digest and no content (BoundMemory in internal/kernel/memory.go, and the
    bundle field memory in internal/kernel/sqlite.go).
    """
    bundle = first_bundle()
    bundle["memory"]["recall"] = {"artifact": ARTIFACT, "revision": 0, "digest": "", "content": ""}
    return bundle


# A reply for a new name that deals with each comment and each correction of
# the sample folder: with no earlier lesson they are all new. It makes one
# new lesson of f-12 and f-16 and sets the other seven aside.
FIRST_DRAFT = {
    "new_lessons": [new_lesson(["f-12", "f-16"])],
    "set_aside": [{"record": r, "reason": ASIDE} for r in ("f-2", "f-4", "f-5", "f-6", "f-7", "f-10", "f-15")],
}


# The output of an earlier launch of distill against revision 2, by
# assumption A16: it kept both lessons and gave its new lesson lesson-5.
EARLIER_OUTPUT = {
    "workflow": WORKFLOW,
    "artifact": ARTIFACT,
    "reply": {**copy.deepcopy(GOOD), "new_lessons": [new_lesson(["f-12", "f-16"], id="lesson-5")]},
    "highest": 5,
}


def revise_bundle(comment=COMMENT):
    """Return the bundle of a launch of distill after the answer revise at the gate review."""
    bundle = first_bundle()
    bundle["outputs"] = {"distill": copy.deepcopy(EARLIER_OUTPUT)}
    bundle["answer"] = {"step": "review", "answer": "revise", "comment": comment}
    return bundle


def reader(changed=None):
    """Return a function that reads one file of the sample folder by its path; changed maps a path to another text."""
    changed = changed or {}

    def read_file(path):
        if path in changed:
            return changed[path]
        return (FOLDER / path).read_text()

    return read_file


def message(role, content):
    return {"role": role, "content": content, "usage": {"input": 0, "output": 0, "cache_read": 0, "cache_write": 0}}


class FakeChat:
    """A stand-in for loom_role.chat.Chat, with a model that follows a script of turns.

    A turn is what the model gives in one model call: a text, which ends its
    reply to a request, or a list of tool calls. A tool call is a pair, the
    name of the tool and its arguments, or the triple that refused returns.
    Dagger runs each tool itself, so one user message with a tool result for
    each call follows the calls, and the model is called again. Once the
    turns are used up, the budget ran out: send gives None, and stopped says
    why.

    The step gets from the chat what Chat offers: send, messages,
    conversation and stopped. more_tools is the one addition to Chat: each
    entry is a further object whose functions the model may call, with the
    names of its functions that are not for the model.

    asked holds the text of each request of the step, so its length is the
    number of times the model was asked. offered holds the functions that
    the model may call. log holds the messages, as Chat.messages gives them.
    """

    def __init__(self, turns, model, system, *, effort, max_steps, max_tokens, tools=None, hide=(), more_tools=(), tool_names=(), wrap_up="", reserve=0):
        self.turns, self.model, self.system, self.effort = list(turns), model, system, effort
        self.offered = [name for name in getattr(tools, "functions", ()) if name not in hide]
        for more, hidden in more_tools:
            self.offered += [name for name in more.functions if name not in hidden]
        self.tool_names = list(tool_names)
        self.asked, self.log = [], []
        self.stopped = ""

    async def send(self, prompt):
        """As Chat.send: the model is called until a reply holds no tool call, and the text of that reply comes back."""
        self.asked.append(prompt)
        self.log.append(message("user", [{"kind": "text", "text": prompt}]))
        while True:
            if not self.turns:
                self.stopped = STOPPED
                return None
            turn = self.turns.pop(0)
            if isinstance(turn, str):
                self.log.append(message("assistant", [{"kind": "text", "text": turn}]))
                return turn
            first = sum(len(m["content"]) for m in self.log)
            calls, results = [], []
            for n, (name, arguments, *error) in enumerate(turn):
                call_id = f"toolu_{first + n}"
                calls.append({"kind": "tool_call", "tool": name, "arguments": copy.deepcopy(arguments), "call_id": call_id})
                results.append({"kind": "tool_result", "call_id": call_id, "errored": bool(error), "text": error[0] if error else ""})
            self.log.append(message("assistant", calls))
            self.log.append(message("user", results))

    async def messages(self):
        """As Chat.messages: every message so far, as the envelope records them."""
        return copy.deepcopy(self.log)

    async def conversation(self, name=""):
        usage = {"input": 0, "output": 0, "cache_read": 0, "cache_write": 0}
        record = {"model": self.model, "system": self.system, "tools": list(self.tool_names), "messages": copy.deepcopy(self.log), "usage": usage}
        return {"name": name, **record} if name else record


class Chats:
    """The function that makes the chat: it hands out one FakeChat with the turns of the canned replies, and keeps it."""

    def __init__(self, *replies):
        self.turns = [turn for reply in replies for turn in turns_of(reply)]
        self.made = []

    def __call__(self, model, system, **settings):
        chat = FakeChat(self.turns, model, system, **settings)
        self.made.append(chat)
        return chat

    @property
    def chat(self):
        assert len(self.made) == 1, f"the step made {len(self.made)} chats, not one"
        return self.made[0]

    def asked(self):
        """Return how many times the model was asked, over every chat the step made."""
        return sum(len(chat.asked) for chat in self.made)


async def run(bundle, *replies, changed=None):
    """Run the step distill on the bundle, with a model that gives these replies, one for each request of the step."""
    chats = Chats(*replies)
    envelope = json.loads(await step.distill(bundle, reader(changed), chats, TOOL_OBJECT, REPLY_OBJECT))
    return envelope, chats


def reply_of(envelope):
    """Return the checked reply in the output of the step."""
    return (envelope["output"] or {}).get("reply") or {}


def artifact(envelope, name):
    found = [a for a in envelope["artifacts"] if a["name"] == name]
    assert len(found) == 1, f"the envelope holds {len(found)} artifacts {name}"
    return found[0]


def lessons_of(envelope):
    return json.loads(artifact(envelope, "lessons.json")["content"])


def lesson(content, lesson_id):
    return next(item for item in content["lessons"] if item["id"] == lesson_id)


def earlier_lesson(text, lesson_id):
    return next(item for item in json.loads(text)["lessons"] if item["id"] == lesson_id)


def with_set_aside(text, records):
    """Return the text of a revision with these records added to its set_aside."""
    value = json.loads(text)
    value["set_aside"] += [{"record": record, "reason": ASIDE} for record in records]
    return json.dumps(value, indent=2) + "\n"


def decorator_name(decorator):
    """Return the name of a decorator, with or without its arguments: function for @function and @function(cache="never")."""
    node = decorator.func if isinstance(decorator, ast.Call) else decorator
    return node.attr if isinstance(node, ast.Attribute) else getattr(node, "id", None)


def module_functions():
    """Return the functions of the Dagger object of the step module distill, by their Python name.

    They are the methods that carry the mark function, in the one class of
    __init__.py that carries the mark object_type. The file is read, not
    imported, so the test runs without Dagger.
    """
    tree = ast.parse((PACKAGE / "__init__.py").read_text())
    objects = [n for n in tree.body if isinstance(n, ast.ClassDef) and any(decorator_name(d) == "object_type" for d in n.decorator_list)]
    assert len(objects) == 1, f"__init__.py of the step module distill holds {len(objects)} classes marked object_type, not one"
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
    """A test of the step distill: it fails at once when the step module is missing."""

    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)

    def assertNoModelCall(self, chats):
        self.assertEqual(chats.asked(), 0, "the step asked the model")


class TheModelGetsTheSnapshotToolsAndTheReplyTools(StepCase):
    """Requirement: The model of the distiller gets the snapshot tools and no tool of Dagger."""

    # Scenario: The conversation is made for the model, the effort and the nine tools.
    async def test_the_chat_is_made_for_opus_at_the_effort_high(self):
        _, chats = await run(first_bundle(), GOOD)
        self.assertEqual((chats.chat.model, chats.chat.effort), (MODEL, EFFORT))

    async def test_the_model_may_call_the_snapshot_tools_and_the_reply_tools_and_no_other(self):
        _, chats = await run(first_bundle(), GOOD)
        self.assertEqual(sorted(chats.chat.offered), TOOLS)

    async def test_the_record_of_the_conversation_names_the_nine_tools(self):
        envelope, _ = await run(first_bundle(), GOOD)
        self.assertEqual([sorted(c["tools"]) for c in envelope["conversations"]], [TOOLS])


class TheReplyOfTheDistillerHasASchemaThroughTheReplyTools(StepCase):
    """Requirement: The reply of the distiller has a schema through the reply tools (spec recall-workflow
    of the change migrate-workflows-to-manifests).

    The module workflows/recall/modules/distill exposes run(bundle, folder),
    hidden from the model, and the six reply tools. Python names the tools
    new_lesson and set_aside; Dagger shows them to the model as newLesson and
    setAside.
    """

    # The six reply tools by their Python names, each with its arguments in
    # the order of the spec: (name, annotation, has a default).
    TEXT, OPTIONAL = ("str", False), ("str", True)
    REPLY_TOOLS = {
        "keep": [("lesson", *TEXT)],
        "change": [("lesson", *TEXT), ("reason", *TEXT), ("observed", *OPTIONAL), ("why", *OPTIONAL),
                   ("scope", *OPTIONAL), ("text", *OPTIONAL), ("expects", *OPTIONAL)],
        "drop": [("lesson", *TEXT), ("reason", *TEXT)],
        "new_lesson": [("observed", *TEXT), ("why", *TEXT), ("scope", *TEXT), ("records", "list[str]", False),
                       ("text", *TEXT), ("expects", *TEXT), ("id", *OPTIONAL)],
        "link": [("record", *TEXT), ("lesson", *TEXT)],
        "set_aside": [("record", *TEXT), ("reason", *TEXT)],
    }

    def test_the_module_exposes_run_and_the_six_reply_tools_and_no_other_function(self):
        self.assertEqual(sorted(module_functions()), sorted(["run", *self.REPLY_TOOLS]))

    def test_run_takes_the_bundle_and_the_folder(self):
        run_function = module_functions().get("run")
        self.assertIsNotNone(run_function, "the step module distill has no function run")
        self.assertEqual([name for name, _, _ in parameters(run_function)], ["bundle", "folder"])

    def test_each_reply_tool_takes_the_arguments_of_the_spec(self):
        functions = module_functions()
        for name, want in self.REPLY_TOOLS.items():
            with self.subTest(tool=name):
                self.assertIn(name, functions, f"the step module distill has no reply tool {name}")
                self.assertEqual(parameters(functions[name]), want)

    # The role hides run, so the model sees only the six reply tools of the module.
    def test_the_functions_that_the_step_hides_leave_only_the_six_reply_tools(self):
        hidden = tuple(step.NOT_TOOLS)
        offered = [name for name in RecallModule.functions if name not in hidden]
        self.assertEqual(sorted(offered), sorted(REPLY_TOOLS))


class TheStepReadsTheReplyFromTheCalls(StepCase):
    """Requirement: The step reads the reply from the calls of the reply tools."""

    ASIDE_ALL = [("setAside", {"record": record, "reason": ASIDE}) for record in ("f-5", "f-7", "f-12", "f-15", "f-16")]
    CHANGE = "The year of a study comes from the study and from its data sheet."
    NEW_TEXT = "Take the year and the numbers of a study from the study or its data sheet."

    # Scenario: A change gives only the fields that it changes.
    async def test_a_change_gives_only_the_fields_that_it_changes(self):
        calls = [
            ("keep", {"lesson": "lesson-1"}),
            ("change", {"lesson": "lesson-2", "reason": self.CHANGE, "text": self.NEW_TEXT}),
            *self.ASIDE_ALL,
        ]
        envelope, _ = await run(first_bundle(), [calls, CLOSING])
        self.assertEqual(
            reply_of(envelope).get("decisions"),
            [
                {"lesson": "lesson-1", "decision": "keep"},
                {"lesson": "lesson-2", "decision": "change", "reason": self.CHANGE, "text": self.NEW_TEXT},
            ],
        )

    async def test_a_lesson_keeps_each_field_that_its_change_does_not_give(self):
        calls = [
            ("keep", {"lesson": "lesson-1"}),
            ("change", {"lesson": "lesson-2", "reason": self.CHANGE, "text": self.NEW_TEXT}),
            *self.ASIDE_ALL,
        ]
        envelope, _ = await run(first_bundle(), [calls, CLOSING])
        self.assertEqual(lesson(lessons_of(envelope), "lesson-2"), {**earlier_lesson(REVISION_2_TEXT, "lesson-2"), "text": self.NEW_TEXT})

    # Scenario: A new lesson gives its records as a list. f-14 is a gate
    # answer of the sample folder: a new lesson names any record of the
    # frozen file.
    async def test_a_new_lesson_gives_its_records_as_a_list_and_no_id(self):
        texts = {
            "observed": "A comment said that a claim holds only for some houses, and the plan was approved without it.",
            "why": "The writer gave a claim without the house that it holds for.",
            "scope": "The step write of deep-research, for each claim on a house.",
            "text": "Say for which house a claim holds.",
            "expects": "No comment that a claim holds only for some houses.",
        }
        calls = [
            ("keep", {"lesson": "lesson-1"}),
            ("keep", {"lesson": "lesson-2"}),
            ("newLesson", {**texts, "records": ["f-12", "f-14"]}),
            *[("setAside", {"record": record, "reason": ASIDE}) for record in ("f-5", "f-7", "f-15", "f-16")],
        ]
        envelope, _ = await run(first_bundle(), [calls, CLOSING])
        # The call gave no id, so code gives the next free one: lesson-5.
        self.assertEqual(reply_of(envelope).get("new_lessons"), [{"id": "lesson-5", **texts, "records": ["f-12", "f-14"]}])

    # Scenario: A call that Dagger refused is not part of the reply. The
    # model calls drop with no reason, reads the error of Dagger in the tool
    # result, and calls drop again in its next model call.
    async def test_a_call_that_dagger_refused_is_not_part_of_the_reply(self):
        reason = "No run since revision 1 had a table."
        first = [
            ("keep", {"lesson": "lesson-1"}),
            ("keep", {"lesson": "lesson-2"}),
            refused("drop", {"lesson": "lesson-3"}),
            ("keep", {"lesson": "lesson-4"}),
            *[("setAside", {"record": record, "reason": ASIDE}) for record in ("f-10", "f-12", "f-15", "f-16")],
        ]
        second = [("drop", {"lesson": "lesson-3", "reason": reason})]
        envelope, chats = await run(revision_1_bundle(), [first, second, CLOSING])
        self.assertEqual(envelope["outcome"], "done", envelope["error"])
        self.assertEqual(len(chats.chat.asked), 1, "the reply did not pass the check at once")
        decisions = [entry for entry in reply_of(envelope).get("decisions") or [] if entry["lesson"] == "lesson-3"]
        self.assertEqual(decisions, [{"lesson": "lesson-3", "decision": "drop", "reason": reason}])

    async def test_a_refused_call_in_the_same_model_call_is_not_part_of_the_reply(self):
        reason = "No run since revision 1 had a table."
        calls = [
            ("keep", {"lesson": "lesson-1"}),
            ("keep", {"lesson": "lesson-2"}),
            refused("drop", {"lesson": "lesson-3"}),
            ("drop", {"lesson": "lesson-3", "reason": reason}),
            ("keep", {"lesson": "lesson-4"}),
            *[("setAside", {"record": record, "reason": ASIDE}) for record in ("f-10", "f-12", "f-15", "f-16")],
        ]
        envelope, _ = await run(revision_1_bundle(), [calls, CLOSING])
        self.assertEqual(envelope["outcome"], "done", envelope["error"])
        decisions = [entry for entry in reply_of(envelope).get("decisions") or [] if entry["lesson"] == "lesson-3"]
        self.assertEqual(decisions, [{"lesson": "lesson-3", "decision": "drop", "reason": reason}])

    # The requirement: the step reads the arguments from the calls of the
    # conversation. The model reads the folder with the snapshot tools
    # first, and those calls are no part of the reply.
    async def test_a_call_of_a_snapshot_tool_is_not_part_of_the_reply(self):
        turns = [
            [("files", {})],
            [("read", {"path": "snapshot.json"}), ("search", {"text": "f-15"})],
            calls_of(GOOD),
            CLOSING,
        ]
        envelope, chats = await run(first_bundle(), turns)
        self.assertEqual(envelope["outcome"], "done", envelope["error"])
        self.assertEqual(len(chats.chat.asked), 1, "the reply did not pass the check at once")
        self.assertEqual(reply_of(envelope), with_ids(GOOD, "lesson-5"))

    # The model may spread its calls of the reply tools over several model
    # calls of one request: together they are one reply, in their order.
    async def test_the_calls_of_several_model_calls_after_one_request_are_one_reply(self):
        calls = calls_of(GOOD)  # two keeps, one new lesson, one link and two records set aside
        turns = [calls[:1], [("read", {"path": "snapshot.json"})], calls[1:3], calls[3:4], calls[4:], CLOSING]
        envelope, chats = await run(first_bundle(), turns)
        self.assertEqual(envelope["outcome"], "done", envelope["error"])
        self.assertEqual(len(chats.chat.asked), 1, "the reply did not pass the check at once")
        self.assertEqual(reply_of(envelope), with_ids(GOOD, "lesson-5"))


class NoMemoryEndsTheStep(StepCase):
    """Requirement: The step ends before a model call when the run bound no memory."""

    # Done when: the step ends as invalid with no model call for a bundle with no memory.
    async def test_a_bundle_with_no_memory_ends_as_invalid_with_the_flag_named(self):
        # Scenario: A run with no memory flag ends as invalid
        # Fails when: the error of a bundle with no field memory does not name
        # the flag --memory recall=<project artifact>, or the step asks the model.
        bundle = first_bundle()
        del bundle["memory"]
        envelope, chats = await run(bundle, GOOD)
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertIn(MEMORY_FLAG, envelope["error"])
        self.assertNoModelCall(chats)
        self.assertEqual(envelope["artifacts"], [])

    async def test_a_bundle_with_other_memory_only_ends_as_invalid_with_the_flag_named(self):
        # Scenario: A run with no memory flag ends as invalid
        # Fails when: the error of a bundle whose field memory holds no memory
        # recall does not name the flag --memory recall=<project artifact>.
        bundle = first_bundle()
        bundle["memory"] = {}
        envelope, chats = await run(bundle, GOOD)
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertIn(MEMORY_FLAG, envelope["error"])
        self.assertNoModelCall(chats)
        self.assertEqual(envelope["artifacts"], [])

    async def test_a_bundle_with_the_recall_under_the_old_field_slots_ends_as_invalid(self):
        # Scenario: A run with no memory flag ends as invalid
        # Fails when: the step still reads its project artifact from the old
        # bundle field slots, and asks the model.
        bundle = first_bundle()
        bundle["slots"] = bundle.pop("memory")
        envelope, chats = await run(bundle, GOOD)
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertIn(MEMORY_FLAG, envelope["error"])
        self.assertNoModelCall(chats)
        self.assertEqual(envelope["artifacts"], [])


class NoNewRecordEndsTheStep(StepCase):
    """Requirement: With no new record the run ends well, before a model call."""

    ALL_NAMED = ["f-5", "f-7", "f-12", "f-15", "f-16"]

    # Scenario: A snapshot with no new record ends the step as escalate.
    async def test_a_snapshot_whose_records_are_all_named_ends_as_escalate(self):
        envelope, chats = await run(first_bundle(with_set_aside(REVISION_2_TEXT, self.ALL_NAMED)), GOOD)
        self.assertEqual((envelope["outcome"], envelope["error"]), ("escalate", ""))
        self.assertNoModelCall(chats)
        self.assertEqual(envelope["artifacts"], [])

    async def test_the_step_says_that_nothing_is_new_and_names_the_workflow_and_the_lessons(self):
        envelope, _ = await run(first_bundle(with_set_aside(REVISION_2_TEXT, self.ALL_NAMED)), GOOD)
        self.assertEqual(
            envelope["output"],
            {"says": f"No comment and no correction of the workflow {WORKFLOW} is new, so {ARTIFACT} stays as it is."},
        )

    # Scenario: A snapshot with accepts only ends the step as escalate.
    async def test_a_snapshot_with_accepts_and_ratings_only_ends_as_escalate(self):
        frozen = copy.deepcopy(FROZEN)
        frozen["feedback"] = [f for f in frozen["feedback"] if f["kind"] in ("accept", "rating")]
        envelope, chats = await run(first_bundle(), GOOD, changed={"snapshot.json": json.dumps(frozen)})
        self.assertEqual(envelope["outcome"], "escalate")
        self.assertIn(WORKFLOW, envelope["output"]["says"])
        self.assertNoModelCall(chats)
        self.assertEqual(envelope["artifacts"], [])


class UnreadableSnapshotEndsTheStep(StepCase):
    """Requirement: The step ends before a model call when it cannot read the snapshot."""

    async def test_a_snapshot_with_no_list_of_feedback_ends_as_invalid_and_not_as_nothing_new(self):
        # Scenario: A snapshot that cannot be read ends the step as invalid
        no_list = [{k: v for k, v in FROZEN.items() if k != "feedback"}] + [{**FROZEN, "feedback": f} for f in (None, {}, "f-1")]
        for text in ["no JSON", "[]", "{}", *map(json.dumps, no_list)]:
            with self.subTest(snapshot=text[-60:]):
                envelope, chats = await run(first_bundle(), GOOD, changed={"snapshot.json": text})
                self.assertEqual(envelope["outcome"], "invalid")
                self.assertIn("snapshot.json", envelope["error"])
                self.assertNoModelCall(chats)
                self.assertEqual(envelope["artifacts"], [])


class UnreadableLessonsEndTheStep(StepCase):
    """Requirement: The step ends before a model call when it cannot read the earlier lessons."""

    async def test_earlier_lessons_that_are_not_json_end_as_invalid_with_the_memory_named(self):
        # Scenario: Earlier lessons that are not JSON end the step as invalid
        # Fails when: the error does not name the memory recall, or the step
        # asks the model.
        envelope, chats = await run(first_bundle("These are my lessons."), GOOD)
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertIn("memory recall", envelope["error"])
        self.assertNoModelCall(chats)
        self.assertEqual(envelope["artifacts"], [])


class TheReplyIsChecked(StepCase):
    """Requirement: The reply of the distiller is checked before it counts."""

    # Scenario: A failed reply goes back once.
    # Done when: the step asks the model twice after a reply that leaves a record out.
    async def test_a_reply_that_leaves_a_correction_out_goes_back_once(self):
        envelope, chats = await run(first_bundle(), NO_F15, GOOD)
        self.assertEqual(len(chats.chat.asked), 2)
        self.assertEqual(envelope["outcome"], "done")

    async def test_the_second_request_names_the_correction_left_out(self):
        _, chats = await run(first_bundle(), NO_F15, GOOD)
        self.assertEqual(len(chats.chat.asked), 2)
        self.assertRegex(chats.chat.asked[1], r"(?<![\w-])f-15(?![\w-])")

    # Scenario: Only the calls after the second request count. The first
    # reply leaves f-15 out. A reply that held the calls of both requests
    # would hold two decisions for each lesson.
    async def test_only_the_calls_after_the_second_request_count(self):
        first = {
            "decisions": GOOD["decisions"],
            "new_lessons": [new_lesson(["f-12", "f-16"], text="Name the house of each claim.")],
            "set_aside": [{"record": record, "reason": "It is the view of one reader."} for record in ("f-5", "f-7")],
        }
        envelope, chats = await run(first_bundle(), first, GOOD)
        self.assertEqual(len(chats.chat.asked), 2)
        self.assertEqual(envelope["outcome"], "done", envelope["error"])
        self.assertEqual(reply_of(envelope), with_ids(GOOD, "lesson-5"))

    # Scenario: A reply with no call of a reply tool is refused (spec
    # lesson-distilling). The model reads the folder and ends with a text.
    async def test_a_reply_with_a_text_and_no_call_of_a_reply_tool_goes_back_once(self):
        envelope, chats = await run(first_bundle(), [[("files", {})], PLAIN_TEXT], GOOD)
        self.assertEqual(len(chats.chat.asked), 2)
        self.assertIn(NO_CALL, chats.chat.asked[1])
        self.assertEqual(envelope["outcome"], "done", envelope["error"])

    async def test_two_replies_with_no_call_of_a_reply_tool_end_as_invalid(self):
        envelope, chats = await run(first_bundle(), [PLAIN_TEXT], [PLAIN_TEXT], GOOD)
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertEqual(len(chats.chat.asked), 2)
        self.assertIn(NO_CALL, envelope["error"])
        self.assertEqual(envelope["artifacts"], [])

    # Scenario: Two failed replies end the step as invalid.
    async def test_two_failed_replies_end_as_invalid_with_no_artifact(self):
        envelope, chats = await run(first_bundle(), NO_F15, NO_F15, GOOD)
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertEqual(len(chats.chat.asked), 2)
        self.assertEqual(envelope["artifacts"], [])

    async def test_the_error_of_two_failed_replies_says_what_failed(self):
        envelope, _ = await run(first_bundle(), NO_F15, NO_F15)
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertRegex(envelope["error"], r"(?<![\w-])f-15(?![\w-])")

    # Scenario: A budget that runs out ends the step as limit.
    async def test_a_budget_that_runs_out_ends_as_limit_with_the_conversation(self):
        envelope, chats = await run(first_bundle())
        self.assertEqual(envelope["outcome"], "limit")
        self.assertEqual(envelope["artifacts"], [])
        self.assertEqual(len(envelope["conversations"]), 1)
        self.assertEqual(envelope["conversations"][0]["messages"], chats.chat.log)


class TheStepReturnsTheLessonsAndAReviewText(StepCase):
    """Requirement: The step returns the lessons through the memory, and a review text."""

    # Scenario: The envelope holds the two artifacts.
    # Done when: a reply that passes gives lessons.json through the memory recall, and review.md.
    async def test_the_envelope_holds_lessons_json_and_review_md_and_no_other(self):
        # Scenario: The envelope holds the two artifacts
        # Fails when: the envelope holds another artifact than lessons.json and review.md, or lacks one.
        # Guard of slice S2 of slot-to-memory: the rename leaves it as it is.
        envelope, _ = await run(first_bundle(), GOOD)
        self.assertEqual(envelope["outcome"], "done")
        self.assertEqual(sorted(a["name"] for a in envelope["artifacts"]), ["lessons.json", "review.md"])

    async def test_lessons_json_names_the_memory_recall(self):
        # Scenario: The envelope holds the two artifacts
        # Fails when: lessons.json does not name the memory recall in its field memory.
        envelope, _ = await run(first_bundle(), GOOD)
        self.assertEqual(artifact(envelope, "lessons.json").get("memory"), "recall")

    async def test_lessons_json_holds_no_old_field_slot(self):
        # Scenario: The envelope holds the two artifacts
        # Fails when: lessons.json still holds the old field slot, which the kernel does not take for memory.
        envelope, _ = await run(first_bundle(), GOOD)
        self.assertNotIn("slot", artifact(envelope, "lessons.json"))

    async def test_review_md_names_no_memory(self):
        # Scenario: The envelope holds the two artifacts
        # Fails when: review.md names a memory, in the field memory or the old field slot.
        envelope, _ = await run(first_bundle(), GOOD)
        review_md = artifact(envelope, "review.md")
        self.assertEqual((review_md.get("memory"), review_md.get("slot")), (None, None))

    # Scenario: The lessons are the next revision.
    async def test_lessons_json_holds_the_kept_lesson_and_the_new_lesson_with_its_id(self):
        # Scenario: The lessons are the next revision
        # Fails when: the list lessons of lessons.json lacks the kept lesson or the new lesson with its id.
        # Guard of slice S2 of slot-to-memory: the rename leaves it as it is.
        reply = {
            "decisions": [
                {"lesson": "lesson-1", "decision": "keep"},
                {"lesson": "lesson-2", "decision": "drop", "reason": "No correction of a year came in three runs."},
            ],
            "new_lessons": [new_lesson(["f-12", "f-16"])],
            "set_aside": [{"record": r, "reason": ASIDE} for r in ("f-5", "f-7", "f-15")],
        }
        envelope, _ = await run(first_bundle(), reply)
        content = lessons_of(envelope)
        self.assertIsInstance(content, dict)
        self.assertEqual([item["id"] for item in content["lessons"]], ["lesson-1", "lesson-5"])
        self.assertEqual(lesson(content, "lesson-1"), earlier_lesson(REVISION_2_TEXT, "lesson-1"))
        self.assertEqual(lesson(content, "lesson-5"), {"id": "lesson-5", **new_lesson(["f-12", "f-16"])})

    # Scenario: The page of the gate finds the review text.
    async def test_the_envelope_holds_the_input_of_the_page_of_the_gate(self):
        # Scenario: The page of the gate finds the review text
        # Fails when: the envelope lacks an artifact that the gate review shows (gate-link: the gate is a review with shows).
        # The gate review of the manifest of the workflow folder.
        self.assertTrue(MANIFEST.is_file(), f"the workflow folder workflows/recall has no manifest {MANIFEST.relative_to(ROOT)}")
        gate =json.loads(MANIFEST.read_text())["steps"]["review"]
        # The gate is a review: the page shows the artifacts of its shows (gate-link).
        inputs = gate["shows"]
        envelope, _ = await run(first_bundle(), GOOD)
        self.assertEqual(envelope["outcome"], "done")
        names = [a["name"] for a in envelope["artifacts"]]
        for name in inputs:
            with self.subTest(name=name):
                self.assertIn(name, names)

    # Scenario: The envelope holds the conversation.
    # Done when: the envelope holds the conversation.
    async def test_the_envelope_holds_one_conversation_with_the_model_and_its_messages(self):
        # Scenario: The envelope holds the conversation
        # Fails when: the envelope holds no conversation, or one without the name of the model and its messages.
        # Guard of slice S2 of slot-to-memory: the rename leaves it as it is.
        envelope, chats = await run(first_bundle(), GOOD)
        self.assertEqual(len(chats.chat.asked), 1, "the step did not end after one reply of the model")
        self.assertEqual(len(envelope["conversations"]), 1)
        conversation = envelope["conversations"][0]
        self.assertEqual(conversation["model"], MODEL)
        self.assertEqual(conversation["messages"], chats.chat.log)


class TheReviewTextOfAFirstDraftForANewName(StepCase):
    """Requirement: The review text shows each decision (spec lesson-distilling).

    test_review.py gives the builder of the review text no revision. Here
    the step runs with the memory as the kernel writes it for a new name.
    """

    # Scenario: A draft for a new name says that there is no earlier revision.
    async def test_a_draft_for_a_new_name_says_that_there_is_no_earlier_revision(self):
        envelope, _ = await run(new_name_bundle(), FIRST_DRAFT)
        self.assertEqual(envelope["outcome"], "done", envelope["error"])
        text = artifact(envelope, "review.md")["content"]
        self.assertIn(ARTIFACT, text)
        self.assertRegex(text, re.compile(r"no earlier revision", re.IGNORECASE))


class TheOutputHoldsTheDraft(StepCase):
    """Requirement: The output of the step holds the draft."""

    # Scenario: The output holds the reply with the ids of the new lessons.
    # Done when: the output holds the draft.
    # The earlier lessons are revision 1, whose highest id is lesson-4.
    REPLY = {
        "decisions": [{"lesson": f"lesson-{n}", "decision": "keep"} for n in range(1, 5)],
        "new_lessons": [new_lesson(["f-12"]), new_lesson(["f-16"], text="Give the noise of a heat pump at the power it runs at.")],
        "links": [{"record": "f-10", "lesson": "lesson-1"}],
        "set_aside": [{"record": "f-15", "reason": ASIDE}],
    }

    async def test_the_output_names_the_workflow_and_the_project_artifact(self):
        envelope, _ = await run(revision_1_bundle(), self.REPLY)
        output = envelope["output"] or {}
        self.assertEqual((output.get("workflow"), output.get("artifact")), (WORKFLOW, ARTIFACT))

    async def test_the_output_holds_the_decisions_the_links_and_the_records_set_aside(self):
        envelope, _ = await run(revision_1_bundle(), self.REPLY)
        reply = (envelope["output"] or {}).get("reply") or {}
        for name in ("decisions", "links", "set_aside"):
            with self.subTest(name=name):
                self.assertEqual(reply.get(name), self.REPLY[name])

    async def test_the_output_holds_the_new_lessons_with_the_ids_lesson_5_and_lesson_6(self):
        envelope, _ = await run(revision_1_bundle(), self.REPLY)
        reply = (envelope["output"] or {}).get("reply") or {}
        expected = [{"id": "lesson-5", **self.REPLY["new_lessons"][0]}, {"id": "lesson-6", **self.REPLY["new_lessons"][1]}]
        self.assertEqual(reply.get("new_lessons"), expected)

    async def test_the_output_holds_the_highest_number_6(self):
        envelope, _ = await run(revision_1_bundle(), self.REPLY)
        self.assertEqual((envelope["output"] or {}).get("highest"), 6)


class TheStepWritesTheQuestionOfTheGate(StepCase):
    """Requirement: The gate asks with the words of the step."""

    async def asks(self, bundle, answer) -> dict:
        envelope, _ = await run(bundle, answer)
        asks = (envelope["output"] or {}).get("asks")
        self.assertIsInstance(asks, dict)
        self.assertEqual(sorted(asks), ["text", "title"])
        return asks

    # Scenario: The question names the workflow and the lessons.
    async def test_the_title_names_the_workflow_and_what_is_new(self):
        asks = await self.asks(revision_1_bundle(), TheOutputHoldsTheDraft.REPLY)
        self.assertEqual(asks["title"], f"{WORKFLOW}: 2 new lessons. Is that right?")

    async def test_the_text_says_what_each_answer_does(self):
        asks = await self.asks(revision_1_bundle(), TheOutputHoldsTheDraft.REPLY)
        for words in ("4 new comments and corrections", "review.md", f'"approve" makes them count: each later run of {WORKFLOW} that is bound to {ARTIFACT} reads them.', '"revise"', "your comment", "at most three drafts"):
            with self.subTest(words=words):
                self.assertIn(words, asks["text"])

    async def test_the_title_counts_changed_and_dropped_lessons(self):
        asks = await self.asks(revise_bundle(), ARevisedDraftComesFromTheBoundRevision.REPLY)
        self.assertEqual(asks["title"], f"{WORKFLOW}: 1 new lesson, 1 dropped. Is that right?")

    # Scenario: No lesson changes.
    async def test_the_title_says_when_no_lesson_changes(self):
        reply = {
            "decisions": [{"lesson": f"lesson-{n}", "decision": "keep"} for n in range(1, 5)],
            "set_aside": [{"record": r, "reason": ASIDE} for r in ("f-10", "f-12", "f-15", "f-16")],
        }
        asks = await self.asks(revision_1_bundle(), reply)
        self.assertEqual(asks["title"], f"{WORKFLOW}: no lesson changes. Is that right?")


class CodeWritesTheWhys(StepCase):
    """Requirement: Code writes the why of each artifact."""

    # Scenario: The why of a first draft says what it was distilled from.
    async def test_the_why_names_the_workflow_the_new_records_and_the_lessons(self):
        # Four new records of the workflow choice: revision 2 with f-5 set
        # aside leaves f-7, f-12, f-15 and f-16 new.
        frozen = copy.deepcopy(FROZEN)
        frozen["workflow"] = "choice"
        reply = {
            "decisions": [{"lesson": "lesson-1", "decision": "keep"}, {"lesson": "lesson-2", "decision": "keep"}],
            "new_lessons": [new_lesson(["f-7", "f-12", "f-15", "f-16"])],
        }
        bundle = first_bundle(with_set_aside(REVISION_2_TEXT, ["f-5"]), workflow="choice")
        envelope, _ = await run(bundle, reply, changed={"snapshot.json": json.dumps(frozen)})
        why = artifact(envelope, "lessons.json").get("why") or ""
        self.assertIn("choice", why)
        self.assertRegex(why, r"\b(4|four) new records?\b")
        self.assertRegex(why, r"\b(1|one) new lessons?\b")
        self.assertRegex(why, r"\b(2|two) kept\b")

    # Scenario: The why gives the reason of a change and of a drop.
    async def test_the_why_gives_the_reason_of_a_change_and_of_a_drop_with_the_ids(self):
        change = "The year of a study comes from the study and from its data sheet."
        drop = "No run since revision 1 had a table."
        reply = {
            "decisions": [
                {"lesson": "lesson-1", "decision": "keep"},
                {"lesson": "lesson-2", "decision": "change", "reason": change, "text": "Take the year and the numbers of a study from the study or its data sheet."},
                {"lesson": "lesson-3", "decision": "drop", "reason": drop},
                {"lesson": "lesson-4", "decision": "keep"},
            ],
            "set_aside": [{"record": r, "reason": ASIDE} for r in ("f-10", "f-12", "f-15", "f-16")],
        }
        envelope, _ = await run(revision_1_bundle(), reply)
        why = artifact(envelope, "lessons.json").get("why") or ""
        for text in ("lesson-2", change, "lesson-3", drop):
            with self.subTest(text=text):
                self.assertIn(text, why)

    # Scenario: Each artifact has a why.
    # Done when: a why for each artifact.
    async def test_lessons_json_and_review_md_each_hold_a_why_that_is_not_empty(self):
        envelope, _ = await run(first_bundle(), GOOD)
        for name in ("lessons.json", "review.md"):
            with self.subTest(name=name):
                why = artifact(envelope, name).get("why")
                self.assertIsInstance(why, str)
                self.assertTrue(why.strip(), f"the why of {name} is empty")


class ARevisedDraftComesFromTheBoundRevision(StepCase):
    """Requirement: A revise gives a new draft from the same earlier lessons."""

    # The new reply drops lesson-2, which the earlier draft kept, and keeps
    # the new lesson of the earlier draft under its id.
    REPLY = {
        "decisions": [
            {"lesson": "lesson-1", "decision": "keep"},
            {"lesson": "lesson-2", "decision": "drop", "reason": "It holds for the step research only, and lesson-1 covers it."},
        ],
        "new_lessons": [new_lesson(["f-12", "f-16"], id="lesson-5")],
        "set_aside": [{"record": r, "reason": ASIDE} for r in ("f-5", "f-7", "f-15")],
    }

    # Scenario: A revised draft is built from the bound revision.
    async def test_a_revised_draft_holds_the_bound_lessons_and_not_the_dropped_one(self):
        envelope, _ = await run(revise_bundle(), self.REPLY)
        content = lessons_of(envelope)
        self.assertEqual([item["id"] for item in content["lessons"]], ["lesson-1", "lesson-5"])
        self.assertEqual(lesson(content, "lesson-1"), earlier_lesson(REVISION_2_TEXT, "lesson-1"))

    async def test_a_revised_draft_returns_lessons_json_and_review_md_again(self):
        envelope, _ = await run(revise_bundle(), self.REPLY)
        self.assertEqual(sorted(a["name"] for a in envelope["artifacts"]), ["lessons.json", "review.md"])

    # Scenario: The why of a revised draft holds the comment.
    async def test_each_why_of_a_revised_draft_names_the_revise_and_holds_the_comment(self):
        envelope, _ = await run(revise_bundle(), self.REPLY)
        for name in ("lessons.json", "review.md"):
            with self.subTest(name=name):
                why = artifact(envelope, name).get("why") or ""
                self.assertRegex(why, r"\brevised?\b")
                self.assertIn(COMMENT, why)


if __name__ == "__main__":
    unittest.main()
