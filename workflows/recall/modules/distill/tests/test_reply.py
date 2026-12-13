"""Run with: python3 -m unittest discover -s workflows/recall/modules/distill/tests

The check of the reply of the distiller (spec lesson-distilling of the
change add-recall, assumptions A10 and A12 of its design). No test needs
Dagger.

The earlier lessons are lesson-1, lesson-2 and lesson-3, which name the
records f-1, f-2 and f-3. The frozen file holds those three records, the
accept f-10 and the new correction f-12. The valid reply keeps lesson-1,
changes the text of lesson-2 with a reason, drops lesson-3 with a reason and
sets f-12 aside with a reason. Each test that breaks a rule changes one part
of a copy of it, so that the rule it breaks is the only one.

The model gives its reply as calls of the six reply tools (design V1 of
the change). reply.read_calls takes the calls of one reply, each as the name
that Dagger shows the model and the arguments of the call, and returns the
reply with its four lists and the errors of the check.

An error names an id when the id stands in its text as a whole word: f-1
does not name f-12.

The suite reads the step module distill of the workflow folder
workflows/recall (change migrate-workflows-to-manifests). It finds the Python
package of the module as the one folder under src that holds step.py, and it
reads the shared package loom_role from modules/role.
"""

import copy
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
    import reply  # noqa: E402
else:
    reply = None

def lesson(lesson_id, records):
    return {
        "id": lesson_id,
        "observed": f"What was observed for {lesson_id}.",
        "why": "Why, as the distiller reads it.",
        "scope": "The reports of deep-research.",
        "records": records,
        "text": f"The text for the roles of {lesson_id}.",
        "expects": "Fewer corrections of this kind.",
    }


EARLIER = {
    "lessons": [lesson("lesson-1", ["f-1"]), lesson("lesson-2", ["f-2"]), lesson("lesson-3", ["f-3"])],
    "links": [],
    "set_aside": [],
}
NO_EARLIER = {"lessons": [], "links": [], "set_aside": []}
FROZEN = ["f-1", "f-2", "f-3", "f-10", "f-12"]  # f-10 is an accept
NEW = ["f-12"]

VALID = {
    "decisions": [
        {"lesson": "lesson-1", "decision": "keep"},
        {"lesson": "lesson-2", "decision": "change", "reason": "The text was too long.", "text": "A shorter text."},
        {"lesson": "lesson-3", "decision": "drop", "reason": "No run had the lesson."},
    ],
    "new_lessons": [],
    "links": [],
    "set_aside": [{"record": "f-12", "reason": "It fits one result only."}],
}


def new_lesson(records, **fields):
    """Return a whole new lesson of a reply, with no id, and these fields changed."""
    value = {
        "observed": "The reports cite no primary source.",
        "why": "The researcher stops at the first summary.",
        "scope": "The researcher of deep-research.",
        "records": records,
        "text": "Cite the primary source of every claim.",
        "expects": "Fewer corrections about sources.",
    }
    value.update(fields)
    return value


def valid():
    """Return a copy of the valid reply, to change in a test."""
    return copy.deepcopy(VALID)


def decision(value, lesson_id):
    """Return the decision of the reply for this lesson."""
    return next(d for d in value["decisions"] if d["lesson"] == lesson_id)


def names(error, word):
    return re.search(rf"(?<![\w-]){re.escape(word)}(?![\w-])", error) is not None


def check(value, earlier=EARLIER, frozen=FROZEN, new=NEW, draft=()):
    return reply.check(value, earlier, frozen, new, list(draft))


def read_calls(calls, earlier=EARLIER, frozen=FROZEN, new=NEW, draft=()):
    """Return the reply that these calls of the reply tools give, and the errors of its check."""
    return reply.read_calls(list(calls), earlier, frozen, new, list(draft))


ASIDE = "It fits one result only."


class DistillCase(unittest.TestCase):
    """A test of the step module distill: it fails at once when the module is missing."""

    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)


