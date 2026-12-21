"""Run with: python3 -m unittest discover -s workflows/recall/modules/distill/tests

The review text of a draft of the lessons (spec lesson-distilling of the
change add-recall, assumption A18 of its design). No test needs Dagger, and
no test calls a model.

The builder review.review_text takes the workflow, the project artifact and
the number of the revision that the draft starts from, the earlier lessons,
the checked reply whose new lessons hold their ids, the next revision, the
count of each earlier lesson and the frozen file. The folder is
internal/kernel/testdata/sample-snapshot. It learns from deep-research. Its
project artifact team-lessons has two revisions: revision 1 holds lesson-1
to lesson-4 and sets f-6 aside; revision 2 holds lesson-1 and lesson-2, the
link of f-10 to lesson-1, and f-6 set aside. Against revision 1 the new
records are f-10, f-12, f-15 and f-16.

The scenarios name records that do not fit the sample folder (f-13 and f-14
are gate answers there), so the tests take records of the folder with the
same part: the correction f-15 is set aside, the comment f-10 is linked to
lesson-1, and the new lesson-5 names the comments f-12 and f-16.

The review text is Markdown. Each lesson of the draft, and each dropped
lesson, has exactly one heading that holds its id and its decision (new,
kept, changed or dropped); its part runs to the next heading of the same or
a higher level. The records that the reply links stand under a heading with
the word "linked", and those it sets aside under a heading with the words
"set aside"; neither heading holds a lesson id. A count stands as
"<linked> of <reviewed>", as the scenarios write it.

The suite reads the step module distill of the workflow folder
workflows/recall (change migrate-workflows-to-manifests). It finds the Python
package of the module as the one folder under src that holds step.py, and it
reads the shared package loom_role from modules/role.
"""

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
    import earlier  # noqa: E402
    import revision  # noqa: E402
    import review  # noqa: E402
    import reply as reply_check  # noqa: E402
    from earlier import Count  # noqa: E402
else:
    earlier = revision = review = reply_check = Count = None

FOLDER = ROOT / "internal" / "kernel" / "testdata" / "sample-snapshot"
BUNDLE = json.loads((ROOT / "cmd" / "loom" / "testdata" / "sample-bundle.json").read_text())
FROZEN = json.loads((FOLDER / "snapshot.json").read_text())

WORKFLOW = "deep-research"
ARTIFACT = "team-lessons"
REVISION_1 = "5e8737e08c542990cf698d1e2e5ec230554595001b6c0db8ab90c7730891b0da"
REVISION_2 = "c23bb0848a54cb6b27c19f1b1fde329fd05b9b31c3d00f484bbf36def8a0a12b"
REVISION_1_TEXT = (FOLDER / "artifacts" / REVISION_1).read_text()
REVISION_2_TEXT = (FOLDER / "artifacts" / REVISION_2).read_text()
NO_EARLIER = {"lessons": [], "links": [], "set_aside": []}

LESSON_1_TEXT = "Name the source of each claim, with a link to the page that holds it."
LESSON_2_TEXT = "Take the year and the numbers of a study from the study itself, not from a summary of it."
LESSON_2_NEW_TEXT = "Take the year, the numbers and the units of a study from the study itself."
LESSON_2_REASON = "The correction f-15 shows that the units of a data sheet go wrong in the same way."
LESSON_3_TEXT = "Give the unit in the head of each column of a table."
LESSON_3_REASON = "A person removed the lessons on tables in revision 2."
LESSON_4_TEXT = "List each option once in a table."
F15_REASON = "One data sheet only, and no other record names the noise of a pump."

NEW_LESSON = {
    "observed": "Two comments said that a claim holds only for some houses, or that the plan left a rule of the town out.",
    "why": "The writer gave a claim without the house and the town that it holds for.",
    "scope": "The steps plan and write of deep-research, for each claim on a house.",
    "records": ["f-12", "f-16"],
    "text": "Say for which house and which town a claim holds.",
    "expects": "No comment that a claim holds only for some houses.",
}

# The draft of every decision: against revision 1, it keeps lesson-1 and
# lesson-4, changes the text of lesson-2, drops lesson-3, adds lesson-5,
# links f-10 to lesson-1 and sets f-15 aside. The counts are given as the
# step would pass them.
FULL_REPLY = {
    "decisions": [
        {"lesson": "lesson-1", "decision": "keep"},
        {"lesson": "lesson-2", "decision": "change", "reason": LESSON_2_REASON, "text": LESSON_2_NEW_TEXT},
        {"lesson": "lesson-3", "decision": "drop", "reason": LESSON_3_REASON},
        {"lesson": "lesson-4", "decision": "keep"},
    ],
    "new_lessons": [NEW_LESSON],
    "links": [{"record": "f-10", "lesson": "lesson-1"}],
    "set_aside": [{"record": "f-15", "reason": F15_REASON}],
}


