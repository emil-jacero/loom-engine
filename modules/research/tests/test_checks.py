"""Run with: python3 -m unittest discover -s modules/research/tests"""

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src" / "research"))

from checks import check_figures, check_findings, check_plan, check_quotes, check_report, opening, page_key, report_links, title, words  # noqa: E402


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



URLS = {"https://a.example/guide", "https://a.example/guide/start", "https://en.example/wiki/Sandbox_(computing)"}
BODY = " ".join(["The sandbox starts fast."] * 60)  # 240 words


def report(text):
    return f"# Which sandbox\n\n{BODY}\n\n{text}\n"


class CheckReport(unittest.TestCase):
    def test_a_report_that_links_to_findings_passes(self):
        text = "It starts in 150 ms ([the guide](https://a.example/guide/start)), as [the wiki](https://en.example/wiki/Sandbox_(computing)) says."
        self.assertEqual(check_report(report(text), URLS), [])
        self.assertEqual(
            report_links(report(text), URLS),
            (["https://a.example/guide/start", "https://en.example/wiki/Sandbox_(computing)"], []),
        )

    def test_an_address_that_is_no_finding_is_named(self):
        text = "See [the guide](https://a.example/guide) and [a blog](https://b.example/post)."
        self.assertEqual(
            check_report(report(text), URLS),
            ["https://b.example/post is not the address of a finding. Link only to the address of a finding, copied exactly"],
        )

    def test_a_findings_address_with_a_fragment_or_without_a_link_passes(self):
        text = "See [the guide](https://a.example/guide#start), or https://a.example/guide/."
        self.assertEqual(report_links(report(text), URLS), (["https://a.example/guide"], []))

    def test_a_report_without_a_title_a_body_or_a_link_is_named(self):
        self.assertEqual(
            check_report("Here is the report.\n\n# Which sandbox\n", URLS),
            [
                'the first line is not the title, which starts with "# "',
                "the report has fewer than 200 words",
                "the report links to no finding",
            ],
        )

    def test_the_title_is_the_first_line(self):
        self.assertEqual(title("# Which sandbox \n\nText."), "Which sandbox")



VERTEX = "https://cloud.example/vertex-ai/context-cache"
PRICES = "https://ai.example/pricing"
SOURCES = [
    {"claim": "Implicit caching on Vertex AI gives a 90% discount on cached tokens.", "url": VERTEX,
     "quote": "Implicit caching gives a 90 % discount on cached input tokens"},
    {"claim": "Output costs $1,000 per billion tokens.", "url": PRICES, "quote": "Output: 1000 dollars per 1B tokens, since 2025"},
]


class CheckFigures(unittest.TestCase):
    def test_figures_that_a_finding_of_the_linked_page_holds_pass(self):
        text = (
            "Implicit caching gives a 90% discount ([Vertex AI](https://cloud.example/vertex-ai/context-cache#implicit)). "
            "Output costs $1000 per 1 billion tokens in 2026, as [the price list](https://ai.example/pricing) shows.\n\n"
            "1. The discount of 90 percent is automatic, says https://cloud.example/vertex-ai/context-cache.\n"
        )
        self.assertEqual(check_figures(report(text), SOURCES), [])

    def test_the_q05_figures_next_to_a_page_that_holds_only_one_are_named(self):
        sentence = "Implicit caching gives a 95%, 90% or 75% discount by model ([Vertex AI](https://cloud.example/vertex-ai/context-cache))."
        self.assertEqual(
            check_figures(report("Caching pays. " + sentence + " It is on by default."), SOURCES),
            [{"sentence": sentence, "urls": [VERTEX], "figures": ["95%", "75%"]}],
        )

    def test_a_figure_from_another_page_is_named(self):
        sentence = "| Output | $1,000 per 1B tokens | 90% off when cached | [Prices](https://ai.example/pricing) |"
        self.assertEqual(
            check_figures(report(sentence), SOURCES),
            [{"sentence": sentence, "urls": [PRICES], "figures": ["90%"]}],
        )

    def test_a_figure_passes_when_any_page_linked_in_its_sentence_holds_it(self):
        text = "Cached tokens cost 90% less ([Vertex AI](https://cloud.example/vertex-ai/context-cache)), and output costs $1,000 per 1B ([prices](https://ai.example/pricing))."
        self.assertEqual(check_figures(report(text), SOURCES), [])

    def test_years_versions_and_sentences_without_a_link_are_not_checked(self):
        text = (
            "In 2024 Gemini 2.5 and GPT-4 came out on 2025-03-01 ([Vertex AI](https://cloud.example/vertex-ai/context-cache)). "
            "Some say 40% of tokens are cached."
        )
        self.assertEqual(check_figures(report(text), SOURCES), [])


class Words(unittest.TestCase):
    def test_a_links_address_and_a_tables_rule_are_not_words(self):
        text = "# Two words\n\nSee [the guide](https://a.example/wiki/Sandbox_(computing)) now.\n\n| A | B |\n|---|:-:|\n| 1.5 ms | 20% |\n"
        self.assertEqual(words(text), 11)

    def test_the_opening_is_the_text_under_the_title(self):
        self.assertEqual(opening("# Title\n\n**Summary.** One two three four five.\n\n## Body\n\nMore.\n").strip(), "**Summary.** One two three four five.")

    def test_the_opening_is_the_first_section_when_the_title_has_no_text(self):
        self.assertEqual(opening("# Title\n\n## Summary\n\nOne two three.\n\n## Body\n\nMore.\n").strip(), "One two three.")


if __name__ == "__main__":
    unittest.main()