class Base(DistillCase):
    def assert_refused(self, errors, *words):
        """Assert that one error names every word."""
        self.assertTrue(
            any(all(names(e, w) for w in words) for e in errors),
            f"no error names {', '.join(words)}: {errors}",
        )

    def assert_only_about(self, errors, word):
        """Assert that the reply fails, and that every error names this id: the rest of the reply passes."""
        self.assertTrue(errors, "the reply passes the check")
        for error in errors:
            self.assertTrue(names(error, word), f"the error does not name {word}: {error}")


class TheReplyIsTheCallsOfTheReplyTools(Base):
    """Requirement: The reply is the calls of the reply tools."""

    TWO_EARLIER = {"lessons": EARLIER["lessons"][:2], "links": [], "set_aside": []}  # lesson-1 and lesson-2

    # Scenario: The calls are collected into the four lists.
    def test_the_calls_are_collected_into_the_four_lists(self):
        calls = [
            ("keep", {"lesson": "lesson-1"}),
            ("change", {"lesson": "lesson-2", "reason": "The text was too long.", "text": "A shorter text."}),
            ("newLesson", new_lesson(["f-12"])),
            ("link", {"record": "f-10", "lesson": "lesson-1"}),
            ("setAside", {"record": "f-13", "reason": ASIDE}),
        ]
        value, _ = read_calls(calls, earlier=self.TWO_EARLIER, frozen=FROZEN + ["f-13"], new=["f-12", "f-13"])
        self.assertEqual(
            value,
            {
                "decisions": [
                    {"lesson": "lesson-1", "decision": "keep"},
                    {"lesson": "lesson-2", "decision": "change", "reason": "The text was too long.", "text": "A shorter text."},
                ],
                "new_lessons": [new_lesson(["f-12"])],
                "links": [{"record": "f-10", "lesson": "lesson-1"}],
                "set_aside": [{"record": "f-13", "reason": ASIDE}],
            },
        )

    def test_the_collected_calls_pass_the_check(self):
        calls = [
            ("keep", {"lesson": "lesson-1"}),
            ("change", {"lesson": "lesson-2", "reason": "The text was too long.", "text": "A shorter text."}),
            ("newLesson", new_lesson(["f-12"])),
            ("link", {"record": "f-10", "lesson": "lesson-1"}),
            ("setAside", {"record": "f-13", "reason": ASIDE}),
        ]
        _, errors = read_calls(calls, earlier=self.TWO_EARLIER, frozen=FROZEN + ["f-13"], new=["f-12", "f-13"])
        self.assertEqual(errors, [])

    def test_each_list_holds_its_calls_in_the_order_of_the_reply(self):
        # The model gives the kinds of call in any order, and one kind more than once.
        second = new_lesson(["f-10"], text="Give the year of every study.")
        calls = [
            ("setAside", {"record": "f-13", "reason": ASIDE}),
            ("keep", {"lesson": "lesson-1"}),
            ("newLesson", new_lesson(["f-12"])),
            ("drop", {"lesson": "lesson-3", "reason": "No run had the lesson."}),
            ("link", {"record": "f-1", "lesson": "lesson-1"}),
            ("newLesson", second),
            ("change", {"lesson": "lesson-2", "reason": "The text was too long.", "text": "A shorter text."}),
        ]
        value, _ = read_calls(calls, frozen=FROZEN + ["f-13"], new=["f-12", "f-13"])
        self.assertEqual(
            value["decisions"],
            [
                {"lesson": "lesson-1", "decision": "keep"},
                {"lesson": "lesson-3", "decision": "drop", "reason": "No run had the lesson."},
                {"lesson": "lesson-2", "decision": "change", "reason": "The text was too long.", "text": "A shorter text."},
            ],
        )
        self.assertEqual(value["new_lessons"], [new_lesson(["f-12"]), second])

    # Scenario: A new lesson gives its records as a list (spec
    # recall-workflow): the entry is the arguments of the call, so a call
    # with no id gives a new lesson with no id.
    def test_a_new_lesson_of_a_call_with_no_id_holds_no_id(self):
        calls = [("newLesson", new_lesson(["f-12", "f-10"]))]
        value, _ = read_calls(calls, earlier=NO_EARLIER)
        self.assertEqual(value["new_lessons"], [new_lesson(["f-12", "f-10"])])
        self.assertNotIn("id", value["new_lessons"][0])

    def test_a_new_lesson_of_a_call_with_an_id_holds_the_id(self):
        calls = [("newLesson", new_lesson(["f-12"], id="lesson-5"))]
        value, errors = read_calls(calls, earlier=NO_EARLIER, draft=["lesson-5"])
        self.assertEqual(value["new_lessons"], [new_lesson(["f-12"], id="lesson-5")])
        self.assertEqual(errors, [])

    # Scenario: A kind of call that the reply does not hold gives an empty list.
    def test_a_kind_of_call_that_the_reply_does_not_hold_gives_an_empty_list(self):
        calls = [("newLesson", new_lesson(["f-12"])), ("setAside", {"record": "f-13", "reason": ASIDE})]
        value, errors = read_calls(calls, earlier=NO_EARLIER, frozen=["f-12", "f-13"], new=["f-12", "f-13"])
        self.assertEqual(errors, [])
        self.assertEqual((value["decisions"], value["links"]), ([], []))

    def test_calls_of_two_kinds_that_leave_a_new_record_out_are_refused(self):
        calls = [("newLesson", new_lesson(["f-12"])), ("setAside", {"record": "f-13", "reason": ASIDE})]
        _, errors = read_calls(calls, earlier=NO_EARLIER, frozen=["f-12", "f-13", "f-15"], new=["f-12", "f-13", "f-15"])
        self.assert_only_about(errors, "f-15")

    # Scenario: A reply with no call of a reply tool is refused.
    def test_a_reply_with_no_call_of_a_reply_tool_is_refused(self):
        _, errors = read_calls([])
        self.assertTrue(errors, "the reply passes the check")
        self.assertTrue(
            any("no call of a reply tool" in e for e in errors),
            f"no error says that the reply holds no call of a reply tool: {errors}",
        )

    def test_a_rule_that_the_calls_break_is_refused_with_the_lesson_named(self):
        # The check of the whole reply stays in code: Dagger checks each call alone.
        calls = [("keep", {"lesson": "lesson-1"}), ("keep", {"lesson": "lesson-3"}), ("setAside", {"record": "f-12", "reason": ASIDE})]
        _, errors = read_calls(calls)
        self.assert_only_about(errors, "lesson-2")


