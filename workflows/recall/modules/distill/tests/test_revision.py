"""Run with: python3 -m unittest discover -s workflows/recall/modules/distill/tests

The next revision of the recall artifact and the id of each new lesson
(spec lesson-distilling of the change add-recall, assumptions A6, A11 and
A12 of its design). No test needs Dagger.

The earlier lessons are read with earlier.earlier_lessons from a revision of
the sample snapshot folder internal/kernel/testdata/sample-snapshot, or
from a copy of one that a test changes in memory. Its project artifact
team-lessons has two revisions: revision 1 holds lesson-1 to lesson-4,
links nothing and sets f-6 aside; revision 2 holds lesson-1 and lesson-2,
the link of f-10 to lesson-1, and f-6 set aside. Code wrote both revisions,
in the form of A6: an indent of two spaces and a line break at the end.

Each reply here passes reply.check against its earlier lessons and the
records of the sample frozen file. The builder does not read the frozen
file, so a reply deals only with the records that its test needs, and the
check runs with no new record.

The suite reads the step module distill of the workflow folder
workflows/recall (change migrate-workflows-to-manifests). It finds the Python
package of the module as the one folder under src that holds step.py, and it
reads the shared package loom_role from modules/role.
"""

import copy
import json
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
    import earlier  # noqa: E402
    import revision  # noqa: E402
else:
    earlier = revision = None

from loom_role import lessons as role_lessons  # noqa: E402

FOLDER = ROOT / "internal" / "kernel" / "testdata" / "sample-snapshot"
BUNDLE = json.loads((ROOT / "cmd" / "loom" / "testdata" / "sample-bundle.json").read_text())
FROZEN = json.loads((FOLDER / "snapshot.json").read_text())

ARTIFACT = "team-lessons"
REVISION_1 = "5e8737e08c542990cf698d1e2e5ec230554595001b6c0db8ab90c7730891b0da"
REVISION_2 = "c23bb0848a54cb6b27c19f1b1fde329fd05b9b31c3d00f484bbf36def8a0a12b"
REVISION_1_TEXT = (FOLDER / "artifacts" / REVISION_1).read_text()
REVISION_2_TEXT = (FOLDER / "artifacts" / REVISION_2).read_text()

LESSON_1_TEXT = "Name the source of each claim, with a link to the page that holds it."
LESSON_2_TEXT = "Take the year and the numbers of a study from the study itself, not from a summary of it."
F6_REASON = "It asks for a shorter report once, and no other record asks for it."
FIELDS = ["id", "observed", "why", "scope", "records", "text", "expects"]  # the fields of a lesson, in the order of A6
NOTE = "The platform team reads these lessons each Friday."  # a field that a person added beside the three lists


def bundle_with(content):
    """Return the sample bundle whose memory recall binds team-lessons with this content."""
    bundle = copy.deepcopy(BUNDLE)
    bundle["memory"]["recall"] = {"artifact": ARTIFACT, "revision": 2, "digest": REVISION_2, "content": content}
    return bundle


def read(text):
    """Return the earlier lessons of a bound revision with this text."""
    return earlier.earlier_lessons(bundle_with(text))


def read_value(value):
    """Return the earlier lessons of a bound revision that is this JSON value."""
    return read(json.dumps(value, indent=2) + "\n")


NO_EARLIER = {"lessons": [], "links": [], "set_aside": []}


def read_file(path):
    """Read one file of the sample folder by its path."""
    return (FOLDER / path).read_text()


def new_lesson(records, text="Cite the primary source of every claim.", **fields):
    """Return a whole new lesson of a reply, with no id unless fields gives one."""
    value = {
        "observed": f"The reports show the problem of {records[0]}.",
        "why": "The researcher stops at the first summary.",
        "scope": "The researcher of deep-research.",
        "records": records,
        "text": text,
        "expects": "Fewer corrections about sources.",
    }
    value.update(fields)
    return value


def keep(*ids):
    return [{"lesson": lesson_id, "decision": "keep"} for lesson_id in ids]


def reply_of(decisions=(), new_lessons=(), links=(), set_aside=()):
    return {
        "decisions": list(decisions),
        "new_lessons": list(new_lessons),
        "links": list(links),
        "set_aside": list(set_aside),
    }


