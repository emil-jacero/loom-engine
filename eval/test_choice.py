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


if __name__ == "__main__":
    unittest.main()