class TheReplyHoldsOneDecisionForEachEarlierLesson(Base):
    def test_a_reply_with_one_decision_for_each_lesson_passes(self):
        self.assertEqual(check(valid()), [])

    def test_a_list_that_the_reply_leaves_out_counts_as_empty(self):
        value = {
            "new_lessons": [new_lesson(["f-12"])],
            "set_aside": [{"record": "f-13", "reason": "It fits one result only."}],
        }
        errors = check(value, earlier=NO_EARLIER, frozen=["f-12", "f-13"], new=["f-12", "f-13"])
        self.assertEqual(errors, [])

    def test_a_lesson_with_no_decision_is_refused(self):
        value = valid()
        value["decisions"] = [d for d in value["decisions"] if d["lesson"] != "lesson-2"]
        self.assert_only_about(check(value), "lesson-2")

    def test_two_decisions_for_one_lesson_are_refused(self):
        value = valid()
        value["decisions"].append({"lesson": "lesson-1", "decision": "drop", "reason": "It changed nothing."})
        self.assert_only_about(check(value), "lesson-1")

    def test_a_decision_for_a_lesson_that_does_not_exist_is_refused(self):
        value = valid()
        value["decisions"].append({"lesson": "lesson-9", "decision": "keep"})
        self.assert_only_about(check(value), "lesson-9")

    def test_a_change_with_no_reason_is_refused(self):
        for case, reason in (("missing", None), ("empty", "")):
            with self.subTest(case):
                value = valid()
                change = decision(value, "lesson-2")
                del change["reason"]
                if reason is not None:
                    change["reason"] = reason
                errors = check(value)
                self.assert_only_about(errors, "lesson-2")
                self.assert_refused(errors, "lesson-2", "reason")

    def test_a_change_with_no_changed_field_is_refused(self):
        value = valid()
        del decision(value, "lesson-2")["text"]
        self.assert_only_about(check(value), "lesson-2")

    def test_a_drop_with_no_reason_is_refused(self):
        for case, reason in (("missing", None), ("empty", "")):
            with self.subTest(case):
                value = valid()
                drop = decision(value, "lesson-3")
                del drop["reason"]
                if reason is not None:
                    drop["reason"] = reason
                errors = check(value)
                self.assert_only_about(errors, "lesson-3")
                self.assert_refused(errors, "lesson-3", "reason")

    def test_a_decision_that_is_none_of_the_three_is_refused(self):
        value = valid()
        decision(value, "lesson-1")["decision"] = "merge"
        errors = check(value)
        self.assert_only_about(errors, "lesson-1")
        self.assert_refused(errors, "lesson-1", "keep", "change", "drop")