def build(lessons, reply, ids=()):
    """Return the next revision as its JSON text and as a JSON value."""
    text = revision.next_revision(lessons, reply, list(ids))
    return text, json.loads(text)


def lesson_of(value, lesson_id):
    return next(lesson for lesson in value["lessons"] if lesson["id"] == lesson_id)


def lesson_block(text, lesson_id):
    """Return the JSON text of one lesson in the text of a revision that code wrote, with no comma after it.

    In the form of A6 a lesson of the list lessons starts with the line "    {"
    and ends with the line "    }" or "    },".
    """
    lines = text.split("\n")
    start = lines.index(f'      "id": "{lesson_id}",') - 1
    end = next(n for n in range(start + 1, len(lines)) if lines[n] in ("    }", "    },"))
    return "\n".join(lines[start:end] + ["    }"])


def records_set_aside(value):
    return [entry["record"] for entry in value["set_aside"]]


class DistillCase(unittest.TestCase):
    """A test of the step module distill: it fails at once when the module is missing."""

    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)


class TheRecallArtifactHoldsLessonsLinksAndRecordsSetAside(DistillCase):
    """Requirement: The recall artifact holds lessons, links and records set aside."""

    def test_a_revision_that_code_builds_holds_the_three_lists(self):
        # The reply needs an earlier lesson to link a record to. The
        # earlier lessons are one lesson that a person wrote, which the reply
        # keeps, so lessons holds that lesson and the one new lesson.
        lessons = read_value({"lessons": [{"id": "lesson-1", "text": LESSON_1_TEXT}]})
        reply = reply_of(
            keep("lesson-1"),
            [new_lesson(["f-4"])],
            [{"record": "f-10", "lesson": "lesson-1"}],
            [{"record": "f-6", "reason": F6_REASON}],
        )
        _, value = build(lessons, reply, ["lesson-2"])
        self.assertIsInstance(value, dict)
        self.assertEqual(list(value), ["lessons", "links", "set_aside"])
        self.assertEqual([lesson["id"] for lesson in value["lessons"]], ["lesson-1", "lesson-2"])
        self.assertEqual(value["links"], [{"record": "f-10", "lesson": "lesson-1"}])
        self.assertEqual(value["set_aside"], [{"record": "f-6", "reason": F6_REASON}])

    # Scenario: A field of the object that code does not know stays (design
    # V2). The earlier lessons are read from the bound revision, and the
    # next revision is built from them, as the step does it.
    def test_a_field_that_a_person_added_beside_the_lists_stays_after_them(self):
        value = json.loads(REVISION_2_TEXT)
        value["note"] = NOTE
        _, built = build(read_value(value), reply_of(keep("lesson-1", "lesson-2")))
        self.assertEqual(list(built), ["lessons", "links", "set_aside", "note"])
        self.assertEqual(built["note"], NOTE)

    def test_a_field_that_is_no_text_stays_with_the_same_value(self):
        note = {"owner": "the platform team", "read on": ["2026-11-20", "2026-11-27"], "runs": 3}
        value = json.loads(REVISION_2_TEXT)
        value["note"] = note
        reply = reply_of(keep("lesson-1", "lesson-2"), [new_lesson(["f-12"])])
        _, built = build(read_value(value), reply, ["lesson-5"])
        self.assertEqual(list(built), ["lessons", "links", "set_aside", "note"])
        self.assertEqual(built["note"], note)

    def test_a_field_that_stood_before_the_lists_stands_after_them(self):
        # A person started the artifact by hand, with a note and lessons only.
        value = {"note": NOTE, "lessons": [{"id": "lesson-1", "text": LESSON_1_TEXT}]}
        _, built = build(read_value(value), reply_of(keep("lesson-1")))
        self.assertEqual(list(built), ["lessons", "links", "set_aside", "note"])
        self.assertEqual(built["note"], NOTE)

    def test_a_revision_is_written_in_the_form_of_a6(self):
        # The reply gives the fields of the new lesson in another order, and
        # one field that the contract does not name.
        reply = reply_of(
            new_lessons=[
                {
                    "text": "Take the year of a study from the study itself.",
                    "records": ["f-4"],
                    "expects": "No correction of the year of a study.",
                    "scope": "The step research of deep-research.",
                    "why": "The researcher read a summary.",
                    "confidence": "high",
                    "observed": "The report gave the wrong year for a study.",
                }
            ],
            set_aside=[{"record": "f-6", "reason": F6_REASON}],
        )
        text, _ = build(NO_EARLIER, reply, ["lesson-1"])
        self.assertEqual(
            text,
            "{\n"
            '  "lessons": [\n'
            "    {\n"
            '      "id": "lesson-1",\n'
            '      "observed": "The report gave the wrong year for a study.",\n'
            '      "why": "The researcher read a summary.",\n'
            '      "scope": "The step research of deep-research.",\n'
            '      "records": [\n'
            '        "f-4"\n'
            "      ],\n"
            '      "text": "Take the year of a study from the study itself.",\n'
            '      "expects": "No correction of the year of a study."\n'
            "    }\n"
            "  ],\n"
            '  "links": [],\n'
            '  "set_aside": [\n'
            "    {\n"
            '      "record": "f-6",\n'
            f'      "reason": "{F6_REASON}"\n'
            "    }\n"
            "  ]\n"
            "}\n",
        )

    def test_a_revision_with_every_lesson_kept_and_nothing_new_has_the_bytes_of_the_bound_revision(self):
        text, _ = build(read(REVISION_2_TEXT), reply_of(keep("lesson-1", "lesson-2")))
        self.assertEqual(text, REVISION_2_TEXT)

    def test_a_reading_role_gets_only_the_texts(self):
        # Revision 2 holds two lessons, one link and one record set aside.
        # The reply keeps both lessons, so the next revision holds the same.
        text, value = build(read(REVISION_2_TEXT), reply_of(keep("lesson-1", "lesson-2")))
        self.assertEqual((len(value["lessons"]), len(value["links"]), len(value["set_aside"])), (2, 1, 1))
        self.assertEqual(role_lessons.lessons(bundle_with(text)), [LESSON_1_TEXT, LESSON_2_TEXT])


