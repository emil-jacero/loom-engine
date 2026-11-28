"""Run with: python3 -m unittest discover -s modules/research/tests"""

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src" / "research"))

from artifacts import plan_artifacts, report_artifacts, source_artifacts  # noqa: E402
from plan_text import render_plan  # noqa: E402

PLAN = {
    "angles": [
        {"question": "What does a heat pump cost to install?", "why": "The report compares the cost of each option."},
        {"question": "How long does a heat pump last?", "why": "A short life raises the cost over the years."},
    ]
}
COMMENT = "Add the pricing angle"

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


def findings(count):
    return [
        {"angle": 1, "claim": f"Claim {n}.", "url": f"https://example.org/{n}", "quote": f"Quote {n}.", "source": "ab" * 32}
        for n in range(1, count + 1)
    ]


def only(artifacts, name):
    named = [a for a in artifacts if a["name"] == name]
    if len(named) != 1:
        raise AssertionError(f"expected one artifact named {name!r}, got {artifacts!r}")
    return named[0]


class PlanArtifacts(unittest.TestCase):
    # Scenario: The first plan says that it is the first.
    def test_the_first_plan_says_that_it_is_the_first(self):
        plan = only(plan_artifacts(PLAN, None), "plan.md")
        self.assertIn("first", plan["why"].lower(), f"the why of the first plan does not say first: {plan['why']!r}")

    # Scenario: A revised plan names the comment.
    def test_a_revised_plan_says_it_was_revised_and_holds_the_comment(self):
        answer = {"step": "plan", "answer": "revise", "comment": COMMENT}
        why = only(plan_artifacts(PLAN, answer), "plan.md")["why"]
        self.assertIn("revise", why.lower(), f"the why of a revised plan does not say revised: {why!r}")
        self.assertIn(COMMENT, why)

    # Scenario: A revised plan names the comment (it is not called the first plan).
    def test_a_revised_plan_does_not_say_that_it_is_the_first(self):
        answer = {"step": "plan", "answer": "revise", "comment": COMMENT}
        why = only(plan_artifacts(PLAN, answer), "plan.md")["why"]
        self.assertNotIn("first", why.lower(), f"the why of a revised plan calls it the first: {why!r}")

    # Done when: plan.md keeps the envelope form of today, plus why.
    def test_plan_md_keeps_its_name_type_and_content(self):
        plan = only(plan_artifacts(PLAN, None), "plan.md")
        self.assertEqual(
            {k: v for k, v in plan.items() if k != "why"},
            {"name": "plan.md", "media_type": "text/markdown", "content": render_plan(PLAN)},
        )


class SourceArtifacts(unittest.TestCase):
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


class ReportArtifacts(unittest.TestCase):
    REPORT = "# Heat pumps\n\nA heat pump costs money.\n"

    # Scenario: The report says what it was written from.
    def test_the_report_says_from_how_many_findings_it_was_written(self):
        for count in (3, 7):
            with self.subTest(findings=count):
                why = only(report_artifacts(self.REPORT, findings(count)), "report.md")["why"]
                self.assertRegex(why, rf"(?<!\d){count}(?!\d)", f"the why does not name {count} findings: {why!r}")
                self.assertIn("finding", why.lower())

    # Done when: report.md keeps the envelope form of today, plus why.
    def test_report_md_keeps_its_name_type_and_content(self):
        report = only(report_artifacts(self.REPORT, findings(3)), "report.md")
        self.assertEqual(
            {k: v for k, v in report.items() if k != "why"},
            {"name": "report.md", "media_type": "text/markdown", "content": self.REPORT},
        )


class EveryArtifactHasAWhy(unittest.TestCase):
    # Done when: the functions of scope, research and write return each artifact with a why.
    def test_every_artifact_of_the_three_steps_has_a_why_that_is_not_empty(self):
        returned = {
            "scope, first": plan_artifacts(PLAN, None),
            "scope, revised": plan_artifacts(PLAN, {"step": "plan", "answer": "revise", "comment": COMMENT}),
            "research": source_artifacts([SEARCH_RECORD, FETCH_RECORD]),
            "write": report_artifacts("# Report\n", findings(2)),
        }
        for step, artifacts in returned.items():
            with self.subTest(step=step):
                self.assertTrue(artifacts, f"{step} returned no artifact")
                for artifact in artifacts:
                    why = artifact.get("why")
                    self.assertIsInstance(why, str, f"{artifact['name']} has no why")
                    self.assertTrue(why.strip(), f"{artifact['name']} has an empty why")


if __name__ == "__main__":
    unittest.main()