def full_counts():
    """The count of each earlier lesson of revision 1 in the full case."""
    return {
        "lesson-1": Count(linked=1, reviewed=2),
        "lesson-2": Count(linked=0, reviewed=4),
        "lesson-3": Count(linked=0, reviewed=1),
        "lesson-4": Count(linked=0, reviewed=0),
    }


def bundle_with(content, revision_number, digest):
    bundle = copy.deepcopy(BUNDLE)
    bundle["memory"]["recall"] = {"artifact": ARTIFACT, "revision": revision_number, "digest": digest, "content": content}
    return bundle


def read(text, revision_number=2, digest=REVISION_2):
    """Return the earlier lessons of a bound revision with this text."""
    return earlier.earlier_lessons(bundle_with(text, revision_number, digest))


def reader(path):
    return (FOLDER / path).read_text()


def with_ids(reply, ids):
    """Return the reply whose new lessons hold these ids, as the output of the step holds it (A16)."""
    value = copy.deepcopy(reply)
    value["new_lessons"] = [{"id": lesson_id, **lesson} for lesson_id, lesson in zip(ids, value["new_lessons"], strict=True)]
    return value


def build(lessons, reply, ids, counts, revision_number=2, frozen=FROZEN):
    """Return the review text of the draft of this reply on these earlier lessons."""
    errors = reply_check.check(reply, lessons, [f["id"] for f in frozen["feedback"]], earlier.new_records(frozen, lessons), [])
    if errors:
        raise AssertionError(f"the reply of the test does not pass the check: {errors}")
    next_text = revision.next_revision(lessons, reply, list(ids))
    return review.review_text(WORKFLOW, ARTIFACT, revision_number, lessons, with_ids(reply, ids), next_text, counts, frozen)


def full_text():
    return build(read(REVISION_1_TEXT, 1, REVISION_1), FULL_REPLY, ["lesson-5"], full_counts(), revision_number=1)


def keep_both(links=(), set_aside=(), new_lessons=()):
    return {
        "decisions": [{"lesson": "lesson-1", "decision": "keep"}, {"lesson": "lesson-2", "decision": "keep"}],
        "new_lessons": list(new_lessons),
        "links": list(links),
        "set_aside": list(set_aside),
    }


def aside(*records):
    return [{"record": record, "reason": "It names one report only."} for record in records]


HEADING = re.compile(r"^(#{1,6})\s")


def sections(text, match):
    """Return the parts of the text whose heading line passes match, each from its heading to the next heading of the same or a higher level."""
    lines = text.split("\n")
    found = []
    for n, line in enumerate(lines):
        head = HEADING.match(line)
        if head is None or not match(line):
            continue
        level = len(head.group(1))
        end = len(lines)
        for m in range(n + 1, len(lines)):
            other = HEADING.match(lines[m])
            if other is not None and len(other.group(1)) <= level:
                end = m
                break
        found.append("\n".join(lines[n:end]))
    return found


def lesson_section(text, lesson_id):
    """Return the part of one lesson; fail unless exactly one heading holds its id."""
    found = sections(text, lambda line: has_id(line, lesson_id))
    if len(found) != 1:
        raise AssertionError(f"the review text holds {len(found)} headings with {lesson_id}, not one:\n{text}")
    return found[0]


def list_section(text, words):
    """Return the first part whose heading holds these words and no lesson id; fail when there is none."""
    pattern = re.compile(rf"\b{words}\b", re.IGNORECASE)
    found = sections(text, lambda line: pattern.search(line) is not None and re.search(r"lesson-\d", line) is None)
    if not found:
        raise AssertionError(f"the review text holds no heading with the words {words!r}:\n{text}")
    return found[0]


def heading(section):
    return section.split("\n", 1)[0]


def has_id(text, record_id):
    """Return whether the text names this id as a whole word, so that f-1 does not match f-10."""
    return re.search(rf"(?<![\w-]){re.escape(record_id)}(?![\w-])", text) is not None


def has_count(text, linked, reviewed):
    return re.search(rf"(?<!\d){linked} of {reviewed}(?!\d)", text) is not None