class ALessonHoldsOnlyWhatItWasMadeWith(DistillCase):
    """Requirement: A lesson holds only what it was made with."""

    def test_a_new_lesson_holds_its_seven_fields(self):
        # The new lesson of the reply holds a field that the contract does not name.
        reply = reply_of(new_lessons=[new_lesson(["f-4"], confidence="high")])
        _, value = build(NO_EARLIER, reply, ["lesson-1"])
        self.assertEqual(sorted(value["lessons"][0]), sorted(FIELDS))
        self.assertEqual(
            value["lessons"][0],
            {"id": "lesson-1", **new_lesson(["f-4"])},
        )

    def test_a_later_link_stands_beside_the_lessons(self):
        reply = reply_of(keep("lesson-1", "lesson-2"), links=[{"record": "f-12", "lesson": "lesson-1"}])
        _, value = build(read(REVISION_2_TEXT), reply)
        self.assertIn({"record": "f-12", "lesson": "lesson-1"}, value["links"])
        self.assertEqual(lesson_of(value, "lesson-1")["records"], ["f-2", "f-3"])
        self.assertEqual(sorted(lesson_of(value, "lesson-1")), sorted(FIELDS))


class CodeBuildsTheNextRevisionFromTheDecisions(DistillCase):
    """Requirement: Code builds the next revision from the decisions."""

    def test_a_kept_lesson_is_the_same_in_both_revisions(self):
        reply = reply_of(keep("lesson-1", "lesson-2"), links=[{"record": "f-12", "lesson": "lesson-1"}])
        text, _ = build(read(REVISION_2_TEXT), reply)
        self.assertEqual(lesson_block(text, "lesson-1"), lesson_block(REVISION_2_TEXT, "lesson-1"))

    def test_a_kept_lesson_keeps_a_field_that_the_distiller_does_not_know(self):
        value = json.loads(REVISION_2_TEXT)
        first = value["lessons"][0]
        # A person adds the field note between scope and records.
        value["lessons"][0] = {}
        for key, field in first.items():
            if key == "records":
                value["lessons"][0]["note"] = "Added by hand after the run of 20 November."
            value["lessons"][0][key] = field
        _, built = build(read_value(value), reply_of(keep("lesson-1", "lesson-2")))
        lesson = lesson_of(built, "lesson-1")
        self.assertEqual(list(lesson), ["id", "observed", "why", "scope", "note", "records", "text", "expects"])
        self.assertEqual(lesson, value["lessons"][0])

    def test_a_changed_lesson_keeps_its_id_and_its_records(self):
        change = {
            "lesson": "lesson-2",
            "decision": "change",
            "reason": "The text named only the year.",
            "text": "Take every figure of a study from the study itself.",
            "records": ["f-12"],  # a change gives no records, so this field is dropped
        }
        _, value = build(read(REVISION_2_TEXT), reply_of(keep("lesson-1") + [change]))
        before = json.loads(REVISION_2_TEXT)["lessons"][1]
        self.assertEqual([lesson["id"] for lesson in value["lessons"]], ["lesson-1", "lesson-2"])
        changed = value["lessons"][1]
        self.assertEqual(list(changed), list(before))
        self.assertEqual(changed, {**before, "text": "Take every figure of a study from the study itself."})
        self.assertEqual(changed["records"], ["f-4"])

    def test_a_dropped_lesson_leaves_the_list(self):
        drop = {"lesson": "lesson-3", "decision": "drop", "reason": "No run had the lesson."}
        reply = reply_of(keep("lesson-1", "lesson-2") + [drop] + keep("lesson-4"))
        _, value = build(read(REVISION_1_TEXT), reply)
        self.assertEqual([lesson["id"] for lesson in value["lessons"]], ["lesson-1", "lesson-2", "lesson-4"])

    def test_the_new_lessons_follow_the_earlier_lessons(self):
        first = new_lesson(["f-12"], text="Give the unit of each figure.")
        second = new_lesson(["f-15"], text="Name the test that gives a number.")
        reply = reply_of(keep("lesson-1", "lesson-2"), [first, second])
        _, value = build(read(REVISION_2_TEXT), reply, ["lesson-5", "lesson-6"])
        self.assertEqual(
            [(lesson["id"], lesson["text"]) for lesson in value["lessons"]],
            [
                ("lesson-1", LESSON_1_TEXT),
                ("lesson-2", LESSON_2_TEXT),
                ("lesson-5", "Give the unit of each figure."),
                ("lesson-6", "Name the test that gives a number."),
            ],
        )


