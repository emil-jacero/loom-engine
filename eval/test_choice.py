"""Tests of choice.py: python3 -m unittest test_choice, from eval/."""

import collections
import json
import pathlib
import tempfile
import unittest

import choice

# Every field that an entry of the set may hold. None of them is a field of the agent.
ENTRY_FIELDS = {"id", "source", "scope", "question", "options", "letter", "words"}

# The question set, at the path that the spec names: eval/choice/questions.json.
SET = pathlib.Path(__file__).resolve().parent / "choice" / "questions.json"


def entry(id="add-gate-ui/q3", options=None, letter="a", **extra):
    """A well-formed entry; extra adds or replaces fields."""
    ledger, _, ledger_id = id.partition("/")
    value = {
        "id": id,
        "source": {"ledger": ledger, "entry": ledger_id},
        "scope": "product",
        "question": "Which one?",
        "options": options if options is not None else {"a": "The first.", "b": "The second."},
        "letter": letter,
        "words": None,
    }
    value.update(extra)
    return value


class QuestionSetCase(unittest.TestCase):
    def read(self, entries):
        """Write entries as a set in a folder of its own and read it."""
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        path = pathlib.Path(folder.name) / "questions.json"
        path.write_text(json.dumps(entries))
        return choice.read_questions(path)


class TheSetFile(unittest.TestCase):
    def test_the_set_holds_the_answers_of_the_four_ledgers(self):
        entries = choice.read_questions(SET)
        self.assertEqual(len(entries), 42)
        counts = collections.Counter(e["source"]["ledger"] for e in entries)
        self.assertEqual(
            counts,
            {"add-gate-ui": 7, "add-project-artifacts": 17, "add-snapshots": 9, "add-choice-workflow": 9},
        )

    def test_an_entry_names_its_source(self):
        entries = {e["id"]: e for e in choice.read_questions(SET)}
        q1 = entries["add-choice-workflow/q1"]
        self.assertEqual(q1["source"], {"ledger": "add-choice-workflow", "entry": "q1"})
        self.assertEqual(q1["scope"], "product")
        self.assertEqual(q1["question"], "Where does the experiment of milestone 2 run?")
        self.assertEqual(
            list(q1["options"].items()),
            [
                ("a", "Develop here, prove on deep research. Recall is built and tuned on the new workflow, and its score is a reported number. The blind comparison on deep research stays the finish line of milestone 2."),
                ("b", "Move the experiment here. The finish line becomes a pass mark on letters, set before the first run, and no blind comparison runs on deep research."),
                ("c", "Both count. A pass mark here and the blind comparison on deep research, and milestone 2 is done when both pass."),
            ],
        )
        self.assertEqual(q1["letter"], "b")
        self.assertEqual(
            q1["words"],
            "I don't want to use deep research at all for the recall test, it is too expensive and needs more work to be useful. That is WHY I wanted a NEW workflow.",
        )

    def test_an_entry_with_no_words_of_the_owner_holds_none(self):
        entries = {e["id"]: e for e in choice.read_questions(SET)}
        q3 = entries["add-choice-workflow/q3"]
        self.assertEqual(q3["letter"], "a")
        self.assertIsNone(q3["words"])

    def test_no_entry_holds_a_field_of_the_agent(self):
        for e in choice.read_questions(SET):
            with self.subTest(entry=e.get("id")):
                self.assertLessEqual(set(e), ENTRY_FIELDS)
                for field in ("recommended", "recommendation", "reason", "predicted_answer", "predicted_outcome", "prediction"):
                    self.assertNotIn(field, e)


class AGoodSet(QuestionSetCase):
    def test_a_set_with_no_fault_reads_as_its_entries(self):
        entries = [entry("add-gate-ui/q3"), entry("add-snapshots/q1", options={"a": "x", "b": "y", "c": "z", "d": "w"}, letter="d")]
        self.assertEqual(self.read(entries), entries)


