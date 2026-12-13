"""Run with: python3 -m unittest discover -s workflows/deep-research/modules/research/tests

The artifacts that the step research returns: one source file for each tool
record that holds a page or an answer, each with its why. The why says why
the step wrote this revision. The code of the step writes it: no model is
asked for it.

The suite reads the step module research of the workflow folder
workflows/deep-research (change migrate-workflows-to-manifests). It finds the
Python package of the module as the one folder under src that holds
artifacts.py.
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


PACKAGE = package_folder("artifacts.py")
MISSING = f"the step module {STEP.relative_to(ROOT)} holds no Python package with artifacts.py under src"

if PACKAGE:
    sys.path.insert(0, str(PACKAGE))
    from artifacts import source_artifacts  # noqa: E402
else:
    source_artifacts = None

SEARCH_RECORD = {
    "query": "heat pump installation cost 2026",
    "links": [{"title": "Prices", "url": "https://example.org/prices"}],
    "summary": "Prices range widely.",
    "source": "a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f90",
    "raw": '{"web": {"results": []}}',
}
FETCH_RECORD = {
    "url": "https://example.org/heat-pumps",
    "final_url": "https://example.org/heat-pumps/",
    "title": "Heat pumps",
    "text": "A heat pump costs money.",
    "raw": "<html><body>A heat pump costs money.</body></html>",
    "media_type": "text/html",
    "source": "f0e1d2c3b4a5968778695a4b3c2d1e0ff0e1d2c3b4a5968778695a4b3c2d1e0f",
}


def only(artifacts, name):
    named = [a for a in artifacts if a["name"] == name]
    if len(named) != 1:
        raise AssertionError(f"expected one artifact named {name!r}, got {artifacts!r}")
    return named[0]


class ResearchCase(unittest.TestCase):
    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)


class SourceArtifacts(ResearchCase):
    # Scenario: A source names what returned it (a search).
    def test_a_source_from_a_search_names_the_query(self):
        (source,) = source_artifacts([SEARCH_RECORD])
        self.assertIn(SEARCH_RECORD["query"], source["why"])

    # Scenario: A source names what returned it (a fetch).
    def test_a_source_from_a_fetch_names_the_address(self):
        (source,) = source_artifacts([FETCH_RECORD])
        self.assertIn(FETCH_RECORD["url"], source["why"])

    # Scenario: A source names what returned it, each source its own.
    def test_each_source_names_its_own_query_or_address(self):
        sources = source_artifacts([SEARCH_RECORD, FETCH_RECORD])
        search = only(sources, "sources/a1b2c3d4e5f60718.json")
        fetch = only(sources, "sources/f0e1d2c3b4a59687.html")
        self.assertIn(SEARCH_RECORD["query"], search["why"])
        self.assertNotIn(FETCH_RECORD["url"], search["why"])
        self.assertIn(FETCH_RECORD["url"], fetch["why"])
        self.assertNotIn(SEARCH_RECORD["query"], fetch["why"])

    # Done when: a source file keeps the envelope form of today, plus why.
    def test_a_source_file_keeps_its_name_type_and_content(self):
        (source,) = source_artifacts([FETCH_RECORD])
        self.assertEqual(
            {k: v for k, v in source.items() if k != "why"},
            {"name": "sources/f0e1d2c3b4a59687.html", "media_type": "text/html", "content": FETCH_RECORD["raw"]},
        )

    # Done when: a record with no page or answer gives no source file, as today.
    def test_a_record_with_an_error_gives_no_source(self):
        failed = {"url": "https://example.org/gone", "error": "the server answered 404"}
        self.assertEqual(source_artifacts([failed]), [])


class EveryArtifactHasAWhy(ResearchCase):
    # Done when: the function of research returns each artifact with a why.
    def test_every_artifact_of_research_has_a_why_that_is_not_empty(self):
        artifacts = source_artifacts([SEARCH_RECORD, FETCH_RECORD])
        self.assertTrue(artifacts, "research returned no artifact")
        for artifact in artifacts:
            why = artifact.get("why")
            self.assertIsInstance(why, str, f"{artifact['name']} has no why")
            self.assertTrue(why.strip(), f"{artifact['name']} has an empty why")


if __name__ == "__main__":
    unittest.main()
