"""Run with: python3 -m unittest discover -s modules/recall/tests

The step distill (spec recall-workflow of the change add-recall, assumptions
A14 to A17 of its design). No test needs Dagger, and no test calls a model.

The step step.distill takes the bundle, a function that reads one file of
the snapshot folder by its path, a function that makes the chat, and the
object whose functions the model may call. The chat is a stand-in whose
model gives canned replies, as in modules/choice/tests/test_step.py. The
folder is internal/kernel/testdata/sample-snapshot. It learns from
deep-research. Its project artifact team-lessons has two revisions:
revision 1 holds lesson-1 to lesson-4, revision 2 holds lesson-1 and
lesson-2, the link of f-10 to lesson-1, and f-6 set aside. Against revision
2 the new records are f-5, f-7, f-12, f-15 and f-16; against revision 1
they are f-10, f-12, f-15 and f-16. The highest id in use is lesson-4. The
bundle is a copy of cmd/loom/testdata/sample-bundle.json, changed in memory
to the bundle of a launch of distill. A test that needs another case
changes a copy of a file in memory.
"""

import copy
import json
import re
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src" / "recall"))
sys.path.insert(0, str(Path(__file__).parents[2] / "role" / "src"))  # the shared package loom_role

import step  # noqa: E402
from topology import TOPOLOGY  # noqa: E402

ROOT = Path(__file__).parents[3]
FOLDER = ROOT / "internal" / "kernel" / "testdata" / "sample-snapshot"
BUNDLE = json.loads((ROOT / "cmd" / "loom" / "testdata" / "sample-bundle.json").read_text())
FROZEN = json.loads((FOLDER / "snapshot.json").read_text())

WORKFLOW = "deep-research"
ARTIFACT = "team-lessons"
REVISION_1 = "5e8737e08c542990cf698d1e2e5ec230554595001b6c0db8ab90c7730891b0da"
REVISION_2 = "c23bb0848a54cb6b27c19f1b1fde329fd05b9b31c3d00f484bbf36def8a0a12b"
REVISION_1_TEXT = (FOLDER / "artifacts" / REVISION_1).read_text()
REVISION_2_TEXT = (FOLDER / "artifacts" / REVISION_2).read_text()

# The spec: the model of the distiller, its effort and its three tools.
MODEL = "claude-opus-5-5"
EFFORT = "high"
TOOLS = ["files", "read", "search"]
SLOT_FLAG = "--slot recall=<project artifact>"
COMMENT = "Merge the two lessons on the store"

# What the model says when its budget ran out.
STOPPED = "the cap on model calls was reached"


class SnapshotTools:
    """A stand-in for the object of modules/snapshot over the folder: the functions that the model may call."""

    functions = ("files", "read", "search")


TOOL_OBJECT = SnapshotTools()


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


def first_bundle(content=REVISION_2_TEXT, revision=2, digest=REVISION_2, workflow=WORKFLOW):
    """Return the bundle of a first launch of distill whose slot recall binds team-lessons with this content."""
    bundle = copy.deepcopy(BUNDLE)
    bundle["step"] = "distill"
    bundle["input"] = {"question": workflow}
    bundle["outputs"] = {}
    bundle.pop("answer", None)
    bundle["slots"]["recall"] = {"artifact": ARTIFACT, "revision": revision, "digest": digest, "content": content}
    return bundle


def revision_1_bundle():
    return first_bundle(REVISION_1_TEXT, 1, REVISION_1)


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


class FakeChat:
    """A stand-in for chat.Chat, with a model that gives canned replies.

    A reply is a JSON value, which the model gives as its text. Once the
    replies are used up, the budget ran out: send gives None, and stopped
    says why. asked holds the text of each request, so its length is the
    number of times the model was asked.
    """

    def __init__(self, replies, model, system, *, effort, max_steps, max_tokens, tools=None, hide=(), tool_names=(), wrap_up="", reserve=0):
        self.replies, self.model, self.system, self.effort = list(replies), model, system, effort
        self.tools, self.hide, self.tool_names = tools, tuple(hide), list(tool_names)
        self.asked, self.messages = [], []
        self.stopped = ""

    async def send(self, prompt):
        self.asked.append(prompt)
        self.messages.append({"role": "user", "content": [{"kind": "text", "text": prompt}]})
        if not self.replies:
            self.stopped = STOPPED
            return None
        text = json.dumps(self.replies.pop(0))
        self.messages.append({"role": "assistant", "content": [{"kind": "text", "text": text}]})
        return text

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

    def asked(self):
        """Return how many times the model was asked, over every chat the step made."""
        return sum(len(chat.asked) for chat in self.made)


async def run(bundle, *replies, changed=None):
    """Run the step distill on the bundle, with a model that gives these replies."""
    chats = Chats(*replies)
    envelope = json.loads(await step.distill(bundle, reader(changed), chats, TOOL_OBJECT))
    return envelope, chats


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


class StepCase(unittest.IsolatedAsyncioTestCase):
    def assertNoModelCall(self, chats):
        self.assertEqual(chats.asked(), 0, "the step asked the model")


class TheModelGetsTheSnapshotTools(StepCase):
    """Requirement: The model of the distiller gets the snapshot tools and no tool of Dagger."""

    # Scenario: The conversation is made for the model, the effort and the three tools.
    async def test_the_chat_is_made_for_opus_at_the_effort_high(self):
        _, chats = await run(first_bundle(), GOOD)
        self.assertEqual((chats.chat.model, chats.chat.effort), (MODEL, EFFORT))

    async def test_the_chat_gets_the_snapshot_tools_with_none_hidden(self):
        _, chats = await run(first_bundle(), GOOD)
        self.assertIs(chats.chat.tools, TOOL_OBJECT)
        self.assertEqual(chats.chat.hide, ())

    async def test_the_record_of_the_conversation_names_files_read_and_search(self):
        envelope, _ = await run(first_bundle(), GOOD)
        self.assertEqual([sorted(c["tools"]) for c in envelope["conversations"]], [TOOLS])