class AFaultySet(QuestionSetCase):
    def test_two_entries_with_the_same_id_are_refused(self):
        with self.assertRaisesRegex(ValueError, "add-gate-ui/q3"):
            self.read([entry("add-gate-ui/q3"), entry("add-gate-ui/q3", letter="b")])

    def test_an_entry_with_one_option_is_refused(self):
        with self.assertRaisesRegex(ValueError, "add-gate-ui/q5"):
            self.read([entry("add-gate-ui/q3"), entry("add-gate-ui/q5", options={"a": "The only one."})])

    def test_an_entry_with_five_options_is_refused(self):
        options = {"a": "1", "b": "2", "c": "3", "d": "4", "e": "5"}
        with self.assertRaisesRegex(ValueError, "add-gate-ui/q5"):
            self.read([entry("add-gate-ui/q3"), entry("add-gate-ui/q5", options=options)])

    def test_a_letter_that_is_no_option_is_refused(self):
        with self.assertRaises(ValueError) as caught:
            self.read([entry("add-gate-ui/q3"), entry("add-gate-ui/q5", letter="c")])
        self.assertIn("add-gate-ui/q5", str(caught.exception))
        self.assertRegex(str(caught.exception), r"\bc\b")

    def test_an_entry_with_a_field_of_the_agent_is_refused(self):
        for field, value in (("recommended", "a"), ("reason", "Because."), ("predicted_answer", "a"), ("predicted_outcome", "It goes well.")):
            with self.subTest(field=field):
                with self.assertRaises(ValueError) as caught:
                    self.read([entry("add-gate-ui/q3"), entry("add-gate-ui/q5", **{field: value})])
                self.assertIn("add-gate-ui/q5", str(caught.exception))
                self.assertIn(field, str(caught.exception))



# An entry with words of the owner, three options and the owner's letter b.
WORDED = entry(
    "add-snapshots/q2",
    options={"a": "Keep one copy.", "b": "Keep every copy.", "c": "Keep no copy."},
    letter="b",
    words="Every copy, so that I can go back.",
)


def result(id, letter, seen, status="delivered"):
    """What a run of a pass yields to the score: letter is the letter the run gave, None for no answer."""
    return {"id": id, "status": status, "letter": letter, "order": seen}


class TheStartOfARun(unittest.TestCase):
    """A run of the pass gets only the question and its options."""

    # Spec workflow-manifests, scenario "The eval scripts build loom start commands for workflow
    # folders", and spec choice-workflow: the workflow is the folder workflows/choice.
    def test_a_run_starts_the_workflow_folder(self):
        args = choice.start_args(WORDED)
        self.assertEqual(args[:2], ["start", "workflows/choice"])

    def test_a_run_names_no_path_under_modules(self):
        for slot in (None, "recall=choice-lessons"):
            with self.subTest(slot=slot):
                args = choice.start_args(WORDED, slot=slot)
                self.assertFalse([a for a in args if a.startswith("modules/") or "/modules/choice" in a], args)

    def test_the_question_of_a_run_holds_no_answer(self):
        args = choice.start_args(WORDED)
        question = json.loads(args[2])
        self.assertEqual(set(question), {"question", "options"})
        self.assertEqual(question["question"], "Which one?")
        self.assertEqual(sorted(question["options"].values()), ["Keep every copy.", "Keep no copy.", "Keep one copy."])
        text = " ".join(args)
        for absent in ("Every copy, so that I can go back.", "add-snapshots/q2", "add-snapshots", "letter", "words", "source", "scope"):
            with self.subTest(absent=absent):
                self.assertNotIn(absent, text)

    def test_a_pass_with_a_slot_passes_the_flag(self):
        # The pass has --slot recall=choice-lessons, and the value of the flag goes to loom start as it is.
        args = choice.start_args(WORDED, slot="recall=choice-lessons")
        self.assertEqual(args.count("--slot"), 1)
        self.assertEqual(args[args.index("--slot") + 1], "recall=choice-lessons")

    def test_a_pass_with_no_slot_passes_no_flag(self):
        args = choice.start_args(WORDED)
        self.assertFalse([a for a in args if a.startswith("--slot")])