class TheReplyDealsWithEachNewRecord(Base):
    def test_a_record_that_is_left_out_is_refused(self):
        value = valid()
        value["set_aside"] = []
        self.assert_only_about(check(value), "f-12")

    def test_a_record_that_is_set_aside_with_a_reason_passes(self):
        value = valid()
        self.assertEqual(value["set_aside"], [{"record": "f-12", "reason": "It fits one result only."}])
        self.assertEqual(check(value), [])

    def test_a_record_that_is_linked_to_an_earlier_lesson_passes(self):
        value = valid()
        value["set_aside"] = []
        value["links"] = [{"record": "f-12", "lesson": "lesson-1"}]
        self.assertEqual(check(value), [])

    def test_a_record_in_a_new_lesson_passes(self):
        value = valid()
        value["set_aside"] = []
        value["new_lessons"] = [new_lesson(["f-12"])]
        self.assertEqual(check(value), [])

    def test_a_record_that_is_set_aside_with_no_reason_is_refused(self):
        value = valid()
        value["set_aside"] = [{"record": "f-12", "reason": ""}]
        errors = check(value)
        self.assert_only_about(errors, "f-12")
        self.assert_refused(errors, "f-12", "reason")

    def test_a_record_that_is_set_aside_and_also_used_is_refused(self):
        value = valid()
        value["links"] = [{"record": "f-12", "lesson": "lesson-1"}]
        self.assert_only_about(check(value), "f-12")

    def test_an_accept_needs_no_decision(self):
        value = valid()
        self.assertNotIn("f-10", repr(value))
        self.assertEqual(check(value), [])


class TheReplyNamesOnlyRecordsAndLessonsThatExist(Base):
    def test_a_new_lesson_with_an_unknown_record_is_refused(self):
        value = valid()
        value["new_lessons"] = [new_lesson(["f-99"])]
        self.assert_only_about(check(value), "f-99")

    def test_a_link_with_an_unknown_record_is_refused(self):
        value = valid()
        value["links"] = [{"record": "f-99", "lesson": "lesson-1"}]
        self.assert_only_about(check(value), "f-99")

    def test_a_set_aside_entry_with_an_unknown_record_is_refused(self):
        value = valid()
        value["set_aside"].append({"record": "f-99", "reason": "It fits one result only."})
        self.assert_only_about(check(value), "f-99")

    def test_a_link_to_an_unknown_lesson_is_refused(self):
        value = valid()
        value["links"] = [{"record": "f-10", "lesson": "lesson-9"}]
        self.assert_only_about(check(value), "lesson-9")

    def test_a_link_to_a_dropped_lesson_is_refused(self):
        value = valid()
        value["links"] = [{"record": "f-10", "lesson": "lesson-3"}]
        self.assert_only_about(check(value), "lesson-3")