class NoSlotEndsTheStep(StepCase):
    """Requirement: The step ends before a model call when the run bound no slot."""

    # Scenario: A run with no slot flag ends as invalid.
    # Done when: the step ends as invalid with no model call for a bundle with no slot.
    async def test_a_bundle_with_no_slots_ends_as_invalid_with_the_flag_named(self):
        bundle = first_bundle()
        del bundle["slots"]
        envelope, chats = await run(bundle, GOOD)
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertIn(SLOT_FLAG, envelope["error"])
        self.assertNoModelCall(chats)
        self.assertEqual(envelope["artifacts"], [])

    async def test_a_bundle_with_other_slots_only_ends_as_invalid_with_the_flag_named(self):
        bundle = first_bundle()
        bundle["slots"] = {}
        envelope, chats = await run(bundle, GOOD)
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertIn(SLOT_FLAG, envelope["error"])
        self.assertNoModelCall(chats)
        self.assertEqual(envelope["artifacts"], [])


class NoNewRecordEndsTheStep(StepCase):
    """Requirement: The step ends before a model call when no record is new."""

    # Scenario: A snapshot with no new record ends the step as invalid.
    # Done when: the step ends as invalid with no model call for a snapshot with no new record.
    async def test_a_snapshot_whose_records_are_all_named_ends_as_invalid(self):
        bundle = first_bundle(with_set_aside(REVISION_2_TEXT, ["f-5", "f-7", "f-12", "f-15", "f-16"]))
        envelope, chats = await run(bundle, GOOD)
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertNoModelCall(chats)
        self.assertEqual(envelope["artifacts"], [])

    async def test_the_error_says_that_nothing_is_new_and_names_the_workflow(self):
        bundle = first_bundle(with_set_aside(REVISION_2_TEXT, ["f-5", "f-7", "f-12", "f-15", "f-16"]))
        envelope, _ = await run(bundle, GOOD)
        error = envelope["error"]
        self.assertEqual(envelope["outcome"], "invalid")
        for word in ("comment", "correction", "new", WORKFLOW):
            with self.subTest(word=word):
                self.assertIn(word, error)

    # Scenario: A snapshot with accepts only ends the step as invalid.
    async def test_a_snapshot_with_accepts_and_ratings_only_ends_as_invalid(self):
        frozen = copy.deepcopy(FROZEN)
        frozen["feedback"] = [f for f in frozen["feedback"] if f["kind"] in ("accept", "rating")]
        envelope, chats = await run(first_bundle(), GOOD, changed={"snapshot.json": json.dumps(frozen)})
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertIn(WORKFLOW, envelope["error"])
        self.assertNoModelCall(chats)
        self.assertEqual(envelope["artifacts"], [])


class UnreadableLessonsEndTheStep(StepCase):
    """Requirement: The step ends before a model call when it cannot read the earlier lessons."""

    # Scenario: Earlier lessons that are not JSON end the step as invalid.
    async def test_earlier_lessons_that_are_not_json_end_as_invalid_with_the_slot_named(self):
        envelope, chats = await run(first_bundle("These are my lessons."), GOOD)
        self.assertEqual(envelope["outcome"], "invalid")
        self.assertIn("slot recall", envelope["error"])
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
        self.assertEqual(envelope["conversations"][0]["messages"], chats.chat.messages)


class TheStepReturnsTheLessonsAndAReviewText(StepCase):
    """Requirement: The step returns the lessons through the slot, and a review text."""

    # Scenario: The envelope holds the two artifacts.
    # Done when: a reply that passes gives lessons.json through the slot recall, and review.md.
    async def test_the_envelope_holds_lessons_json_and_review_md_and_no_other(self):
        envelope, _ = await run(first_bundle(), GOOD)
        self.assertEqual(envelope["outcome"], "done")
        self.assertEqual(sorted(a["name"] for a in envelope["artifacts"]), ["lessons.json", "review.md"])

    async def test_lessons_json_names_the_slot_recall_and_review_md_names_none(self):
        envelope, _ = await run(first_bundle(), GOOD)
        self.assertEqual(artifact(envelope, "lessons.json").get("slot"), "recall")
        self.assertFalse(artifact(envelope, "review.md").get("slot"), "review.md names a slot")

    # Scenario: The lessons are the next revision.
    async def test_lessons_json_holds_the_kept_lesson_and_the_new_lesson_with_its_id(self):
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
        gate = next(s for s in TOPOLOGY["steps"] if s["id"] == "review")
        inputs = next(m for m in gate["methods"] if m["kind"] == "annotate")["inputs"]
        envelope, _ = await run(first_bundle(), GOOD)
        self.assertEqual(envelope["outcome"], "done")
        names = [a["name"] for a in envelope["artifacts"]]
        for name in inputs:
            with self.subTest(name=name):
                self.assertIn(name, names)

    # Scenario: The envelope holds the conversation.
    # Done when: the envelope holds the conversation.
    async def test_the_envelope_holds_one_conversation_with_the_model_and_its_messages(self):
        envelope, chats = await run(first_bundle(), GOOD)
        self.assertEqual(len(chats.chat.asked), 1, "the step did not end after one reply of the model")
        self.assertEqual(len(envelope["conversations"]), 1)
        conversation = envelope["conversations"][0]
        self.assertEqual(conversation["model"], MODEL)
        self.assertEqual(conversation["messages"], chats.chat.messages)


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