class TheOrderOfTheOptions(unittest.TestCase):
    """A run sees the options in an order that the id of the question fixes."""

    def test_the_order_of_an_entry_is_the_same_in_every_pass(self):
        first = choice.question_object(WORDED)
        second = choice.question_object(dict(WORDED, options=dict(WORDED["options"])))
        self.assertEqual(list(first["options"].items()), list(second["options"].items()))

    def test_the_order_depends_only_on_the_id(self):
        other = dict(WORDED, question="Which copy?", letter="c", words=None)
        self.assertEqual(choice.order(WORDED), choice.order(other))

    def test_every_option_of_the_entry_reaches_the_run(self):
        question = choice.question_object(WORDED)
        self.assertEqual(sorted(question["options"]), ["a", "b", "c"])
        self.assertEqual(sorted(question["options"].values()), sorted(WORDED["options"].values()))
        seen = choice.order(WORDED)
        for run_letter, text in question["options"].items():
            with self.subTest(run_letter=run_letter):
                self.assertEqual(WORDED["options"][seen[run_letter]], text)

    def test_the_order_does_not_follow_the_entry_everywhere(self):
        moved = []
        for e in choice.read_questions(SET):
            seen = choice.order(e)
            under = [run_letter for run_letter, entry_letter in seen.items() if entry_letter == e["letter"]]
            if under != [e["letter"]]:
                moved.append(e["id"])
        self.assertTrue(moved, "in every entry the option of the owner stands under its own letter")

    def test_the_letter_of_a_run_is_translated_back(self):
        seen = {"a": "b", "b": "c", "c": "a"}
        self.assertEqual(choice.translate(seen, "c"), "a")

    def test_a_translated_letter_counts_as_a_match(self):
        owner_a = entry("add-gate-ui/q3", options={"a": "x", "b": "y", "c": "z"}, letter="a")
        text = choice.score([result("add-gate-ui/q3", "c", {"a": "b", "b": "c", "c": "a"})], [owner_a])
        self.assertIn("1 of 1 letters match", text)


class OnlyTheNamedQuestions(unittest.TestCase):
    """A pass runs only the named questions on request."""

    ENTRIES = [entry("add-gate-ui/q3"), entry("add-gate-ui/q5"), entry("add-snapshots/q1")]

    def test_only_the_named_questions_are_selected(self):
        chosen = choice.select(self.ENTRIES, ["add-snapshots/q1", "add-gate-ui/q3"])
        self.assertEqual(sorted(e["id"] for e in chosen), ["add-gate-ui/q3", "add-snapshots/q1"])

    def test_an_unknown_id_is_refused(self):
        with self.assertRaisesRegex(ValueError, "add-gate-ui/q99"):
            choice.select(self.ENTRIES, ["add-gate-ui/q3", "add-gate-ui/q99"])


class TheScore(unittest.TestCase):
    """A pass prints how many letters match."""

    SAME = {"a": "a", "b": "b", "c": "c"}

    def test_the_score_counts_the_matching_letters(self):
        entries = [
            entry("add-gate-ui/q1", options={"a": "x", "b": "y", "c": "z"}, letter="b"),
            entry("add-gate-ui/q2", options={"a": "x", "b": "y", "c": "z"}, letter="c"),
            entry("add-gate-ui/q3", options={"a": "x", "b": "y", "c": "z"}, letter="a"),
        ]
        results = [
            result("add-gate-ui/q1", "b", self.SAME),
            result("add-gate-ui/q2", "a", self.SAME),
            result("add-gate-ui/q3", None, self.SAME),
        ]
        text = choice.score(results, entries)
        self.assertIn("1 of 3 letters match", text)
        self.assertIn("1 run gave no answer", text)

    def test_a_run_that_is_not_delivered_gives_no_answer(self):
        entries = [
            entry("add-gate-ui/q1", options={"a": "x", "b": "y", "c": "z"}, letter="b"),
            entry("add-gate-ui/q2", options={"a": "x", "b": "y", "c": "z"}, letter="c"),
        ]
        results = [
            result("add-gate-ui/q1", "b", self.SAME, status="failed"),
            result("add-gate-ui/q2", "c", self.SAME),
        ]
        text = choice.score(results, entries)
        self.assertIn("1 of 2 letters match", text)
        self.assertIn("1 run gave no answer", text)

    def test_the_most_common_letter_is_printed(self):
        entries = [
            entry("add-gate-ui/q1", options={"a": "x", "b": "y"}, letter="a"),
            entry("add-gate-ui/q2", options={"a": "x", "b": "y"}, letter="b"),
            entry("add-gate-ui/q3", options={"a": "x", "b": "y", "c": "z"}, letter="c"),
        ]
        results = [
            result("add-gate-ui/q1", "a", {"a": "a", "b": "b"}),
            result("add-gate-ui/q2", "a", {"a": "b", "b": "a"}),
            result("add-gate-ui/q3", "a", {"a": "a", "b": "c", "c": "b"}),
        ]
        text = choice.score(results, entries)
        self.assertIn("a held the owner's option in 2 of 3 questions", text)