class TheLinksAndTheRecordsSetAsideAreCarriedOn(DistillCase):
    """Requirement: The links and the records set aside are carried on."""

    def test_a_new_link_stands_after_the_earlier_links(self):
        reply = reply_of(keep("lesson-1", "lesson-2"), links=[{"record": "f-12", "lesson": "lesson-2"}])
        _, value = build(read(REVISION_2_TEXT), reply)
        self.assertEqual(
            value["links"],
            [{"record": "f-10", "lesson": "lesson-1"}, {"record": "f-12", "lesson": "lesson-2"}],
        )

    def test_a_new_entry_stands_after_the_earlier_records_set_aside(self):
        reply = reply_of(keep("lesson-1", "lesson-2"), set_aside=[{"record": "f-14", "reason": "It fits one result only."}])
        _, value = build(read(REVISION_2_TEXT), reply)
        self.assertEqual(
            value["set_aside"],
            [{"record": "f-6", "reason": F6_REASON}, {"record": "f-14", "reason": "It fits one result only."}],
        )

    def test_a_record_that_a_new_lesson_names_leaves_the_list(self):
        reply = reply_of(keep("lesson-1", "lesson-2"), [new_lesson(["f-6", "f-12"], text="Keep a report short.")])
        _, value = build(read(REVISION_2_TEXT), reply, ["lesson-5"])
        self.assertNotIn("f-6", records_set_aside(value))
        self.assertEqual(lesson_of(value, "lesson-5")["records"], ["f-6", "f-12"])

    def test_a_record_that_a_new_link_names_leaves_the_list(self):
        reply = reply_of(keep("lesson-1", "lesson-2"), links=[{"record": "f-6", "lesson": "lesson-2"}])
        _, value = build(read(REVISION_2_TEXT), reply)
        self.assertNotIn("f-6", records_set_aside(value))
        self.assertIn({"record": "f-6", "lesson": "lesson-2"}, value["links"])

    def test_a_link_to_a_lesson_that_is_gone_is_left_out(self):
        value = json.loads(REVISION_2_TEXT)
        value["lessons"] = value["lessons"][:1]  # a person removed lesson-2
        value["links"] = [{"record": "f-10", "lesson": "lesson-1"}, {"record": "f-12", "lesson": "lesson-2"}]
        _, built = build(read_value(value), reply_of(keep("lesson-1")))
        self.assertEqual(built["links"], [{"record": "f-10", "lesson": "lesson-1"}])