class DistillCase(unittest.TestCase):
    """A test of the step module distill: it fails at once when the module is missing."""

    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)


class TheReviewTextShowsEachDecision(DistillCase):
    """Requirement: The review text shows each decision."""

    def setUp(self):
        super().setUp()
        self.text = full_text()

    def test_a_new_lesson_is_shown_with_its_records(self):
        section = lesson_section(self.text, "lesson-5")
        self.assertRegex(heading(section), r"\bnew\b")
        for field in ("text", "observed", "why", "scope", "expects"):
            self.assertIn(NEW_LESSON[field], section, field)
        for record_id in ("f-12", "f-16"):
            self.assertTrue(has_id(section, record_id), record_id)

    def test_a_changed_lesson_is_shown_with_its_reason_as_it_was_and_as_it_is(self):
        section = lesson_section(self.text, "lesson-2")
        self.assertRegex(heading(section), r"\bchanged\b")
        self.assertIn(LESSON_2_REASON, section)
        self.assertIn(LESSON_2_TEXT, section)
        self.assertIn(LESSON_2_NEW_TEXT, section)
        self.assertLess(section.index(LESSON_2_TEXT), section.index(LESSON_2_NEW_TEXT), "the text as it was stands before the text as it is")

    def test_a_dropped_lesson_is_shown_with_its_reason(self):
        section = lesson_section(self.text, "lesson-3")
        self.assertRegex(heading(section), r"\bdropped\b")
        self.assertIn(LESSON_3_TEXT, section)
        self.assertIn(LESSON_3_REASON, section)

    def test_a_kept_lesson_is_shown(self):
        section = lesson_section(self.text, "lesson-1")
        self.assertRegex(heading(section), r"\bkept\b")
        self.assertIn(LESSON_1_TEXT, section)

    def test_the_review_text_names_what_the_draft_starts_from(self):
        # The scenario names the workflow choice and revision 2 of
        # choice-lessons; the sample folder learns from deep-research and
        # binds revision 2 of team-lessons.
        text = build(
            read(REVISION_2_TEXT),
            keep_both(links=[{"record": "f-15", "lesson": "lesson-1"}], set_aside=aside("f-5", "f-7", "f-12", "f-16")),
            [],
            {"lesson-1": Count(1, 2), "lesson-2": Count(0, 2)},
        )
        self.assertIn(WORKFLOW, text)
        self.assertIn(ARTIFACT, text)
        self.assertRegex(text, re.compile(r"revision\W{0,3}2(?!\d)", re.IGNORECASE))

    def test_a_draft_for_a_new_name_says_that_there_is_no_earlier_revision(self):
        new = earlier.new_records(FROZEN, NO_EARLIER)
        lesson = dict(NEW_LESSON, records=["f-12", "f-16"])
        text = build(NO_EARLIER, {"new_lessons": [lesson], "set_aside": aside(*[r for r in new if r not in ("f-12", "f-16")])},
                     ["lesson-1"], {}, revision_number=None)
        self.assertIn(ARTIFACT, text)
        self.assertRegex(text, re.compile(r"no earlier revision", re.IGNORECASE))


class TheReviewTextShowsTheCountOfEachEarlierLesson(DistillCase):
    """Requirement: The review text shows the count of each earlier lesson."""

    def test_the_count_is_shown_as_two_numbers(self):
        # Three reviewed runs had lesson-1: r-5b2c47, r-7d4e02, and r-9e07a3
        # with an accept added here. The earlier lessons link nothing to it,
        # and the draft links the correction f-15 of r-7d4e02 to it. The step
        # counts with the links of the draft (A9) and passes the counts on.
        frozen = copy.deepcopy(FROZEN)
        frozen["feedback"].append(
            {"id": "f-22", "run": "r-9e07a3", "step": "write", "target": {"artifact": "sha256:" + "0" * 64},
             "kind": "accept", "author": {"kind": "person"}}
        )
        value = json.loads(REVISION_2_TEXT)
        value["links"] = []
        lessons = read(json.dumps(value, indent=2) + "\n")
        reply = keep_both(links=[{"record": "f-15", "lesson": "lesson-1"}], set_aside=aside("f-5", "f-7", "f-10", "f-12", "f-16"))
        draft = read(revision.next_revision(lessons, reply, []))
        counts = earlier.count(frozen, draft, ARTIFACT, reader)
        self.assertEqual(counts["lesson-1"], Count(linked=1, reviewed=3), "the fixture gives lesson-1 the count 1 of 3")
        section = lesson_section(build(lessons, reply, [], counts, frozen=frozen), "lesson-1")
        self.assertTrue(has_count(section, 1, 3), section)
        self.assertRegex(section, re.compile(r"reviewed runs?", re.IGNORECASE))

    def test_a_lesson_that_no_reviewed_run_had_says_so(self):
        section = lesson_section(full_text(), "lesson-4")
        self.assertRegex(section, re.compile(r"no reviewed run had", re.IGNORECASE))

    def test_a_lesson_with_no_linked_record_is_not_called_fixed(self):
        text = full_text()
        self.assertTrue(has_count(lesson_section(text, "lesson-2"), 0, 4))
        self.assertNotRegex(text, re.compile(r"\bfixed\b", re.IGNORECASE))


