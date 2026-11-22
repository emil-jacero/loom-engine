"""Run with: python3 -m unittest discover -s modules/research/tests"""

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src" / "research"))

from checks import check_findings, check_plan, check_quotes, page_key  # noqa: E402


def plan(*angles):
    return {"angles": list(angles)}


def angle(question="What does it cost?", why="The report compares cost."):
    return {"question": question, "why": why}


class CheckPlan(unittest.TestCase):
    def test_a_plan_with_distinct_angles_is_valid(self):
        self.assertEqual(check_plan(plan(angle("What does A cost?"), angle("What does B cost?"))), [])

    def test_a_value_that_is_no_plan_is_named(self):
        self.assertEqual(check_plan(["an angle"]), ["the plan is not a JSON object"])
        self.assertEqual(check_plan({"angle": []}), ['"angles" is missing or is not a list'])

    def test_too_few_and_too_many_angles_are_named(self):
        self.assertEqual(check_plan(plan(angle())), ["the plan has 1 angles, and it must have 2 to 6"])
        seven = plan(*[angle(f"Question {n}?") for n in range(7)])
        self.assertEqual(check_plan(seven), ["the plan has 7 angles, and it must have 2 to 6"])

    def test_every_error_in_a_bad_plan_is_named(self):
        bad = plan(angle(), "not an object", {"question": " ", "why": 3}, angle("what does it  COST?"))
        self.assertEqual(
            check_plan(bad),
            [
                "angle 2 is not a JSON object",
                'angle 3: "question" is missing or empty',
                'angle 3: "why" is missing or empty',
                "angle 4 repeats the question of an earlier angle",
            ],
        )


PAGE = "# Start times\n\nThe sandbox \u201cstarts in 150\u00a0milliseconds\u201d on the [test machine](https://example.org/m), says the guide. It needs 12 MiB of memory per sandbox."


def finding(quote="starts in 150 milliseconds", url="https://example.org/guide", claim="It starts in 150 ms."):
    return {"claim": claim, "url": url, "quote": quote}


class CheckFindings(unittest.TestCase):
    def test_findings_with_gaps_are_valid(self):
        self.assertEqual(check_findings({"findings": [finding()], "gaps": ["No number for memory."]}), [])
        self.assertEqual(check_findings({"findings": [finding()]}), [])

    def test_a_value_that_holds_no_findings_is_named(self):
        self.assertEqual(check_findings([]), ["the reply is not a JSON object"])
        self.assertEqual(check_findings({"gaps": []}), ['"findings" is missing or is not a list'])
        self.assertEqual(check_findings({"findings": []}), ["the reply has 0 findings, and it must have 1 to 30"])

    def test_every_error_in_bad_findings_is_named(self):
        bad = {"findings": [finding(), "text", {"claim": "A claim.", "url": "example.org", "quote": ""}], "gaps": "none"}
        self.assertEqual(
            check_findings(bad),
            [
                "finding 2 is not a JSON object",
                'finding 3: "quote" is missing or empty',
                'finding 3: "url" is not a web address',
                '"gaps" is not a list of strings',
            ],
        )


class CheckQuotes(unittest.TestCase):
    pages = {page_key("https://example.org/guide/"): PAGE}

    def test_a_quote_that_is_on_its_page_passes(self):
        for quote in (
            "starts in 150 milliseconds",
            "The sandbox \"starts in 150 milliseconds\" on the test machine, says the guide.",  # no link address, plain marks
            "  STARTS in 150\nmilliseconds on the test machine ",
            "The sandbox starts in 150 milliseconds ... It needs 12 MiB of memory",
            "starts in 150 milliseconds [\u2026] 12 MiB of memory per sandbox",
        ):
            self.assertEqual(check_quotes([finding(quote, "https://example.org/guide#start")], self.pages), {}, quote)

    def test_a_quote_that_is_not_on_its_page_is_named(self):
        got = check_quotes(
            [
                finding(),
                finding("starts in 5 milliseconds on any machine"),
                finding("starts in 150 milliseconds ... and needs no memory at all"),
                finding("150", claim="Too short to mean anything."),
                finding(url="https://example.org/other"),
            ],
            self.pages,
        )
        self.assertEqual(sorted(got), [2, 3, 4, 5])
        self.assertIn("is not on the page at https://example.org/guide word for word", got[2])
        self.assertIn("shorter than 20 characters", got[4])
        self.assertIn("https://example.org/other was not fetched", got[5])


if __name__ == "__main__":
    unittest.main()