def with_lesson_3():
    """Return earlier lessons with lesson-1, which names f-2 and f-3, and lesson-3, which names f-1, and a link of f-6 to lesson-3."""
    value = json.loads(REVISION_1_TEXT)
    lesson_3 = value["lessons"][2]
    lesson_3["records"] = ["f-1"]
    value["lessons"] = [value["lessons"][0], lesson_3]
    value["links"] = [{"record": "f-6", "lesson": "lesson-3"}]
    value["set_aside"] = []
    return value


DROP_REASON = "The unit is a matter of one report only."


def drop_3():
    return {"lesson": "lesson-3", "decision": "drop", "reason": DROP_REASON}


class TheRecordsOfADroppedLessonAreSetAside(DistillCase):
    """Requirement: The records of a dropped lesson are set aside."""

    def test_the_records_of_a_dropped_lesson_are_set_aside(self):
        _, value = build(read_value(with_lesson_3()), reply_of(keep("lesson-1") + [drop_3()]))
        self.assertEqual(
            sorted(value["set_aside"], key=lambda entry: entry["record"]),
            [
                {"record": "f-1", "reason": DROP_REASON, "lesson": "lesson-3"},
                {"record": "f-6", "reason": DROP_REASON, "lesson": "lesson-3"},
            ],
        )
        self.assertEqual([link for link in value["links"] if link["lesson"] == "lesson-3"], [])

    def test_a_record_that_another_lesson_still_names_is_not_set_aside(self):
        value = with_lesson_3()
        value["lessons"][0]["records"] = ["f-1", "f-2", "f-3"]  # lesson-1 names f-1 too
        _, built = build(read_value(value), reply_of(keep("lesson-1") + [drop_3()]))
        self.assertNotIn("f-1", records_set_aside(built))
        self.assertIn("f-6", records_set_aside(built))

    def test_a_record_that_a_new_link_still_names_is_not_set_aside(self):
        reply = reply_of(keep("lesson-1") + [drop_3()], links=[{"record": "f-1", "lesson": "lesson-1"}])
        _, value = build(read_value(with_lesson_3()), reply)
        self.assertNotIn("f-1", records_set_aside(value))
        self.assertIn("f-6", records_set_aside(value))
        self.assertIn({"record": "f-1", "lesson": "lesson-1"}, value["links"])


def frozen_with_no_revision():
    """Return a copy of the sample frozen file that lists no revision of team-lessons: a new name."""
    frozen = copy.deepcopy(FROZEN)
    frozen["revisions"].pop(ARTIFACT, None)
    return frozen


def pointer(number, storage_kind, digest):
    """Return the entry of a revision that is a pointer, as the frozen file lists it (change outside-kinds). The sample folder holds no file for it."""
    return {
        "revision": number,
        "digest": digest,
        "maker": "person",
        "time": "2026-12-22T09:00:00Z",
        "why": "The lessons moved to the repository of the tool.",
        "storage_kind": storage_kind,
    }


GIT_COMMIT = pointer(2, "git", "c0ffee00aa11bb22cc33dd44ee55ff6677889900")
OCI_ARTIFACT = pointer(3, "oci", "sha256:feedface00112233445566778899aabbccddeeff00112233445566778899aabb")


def frozen_with(*entries):
    """Return a copy of the sample frozen file that lists these revisions of team-lessons."""
    frozen = copy.deepcopy(FROZEN)
    frozen["revisions"][ARTIFACT] = list(entries)
    return frozen