class TheReviewTextListsWhatWasLinkedAndWhatWasSetAside(DistillCase):
    """Requirement: The review text lists what was linked and what was set aside."""

    def setUp(self):
        super().setUp()
        self.text = full_text()

    def test_a_record_that_was_set_aside_is_listed_with_its_reason(self):
        # The scenario sets the correction f-13 aside; in the sample folder
        # the correction is f-15.
        section = list_section(self.text, "set aside")
        self.assertTrue(has_id(section, "f-15"), section)
        self.assertIn("correction", section)
        self.assertIn("45 dB", section)  # the value of f-15
        self.assertIn("The data sheet gives 45 dB at full power.", section)  # the reason of f-15
        self.assertIn(F15_REASON, section)  # the reason of the distiller

    def test_a_linked_record_is_listed_with_its_lesson(self):
        # The scenario links the comment f-12; in this draft the comment
        # f-10 is linked, and f-12 stands in the new lesson.
        section = list_section(self.text, "linked")
        self.assertTrue(has_id(section, "f-10"), section)
        self.assertIn("comment", section)
        self.assertIn("Which test gives this number?", section)  # the value of f-10
        self.assertTrue(has_id(section, "lesson-1"), section)

    def test_a_draft_that_sets_nothing_aside_says_so(self):
        lesson = dict(NEW_LESSON, records=["f-5", "f-7", "f-12", "f-15", "f-16"])
        text = build(read(REVISION_2_TEXT), keep_both(new_lessons=[lesson]), ["lesson-5"],
                     {"lesson-1": Count(1, 2), "lesson-2": Count(0, 2)})
        self.assertRegex(text, re.compile(r"no record was set aside", re.IGNORECASE))


class TheReviewBuilderShowsTheWholeDraft(DistillCase):
    """Done when of slice S8: each lesson with its decision, its reason, its records and its count, and each record linked or set aside."""

    def setUp(self):
        super().setUp()
        self.text = full_text()

    def test_each_lesson_stands_with_its_decision_and_its_records(self):
        expected = {
            "lesson-1": ("kept", ["f-2", "f-3"]),
            "lesson-2": ("changed", ["f-4"]),
            "lesson-3": ("dropped", ["f-5"]),
            "lesson-4": ("kept", ["f-7"]),
            "lesson-5": ("new", ["f-12", "f-16"]),
        }
        for lesson_id, (decision, records) in expected.items():
            section = lesson_section(self.text, lesson_id)
            self.assertRegex(heading(section), rf"\b{decision}\b", lesson_id)
            for record_id in records:
                self.assertTrue(has_id(section, record_id), f"{lesson_id}: {record_id}")

    def test_each_change_and_each_drop_stands_with_its_reason(self):
        self.assertIn(LESSON_2_REASON, lesson_section(self.text, "lesson-2"))
        self.assertIn(LESSON_3_REASON, lesson_section(self.text, "lesson-3"))

    def test_each_earlier_lesson_stands_with_its_count(self):
        self.assertTrue(has_count(lesson_section(self.text, "lesson-1"), 1, 2))
        self.assertTrue(has_count(lesson_section(self.text, "lesson-2"), 0, 4))
        self.assertTrue(has_count(lesson_section(self.text, "lesson-3"), 0, 1))
        self.assertRegex(lesson_section(self.text, "lesson-4"), re.compile(r"no reviewed run had", re.IGNORECASE))

    def test_each_record_linked_or_set_aside_is_listed(self):
        self.assertTrue(has_id(list_section(self.text, "linked"), "f-10"))
        self.assertTrue(has_id(list_section(self.text, "set aside"), "f-15"))


if __name__ == "__main__":
    unittest.main()