# The shared file of records: the expected records of a miss (spec choice-scoring, design A6).
SHARED_RECORDS = pathlib.Path(__file__).resolve().parent.parent / "cmd" / "loom" / "testdata" / "choice-records.json"

# The owner chose c of the entry, and the run saw that option under b. The words are those of the shared file.
SEEN_UNDER_B = {"a": "a", "b": "c", "c": "b"}
WORDED_MISS = entry(
    "add-snapshots/q4",
    options={"a": "Keep one copy.", "b": "Keep no copy.", "c": "Keep every copy."},
    letter="c",
    words="Every copy, so that I can go back.",
)
SAME = {"a": "a", "b": "b", "c": "c"}
UNWORDED = entry("add-gate-ui/q5", options={"a": "x", "b": "y", "c": "z"}, letter="c", words=None)


class TheRecordsOfAPass(unittest.TestCase):
    """The feedback records of a pass come from the answers of the owner."""

    def test_a_match_gives_an_accept(self):
        owner_a = entry("add-gate-ui/q3", options={"a": "x", "b": "y", "c": "z"}, letter="a", words="A, as I said.")
        records = choice.run_records(result("add-gate-ui/q3", "a", SAME), owner_a)
        self.assertEqual(records, [{"target": {"artifact": "answer.json"}, "kind": "accept", "author": {"kind": "person"}}])

    def test_a_match_under_another_letter_gives_an_accept(self):
        # The run gave b, and it saw the owner's option c under b: a match.
        records = choice.run_records(result("add-snapshots/q4", "b", SEEN_UNDER_B), WORDED_MISS)
        self.assertEqual(records, [{"target": {"artifact": "answer.json"}, "kind": "accept", "author": {"kind": "person"}}])

    def test_a_miss_gives_a_correction_with_the_words_of_the_owner(self):
        records = choice.run_records(result("add-snapshots/q4", "a", SEEN_UNDER_B), WORDED_MISS)
        with open(SHARED_RECORDS, encoding="utf-8") as f:
            shared = json.load(f)
        self.assertEqual(records, shared["records"])
        # What the spec says the shared file holds: one correction of the field choice of the item choice to b.
        self.assertEqual(records, [{
            "target": {"artifact": "answer.json", "selector": {"item": "choice", "field": "choice"}},
            "kind": "correction",
            "value": "b",
            "reason": WORDED_MISS["words"],
            "author": {"kind": "person"},
        }])


class ARunWithNoReasonToGive(unittest.TestCase):
    """A run with no reason to give gets no record."""

    def test_a_miss_with_no_words_gives_no_record(self):
        self.assertEqual(choice.run_records(result("add-gate-ui/q5", "a", SAME), UNWORDED), [])

    def test_a_miss_with_no_words_is_listed(self):
        self.assertEqual(choice.misses_with_no_words([result("add-gate-ui/q5", "a", SAME)], [UNWORDED]), ["add-gate-ui/q5"])

    def test_only_the_misses_with_no_words_are_listed(self):
        unworded_match = entry("add-gate-ui/q6", options={"a": "x", "b": "y"}, letter="a", words=None)
        entries = [UNWORDED, WORDED_MISS, unworded_match]
        results = [
            result("add-gate-ui/q5", "a", SAME),
            result("add-snapshots/q4", "a", SEEN_UNDER_B),
            result("add-gate-ui/q6", "a", {"a": "a", "b": "b"}),
        ]
        self.assertEqual(choice.misses_with_no_words(results, entries), ["add-gate-ui/q5"])

    def test_a_run_with_no_answer_gives_no_record(self):
        cases = {
            "no letter": result("add-snapshots/q4", None, SEEN_UNDER_B),
            "not delivered": result("add-snapshots/q4", "a", SEEN_UNDER_B, status="failed"),
        }
        for name, r in cases.items():
            with self.subTest(name):
                self.assertEqual(choice.run_records(r, WORDED_MISS), [])


