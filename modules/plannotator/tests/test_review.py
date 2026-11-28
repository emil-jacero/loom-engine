"""Run with: python3 -m unittest discover -s modules/plannotator/tests

The tests of the pure functions of the Plannotator module: the parser that
turns Plannotator's result into the result of a page, the search for a quote,
and the check of the binary's SHA-256. No test runs Plannotator or Dagger.

The feedback texts follow the Markdown that Plannotator 0.28.32 writes
(evidence/03-plannotator-research/note.md of the change add-gate-ui, and
packages/editor/directEdits.ts and annotateSubmission.ts at tag v0.28.32).
"""

import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src" / "plannotator"))

import review  # noqa: E402

# The file that the owner reviewed in the prototype, byte for byte
# (evidence/01-plannotator-service/plan.md).
PLAN = """# Plan: prompt caching across providers

## Angles

1. How Anthropic prompt caching works: breakpoints, TTL, what invalidates it.
2. How OpenAI automatic caching works, and its minimum prefix length.
3. How Google Gemini context caching is priced and expires.

## Why

Each angle covers one provider, so the report can compare them side by side.
"""

# The real result of the prototype's second run, byte for byte
# (evidence/01-plannotator-service/run2/host-result.json): a general comment,
# a comment on a selection and a deletion, sent with "Send feedback".
REAL_RESULT = r"""{"decision":"annotated","feedback":"# File Feedback\n\nI've reviewed this file and have 3 pieces of feedback:\n\n## 1. General feedback about the file\n> Global comment\n\n## 2. (line 5) Feedback on: \"How Anthropic prompt caching works: breakpoints, TTL, what invalidates it.\"\n> Comment 1\n\n## 3. (line 6) Remove this\n```\nw OpenAI automatic caching works, and its minimum p\n```\n> I don't want this in the file.\n\n---\n"}"""

REAL_FEEDBACK = json.loads(REAL_RESULT)["feedback"]

# Plannotator's zero-feedback sentence (ANNOTATE_NO_FEEDBACK_SENTENCE).
NO_FEEDBACK = "User reviewed the document and has no feedback."

PERSON = {"kind": "person"}


def plannotator(decision, feedback=None):
    """Plannotator's result file, as its strict serializer writes it."""
    result = {"decision": decision}
    if feedback is not None:
        result["feedback"] = feedback
    return json.dumps(result)


def general(text):
    return f"General feedback about the file\n> {text}\n"


def on_selection(label, selection, text):
    return f'({label}) Feedback on: "{selection}"\n> {text}\n'


def deletion(label, selection):
    return f"({label}) Remove this\n```\n{selection}\n```\n> I don't want this in the file.\n"


def file_feedback(*entries):
    """The feedback text of a review of one file, with its numbered entries."""
    count = len(entries)
    pieces = "1 piece" if count == 1 else f"{count} pieces"
    body = "".join(f"## {i}. {entry}\n" for i, entry in enumerate(entries, 1))
    return f"# File Feedback\n\nI've reviewed this file and have {pieces} of feedback:\n\n{body}---\n"


def count_overlapping(text, sub):
    """How often the kernel's record check finds sub in text."""
    return sum(1 for i in range(len(text)) if text.startswith(sub, i))


def only_record(test, source, feedback):
    page = review.page_result(plannotator("annotated", feedback), source, "report.md")
    test.assertEqual(len(page["records"]), 1, page["records"])
    return page["records"][0]


