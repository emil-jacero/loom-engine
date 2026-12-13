"""Run with: python3 -m unittest discover -s workflows/deep-research/modules/research/tests

The checks of the findings that a researcher of the step research replies
with: their form, their quotes against the pages that were fetched, and the
small URL helper page_key, which research keeps in its own module (decision
of the change migrate-workflows-to-manifests: research and write each keep
page_key, with no import between sibling modules).

The suite reads the step module research of the workflow folder
workflows/deep-research. It finds the Python package of the module as the
one folder under src that holds checks.py.
"""

import sys
import unittest
from pathlib import Path

TESTS = Path(__file__).resolve().parent
STEP = TESTS.parent  # workflows/deep-research/modules/research
ROOT = TESTS.parents[4]


def package_folder(source):
    """Return the folder of the Python package of the step module: the one folder under src that holds this source file, or None."""
    found = sorted((STEP / "src").glob(f"*/{source}"))
    return found[0].parent if len(found) == 1 else None


PACKAGE = package_folder("checks.py")
MISSING = f"the step module {STEP.relative_to(ROOT)} holds no Python package with checks.py under src"

if PACKAGE:
    sys.path.insert(0, str(PACKAGE))
    from checks import check_findings, check_quotes, page_key  # noqa: E402
else:
    check_findings = check_quotes = page_key = None

PAGE = "# Start times\n\nThe sandbox “starts in 150 milliseconds” on the [test machine](https://example.org/m), says the guide. It needs 12 MiB of memory per sandbox."


def finding(quote="starts in 150 milliseconds", url="https://example.org/guide", claim="It starts in 150 ms."):
    return {"claim": claim, "url": url, "quote": quote}


class ResearchCase(unittest.TestCase):
    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)


class CheckFindings(ResearchCase):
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


class CheckQuotes(ResearchCase):
    def pages(self):
        return {page_key("https://example.org/guide/"): PAGE}

    def test_a_quote_that_is_on_its_page_passes(self):
        for quote in (
            "starts in 150 milliseconds",
            "The sandbox \"starts in 150 milliseconds\" on the test machine, says the guide.",  # no link address, plain marks
            "  STARTS in 150\nmilliseconds on the test machine ",
            "The sandbox starts in 150 milliseconds ... It needs 12 MiB of memory",
            "starts in 150 milliseconds […] 12 MiB of memory per sandbox",
        ):
            self.assertEqual(check_quotes([finding(quote, "https://example.org/guide#start")], self.pages()), {}, quote)

    def test_a_quote_that_is_not_on_its_page_is_named(self):
        got = check_quotes(
            [
                finding(),
                finding("starts in 5 milliseconds on any machine"),
                finding("starts in 150 milliseconds ... and needs no memory at all"),
                finding("150", claim="Too short to mean anything."),
                finding(url="https://example.org/other"),
            ],
            self.pages(),
        )
        self.assertEqual(sorted(got), [2, 3, 4, 5])
        self.assertIn("is not on the page at https://example.org/guide word for word", got[2])
        self.assertIn("shorter than 20 characters", got[4])
        self.assertIn("https://example.org/other was not fetched", got[5])


class PageKey(ResearchCase):
    # The page_key of modules/research: an address as pages are looked up,
    # without its fragment and a last slash.
    def test_an_address_loses_its_fragment_and_its_last_slash(self):
        self.assertEqual(page_key("https://example.org/guide/#start"), "https://example.org/guide")

    def test_an_address_with_neither_stays_as_it_is(self):
        self.assertEqual(page_key("https://example.org/guide"), "https://example.org/guide")


if __name__ == "__main__":
    unittest.main()
