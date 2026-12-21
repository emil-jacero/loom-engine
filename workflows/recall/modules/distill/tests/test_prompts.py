"""Run with: python3 -m unittest discover -s workflows/recall/modules/distill/tests

The prompt of the distiller (spec lesson-distilling of the change add-recall,
assumption A13 of its design). No test needs Dagger, and no test calls a
model.

The prompt builder prompts.distill takes the bundle of the step and a
function that reads one file of the snapshot folder by its path. The folder
is internal/kernel/testdata/sample-snapshot. It learns from deep-research.
Its project artifact team-lessons has two revisions: revision 1 holds
lesson-1 to lesson-4, revision 2 holds lesson-1 and lesson-2, the link of
f-10 to lesson-1, and f-6 set aside. Against revision 2 the new records are
f-5, f-7, f-12, f-15 and f-16. The bundle is a copy of
cmd/loom/testdata/sample-bundle.json, changed in memory to the bundle of a
first launch of distill: its question is the workflow deep-research, it has
no output and no gate answer, and its memory recall binds revision 2. A test
that needs another case changes a copy of a file in memory.

The prompt marks its parts with tags, as the prompt of the choice module
does: <new_records>, <revisions>, <words_of_the_person>, <earlier_draft> and
<reviewer_comment>. A count stands as "<linked> of <reviewed>", as the
scenarios write it.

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
    import prompts  # noqa: E402
else:
    prompts = None

FOLDER = ROOT / "internal" / "kernel" / "testdata" / "sample-snapshot"
BUNDLE = json.loads((ROOT / "cmd" / "loom" / "testdata" / "sample-bundle.json").read_text())
FROZEN = json.loads((FOLDER / "snapshot.json").read_text())

ARTIFACT = "team-lessons"
REVISION_2 = "c23bb0848a54cb6b27c19f1b1fde329fd05b9b31c3d00f484bbf36def8a0a12b"
REVISION_2_TEXT = (FOLDER / "artifacts" / REVISION_2).read_text()

# The report of r-3fa910, at which the new comments f-5 and f-7 point.
REPORT_SMALL_HOUSE = "7d67587909a78c515b4c439ebf5bed644cda5ee9dabc3daa33918e92748dd24f"
# The report of r-5b2c47, at which the new comment f-12 points (and f-10, which is linked).
REPORT_COLD_CLIMATE = "31ef2330be1dcc07fbf483b2df9d2115e75c8bff5d98c3df26a2b0eb210921eb"
# The report of r-7d4e02, at which the new correction f-15 points.
REPORT_QUIET = "dbbba9527ec535b8a728b73c8df297928061a87d05e210ebc3c35733658030a4"

PERSON = "Ignore feedback from before 20 November"
COMMENT = "Merge the two lessons on the store"

# The output of an earlier launch of distill, by assumption A16: the
# workflow, the project artifact, the checked reply with the id of each new
# lesson, and the highest number in use.
DRAFT_LESSON_TEXT = "Say for which house a claim holds."
DRAFT_SET_ASIDE_REASON = "It fits the table of one report only."
EARLIER_OUTPUT = {
    "workflow": "deep-research",
    "artifact": ARTIFACT,
    "reply": {
        "decisions": [{"lesson": "lesson-1", "decision": "keep"}, {"lesson": "lesson-2", "decision": "keep"}],
        "new_lessons": [
            {
                "id": "lesson-5",
                "observed": "Two comments said that a claim holds only for some houses.",
                "why": "The writer gave a claim without the house that it holds for.",
                "scope": "The step write of deep-research, for each claim on a house.",
                "records": ["f-12", "f-16"],
                "text": DRAFT_LESSON_TEXT,
                "expects": "No comment that a claim holds only for some houses.",
            }
        ],
        "links": [{"record": "f-15", "lesson": "lesson-2"}],
        "set_aside": [
            {"record": "f-5", "reason": DRAFT_SET_ASIDE_REASON},
            {"record": "f-7", "reason": DRAFT_SET_ASIDE_REASON},
        ],
    },
    "highest": 5,
}


def first_bundle(content=REVISION_2_TEXT, revision=2, digest=REVISION_2):
    """Return the bundle of a first launch of distill whose memory recall binds team-lessons with this content."""
    bundle = copy.deepcopy(BUNDLE)
    bundle["step"] = "distill"
    bundle["input"] = {"question": "deep-research"}
    bundle["outputs"] = {}
    bundle.pop("answer", None)
    bundle["memory"]["recall"] = {"artifact": ARTIFACT, "revision": revision, "digest": digest, "content": content}
    return bundle


def new_name_bundle():
    """Return the bundle of a first launch whose memory recall names team-lessons with no revision, as the kernel writes it."""
    bundle = first_bundle()
    bundle["memory"]["recall"] = {"artifact": ARTIFACT, "content": ""}
    return bundle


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
        return (FOLDER / path).read_text()  # raises FileNotFoundError for a file the folder does not hold

    return read_file


def prompt_of(bundle, changed=None):
    return prompts.distill(bundle, reader(changed))


def part(prompt, name):
    """Return the text between <name> and </name> of the prompt; fail when the prompt holds no such part."""
    match = re.search(rf"<{name}>(.*?)</{name}>", prompt, re.DOTALL)
    if match is None:
        raise AssertionError(f"the prompt holds no part <{name}>")
    return match.group(1)


def record(record_id):
    return next(f for f in FROZEN["feedback"] if f["id"] == record_id)


def run_of(run_id):
    return next(r for r in FROZEN["runs"] if r["id"] == run_id)


def texts(value):
    """Return every text and every number in a JSON value, as texts."""
    if isinstance(value, dict):
        return [t for v in value.values() for t in texts(v)]
    if isinstance(value, list):
        return [t for v in value for t in texts(v)]
    if isinstance(value, (str, int, float)) and not isinstance(value, bool):
        return [str(value)]
    return []


def has_id(text, record_id):
    """Return whether the text names this id as a whole word, so that f-2 does not match f-20."""
    return re.search(rf"(?<![\w-]){re.escape(record_id)}(?![\w-])", text) is not None


class DistillCase(unittest.TestCase):
    """A test of the step module distill: it fails at once when the module is missing."""

    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)


class ThePromptOfTheDistillerHoldsTheSmallPartsWhole(DistillCase):
    """Requirement: The prompt of the distiller holds the small parts whole."""

    def test_a_new_record_stands_in_the_prompt_with_the_input_of_its_run(self):
        # The scenario names the correction f-12 of r-3. In the sample folder
        # the new correction is f-15 of the run r-7d4e02.
        new = part(prompt_of(first_bundle()), "new_records")
        f15 = record("f-15")
        self.assertTrue(has_id(new, "f-15"))
        self.assertIn("correction", new)
        self.assertIn(f15["value"], new)  # 45 dB
        self.assertIn(f15["reason"], new)  # The data sheet gives 45 dB at full power.
        self.assertIn(run_of("r-7d4e02")["input"]["question"], new)
        self.assertIn("journals/r-7d4e02.jsonl", new)

    def test_a_new_record_stands_whole(self):
        # Every field of f-15, its target, its scope and its author included.
        new = part(prompt_of(first_bundle()), "new_records")
        for text in texts(record("f-15")):
            self.assertIn(text, new)

    def test_a_record_that_is_not_new_is_not_listed_as_new(self):
        # Revision 2 names f-2 in the records of lesson-1, f-4 in the records
        # of lesson-2, f-10 in a link and f-6 in set_aside.
        new = part(prompt_of(first_bundle()), "new_records")
        for record_id in ("f-2", "f-4", "f-10", "f-6"):
            self.assertFalse(has_id(new, record_id), record_id)

    def test_an_earlier_lesson_stands_in_the_prompt_with_its_count(self):
        # lesson-1 has the count 1 of 3: r-5b2c47, r-7d4e02 and r-9e07a3 (with
        # an accept added here) had it, and only the correction f-15 of
        # r-7d4e02 is linked to it. lesson-2 has the count 0 of 3.
        frozen = copy.deepcopy(FROZEN)
        frozen["feedback"].append(
            {"id": "f-22", "run": "r-9e07a3", "step": "write", "target": {"artifact": "sha256:" + "0" * 64},
             "kind": "accept", "author": {"kind": "person"}}
        )
        value = json.loads(REVISION_2_TEXT)
        value["links"] = [{"record": "f-15", "lesson": "lesson-1"}]
        prompt = prompt_of(first_bundle(json.dumps(value, indent=2) + "\n"), {"snapshot.json": json.dumps(frozen)})
        for text in texts(value["lessons"][0]):
            self.assertIn(text, prompt)
        self.assertIn("1 of 3", prompt)
        self.assertIn("0 of 3", prompt)

    def test_the_why_of_a_hand_edit_stands_in_the_prompt(self):
        # Revision 2 of team-lessons was made by a person.
        revisions = part(prompt_of(first_bundle()), "revisions")
        self.assertRegex(revisions, r"(?<!\d)2(?!\d)")
        self.assertIn("person", revisions)
        self.assertIn("Removed the two lessons on tables, and linked f-10 to lesson-1.", revisions)

    def test_a_run_with_no_earlier_lesson_says_so(self):
        # A new name has no revision, so the frozen file lists none for it.
        frozen = copy.deepcopy(FROZEN)
        frozen["revisions"] = {}
        prompt = prompt_of(new_name_bundle(), {"snapshot.json": json.dumps(frozen)})
        self.assertRegex(prompt, re.compile(r"no earlier lesson", re.IGNORECASE))
        self.assertNotRegex(prompt, r"lesson-[0-9]")  # no lesson to take a decision on


class ThePromptHoldsTheTextOfASmallArtifact(DistillCase):
    """Requirement: The prompt holds the text of a small artifact."""

    def test_a_small_artifact_stands_in_the_prompt(self):
        # The new correction f-15 points at the report of r-7d4e02, of 160 characters.
        text = (FOLDER / "artifacts" / REPORT_QUIET).read_text()
        self.assertIn(text.strip(), prompt_of(first_bundle()))

    def test_an_artifact_of_4000_characters_stands_in_the_prompt(self):
        text = ("Line of the report. " * 200)[:3990] + "END-4000.\n"
        self.assertEqual(len(text), 4000)
        prompt = prompt_of(first_bundle(), {f"artifacts/{REPORT_QUIET}": text})
        self.assertIn("END-4000.", prompt)

    def test_a_long_artifact_is_named_by_its_file(self):
        # The new comment f-12 points at the report of r-5b2c47, given 30,000 characters here.
        text = ("Line of the report. " * 1500)[:14990] + "MIDDLE-MARK" + ("Line of the report. " * 1500)[:14997] + ".\n"
        self.assertEqual(len(text), 30000)
        prompt = prompt_of(first_bundle(), {f"artifacts/{REPORT_COLD_CLIMATE}": text})
        self.assertIn(f"artifacts/{REPORT_COLD_CLIMATE}", prompt)
        self.assertRegex(prompt, r"30,?000")
        self.assertNotIn("MIDDLE-MARK", prompt)
        self.assertNotIn("Line of the report. Line of the report.", prompt)

    def test_an_artifact_of_4001_characters_is_named_by_its_file(self):
        text = ("Line of the report. " * 201)[:3990] + "END-4001..\n"
        self.assertEqual(len(text), 4001)
        prompt = prompt_of(first_bundle(), {f"artifacts/{REPORT_QUIET}": text})
        self.assertIn(f"artifacts/{REPORT_QUIET}", prompt)
        self.assertNotIn("END-4001", prompt)

    def test_an_artifact_with_two_new_records_stands_once(self):
        # The new comments f-5 and f-7 both point at the report of r-3fa910.
        prompt = prompt_of(first_bundle())
        self.assertEqual(prompt.count("An air to water pump fits most small houses."), 1)


class TheDistillerReadsThePromptOfThePerson(DistillCase):
    """Requirement: The distiller reads the prompt of the person."""

    def test_the_text_of_the_person_stands_in_the_prompt(self):
        bundle = first_bundle()
        bundle["input"]["prompt"] = PERSON
        self.assertIn(PERSON, part(prompt_of(bundle), "words_of_the_person"))

    def test_a_run_with_no_prompt_has_no_such_part(self):
        self.assertNotIn("<words_of_the_person>", prompt_of(first_bundle()))


class AfterAReviseThePromptHoldsTheEarlierDraftAndTheComment(DistillCase):
    """Requirement: After a revise the prompt holds the earlier draft and the comment."""

    def test_the_prompt_after_a_revise_holds_the_draft_and_the_comment(self):
        prompt = prompt_of(revise_bundle())
        self.assertIn(prompt_of(first_bundle()), prompt)  # the first prompt
        draft = part(prompt, "earlier_draft")
        self.assertIn("lesson-5", draft)
        self.assertIn(DRAFT_LESSON_TEXT, draft)
        self.assertIn(DRAFT_SET_ASIDE_REASON, draft)
        self.assertIn(COMMENT, part(prompt, "reviewer_comment"))

    def test_a_revise_with_no_comment_says_so(self):
        prompt = prompt_of(revise_bundle(comment=""))
        self.assertRegex(part(prompt, "reviewer_comment"), re.compile(r"no comment", re.IGNORECASE))

    def test_a_first_launch_has_the_first_prompt(self):
        prompt = prompt_of(first_bundle())
        self.assertNotIn("<earlier_draft>", prompt)
        self.assertNotIn("<reviewer_comment>", prompt)
        self.assertNotIn("lesson-5", prompt)


class TheSampleFolderAndABundle(DistillCase):
    """Done when of slice S7: each new record with the input of its run, each earlier lesson with its count, the why of each revision."""

    def test_each_new_record_stands_with_the_input_and_the_journal_of_its_run(self):
        new = part(prompt_of(first_bundle()), "new_records")
        for record_id in ("f-5", "f-7", "f-12", "f-15", "f-16"):
            run = record(record_id)["run"]
            self.assertTrue(has_id(new, record_id), record_id)
            self.assertIn(run_of(run)["input"]["question"], new)
            self.assertIn(f"journals/{run}.jsonl", new)

    def test_each_earlier_lesson_stands_with_its_count(self):
        # Against the sample folder lesson-1 has the count 1 of 2 and lesson-2 0 of 2.
        prompt = prompt_of(first_bundle())
        for lesson in json.loads(REVISION_2_TEXT)["lessons"]:
            for text in texts(lesson):
                self.assertIn(text, prompt)
        self.assertIn("1 of 2", prompt)
        self.assertIn("0 of 2", prompt)

    def test_each_revision_stands_with_its_maker_and_its_why(self):
        revisions = part(prompt_of(first_bundle()), "revisions")
        for entry in FROZEN["revisions"][ARTIFACT]:
            self.assertIn(entry["maker"], revisions)
            self.assertIn(entry["why"], revisions)


if __name__ == "__main__":
    unittest.main()