class Results(unittest.TestCase):
    """The Plannotator module turns a review into the result of a page."""

    def test_an_approved_review_gives_approve(self):
        # The real result of the prototype's first run.
        page = review.page_result('{"decision":"approved"}', PLAN, "plan.md")
        self.assertEqual(page["result"], "approve")
        self.assertEqual(page["comment"], "")
        self.assertEqual(page["records"], [])

    def test_an_approved_review_keeps_its_comments(self):
        feedback = file_feedback(on_selection("line 6", "minimum prefix length", "Name the number."))
        page = review.page_result(plannotator("approved", feedback), PLAN, "plan.md")
        self.assertEqual(page["result"], "approve")
        self.assertEqual(page["comment"], feedback)
        self.assertEqual(len(page["records"]), 1)
        self.assertEqual(page["records"][0]["value"], "Name the number.")

    def test_a_review_with_feedback_gives_feedback(self):
        feedback = file_feedback(
            on_selection("line 5", "breakpoints", "How many are allowed?"),
            on_selection("line 6", "minimum prefix length", "Name the number."),
            on_selection("line 7", "priced and expires", "Add the storage price."),
        )
        page = review.page_result(plannotator("annotated", feedback), PLAN, "plan.md")
        self.assertEqual(page["result"], "feedback")
        self.assertEqual(page["comment"], feedback)
        self.assertEqual(
            [r["value"] for r in page["records"]],
            ["How many are allowed?", "Name the number.", "Add the storage price."],
        )

    def test_a_dismissed_review_gives_none(self):
        page = review.page_result('{"decision":"dismissed"}', PLAN, "plan.md")
        self.assertEqual(page["result"], "none")
        self.assertEqual(page["records"], [])

    def test_a_review_with_no_comment_gives_no_record(self):
        page = review.page_result(plannotator("annotated", NO_FEEDBACK), PLAN, "plan.md")
        self.assertEqual(page["result"], "feedback")
        self.assertEqual(page["comment"], NO_FEEDBACK)
        self.assertEqual(page["records"], [])

    def test_every_record_is_a_comment_by_a_person_on_the_file(self):
        feedback = file_feedback(
            general("Shorter, please."),
            on_selection("line 5", "breakpoints", "How many are allowed?"),
            deletion("line 7", "priced and expires"),
        )
        page = review.page_result(plannotator("annotated", feedback), PLAN, "plan.md")
        self.assertEqual(len(page["records"]), 3)
        for record in page["records"]:
            with self.subTest(record=record):
                self.assertEqual(record["kind"], "comment")
                self.assertEqual(record["author"], PERSON)
                self.assertEqual(record["target"]["artifact"], "plan.md")


class RealResult(unittest.TestCase):
    """The Done when line of S6, and the scenario on the prototype's result."""

    def test_the_real_result_of_the_prototype_gives_three_records(self):
        page = review.page_result(REAL_RESULT, PLAN, "plan.md")
        self.assertEqual(page["result"], "feedback")
        self.assertEqual(page["comment"], REAL_FEEDBACK)
        self.assertEqual(len(page["records"]), 3)
        general_record, selection_record, deletion_record = page["records"]

        self.assertEqual(
            general_record,
            {"target": {"artifact": "plan.md"}, "kind": "comment", "value": "Global comment", "author": PERSON},
        )
        self.assertEqual(
            selection_record,
            {
                "target": {
                    "artifact": "plan.md",
                    "selector": {"quote": "How Anthropic prompt caching works: breakpoints, TTL, what invalidates it."},
                },
                "kind": "comment",
                "value": "Comment 1",
                "author": PERSON,
            },
        )
        self.assertEqual(
            deletion_record["target"],
            {"artifact": "plan.md", "selector": {"quote": "w OpenAI automatic caching works, and its minimum p"}},
        )
        self.assertEqual(deletion_record["kind"], "comment")
        self.assertEqual(deletion_record["author"], PERSON)
        self.assertTrue(deletion_record["value"].endswith("I don't want this in the file."), deletion_record["value"])

    def test_every_quote_of_the_real_result_passes_the_kernel_check(self):
        page = review.page_result(REAL_RESULT, PLAN, "plan.md")
        quoted = [r for r in page["records"] if "selector" in r["target"]]
        self.assertEqual(len(quoted), 2)
        for record in quoted:
            s = record["target"]["selector"]
            with self.subTest(quote=s["quote"]):
                self.assertEqual(count_overlapping(PLAN, s.get("prefix", "") + s["quote"] + s.get("suffix", "")), 1)


