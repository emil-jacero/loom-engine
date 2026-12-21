"""Run with: python3 -m unittest discover -s workflows/recall/modules/distill/tests

The earlier lessons of the memory recall, the new records of a frozen file,
and the count of each lesson (spec lesson-distilling of the change
add-recall, assumptions A6 to A9 of its design). No test needs Dagger.

The frozen file and the files of the folder come from the sample snapshot
folder internal/kernel/testdata/sample-snapshot. It learns from
deep-research. Its project artifact team-lessons has two revisions:
revision 1 holds lesson-1 to lesson-4, revision 2 holds lesson-1 and
lesson-2, the link of f-10 to lesson-1, and f-6 set aside. The bundle is a
copy of cmd/loom/testdata/sample-bundle.json, changed in memory so that its
memory recall binds revision 2 of the folder. A test that needs another case
changes a copy of the frozen file, of a revision or of a file in memory.

A count is read as Count(linked, reviewed): "1 of 3" is linked 1, reviewed 3.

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
    from earlier import Count  # noqa: E402
else:
    earlier = Count = None

FOLDER = ROOT / "internal" / "kernel" / "testdata" / "sample-snapshot"
BUNDLE = json.loads((ROOT / "cmd" / "loom" / "testdata" / "sample-bundle.json").read_text())
FROZEN = json.loads((FOLDER / "snapshot.json").read_text())

ARTIFACT = "team-lessons"
REVISION_1 = "5e8737e08c542990cf698d1e2e5ec230554595001b6c0db8ab90c7730891b0da"
REVISION_2 = "c23bb0848a54cb6b27c19f1b1fde329fd05b9b31c3d00f484bbf36def8a0a12b"
# The revision of the other project artifact style-lessons that run r-8c61f5
# bound. The folder holds no file for it.
STYLE = "c75e4761832b84baf23b34a26b3edeb019c5807c776fc34927e68ab6ca554ab6"

REVISION_2_TEXT = (FOLDER / "artifacts" / REVISION_2).read_text()
REVISION_1_TEXT = (FOLDER / "artifacts" / REVISION_1).read_text()


def bundle_with(content, revision=2, digest=REVISION_2):
    """Return the sample bundle whose memory recall binds team-lessons with this content."""
    bundle = copy.deepcopy(BUNDLE)
    bundle["memory"]["recall"] = {"artifact": ARTIFACT, "revision": revision, "digest": digest, "content": content}
    return bundle


def new_name_bundle():
    """Return the sample bundle whose memory recall names team-lessons with no revision, as the kernel writes it."""
    bundle = copy.deepcopy(BUNDLE)
    bundle["memory"]["recall"] = {"artifact": ARTIFACT, "content": ""}
    return bundle


def revision_2():
    """Return revision 2 of team-lessons as a JSON value, to change in memory."""
    return json.loads(REVISION_2_TEXT)


def read_from(value):
    """Return the earlier lessons of a bundle whose bound revision is this JSON value."""
    return earlier.earlier_lessons(bundle_with(json.dumps(value, indent=2) + "\n"))


def frozen_with(runs=None, feedback=None):
    """Return a copy of the frozen file that holds only these runs and these records, by id; None keeps them all."""
    frozen = copy.deepcopy(FROZEN)
    if runs is not None:
        frozen["runs"] = [r for r in frozen["runs"] if r["id"] in runs]
    if feedback is not None:
        frozen["feedback"] = [f for f in frozen["feedback"] if f["id"] in feedback]
    return frozen


def feedback_of(*runs):
    """Return the ids of the records of the sample frozen file whose run is one of these runs."""
    return [f["id"] for f in FROZEN["feedback"] if f["run"] in runs]


def reader(changed=None):
    """Return a function that reads one file of the sample folder by its path; changed maps a path to another text."""
    changed = changed or {}

    def read_file(path):
        if path in changed:
            return changed[path]
        return (FOLDER / path).read_text()  # raises FileNotFoundError for a file the folder does not hold

    return read_file


def counts(frozen, lessons, changed=None):
    return earlier.count(frozen, lessons, ARTIFACT, reader(changed))


class DistillCase(unittest.TestCase):
    """A test of the step module distill: it fails at once when the module is missing."""

    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)


class TheDistillerReadsTheEarlierLessonsFromItsMemory(DistillCase):
    """Requirement: The distiller reads the earlier lessons from its memory."""

    def test_a_new_name_gives_no_earlier_lesson(self):
        # Scenario: A new name gives no earlier lesson
        # Fails when: a memory recall that names a project artifact with no
        # revision and no content gives an earlier lesson, a link or a record
        # set aside, or an error.
        # Guard: before the rename the distiller finds no memory and gives no earlier lesson.
        lessons = earlier.earlier_lessons(new_name_bundle())
        self.assertEqual(lessons["lessons"], [])
        self.assertEqual(lessons["links"], [])
        self.assertEqual(lessons["set_aside"], [])

    def test_a_new_name_with_no_content_field_gives_no_earlier_lesson(self):
        # Scenario: A new name gives no earlier lesson
        # Fails when: a memory recall with no field content gives an earlier
        # lesson or an error.
        # Guard: before the rename the distiller finds no memory and gives no earlier lesson.
        bundle = copy.deepcopy(BUNDLE)
        bundle["memory"]["recall"] = {"artifact": ARTIFACT}
        lessons = earlier.earlier_lessons(bundle)
        self.assertEqual((lessons["lessons"], lessons["links"], lessons["set_aside"]), ([], [], []))

    def test_a_revision_is_read_with_its_three_lists(self):
        # Scenario: A revision is read with its three lists
        # Fails when: the distiller does not read the revision of the bundle
        # field memory, so it gives no lesson, no link and no record set aside.
        lessons = earlier.earlier_lessons(bundle_with(REVISION_2_TEXT))
        self.assertEqual([lesson["id"] for lesson in lessons["lessons"]], ["lesson-1", "lesson-2"])
        self.assertEqual(lessons["lessons"], json.loads(REVISION_2_TEXT)["lessons"])
        self.assertEqual(lessons["links"], [{"record": "f-10", "lesson": "lesson-1"}])
        self.assertEqual(
            lessons["set_aside"],
            [{"record": "f-6", "reason": "It asks for a shorter report once, and no other record asks for it."}],
        )

    def test_a_revision_that_a_person_wrote_with_lessons_only_is_read(self):
        # Scenario: A revision that a person wrote with lessons only is read
        # Fails when: the distiller does not read the lessons of the bundle
        # field memory, or a revision with no links and no set_aside fails.
        written = [
            {"id": "lesson-1", "text": "Name the source of each claim."},
            {"id": "lesson-2", "text": "Prefer a primary source to a summary of it."},
        ]
        lessons = read_from({"lessons": written})
        self.assertEqual(lessons["lessons"], written)
        self.assertEqual(lessons["links"], [])
        self.assertEqual(lessons["set_aside"], [])


class TheDistillerRefusesEarlierLessonsThatItCannotRead(DistillCase):
    """Requirement: The distiller refuses earlier lessons that it cannot read."""

    def test_content_that_is_not_json_is_refused(self):
        # Scenario: Content that is not JSON is refused
        # Fails when: content of the memory recall that is not JSON is not
        # refused, or the error does not name the memory recall.
        with self.assertRaisesRegex(ValueError, r"\bmemory recall\b"):
            earlier.earlier_lessons(bundle_with("Name the source of each claim."))

    def test_content_that_is_a_json_list_is_refused(self):
        with self.assertRaisesRegex(ValueError, r"\bmemory recall\b"):
            earlier.earlier_lessons(bundle_with(json.dumps(revision_2()["lessons"])))

    def test_content_with_no_list_lessons_is_refused(self):
        with self.assertRaisesRegex(ValueError, r"\bmemory recall\b"):
            read_from({"links": [], "set_aside": []})

    def test_a_lesson_that_is_not_an_object_is_refused(self):
        with self.assertRaisesRegex(ValueError, r"\bmemory recall\b"):
            read_from({"lessons": ["Name the source of each claim."]})

    def test_a_lesson_with_no_id_is_refused(self):
        # Scenario: A lesson with no id is refused
        # Fails when: a lesson with no id in the memory recall is not refused,
        # or the error does not name the memory recall, lesson 2 and the field id.
        value = revision_2()
        del value["lessons"][1]["id"]
        with self.assertRaises(ValueError) as caught:
            read_from(value)
        message = str(caught.exception)
        self.assertRegex(message, r"\bmemory recall\b")
        self.assertRegex(message, r"lesson 2\b|second lesson")
        self.assertRegex(message, r"\bid\b")

    def test_a_lesson_whose_id_is_not_a_text_is_refused(self):
        value = revision_2()
        value["lessons"][0]["id"] = 1
        with self.assertRaises(ValueError) as caught:
            read_from(value)
        self.assertRegex(str(caught.exception), r"\bmemory recall\b")
        self.assertRegex(str(caught.exception), r"\bid\b")

    def test_two_lessons_with_the_same_id_are_refused(self):
        # Scenario: Two lessons with the same id are refused
        # Fails when: two lessons with the id lesson-2 in the memory recall are
        # not refused, or the error does not name the memory recall and lesson-2.
        value = revision_2()
        value["lessons"][0]["id"] = "lesson-2"
        with self.assertRaises(ValueError) as caught:
            read_from(value)
        self.assertRegex(str(caught.exception), r"\bmemory recall\b")
        self.assertIn("lesson-2", str(caught.exception))

    def test_a_link_with_no_record_is_refused(self):
        # Scenario: A link with no record is refused
        # Fails when: a link with no record in the memory recall is not
        # refused, or the error does not name the memory recall and links.
        value = revision_2()
        value["links"] = [{"lesson": "lesson-1"}]
        with self.assertRaises(ValueError) as caught:
            read_from(value)
        self.assertRegex(str(caught.exception), r"\bmemory recall\b")
        self.assertRegex(str(caught.exception), r"\blinks\b")

    def test_an_entry_of_set_aside_with_no_reason_is_refused(self):
        value = revision_2()
        value["set_aside"] = [{"record": "f-6"}]
        with self.assertRaises(ValueError) as caught:
            read_from(value)
        self.assertRegex(str(caught.exception), r"\bmemory recall\b")
        self.assertRegex(str(caught.exception), r"\bset_aside\b")


class ANewRecordIsACommentOrACorrectionThatTheEarlierLessonsDoNotName(DistillCase):
    """Requirement: A new record is a comment or a correction that the earlier lessons do not name."""

    def test_with_no_earlier_lesson_every_comment_and_every_correction_is_new(self):
        # f-2 is a comment, f-4 and f-15 are corrections, f-11, f-18 and f-20 are accepts.
        frozen = frozen_with(feedback={"f-2", "f-4", "f-11", "f-15", "f-18", "f-20"})
        lessons = earlier.earlier_lessons(new_name_bundle())
        self.assertEqual(earlier.new_records(frozen, lessons), ["f-2", "f-4", "f-15"])

    def test_a_record_that_a_lesson_names_is_not_new(self):
        # Spec example f-3; in the sample folder the correction f-4 is the one that lesson-2 names.
        lessons = read_from({"lessons": [{"id": "lesson-2", "text": "Take the year from the study.", "records": ["f-4"]}]})
        new = earlier.new_records(FROZEN, lessons)
        self.assertNotIn("f-4", new)
        self.assertIn("f-2", new)

    def test_a_record_that_a_link_names_is_not_new(self):
        value = revision_2()
        value["links"].append({"record": "f-7", "lesson": "lesson-1"})
        new = earlier.new_records(FROZEN, read_from(value))
        self.assertEqual(new, ["f-5", "f-12", "f-15", "f-16"])

    def test_a_record_that_was_set_aside_is_not_new(self):
        value = revision_2()
        value["set_aside"].append({"record": "f-5", "reason": "It fits one result only."})
        new = earlier.new_records(FROZEN, read_from(value))
        self.assertEqual(new, ["f-7", "f-12", "f-15", "f-16"])

    def test_a_rating_and_a_gate_answer_are_not_new(self):
        # f-3 is a rating and f-13 an answer with a reason; no earlier lesson names them.
        new = earlier.new_records(FROZEN, earlier.earlier_lessons(new_name_bundle()))
        self.assertNotIn("f-3", new)
        self.assertNotIn("f-13", new)
        self.assertEqual(new, ["f-2", "f-4", "f-5", "f-6", "f-7", "f-10", "f-12", "f-15", "f-16"])

    def test_a_comment_on_a_gate_is_new(self):
        # f-16 is a comment whose target is the gate plan of run r-7d4e02.
        new = earlier.new_records(FROZEN, earlier.earlier_lessons(bundle_with(REVISION_2_TEXT)))
        self.assertIn("f-16", new)

    def test_a_record_whose_lesson_a_person_removed_is_new_again(self):
        value = revision_2()
        value["lessons"] = [value["lessons"][0]]  # lesson-1 only
        value["links"].append({"record": "f-7", "lesson": "lesson-2"})
        new = earlier.new_records(FROZEN, read_from(value))
        self.assertIn("f-7", new)


class CodeCountsHowOftenALinkedRecordStillCame(DistillCase):
    """Requirement: Code counts how often a linked record still came."""

    def test_a_linked_record_in_one_of_three_runs_gives_1_of_3(self):
        # Three reviewed runs had lesson-1: r-5b2c47, r-7d4e02, and r-9e07a3 with an accept added here.
        frozen = frozen_with()
        frozen["feedback"].append(
            {"id": "f-22", "run": "r-9e07a3", "step": "write", "target": {"artifact": "sha256:" + "0" * 64},
             "kind": "accept", "author": {"kind": "person"}}
        )
        value = revision_2()
        value["links"] = [{"record": "f-15", "lesson": "lesson-1"}]  # the correction of r-7d4e02
        self.assertEqual(counts(frozen, read_from(value))["lesson-1"], Count(linked=1, reviewed=3))

    def test_a_run_with_no_feedback_record_is_not_counted(self):
        # r-a2f5d0 bound revision 2 and has no feedback record.
        frozen = frozen_with(runs={"r-7d4e02", "r-a2f5d0"}, feedback=set(feedback_of("r-7d4e02")))
        value = revision_2()
        value["links"] = []
        result = counts(frozen, read_from(value))
        self.assertEqual(result["lesson-1"], Count(linked=0, reviewed=1))
        self.assertEqual(result["lesson-2"], Count(linked=0, reviewed=1))

    def test_a_run_with_only_a_gate_answer_is_not_counted(self):
        # r-9e07a3 bound revision 2, and its only record is the gate answer f-21, linked here to lesson-1.
        frozen = frozen_with(runs={"r-7d4e02", "r-9e07a3"}, feedback=set(feedback_of("r-7d4e02", "r-9e07a3")))
        value = revision_2()
        value["links"] = [{"record": "f-21", "lesson": "lesson-1"}]
        self.assertEqual(counts(frozen, read_from(value))["lesson-1"], Count(linked=0, reviewed=1))

    def test_two_linked_records_in_one_run_count_once(self):
        frozen = frozen_with(runs={"r-7d4e02"}, feedback=set(feedback_of("r-7d4e02")))
        value = revision_2()
        value["links"] = [{"record": "f-15", "lesson": "lesson-2"}, {"record": "f-16", "lesson": "lesson-2"}]
        self.assertEqual(counts(frozen, read_from(value))["lesson-2"], Count(linked=1, reviewed=1))

    def test_a_record_in_the_records_of_the_lesson_is_linked(self):
        # The correction f-15 of r-7d4e02 is linked through the records of lesson-2, with no entry of links.
        frozen = frozen_with(runs={"r-7d4e02"}, feedback=set(feedback_of("r-7d4e02")))
        value = revision_2()
        value["links"] = []
        value["lessons"][1]["records"] = ["f-4", "f-15"]
        self.assertEqual(counts(frozen, read_from(value))["lesson-2"], Count(linked=1, reviewed=1))

    def test_a_lesson_that_no_run_had_has_the_count_0_of_0(self):
        value = revision_2()
        value["lessons"].append({"id": "lesson-9", "text": "List each option once in a table.", "records": ["f-7"]})
        self.assertEqual(counts(FROZEN, read_from(value))["lesson-9"], Count(linked=0, reviewed=0))


class ARunHadALessonWhenTheRevisionOfItsMemoryHoldsTheLesson(DistillCase):
    """Requirement: A run had a lesson when the revision of its memory holds the lesson.

    The sample frozen file lists each run with its bound memory under the key
    memory.

    Each case keeps one reviewed run, so the run had the lesson exactly when
    the count of the lesson has reviewed 1.
    """

    def test_a_run_that_bound_a_revision_with_the_lesson_had_it(self):
        # Scenario: A run that bound a revision with the lesson had it
        # Fails when: the count does not read the memory of a run of the
        # frozen file under the key memory, so r-7d4e02 did not have lesson-1.
        # r-7d4e02 bound revision 2, which holds lesson-1.
        frozen = frozen_with(runs={"r-7d4e02"}, feedback=set(feedback_of("r-7d4e02")))
        self.assertEqual(counts(frozen, read_from(revision_2()))["lesson-1"], Count(linked=0, reviewed=1))

    def test_a_run_that_bound_a_revision_before_the_lesson_did_not_have_it(self):
        # Scenario: A run that bound a revision before the lesson did not have it
        # Fails when: r-5b2c47, which bound revision 1 under the key memory,
        # had lesson-5, or did not have lesson-1 of revision 1.
        # r-5b2c47 bound revision 1. The earlier lessons hold lesson-5 too, which revision 1 does not hold.
        frozen = frozen_with(runs={"r-5b2c47"}, feedback=set(feedback_of("r-5b2c47")))
        value = revision_2()
        value["lessons"].append({"id": "lesson-5", "text": "Say for which house a claim holds.", "records": ["f-12"]})
        result = counts(frozen, read_from(value))
        self.assertEqual(result["lesson-5"], Count(linked=0, reviewed=0))
        self.assertEqual(result["lesson-1"], Count(linked=1, reviewed=1))  # f-10 of r-5b2c47 is linked

    def test_a_run_that_bound_a_revision_after_the_lesson_was_removed_did_not_have_it(self):
        # r-7d4e02 bound revision 2; only revision 1 holds lesson-3.
        frozen = frozen_with(runs={"r-7d4e02"}, feedback=set(feedback_of("r-7d4e02")))
        lessons = earlier.earlier_lessons(bundle_with(REVISION_1_TEXT, revision=1, digest=REVISION_1))
        self.assertEqual(counts(frozen, lessons)["lesson-3"], Count(linked=0, reviewed=0))

    def test_a_run_that_bound_no_memory_did_not_have_the_lesson(self):
        # Scenario: A run that bound no memory did not have the lesson
        # Fails when: a run listed with an empty memory had a lesson.
        # Guard: a run with no memory has no lesson whichever key is read.
        # r-3fa910 bound no memory. Its records f-2 and f-3 are in the records of lesson-1.
        frozen = frozen_with(runs={"r-3fa910"}, feedback=set(feedback_of("r-3fa910")))
        result = counts(frozen, read_from(revision_2()))
        self.assertEqual(result, {"lesson-1": Count(linked=0, reviewed=0), "lesson-2": Count(linked=0, reviewed=0)})

    def test_a_run_that_bound_another_project_artifact_did_not_have_the_lesson(self):
        # Scenario: A run that bound another project artifact did not have the lesson
        # Fails when: a run that bound style-lessons had lesson-1, which a
        # revision of style-lessons holds.
        # Guard: this run has no lesson whichever key is read.
        # r-8c61f5 bound style-lessons. Its revision is given a file here that holds an id lesson-1.
        frozen = frozen_with(runs={"r-8c61f5"}, feedback=set(feedback_of("r-8c61f5")))
        style = json.dumps({"lessons": [{"id": "lesson-1", "text": "Keep the report short."}]})
        result = earlier.count(frozen, read_from(revision_2()), ARTIFACT, reader({f"artifacts/{STYLE}": style}))
        self.assertEqual(result["lesson-1"], Count(linked=0, reviewed=0))

    def test_a_revision_that_cannot_be_read_holds_no_lesson(self):
        # Scenario: A revision that cannot be read holds no lesson
        # Fails when: a revision that is not JSON stops the count, gives a
        # lesson, or the runs that bound revision 2 under the key memory are
        # not counted.
        # The file of revision 1, which r-5b2c47 bound, is not JSON here.
        result = counts(FROZEN, read_from(revision_2()), {f"artifacts/{REVISION_1}": "Name the source of each claim."})
        self.assertEqual(result, {"lesson-1": Count(linked=0, reviewed=1), "lesson-2": Count(linked=0, reviewed=1)})


class ARunMadeBeforeTheRenameKeepsItsBoundMemory(DistillCase):
    """Requirement: A run made before the rename keeps its bound memory.

    A frozen file of a snapshot made before the rename lists each run with
    its bound memory under the key slots. Each case keeps the one reviewed
    run r-7d4e02 and gives it the keys memory and slots of the case. The
    earlier lessons are revision 1 of team-lessons, which holds lesson-1 to
    lesson-4; revision 2 holds lesson-1 and lesson-2. No record of r-7d4e02
    is linked to a lesson of revision 1, so a run that had a lesson counts
    0 of 1, and a lesson that it did not have counts 0 of 0.
    """

    HAD_REVISION_2 = {
        "lesson-1": Count(linked=0, reviewed=1),
        "lesson-2": Count(linked=0, reviewed=1),
        "lesson-3": Count(linked=0, reviewed=0),
        "lesson-4": Count(linked=0, reviewed=0),
    }
    HAD_NONE = {
        "lesson-1": Count(linked=0, reviewed=0),
        "lesson-2": Count(linked=0, reviewed=0),
        "lesson-3": Count(linked=0, reviewed=0),
        "lesson-4": Count(linked=0, reviewed=0),
    }
    REVISION_1_BOUND = {"recall": {"artifact": ARTIFACT, "revision": 1, "digest": REVISION_1}}
    REVISION_2_BOUND = {"recall": {"artifact": ARTIFACT, "revision": 2, "digest": REVISION_2}}

    def count_with(self, **keys):
        """Return the count of the lessons of revision 1 when r-7d4e02 holds only these keys of its bound memory."""
        frozen = frozen_with(runs={"r-7d4e02"}, feedback=set(feedback_of("r-7d4e02")))
        run = frozen["runs"][0]
        run.pop("memory", None)
        run.pop("slots", None)
        run.update(keys)
        lessons = earlier.earlier_lessons(bundle_with(REVISION_1_TEXT, revision=1, digest=REVISION_1))
        return counts(frozen, lessons)

    def test_a_run_under_memory_is_counted(self):
        # Scenario: The recall step reads an old frozen file
        # Fails when: the count does not read the key memory of a run of the
        # frozen file, so a run that bound revision 2 had no lesson.
        self.assertEqual(self.count_with(memory=self.REVISION_2_BOUND), self.HAD_REVISION_2)

    def test_a_run_under_slots_is_counted_as_one_under_memory(self):
        # Scenario: The recall step reads an old frozen file
        # Fails when: the count reads only the key memory, so a run of an old
        # frozen file that bound revision 2 under slots had no lesson.
        # Guard: the count read slots before the rename, and must still read it.
        self.assertEqual(self.count_with(slots=self.REVISION_2_BOUND), self.HAD_REVISION_2)

    def test_a_run_with_both_keys_is_counted_by_memory(self):
        # Scenario: The recall step reads an old frozen file
        # Fails when: the count reads slots although the run holds memory, or
        # merges the two keys, so the run had lesson-3 of revision 1.
        self.assertEqual(
            self.count_with(memory=self.REVISION_2_BOUND, slots=self.REVISION_1_BOUND), self.HAD_REVISION_2
        )

    def test_a_run_with_an_empty_memory_and_slots_is_counted_by_the_empty_memory(self):
        # Scenario: The recall step reads an old frozen file
        # Fails when: the count reads slots although the run holds the key
        # memory, empty, so the run had the lessons of revision 2.
        self.assertEqual(self.count_with(memory={}, slots=self.REVISION_2_BOUND), self.HAD_NONE)

    def test_a_run_with_neither_key_had_no_lesson(self):
        # Scenario: The recall step reads an old frozen file
        # Fails when: a run with neither key had a lesson, or the count fails.
        # Guard: a run with no bound memory has no lesson whichever key is read.
        self.assertEqual(self.count_with(), self.HAD_NONE)


class TheSampleFolderAndABundle(DistillCase):
    """Done when of slice S4: the earlier lessons, the ids of the new records and the count of each lesson."""

    def setUp(self):
        super().setUp()
        self.bundle = bundle_with(REVISION_2_TEXT)

    def test_the_earlier_lessons_hold_their_links_and_records_set_aside(self):
        lessons = earlier.earlier_lessons(self.bundle)
        self.assertEqual([lesson["id"] for lesson in lessons["lessons"]], ["lesson-1", "lesson-2"])
        self.assertEqual(lessons["links"], [{"record": "f-10", "lesson": "lesson-1"}])
        self.assertEqual([entry["record"] for entry in lessons["set_aside"]], ["f-6"])

    def test_the_new_records_are_f5_f7_f12_f15_and_f16(self):
        lessons = earlier.earlier_lessons(self.bundle)
        self.assertEqual(earlier.new_records(FROZEN, lessons), ["f-5", "f-7", "f-12", "f-15", "f-16"])

    def test_the_count_is_1_of_2_and_0_of_2(self):
        lessons = earlier.earlier_lessons(self.bundle)
        artifact = self.bundle["memory"]["recall"]["artifact"]
        result = earlier.count(FROZEN, lessons, artifact, reader())
        self.assertEqual(result, {"lesson-1": Count(linked=1, reviewed=2), "lesson-2": Count(linked=0, reviewed=2)})


if __name__ == "__main__":
    unittest.main()