def stored_result(run, id, letter, seen, status="delivered"):
    """A result as the file of a pass keeps it: what the run yields to the score, with the id of the run."""
    return dict(result(id, letter, seen, status), run=run)


class ASecondCallStoresOnlyTheNewRecords(unittest.TestCase):
    """A second call stores only the records that are new."""

    MATCHED = entry("add-gate-ui/q3", options={"a": "x", "b": "y", "c": "z"}, letter="a", words=None)
    MATCHED_TOO = entry("add-gate-ui/q6", options={"a": "x", "b": "y"}, letter="b", words=None)
    WORDS_SINCE = "The third, so that the store stays small."

    def picked(self, results, entries, stored):
        """Return the id of each run that the script picks, with the records of that run."""
        return [(r["run"], records) for r, records in choice.runs_to_store(results, entries, stored)]

    def test_a_run_that_is_stored_is_left_out(self):
        # Three runs with records: a match, a miss with words of the owner, and a match.
        entries = [self.MATCHED, WORDED_MISS, self.MATCHED_TOO]
        results = [
            stored_result("run-1", "add-gate-ui/q3", "a", SAME),
            stored_result("run-2", "add-snapshots/q4", "a", SEEN_UNDER_B),
            stored_result("run-3", "add-gate-ui/q6", "b", {"a": "a", "b": "b"}),
        ]
        picked = self.picked(results, entries, {"run-1"})
        self.assertEqual([run for run, _ in picked], ["run-2", "run-3"])

    def test_a_first_call_picks_every_run_with_records(self):
        entries = [self.MATCHED, WORDED_MISS]
        results = [
            stored_result("run-1", "add-gate-ui/q3", "a", SAME),
            stored_result("run-2", "add-snapshots/q4", "a", SEEN_UNDER_B),
        ]
        picked = self.picked(results, entries, set())
        self.assertEqual([run for run, _ in picked], ["run-1", "run-2"])

    def test_a_run_with_no_records_is_not_picked(self):
        # A miss on an entry with no words, and a run with no answer: neither has a record to store.
        entries = [self.MATCHED, UNWORDED, WORDED_MISS]
        results = [
            stored_result("run-1", "add-gate-ui/q3", "a", SAME),
            stored_result("run-2", "add-gate-ui/q5", "a", SAME),
            stored_result("run-3", "add-snapshots/q4", None, SEEN_UNDER_B),
        ]
        picked = self.picked(results, entries, set())
        self.assertEqual([run for run, _ in picked], ["run-1"])

    def test_a_miss_that_got_words_since_is_stored(self):
        # The earlier call stored the match run-1. The miss run-2 had no record then, because its
        # entry held no words. The owner added words, and the script picks the runs again.
        results = [
            stored_result("run-1", "add-gate-ui/q3", "a", SAME),
            stored_result("run-2", "add-gate-ui/q5", "a", SAME),
        ]
        entries = [self.MATCHED, dict(UNWORDED, words=self.WORDS_SINCE)]
        picked = self.picked(results, entries, {"run-1"})
        # The owner chose c, and the run saw that option under c.
        self.assertEqual(picked, [("run-2", [{
            "target": {"artifact": "answer.json", "selector": {"item": "choice", "field": "choice"}},
            "kind": "correction",
            "value": "c",
            "reason": "The third, so that the store stays small.",
            "author": {"kind": "person"},
        }])])


if __name__ == "__main__":
    unittest.main()