class CommentTypes(unittest.TestCase):
    """Each comment type becomes a comment record."""

    def test_a_general_comment_targets_the_whole_file(self):
        record = only_record(self, PLAN, file_feedback(general("Global comment")))
        self.assertEqual(record["target"], {"artifact": "report.md"})
        self.assertEqual(record["value"], "Global comment")

    def test_a_comment_on_a_selection_targets_its_quote(self):
        selection = "How Anthropic prompt caching works"
        record = only_record(self, PLAN, file_feedback(on_selection("line 5", selection, "Comment 1")))
        self.assertEqual(record["target"]["selector"]["quote"], selection)
        self.assertEqual(record["value"], "Comment 1")

    def test_a_deletion_becomes_a_comment_on_its_quote(self):
        selection = "and its minimum prefix length"
        record = only_record(self, PLAN, file_feedback(deletion("line 6", selection)))
        self.assertEqual(record["kind"], "comment")
        self.assertEqual(record["target"]["selector"]["quote"], selection)
        value = record["value"]
        note = "I don't want this in the file."
        self.assertTrue(value.endswith(note), value)
        # The text says first that the passage is to be removed, then the note.
        self.assertIn("remove", value[: -len(note)].lower())

    def test_a_direct_edit_becomes_one_comment_with_the_diff(self):
        # buildDirectEditsSection of directEdits.ts, with no annotation: the
        # zero-feedback sentence gives way to the edits section alone.
        record = only_record(self, PLAN, DIRECT_EDITS)
        self.assertEqual(record["target"], {"artifact": "report.md"})
        self.assertEqual(record["kind"], "comment")
        self.assertIn(PATCH, record["value"])

    def test_a_direct_edit_beside_comments_gives_one_record_more(self):
        # composeFeedbackWithDirectEdits: the edits section, a rule, then the
        # annotations.
        feedback = DIRECT_EDITS + "\n\n---\n\n" + file_feedback(general("Global comment"))
        page = review.page_result(plannotator("annotated", feedback), PLAN, "plan.md")
        self.assertEqual(page["comment"], feedback)
        self.assertEqual(len(page["records"]), 2, page["records"])
        with_diff = [r for r in page["records"] if PATCH in r["value"]]
        self.assertEqual(len(with_diff), 1)
        self.assertEqual(with_diff[0]["target"], {"artifact": "plan.md"})
        self.assertIn("Global comment", [r["value"] for r in page["records"]])

    def test_an_item_of_an_unknown_type_becomes_a_comment_on_the_whole_file(self):
        """Scenario: An item of an unknown type becomes a comment on the whole file."""
        # An item that is no general comment, no comment on a selection and
        # no deletion, in the place of Plannotator's comment on an image.
        item = '(line 4) Feedback on image "chart.png"\n> Make the chart larger.\n'
        record = only_record(self, PLAN, file_feedback(item))
        self.assertEqual(record["target"], {"artifact": "report.md"})
        self.assertEqual(record["kind"], "comment")
        self.assertIn("Make the chart larger.", record["value"])


PATCH = """===================================================================
--- plan.md (original)
+++ plan.md (edited)
@@ -5,3 +5,3 @@
 1. How Anthropic prompt caching works: breakpoints, TTL, what invalidates it.
-2. How OpenAI automatic caching works, and its minimum prefix length.
+2. How OpenAI caching works.
 3. How Google Gemini context caching is priced and expires."""

DIRECT_EDITS = (
    "# Direct Edits\n\n"
    "The user edited the document directly. Apply these exact changes — "
    "a unified diff against the version you submitted:\n\n"
    "```diff\n" + PATCH + "\n```"
)