class CodeGivesEachNewLessonAnIdThatWasNeverUsed(DistillCase):
    """Requirement: Code gives each new lesson an id that was never used."""

    def test_the_first_lesson_of_a_new_name_is_lesson_1(self):
        first = new_lesson(["f-12"], text="Give the unit of each figure.")
        second = new_lesson(["f-15"], text="Name the test that gives a number.")
        reply = reply_of(new_lessons=[first, second])
        ids = revision.new_ids(reply["new_lessons"], frozen_with_no_revision(), ARTIFACT, read_file)
        self.assertEqual(ids, ["lesson-1", "lesson-2"])
        _, value = build(NO_EARLIER, reply, ids)
        self.assertEqual(
            [(lesson["id"], lesson["text"]) for lesson in value["lessons"]],
            [("lesson-1", "Give the unit of each figure."), ("lesson-2", "Name the test that gives a number.")],
        )

    def test_the_number_goes_on_after_a_lesson_that_was_dropped_earlier(self):
        # The frozen file lists revision 1 (lesson-1 to lesson-4) and the bound revision 2 (lesson-1 and lesson-2).
        reply = reply_of(keep("lesson-1", "lesson-2"), [new_lesson(["f-12"])])
        ids = revision.new_ids(reply["new_lessons"], FROZEN, ARTIFACT, read_file)
        self.assertEqual(ids, ["lesson-5"])
        _, value = build(read(REVISION_2_TEXT), reply, ids)
        self.assertEqual([lesson["id"] for lesson in value["lessons"]], ["lesson-1", "lesson-2", "lesson-5"])

    def test_after_a_revise_the_number_goes_on_after_the_earlier_draft(self):
        reply = reply_of(keep("lesson-1", "lesson-2"), [new_lesson(["f-12"])])
        ids = revision.new_ids(reply["new_lessons"], FROZEN, ARTIFACT, read_file, used=6)
        self.assertEqual(ids, ["lesson-7"])

    def test_a_new_lesson_keeps_its_id_over_a_revise(self):
        # The earlier draft gave lesson-5 to its one new lesson, so it used numbers up to 5.
        kept = new_lesson(["f-12"], text="Give the unit of each figure.", id="lesson-5")
        added = new_lesson(["f-15"], text="Name the test that gives a number.")
        reply = reply_of(keep("lesson-1", "lesson-2"), [kept, added])
        ids = revision.new_ids(reply["new_lessons"], FROZEN, ARTIFACT, read_file, used=5)
        self.assertEqual(ids, ["lesson-5", "lesson-6"])
        _, value = build(read(REVISION_2_TEXT), reply, ids)
        self.assertEqual(lesson_of(value, "lesson-5")["text"], "Give the unit of each figure.")
        self.assertEqual(lesson_of(value, "lesson-6")["text"], "Name the test that gives a number.")

    def test_a_pointer_among_the_revisions_is_skipped(self):
        # Scenario: A pointer among the revisions is skipped
        # Fails when: a git commit as revision 2 ends the step because the folder holds no file for it, or the new lesson gets another id than lesson-5
        revision_1 = FROZEN["revisions"][ARTIFACT][0]  # it holds lesson-1 to lesson-4
        ids = revision.new_ids([new_lesson(["f-12"])], frozen_with(revision_1, GIT_COMMIT), ARTIFACT, read_file)
        self.assertEqual(ids, ["lesson-5"])

    def test_the_revisions_after_a_pointer_still_count(self):
        # Scenario: A pointer among the revisions is skipped
        # Fails when: a git commit or an OCI artifact that comes before the revision with lesson-1 to lesson-4 ends the step or the search, so that a number is given twice
        file = {**FROZEN["revisions"][ARTIFACT][0], "revision": 4}
        ids = revision.new_ids([new_lesson(["f-12"])], frozen_with(GIT_COMMIT, OCI_ARTIFACT, file), ARTIFACT, read_file)
        self.assertEqual(ids, ["lesson-5"])

    def test_a_pointer_leaves_the_numbers_of_the_earlier_draft(self):
        # Scenario: A pointer among the revisions is skipped
        # Fails when: with only pointers listed, the highest number is another one than the 6 that the earlier draft used
        self.assertEqual(revision.highest(frozen_with(GIT_COMMIT, OCI_ARTIFACT), ARTIFACT, read_file, 6), 6)

    def test_a_missing_file_of_a_revision_that_is_no_pointer_still_fails(self):
        # Scenario: A pointer among the revisions is skipped
        # Guard: a missing file fails before the change too.
        # Fails when: code skips every revision whose file is missing, so that a number of a lost revision is given twice
        lost = {name: value for name, value in GIT_COMMIT.items() if name != "storage_kind"}
        revision_1 = FROZEN["revisions"][ARTIFACT][0]
        with self.assertRaises(OSError):
            revision.new_ids([new_lesson(["f-12"])], frozen_with(revision_1, lost), ARTIFACT, read_file)


if __name__ == "__main__":
    unittest.main()
