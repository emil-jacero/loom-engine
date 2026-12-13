"""Run with: python3 -m unittest discover -s workflows/deep-research/modules/write/tests

The checks of the report that the model of the step write replies with: its
title, its links to the addresses of findings, its figures against the
findings of the linked pages, its words, and the small URL helper page_key,
which write keeps in its own module (decision of the change
migrate-workflows-to-manifests: research and write each keep page_key, with
no import between sibling modules).

The suite reads the step module write of the workflow folder
workflows/deep-research. It finds the Python package of the module as the
one folder under src that holds checks.py.
"""

import sys
import unittest
from pathlib import Path

TESTS = Path(__file__).resolve().parent
STEP = TESTS.parent  # workflows/deep-research/modules/write
ROOT = TESTS.parents[4]


def package_folder(source):
    """Return the folder of the Python package of the step module: the one folder under src that holds this source file, or None."""
    found = sorted((STEP / "src").glob(f"*/{source}"))
    return found[0].parent if len(found) == 1 else None


PACKAGE = package_folder("checks.py")
MISSING = f"the step module {STEP.relative_to(ROOT)} holds no Python package with checks.py under src"

if PACKAGE:
    sys.path.insert(0, str(PACKAGE))
    from checks import check_figures, check_report, opening, page_key, report_links, title, words  # noqa: E402
else:
    check_figures = check_report = opening = page_key = report_links = title = words = None


class WriteCase(unittest.TestCase):
    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)


URLS = {"https://a.example/guide", "https://a.example/guide/start", "https://en.example/wiki/Sandbox_(computing)"}
BODY = " ".join(["The sandbox starts fast."] * 60)  # 240 words


def report(text):
    return f"# Which sandbox\n\n{BODY}\n\n{text}\n"


class CheckReport(WriteCase):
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


class CheckFigures(WriteCase):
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


class Words(WriteCase):
    def test_a_links_address_and_a_tables_rule_are_not_words(self):
        text = "# Two words\n\nSee [the guide](https://a.example/wiki/Sandbox_(computing)) now.\n\n| A | B |\n|---|:-:|\n| 1.5 ms | 20% |\n"
        self.assertEqual(words(text), 11)

    def test_the_opening_is_the_text_under_the_title(self):
        self.assertEqual(opening("# Title\n\n**Summary.** One two three four five.\n\n## Body\n\nMore.\n").strip(), "**Summary.** One two three four five.")

    def test_the_opening_is_the_first_section_when_the_title_has_no_text(self):
        self.assertEqual(opening("# Title\n\n## Summary\n\nOne two three.\n\n## Body\n\nMore.\n").strip(), "One two three.")


class PageKey(WriteCase):
    # The page_key of modules/research: an address as pages are looked up,
    # without its fragment and a last slash.
    def test_an_address_loses_its_fragment_and_its_last_slash(self):
        self.assertEqual(page_key("https://example.org/guide/#start"), "https://example.org/guide")

    def test_an_address_with_neither_stays_as_it_is(self):
        self.assertEqual(page_key("https://example.org/guide"), "https://example.org/guide")


if __name__ == "__main__":
    unittest.main()