class Quotes(unittest.TestCase):
    """A quote is found in the file's source."""

    def test_a_plain_selection_is_sent_as_it_is(self):
        source = "# Report\n\nPrices change often, so see the pricing tables for details.\n"
        feedback = file_feedback(on_selection("line 3", "Prices change often", "Since when?"))
        record = only_record(self, source, feedback)
        self.assertEqual(record["target"]["selector"], {"quote": "Prices change often"})

    def test_a_selection_that_is_in_the_file_twice_gets_its_context(self):
        source = (
            "# Report\n\n"
            "After one call the cache is warm.\n\n"
            "A long prompt keeps the cache warm for five minutes.\n"
        )
        paragraphs = {
            3: "After one call the cache is warm.",
            5: "A long prompt keeps the cache warm for five minutes.",
        }
        for line, paragraph in paragraphs.items():
            with self.subTest(line=line):
                feedback = file_feedback(on_selection(f"line {line}", "the cache", "Which cache?"))
                s = only_record(self, source, feedback)["target"]["selector"]
                self.assertEqual(s["quote"], "the cache")
                self.assertTrue(s.get("prefix") or s.get("suffix"), s)
                span = s.get("prefix", "") + s["quote"] + s.get("suffix", "")
                self.assertEqual(count_overlapping(source, span), 1, span)
                start = source.index(paragraph)
                at = source.index(span)
                self.assertTrue(start <= at and at + len(span) <= start + len(paragraph), span)

    def test_a_selection_across_a_link_is_sent_with_the_links_syntax(self):
        source = "# Report\n\nPrices change often, so see the [pricing page](https://example.com/p) for details.\n"
        feedback = file_feedback(on_selection("line 3", "see the pricing page for", "Link the archive."))
        record = only_record(self, source, feedback)
        self.assertEqual(record["target"]["selector"]["quote"], "see the [pricing page](https://example.com/p) for")

    def test_a_selection_across_bold_text_is_sent_with_its_syntax(self):
        source = "# Report\n\nThe batch tier costs **twice** as much as the plain tier.\n"
        feedback = file_feedback(on_selection("line 3", "costs twice as", "Is that still true?"))
        record = only_record(self, source, feedback)
        self.assertEqual(record["target"]["selector"]["quote"], "costs **twice** as")

    def test_a_selection_across_a_line_break_of_one_paragraph_is_found(self):
        source = "# Report\n\nGemini context caching is priced\nper hour of storage.\n"
        # Plannotator names a block of two lines as "lines 3–4".
        feedback = file_feedback(on_selection("lines 3–4", "is priced per hour", "At what rate?"))
        record = only_record(self, source, feedback)
        self.assertEqual(record["target"]["selector"]["quote"], "is priced\nper hour")

    def test_a_selection_that_no_search_finds_is_sent_as_it_is(self):
        source = "# Report\n\nThe first paragraph ends here.\n\nThe second paragraph starts here.\n"
        selection = "ends here. The second paragraph"
        feedback = file_feedback(on_selection("line 3", selection, "Join these."))
        record = only_record(self, source, feedback)
        self.assertEqual(record["target"]["selector"]["quote"], selection)
        self.assertEqual(record["value"], "Join these.")


# The SHA-256 of the empty input and of b"abc" (FIPS 180-2, appendix B.1).
SHA256_EMPTY = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
SHA256_ABC = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"


class Pin(unittest.TestCase):
    """The module pins Plannotator."""

    def test_a_binary_with_another_checksum_is_refused(self):
        with self.assertRaises(ValueError) as caught:
            review.check_sha256(b"abc", SHA256_EMPTY)
        message = str(caught.exception)
        self.assertIn(SHA256_EMPTY, message)
        self.assertIn(SHA256_ABC, message)

    def test_a_binary_with_the_pinned_checksum_is_taken(self):
        self.assertIsNone(review.check_sha256(b"abc", SHA256_ABC))


if __name__ == "__main__":
    unittest.main()