class ANewLessonIsAddedWhole(Base):
    def test_a_whole_new_lesson_passes(self):
        value = valid()
        value["new_lessons"] = [new_lesson(["f-10"])]  # a record that is not new, such as an accept, may show a lesson
        self.assertEqual(check(value), [])

    def test_a_new_lesson_with_no_text_for_the_roles_is_refused(self):
        value = valid()
        value["new_lessons"] = [new_lesson(["f-10"], text=""), new_lesson(["f-1"])]
        errors = check(value)
        self.assertTrue(errors, "the reply passes the check")
        self.assertTrue(
            any("new lesson 1" in e and names(e, "text") for e in errors),
            f"no error names new lesson 1 and the field text: {errors}",
        )
        self.assertFalse(any("new lesson 2" in e for e in errors), f"an error names the whole new lesson 2: {errors}")

    def test_a_new_lesson_with_no_record_is_refused(self):
        value = valid()
        value["new_lessons"] = [new_lesson(["f-10"]), new_lesson([])]
        errors = check(value)
        self.assertTrue(errors, "the reply passes the check")
        self.assertTrue(
            any("new lesson 2" in e and names(e, "records") for e in errors),
            f"no error names new lesson 2 and the field records: {errors}",
        )
        self.assertFalse(any("new lesson 1" in e for e in errors), f"an error names the whole new lesson 1: {errors}")

    def test_a_new_lesson_that_lacks_any_field_is_refused(self):
        for field in ("observed", "why", "scope", "text", "expects", "records"):
            with self.subTest(field):
                value = valid()
                lacking = new_lesson(["f-10"])
                del lacking[field]
                value["new_lessons"] = [lacking]
                errors = check(value)
                self.assertTrue(
                    any("new lesson 1" in e and names(e, field) for e in errors),
                    f"no error names new lesson 1 and the field {field}: {errors}",
                )


class ANewLessonNamesAnIdOnlyToKeepItOverARevise(Base):
    def test_an_id_in_a_first_draft_is_refused(self):
        value = valid()
        value["new_lessons"] = [new_lesson(["f-10"], id="lesson-7")]
        self.assert_only_about(check(value, draft=()), "lesson-7")

    def test_the_id_of_a_new_lesson_of_the_earlier_draft_passes(self):
        value = valid()
        value["new_lessons"] = [new_lesson(["f-10"], id="lesson-5")]
        self.assertEqual(check(value, draft=["lesson-5"]), [])

    def test_the_id_of_an_earlier_lesson_is_refused(self):
        value = valid()
        value["new_lessons"] = [new_lesson(["f-10"], id="lesson-1")]
        self.assert_only_about(check(value, draft=["lesson-5"]), "lesson-1")

    def test_the_same_id_in_two_new_lessons_is_refused(self):
        value = valid()
        value["new_lessons"] = [new_lesson(["f-10"], id="lesson-5"), new_lesson(["f-1"], id="lesson-5")]
        self.assert_only_about(check(value, draft=["lesson-5"]), "lesson-5")


class TheCheckReturnsEveryError(Base):
    """Done when: an error that names the lesson or the record for each rule that the reply breaks."""

    def test_a_reply_that_breaks_three_rules_gets_an_error_for_each(self):
        value = valid()
        value["decisions"] = [d for d in value["decisions"] if d["lesson"] != "lesson-2"]
        value["set_aside"] = []
        value["links"] = [{"record": "f-99", "lesson": "lesson-1"}]
        errors = check(value)
        for word in ("lesson-2", "f-12", "f-99"):
            self.assert_refused(errors, word)


if __name__ == "__main__":
    unittest.main()
