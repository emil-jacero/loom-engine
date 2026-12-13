"""Tests of cve.py: python3 -m unittest test_cve, from eval/.

No test touches the web: the pick gets canned rows of the Red Hat list and a
stand-in for the download of a record.
"""

import argparse
import hashlib
import json
import pathlib
import re
import tempfile
import unittest
from unittest import mock

import cve

# Dates inside the two windows of the spec cve-cases.
TEACH_DATE = "2026-03-10T00:00:00Z"
TEST_DATE = "2026-08-20T00:00:00Z"


def hash_order(ids):
    """The ids in the order of the SHA-256 of the CVE id, as the spec names it."""
    return sorted(ids, key=lambda i: hashlib.sha256(i.encode()).hexdigest())


def row(id, title="libfoo: a flaw in the parser", public=TEST_DATE, severity="moderate"):
    """One row of the Red Hat list of CVEs."""
    return {"CVE": id, "severity": severity, "public_date": public, "bugzilla_description": title}


def record(id, title="libfoo: a flaw in the parser", public=TEST_DATE, severity="Moderate",
           text="A flaw was found in libfoo.", statement="Red Hat rates this as moderate.", **extra):
    """One Red Hat record of a CVE. A field set to None is left out."""
    value = {
        "name": id,
        "threat_severity": severity,
        "public_date": public,
        "bugzilla": {"description": title},
        "details": [text] if text is not None else None,
        "statement": statement,
    }
    value.update(extra)
    return {k: v for k, v in value.items() if v is not None}


class Source:
    """Canned rows and records, and a stand-in for the download of a record."""

    def __init__(self):
        self.rows = []
        self.records = {}

    def add(self, id, title="libfoo: a flaw in the parser", public=TEST_DATE, **fields):
        self.rows.append(row(id, title=title, public=public))
        self.records[id] = record(id, title=title, public=public, **fields)

    def fetch(self, id):
        return self.records[id]


def ids(cases):
    return [c["id"] for c in cases]


class TheComponent(unittest.TestCase):
    def test_the_component_comes_from_the_title(self):
        self.assertEqual(cve.component("OpenSSL: openssl: out-of-bounds read in the parser"), "openssl")

    def test_the_component_is_the_text_before_the_first_colon(self):
        self.assertEqual(cve.component("kernel: drm/amdgpu: fix amdgpu_hmm_range_get_pages"), "kernel")


class ThePick(unittest.TestCase):
    def test_the_pick_takes_the_cves_in_the_order_of_the_hash_of_the_id(self):
        numbers = [f"CVE-2026-{n}" for n in range(1001, 1007)]
        # Precondition of the test data: the first four by hash differ from the first four by
        # number, and from the first four of the rows, so an order by number or by row fails.
        self.assertNotEqual(hash_order(numbers)[:4], sorted(numbers)[:4])
        source = Source()
        for n, id in enumerate(numbers):
            source.add(id, title=f"comp{n}: a flaw")
        picked = cve.pick_test(source.rows, source.fetch, teach=[], size=4)
        self.assertEqual(ids(picked), hash_order(numbers)[:4])

    def test_the_same_list_gives_the_same_cases(self):
        source = Source()
        numbers = [f"CVE-2026-{n}" for n in range(1001, 1013)]
        for n, id in enumerate(numbers):
            source.add(id, title=f"comp{n % 5}: a flaw")
        first = cve.pick_test(source.rows, source.fetch, teach=[], size=6)
        second = cve.pick_test(source.rows, source.fetch, teach=[], size=6)
        self.assertEqual(len(first), 6)
        self.assertEqual(first, second)

    def test_the_order_of_the_rows_does_not_change_the_pick(self):
        source = Source()
        numbers = [f"CVE-2026-{n}" for n in range(1001, 1013)]
        for n, id in enumerate(numbers):
            source.add(id, title=f"comp{n % 5}: a flaw")
        forward = cve.pick_test(source.rows, source.fetch, teach=[], size=6)
        backward = cve.pick_test(list(reversed(source.rows)), source.fetch, teach=[], size=6)
        self.assertEqual(forward, backward)

    def test_a_third_cve_of_a_component_is_skipped(self):
        source = Source()
        numbers = ["CVE-2026-1001", "CVE-2026-1002", "CVE-2026-1003"]
        for id in numbers:
            source.add(id, title="openssl: a flaw in the parser")
        picked = cve.pick_test(source.rows, source.fetch, teach=[], size=3)
        self.assertEqual(ids(picked), hash_order(numbers)[:2])

    def test_the_pick_stops_when_the_file_is_full(self):
        source = Source()
        numbers = [f"CVE-2026-{n}" for n in range(1001, 1007)]
        for n, id in enumerate(numbers):
            source.add(id, title=f"comp{n}: a flaw")
        self.assertEqual(len(cve.pick_test(source.rows, source.fetch, teach=[], size=2)), 2)

    def test_a_cve_with_no_statement_is_no_teaching_case(self):
        source = Source()
        numbers = ["CVE-2026-1001", "CVE-2026-1002", "CVE-2026-1003"]
        first, second, third = hash_order(numbers)
        source.add(first, title="libxml2: a flaw", public=TEACH_DATE, statement=None)
        source.add(second, title="libxml2: a flaw", public=TEACH_DATE)
        source.add(third, title="libxml2: a flaw", public=TEACH_DATE)
        picked = cve.pick_teach(source.rows, source.fetch, size=3)
        # The first is skipped, and the component still has room for the other two.
        self.assertEqual(ids(picked), [second, third])

    def test_a_cve_with_an_empty_statement_is_no_teaching_case(self):
        source = Source()
        source.add("CVE-2026-1001", title="libxml2: a flaw", public=TEACH_DATE, statement="  ")
        source.add("CVE-2026-1002", title="zlib: a flaw", public=TEACH_DATE)
        picked = cve.pick_teach(source.rows, source.fetch, size=2)
        self.assertEqual(ids(picked), ["CVE-2026-1002"])

    def test_a_teaching_case_holds_what_a_run_and_the_score_need(self):
        source = Source()
        source.add("CVE-2026-1001", title="OpenSSL: openssl: out-of-bounds read", public=TEACH_DATE,
                   severity="Important", text="A flaw was found in OpenSSL.",
                   statement="The flaw needs a crafted certificate.")
        picked = cve.pick_teach(source.rows, source.fetch, size=1)
        self.assertEqual(picked, [{
            "id": "CVE-2026-1001",
            "title": "OpenSSL: openssl: out-of-bounds read",
            "text": "A flaw was found in OpenSSL.",
            "severity": "important",
            "public": "2026-03-10",
            "component": "openssl",
            "statement": "The flaw needs a crafted certificate.",
        }])

    def test_a_test_case_holds_no_statement(self):
        source = Source()
        source.add("CVE-2026-1001", title="zlib: a flaw", statement="Red Hat rates this as moderate.")
        picked = cve.pick_test(source.rows, source.fetch, teach=[], size=1)
        self.assertEqual(ids(picked), ["CVE-2026-1001"])
        self.assertNotIn("statement", picked[0])

    def test_a_component_of_a_teaching_case_is_no_test_case(self):
        source = Source()
        source.add("CVE-2026-1001", title="curl: a flaw in the cookie parser")
        source.add("CVE-2026-1002", title="curl: a flaw in the URL parser")
        source.add("CVE-2026-1003", title="zlib: a flaw")
        teach = [{"id": "CVE-2026-0001", "title": "curl: an old flaw", "text": "A flaw.", "severity": "low",
                  "public": "2026-02-01", "component": "curl", "statement": "Low."}]
        picked = cve.pick_test(source.rows, source.fetch, teach=teach, size=3)
        self.assertEqual(ids(picked), ["CVE-2026-1003"])

    def test_a_cve_outside_the_window_is_skipped(self):
        source = Source()
        source.add("CVE-2026-1001", title="zlib: a flaw", public="2026-11-03T00:00:00Z")
        source.add("CVE-2026-1002", title="bzip2: a flaw", public="2026-06-30T00:00:00Z")
        source.add("CVE-2026-1003", title="xz: a flaw", public="2026-10-31T00:00:00Z")
        source.add("CVE-2026-1004", title="tar: a flaw", public="2026-07-01T00:00:00Z")
        picked = cve.pick_test(source.rows, source.fetch, teach=[], size=4)
        self.assertEqual(sorted(ids(picked)), ["CVE-2026-1003", "CVE-2026-1004"])

    def test_a_cve_outside_the_teaching_window_is_no_teaching_case(self):
        source = Source()
        source.add("CVE-2026-1001", title="zlib: a flaw", public="2025-12-31T00:00:00Z")
        source.add("CVE-2026-1002", title="bzip2: a flaw", public="2026-07-01T00:00:00Z")
        source.add("CVE-2026-1003", title="xz: a flaw", public="2026-01-01T00:00:00Z")
        source.add("CVE-2026-1004", title="tar: a flaw", public="2026-06-30T00:00:00Z")
        picked = cve.pick_teach(source.rows, source.fetch, size=4)
        self.assertEqual(sorted(ids(picked)), ["CVE-2026-1003", "CVE-2026-1004"])

    def test_a_cve_whose_record_holds_no_severity_is_skipped(self):
        source = Source()
        source.add("CVE-2026-1001", title="zlib: a flaw", severity=None)
        source.add("CVE-2026-1002", title="bzip2: a flaw")
        # The row of the list still holds a severity: the record decides.
        self.assertEqual(source.rows[0]["severity"], "moderate")
        picked = cve.pick_test(source.rows, source.fetch, teach=[], size=2)
        self.assertEqual(ids(picked), ["CVE-2026-1002"])

    def test_a_cve_whose_record_holds_a_severity_outside_the_four_is_skipped(self):
        source = Source()
        source.add("CVE-2026-1001", title="zlib: a flaw", severity="high")
        source.add("CVE-2026-1002", title="bzip2: a flaw")
        picked = cve.pick_test(source.rows, source.fetch, teach=[], size=2)
        self.assertEqual(ids(picked), ["CVE-2026-1002"])

    def test_a_cve_whose_record_holds_no_text_is_skipped(self):
        source = Source()
        source.add("CVE-2026-1001", title="zlib: a flaw", text=None)
        source.add("CVE-2026-1002", title="bzip2: a flaw")
        picked = cve.pick_test(source.rows, source.fetch, teach=[], size=2)
        self.assertEqual(ids(picked), ["CVE-2026-1002"])


def case(id="CVE-2026-1001", component="libfoo", **extra):
    """A well-formed test case; extra adds or replaces fields."""
    value = {
        "id": id,
        "title": f"{component}: a flaw in the parser",
        "text": "A flaw was found.",
        "severity": "moderate",
        "public": "2026-08-20",
        "component": component,
    }
    value.update(extra)
    return value


def teaching_case(id="CVE-2026-1001", component="libfoo", **extra):
    extra.setdefault("public", "2026-03-10")
    extra.setdefault("statement", "Red Hat rates this as moderate.")
    return case(id, component, **extra)


class TheReader(unittest.TestCase):
    def write(self, cases, teaching=False):
        """Write cases as a case file in a folder of its own and return its path."""
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        path = pathlib.Path(folder.name) / ("teach.json" if teaching else "test-1.json")
        path.write_text(json.dumps(cases))
        return path

    def read(self, cases, teaching=False):
        """Write cases as a case file in a folder of its own and read it."""
        return cve.read_cases(self.write(cases, teaching), teaching=teaching)

    def refusal(self, cases, teaching=False):
        """Read cases as a case file, which must fail. Return the error with the path of the file taken out.

        The folder of the file has a random name, so a check of a word of the error leaves it out.
        """
        path = self.write(cases, teaching)
        with self.assertRaises(ValueError) as caught:
            cve.read_cases(path, teaching=teaching)
        return str(caught.exception).replace(str(path), "")

    def test_a_file_that_it_can_use_is_read(self):
        cases = [case("CVE-2026-1001", "zlib"), case("CVE-2026-1002", "zlib"), case("CVE-2026-1003", "xz")]
        self.assertEqual(self.read(cases), cases)

    def test_a_teaching_file_that_it_can_use_is_read(self):
        cases = [teaching_case("CVE-2026-1001", "zlib"), teaching_case("CVE-2026-1002", "xz")]
        self.assertEqual(self.read(cases, teaching=True), cases)

    def test_two_cases_with_the_same_id_are_refused(self):
        cases = [case("CVE-2026-1234", "zlib"), case("CVE-2026-1234", "xz")]
        with self.assertRaisesRegex(ValueError, "CVE-2026-1234"):
            self.read(cases)

    def test_a_severity_outside_the_four_is_refused(self):
        cases = [case("CVE-2026-1001", "zlib"), case("CVE-2026-1002", "xz", severity="high")]
        with self.assertRaises(ValueError) as caught:
            self.read(cases)
        self.assertIn("CVE-2026-1002", str(caught.exception))
        self.assertIn("high", str(caught.exception))

    def test_a_third_case_of_a_component_is_refused(self):
        cases = [case("CVE-2026-1001", "openssl"), case("CVE-2026-1002", "openssl"), case("CVE-2026-1003", "openssl")]
        with self.assertRaisesRegex(ValueError, "openssl"):
            self.read(cases)

    def test_a_teaching_case_with_no_statement_is_refused(self):
        bare = teaching_case("CVE-2026-1002", "xz")
        del bare["statement"]
        cases = [teaching_case("CVE-2026-1001", "zlib"), bare]
        with self.assertRaisesRegex(ValueError, "CVE-2026-1002"):
            self.read(cases, teaching=True)

    def test_a_teaching_case_with_an_empty_statement_is_refused(self):
        cases = [teaching_case("CVE-2026-1001", "zlib"), teaching_case("CVE-2026-1002", "xz", statement="")]
        with self.assertRaisesRegex(ValueError, "CVE-2026-1002"):
            self.read(cases, teaching=True)

    def test_an_empty_title_is_refused(self):
        cases = [case("CVE-2026-1001", "zlib"), case("CVE-2026-1002", "xz", title="")]
        with self.assertRaisesRegex(ValueError, "CVE-2026-1002"):
            self.read(cases)

    def test_an_empty_text_is_refused(self):
        cases = [case("CVE-2026-1001", "zlib"), case("CVE-2026-1002", "xz", text="")]
        with self.assertRaisesRegex(ValueError, "CVE-2026-1002"):
            self.read(cases)

    def test_a_file_that_is_no_list_is_refused(self):
        # Each file holds one JSON object and no list. The empty object holds nothing that a
        # check of a case can refuse, so only the check of the form of the file refuses it.
        objects = {
            "an empty object": {},
            "one case": case("CVE-2026-1234", "zlib"),
            "a list inside an object": {"cases": [case("CVE-2026-1234", "zlib")]},
        }
        for name, value in objects.items():
            with self.subTest(name):
                path = self.write(value)
                with self.assertRaises(ValueError) as caught:
                    cve.read_cases(path, teaching=False)
                self.assertIn(str(path), str(caught.exception))

    def test_a_case_with_no_id_is_refused(self):
        bare = case("CVE-2026-1003", "tar")
        del bare["id"]
        cases = [case("CVE-2026-1001", "zlib"), case("CVE-2026-1002", "xz"), bare]
        self.assertRegex(self.refusal(cases), r"\bcase 3\b")

    def test_a_case_with_no_public_date_is_refused(self):
        bare = case("CVE-2026-1234", "xz")
        del bare["public"]
        error = self.refusal([case("CVE-2026-1001", "zlib"), bare])
        self.assertIn("CVE-2026-1234", error)
        self.assertRegex(error, r"\bpublic\b")

    def test_a_case_with_another_missing_field_is_refused(self):
        for field in ("title", "text", "severity", "component"):
            with self.subTest(field):
                bare = case("CVE-2026-1234", "xz")
                del bare[field]
                error = self.refusal([case("CVE-2026-1001", "zlib"), bare])
                self.assertIn("CVE-2026-1234", error)
                self.assertRegex(error, rf"\b{field}\b")

    def test_a_field_that_is_no_text_is_refused(self):
        for field in ("title", "text", "severity", "public", "component"):
            with self.subTest(field):
                number = case("CVE-2026-1234", "xz")
                number[field] = 20260820
                error = self.refusal([case("CVE-2026-1001", "zlib"), number])
                self.assertIn("CVE-2026-1234", error)
                self.assertRegex(error, rf"\b{field}\b")

    def test_an_empty_component_is_refused(self):
        empty = case("CVE-2026-1234", "xz")
        empty["component"] = ""
        error = self.refusal([case("CVE-2026-1001", "zlib"), empty])
        self.assertIn("CVE-2026-1234", error)
        self.assertRegex(error, r"\bcomponent\b")

    def test_a_test_case_with_a_statement_is_refused(self):
        cases = [case("CVE-2026-1001", "zlib"),
                 case("CVE-2026-1234", "xz", statement="Red Hat rates this as moderate.")]
        self.assertIn("CVE-2026-1234", self.refusal(cases))


class TheFreeze(unittest.TestCase):
    def folder(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        return pathlib.Path(folder.name)

    def test_a_case_file_that_exists_stops_the_freeze(self):
        folder = self.folder()
        teach = folder / "teach.json"
        teach.write_text("[]")
        with self.assertRaisesRegex(ValueError, "teach.json"):
            cve.check_unfrozen(folder)
        self.assertEqual(teach.read_text(), "[]")
        self.assertEqual(sorted(p.name for p in folder.iterdir()), ["teach.json"])

    def test_a_test_file_that_exists_stops_the_freeze(self):
        folder = self.folder()
        (folder / "test-1.json").write_text("[]")
        with self.assertRaisesRegex(ValueError, "test-1.json"):
            cve.check_unfrozen(folder)
        self.assertEqual(sorted(p.name for p in folder.iterdir()), ["test-1.json"])

    def test_a_folder_with_no_case_file_lets_the_freeze_run(self):
        folder = self.folder()
        self.assertIsNone(cve.check_unfrozen(folder))
        self.assertEqual(list(folder.iterdir()), [])

    def test_the_freeze_stops_before_it_downloads_anything(self):
        folder = self.folder()
        teach = folder / "teach.json"
        teach.write_text("[]")
        calls = []

        def get(url):
            calls.append(url)
            raise AssertionError(f"the freeze downloaded {url}")

        with self.assertRaisesRegex(ValueError, "teach.json"):
            cve.freeze(folder, get)
        self.assertEqual(calls, [])
        self.assertEqual(teach.read_text(), "[]")
        self.assertEqual(sorted(p.name for p in folder.iterdir()), ["teach.json"])


# The committed case files and their attribution, beside this file.
CASES = pathlib.Path(__file__).resolve().parent / "cve"
FOUR = {"low", "moderate", "important", "critical"}


class TheFrozenFiles(unittest.TestCase):
    def path(self, name):
        path = CASES / name
        self.assertTrue(path.is_file(), f"{path} is missing: S5 has not committed it")
        return path

    def read_teach(self):
        return cve.read_cases(self.path("teach.json"), teaching=True)

    def read_test(self):
        return cve.read_cases(self.path("test-1.json"), teaching=False)

    def test_a_teaching_case_holds_the_statement(self):
        cases = self.read_teach()
        self.assertTrue(cases, "the teaching file holds no case")
        for c in cases:
            for field in ("id", "title", "text", "severity", "public", "component", "statement"):
                self.assertIsInstance(c.get(field), str, f"{c.get('id')} holds no {field}")
            self.assertTrue(c["statement"].strip(), f"{c['id']} holds an empty statement")

    def test_a_test_case_holds_no_statement(self):
        cases = self.read_test()
        self.assertTrue(cases, "the test file holds no case")
        self.assertEqual([c["id"] for c in cases if "statement" in c], [])

    def test_the_teaching_file_holds_100_cases_of_january_to_june(self):
        cases = self.read_teach()
        self.assertEqual(len(cases), 100)
        for c in cases:
            self.assertTrue("2026-01-01" <= c["public"] <= "2026-06-30", f"{c['id']} became public on {c['public']}")
            self.assertIn(c["severity"], FOUR, c["id"])

    def test_the_test_file_holds_500_cases_of_july_to_october(self):
        cases = self.read_test()
        self.assertEqual(len(cases), 500)
        for c in cases:
            self.assertTrue("2026-07-01" <= c["public"] <= "2026-10-31", f"{c['id']} became public on {c['public']}")
            self.assertIn(c["severity"], FOUR, c["id"])

    def test_no_component_has_a_third_case_in_a_file(self):
        for cases in (self.read_teach(), self.read_test()):
            count = {}
            for c in cases:
                count[c["component"]] = count.get(c["component"], 0) + 1
            self.assertEqual({k: n for k, n in count.items() if n > 2}, {})

    def test_no_component_is_in_both_files(self):
        teach = {c["component"] for c in self.read_teach()}
        test = {c["component"] for c in self.read_test()}
        self.assertEqual(teach & test, set())

    def test_the_attribution_is_in_the_repo(self):
        text = self.path("README.md").read_text(encoding="utf-8")
        self.assertIn("Red Hat", text)
        self.assertIn("CC BY 4.0", text)
        self.assertIn("https://access.redhat.com/security/data", text)
        # The download came after the last day of the test window, so its date is the only
        # date of the file that is later than 2026-10-31.
        dates = re.findall(r"\b\d{4}-\d{2}-\d{2}\b", text)
        self.assertTrue([d for d in dates if d > "2026-10-31"], f"no date of the download in {dates}")


# A teaching case as the frozen file holds it, with fields that a run never sees.
TEACHING = teaching_case(
    "CVE-2026-2791", "libxml2",
    title="libxml2: use after free in the parser",
    text="A use after free flaw was found in the parser of libxml2.",
    severity="important",
    public="2026-03-10",
    statement="The flaw needs a crafted document, and an attacker gains no code execution.",
)


def run_result(id, severity, status="delivered", run=None):
    """A result as the file of a pass keeps it: severity is the severity the run gave, None for no answer."""
    return {"id": id, "run": run or f"run-{id}", "status": status, "severity": severity}


def kept_pass(name, slot, results, label="teach-0"):
    """The file of a pass: its label, its set, its slot and one result for each case that ran (design A5)."""
    return {"label": label, "set": name, "slot": slot, "results": results}


def numbered_cases(count, teaching=True):
    """count cases of distinct components, in the order of their numbers."""
    make = teaching_case if teaching else case
    return [make(f"CVE-2026-{1000 + n}", f"comp{n}") for n in range(count)]


class TheStartOfARun(unittest.TestCase):
    """A run of the pass gets only the id, the title and the text."""

    # Spec workflow-manifests, scenario "The eval scripts build loom start commands for workflow
    # folders", and spec cve-workflow: the workflow is the folder workflows/cve.
    def test_a_run_starts_the_workflow_folder(self):
        args = cve.start_args(TEACHING)
        self.assertEqual(args[:2], ["start", "workflows/cve"])

    def test_a_run_names_no_path_under_modules(self):
        for slot in (None, "recall=cve-lessons"):
            with self.subTest(slot=slot):
                args = cve.start_args(TEACHING, slot=slot)
                self.assertFalse([a for a in args if a.startswith("modules/") or "/modules/cve" in a], args)

    def test_the_question_of_a_run_holds_no_answer(self):
        self.assertEqual(cve.question_object(TEACHING), {
            "id": "CVE-2026-2791",
            "title": "libxml2: use after free in the parser",
            "text": "A use after free flaw was found in the parser of libxml2.",
        })

    def test_the_start_of_a_run_carries_the_question_and_nothing_else_of_the_case(self):
        args = cve.start_args(TEACHING)
        question = json.loads(args[2])
        self.assertEqual(set(question), {"id", "title", "text"})
        text = " ".join(args)
        for absent in ("important", TEACHING["statement"], "2026-03-10", "severity", "statement", "public", "component"):
            with self.subTest(absent=absent):
                self.assertNotIn(absent, text)

    def test_a_pass_with_a_slot_passes_the_flag(self):
        args = cve.start_args(TEACHING, slot="recall=cve-lessons")
        self.assertEqual(args.count("--slot"), 1)
        self.assertEqual(args[args.index("--slot") + 1], "recall=cve-lessons")

    def test_a_pass_with_no_slot_passes_no_flag(self):
        args = cve.start_args(TEACHING)
        self.assertFalse([a for a in args if a.startswith("--slot")])


class APassRunsOneSet(unittest.TestCase):
    """A pass runs one set of cases."""

    def test_the_test_set_is_the_test_file(self):
        with open(CASES / "test-1.json", encoding="utf-8") as f:
            in_file = [c["id"] for c in json.load(f)]
        self.assertEqual(ids(cve.set_cases("test-1")), in_file)

    def test_the_teaching_set_is_the_teaching_file(self):
        with open(CASES / "teach.json", encoding="utf-8") as f:
            in_file = [c["id"] for c in json.load(f)]
        self.assertEqual(ids(cve.set_cases("teach")), in_file)

    def test_a_pass_over_the_test_set_plans_one_run_for_each_case(self):
        with open(CASES / "test-1.json", encoding="utf-8") as f:
            in_file = [c["id"] for c in json.load(f)]
        planned = cve.plan(cve.set_cases("test-1"), "test-1", None)
        self.assertEqual(len(planned), 500)
        self.assertEqual(ids(planned), in_file)

    def test_an_unknown_set_is_refused(self):
        with self.assertRaisesRegex(ValueError, "test-9"):
            cve.set_cases("test-9")


class OnlyTheNamedCases(unittest.TestCase):
    """A pass runs only the named cases on request."""

    SET = numbered_cases(5)

    def test_only_the_named_cases_are_planned(self):
        chosen = cve.select(self.SET, ["CVE-2026-1003", "CVE-2026-1001"])
        self.assertEqual(ids(chosen), ["CVE-2026-1001", "CVE-2026-1003"])

    def test_with_no_only_every_case_is_planned(self):
        self.assertEqual(ids(cve.select(self.SET, None)), ids(self.SET))

    def test_an_unknown_id_is_refused(self):
        with self.assertRaisesRegex(ValueError, "CVE-2026-9999"):
            cve.select(self.SET, ["CVE-2026-1001", "CVE-2026-9999"])


class APassGoesOn(unittest.TestCase):
    """A pass that stopped goes on under its label."""

    TEACH = numbered_cases(100)

    def test_only_the_cases_with_no_result_are_planned(self):
        kept = kept_pass("teach", None, [run_result(c["id"], "moderate") for c in self.TEACH[:40]])
        planned = cve.plan(self.TEACH, "teach", None, kept)
        self.assertEqual(ids(planned), ids(self.TEACH[40:]))

    def test_a_pass_that_is_complete_plans_nothing(self):
        kept = kept_pass("teach", None, [run_result(c["id"], "moderate") for c in self.TEACH])
        self.assertEqual(cve.plan(self.TEACH, "teach", None, kept), [])

    def test_a_pass_that_is_complete_prints_its_score(self):
        cases = [teaching_case("CVE-2026-1001", "zlib", severity="moderate"),
                 teaching_case("CVE-2026-1002", "xz", severity="low")]
        kept = kept_pass("teach", None, [run_result("CVE-2026-1001", "moderate"), run_result("CVE-2026-1002", "low")])
        self.assertEqual(cve.plan(cases, "teach", None, kept), [])
        self.assertIn("2 of 2 severities match", cve.score(kept["results"], cases))

    def test_the_first_run_of_one_case_goes_on_with_the_others(self):
        # Step 1 and 2 of the experiment: run teach-0 --only <id>, then run teach-0 with no --only.
        kept = kept_pass("teach", None, [run_result("CVE-2026-1007", "low")])
        planned = cve.plan(self.TEACH, "teach", None, kept)
        self.assertEqual(len(planned), 99)
        self.assertNotIn("CVE-2026-1007", ids(planned))

    def test_a_run_that_ended_with_no_answer_is_not_run_again(self):
        # Design A7: a run that ended is final.
        kept = kept_pass("teach", None, [run_result("CVE-2026-1000", None, status="failed"),
                                         run_result("CVE-2026-1001", None)])
        planned = cve.plan(self.TEACH[:3], "teach", None, kept)
        self.assertEqual(ids(planned), ["CVE-2026-1002"])

    def test_a_case_whose_start_failed_is_planned_again(self):
        # Design A7: a case whose loom start failed has no run.
        failed = dict(run_result("CVE-2026-1000", None, status="not started"), run=None)
        kept = kept_pass("teach", None, [failed, run_result("CVE-2026-1001", "low")])
        planned = cve.plan(self.TEACH[:3], "teach", None, kept)
        self.assertEqual(ids(planned), ["CVE-2026-1000", "CVE-2026-1002"])

    def test_another_slot_is_refused(self):
        kept = kept_pass("teach", None, [run_result(c["id"], "moderate") for c in self.TEACH[:40]])
        with self.assertRaises(ValueError) as caught:
            cve.plan(self.TEACH, "teach", "recall=cve-lessons", kept)
        self.assertIn("slot", str(caught.exception))

    def test_another_slot_is_refused_with_the_slot_of_the_file(self):
        kept = kept_pass("teach", "recall=cve-lessons", [run_result(c["id"], "moderate") for c in self.TEACH[:40]])
        with self.assertRaisesRegex(ValueError, "recall=cve-lessons"):
            cve.plan(self.TEACH, "teach", None, kept)

    def test_another_set_is_refused(self):
        tests = numbered_cases(10, teaching=False)
        kept = kept_pass("teach", None, [run_result(c["id"], "moderate") for c in self.TEACH[:40]])
        with self.assertRaises(ValueError) as caught:
            cve.plan(tests, "test-1", None, kept)
        self.assertRegex(str(caught.exception), r"\bteach\b")


class TheScore(unittest.TestCase):
    """A pass prints how many severities match."""

    def test_the_score_counts_the_matching_severities(self):
        cases = [teaching_case("CVE-2026-1001", "zlib", severity="moderate"),
                 teaching_case("CVE-2026-1002", "xz", severity="important"),
                 teaching_case("CVE-2026-1003", "tar", severity="low")]
        results = [run_result("CVE-2026-1001", "moderate"),
                   run_result("CVE-2026-1002", "moderate"),
                   run_result("CVE-2026-1003", None)]
        text = cve.score(results, cases)
        self.assertIn("1 of 3 severities match", text)
        self.assertIn("1 run gave no answer", text)

    def test_a_run_that_is_not_delivered_gives_no_answer(self):
        cases = [teaching_case("CVE-2026-1001", "zlib", severity="moderate"),
                 teaching_case("CVE-2026-1002", "xz", severity="low")]
        results = [run_result("CVE-2026-1001", "moderate", status="failed"),
                   run_result("CVE-2026-1002", "low")]
        text = cve.score(results, cases)
        self.assertIn("1 of 2 severities match", text)
        self.assertIn("1 run gave no answer", text)

    def test_the_direction_of_the_misses_is_printed(self):
        cases = [teaching_case("CVE-2026-1001", "zlib", severity="important"),
                 teaching_case("CVE-2026-1002", "xz", severity="important"),
                 teaching_case("CVE-2026-1003", "tar", severity="low")]
        results = [run_result("CVE-2026-1001", "moderate"),
                   run_result("CVE-2026-1002", "low"),
                   run_result("CVE-2026-1003", "moderate")]
        text = cve.score(results, cases)
        self.assertIn("0 of 3 severities match", text)
        self.assertRegex(text, r"\b2 runs rated lower than Red Hat")
        self.assertRegex(text, r"\b1 run rated higher than Red Hat")


# The shared file of records: the expected records of a miss (spec cve-scoring). Slice S8 imports it in a kernel test.
SHARED_RECORDS = pathlib.Path(__file__).resolve().parent.parent / "cmd" / "loom" / "testdata" / "cve-records.json"

# A teaching case that Red Hat rates important. Its statement is the reason of the shared file.
IMPORTANT = teaching_case(
    "CVE-2026-2805", "libxml2",
    title="libxml2: heap overflow in the parser",
    text="A heap overflow was found in the parser of libxml2.",
    severity="important",
    statement="A remote attacker who sends a crafted document can run code as the user of the parser.",
)
MODERATE = teaching_case("CVE-2026-2806", "zlib", severity="moderate",
                         statement="The flaw needs a local user, and it only stops the process.")

# The accept of a match, as the spec states it: on rating.json, author kind person, no value and no reason.
ACCEPT = {"target": {"artifact": "rating.json"}, "kind": "accept", "author": {"kind": "person"}}


class TheRecordsOfATeachingPass(unittest.TestCase):
    """The feedback records of a teaching pass come from the Red Hat records."""

    def test_a_match_gives_an_accept(self):
        records = cve.run_records(run_result("CVE-2026-2806", "moderate"), MODERATE)
        self.assertEqual(records, [ACCEPT])

    def test_the_accept_holds_no_value_and_no_reason(self):
        records = cve.run_records(run_result("CVE-2026-2806", "moderate"), MODERATE)
        self.assertEqual(len(records), 1)
        self.assertNotIn("value", records[0])
        self.assertNotIn("reason", records[0])

    def test_a_miss_gives_the_records_of_the_shared_file(self):
        records = cve.run_records(run_result("CVE-2026-2805", "moderate"), IMPORTANT)
        with open(SHARED_RECORDS, encoding="utf-8") as f:
            shared = json.load(f)
        self.assertEqual(records, shared["records"])

    def test_a_miss_gives_a_correction_of_the_severity_with_the_statement(self):
        # What the spec says the shared file holds: one correction of the field severity of the
        # item rating to important, with the statement as its reason and the author kind person.
        records = cve.run_records(run_result("CVE-2026-2805", "moderate"), IMPORTANT)
        self.assertEqual(records, [{
            "target": {"artifact": "rating.json", "selector": {"item": "rating", "field": "severity"}},
            "kind": "correction",
            "value": "important",
            "reason": "A remote attacker who sends a crafted document can run code as the user of the parser.",
            "author": {"kind": "person"},
        }])

    def test_a_miss_that_rated_higher_gives_the_red_hat_severity(self):
        records = cve.run_records(run_result("CVE-2026-2806", "critical"), MODERATE)
        self.assertEqual(records, [{
            "target": {"artifact": "rating.json", "selector": {"item": "rating", "field": "severity"}},
            "kind": "correction",
            "value": "moderate",
            "reason": "The flaw needs a local user, and it only stops the process.",
            "author": {"kind": "person"},
        }])


class ARunWithNoAnswer(unittest.TestCase):
    """A run with no answer gets no record."""

    def test_a_run_with_no_answer_gives_no_record(self):
        cases = {
            "no severity": run_result("CVE-2026-2805", None),
            "not delivered": run_result("CVE-2026-2805", "moderate", status="failed"),
            "a severity outside the four": run_result("CVE-2026-2805", "severe"),
        }
        for name, r in cases.items():
            with self.subTest(name):
                self.assertEqual(cve.run_records(r, IMPORTANT), [])

    def test_no_import_is_planned_for_a_run_with_no_answer(self):
        cases = [MODERATE, IMPORTANT]
        kept = kept_pass("teach", None, [run_result("CVE-2026-2806", "moderate", run="run-1"),
                                         run_result("CVE-2026-2805", None, run="run-2")])
        picked = cve.runs_to_store(kept, cases, set())
        self.assertEqual([(r["run"], records) for r, records in picked], [("run-1", [ACCEPT])])


class NoRecordForATestCase(unittest.TestCase):
    """No run on a test case gets a feedback record."""

    def test_the_records_of_a_test_pass_are_refused(self):
        tests = [case("CVE-2026-3001", "zlib", severity="important"), case("CVE-2026-3002", "xz", severity="low")]
        kept = kept_pass("test-1", None, [run_result("CVE-2026-3001", "moderate", run="run-1"),
                                          run_result("CVE-2026-3002", "low", run="run-2")], label="test-0")
        with self.assertRaisesRegex(ValueError, r"\btest-1\b"):
            cve.runs_to_store(kept, tests, set())

    def test_a_test_pass_with_a_slot_is_refused_too(self):
        tests = [case("CVE-2026-3001", "zlib", severity="important")]
        kept = kept_pass("test-1", "recall=cve-lessons", [run_result("CVE-2026-3001", "important", run="run-1")],
                         label="test-1")
        with self.assertRaisesRegex(ValueError, r"\btest-1\b"):
            cve.runs_to_store(kept, tests, set())

    def test_a_teaching_pass_is_not_refused(self):
        kept = kept_pass("teach", None, [run_result("CVE-2026-2806", "moderate", run="run-1")])
        picked = cve.runs_to_store(kept, [MODERATE], set())
        self.assertEqual([r["run"] for r, _ in picked], ["run-1"])


class NoRecordForAResultOutsideTheSet(unittest.TestCase):
    """No record is written for a result outside the set."""

    def setUp(self):
        """Make a store of its own for the command records, with a pass over the set teach in it.

        The file of the pass holds a result for a case of the set, which gives an accept, and a
        result for CVE-2026-99999. The store holds a file in the place of the loom binary, so the
        result outside the set is all that stops the command. The command reads the store of
        cve.HOME, so the test points it at the new folder. A stand-in takes the place of cve.loom
        and keeps each call: no test starts loom.
        """
        teach = cve.set_cases("teach")
        # Precondition of the test data: the set teach does not hold CVE-2026-99999.
        self.assertNotIn("CVE-2026-99999", ids(teach))
        kept = kept_pass("teach", None, [run_result(teach[0]["id"], teach[0]["severity"], run="run-1"),
                                         run_result("CVE-2026-99999", "moderate", run="run-2")])
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.home = pathlib.Path(folder.name)
        (self.home / "passes").mkdir()
        (self.home / "passes" / "teach-0.json").write_text(json.dumps(kept))
        (self.home / "loom").write_text("")
        self.calls = []

        def loom(home, args, cwd, log=None):
            self.calls.append(args)
            return 0, "feedback-1"

        for name, value in (("HOME", self.home), ("loom", loom)):
            patch = mock.patch.object(cve, name, value)
            patch.start()
            self.addCleanup(patch.stop)

    def files(self):
        """Every file and folder of the store, with the text of each file."""
        return {str(p.relative_to(self.home)): p.read_text() if p.is_file() else None
                for p in sorted(self.home.rglob("*"))}

    def test_a_result_outside_the_set_is_refused(self):
        with self.assertRaises(SystemExit) as stopped:
            cve.store_records(argparse.Namespace(label="teach-0"))
        self.assertIn("CVE-2026-99999", str(stopped.exception.code))

    def test_a_result_outside_the_set_stores_no_record(self):
        before = self.files()
        with self.assertRaises(SystemExit):
            cve.store_records(argparse.Namespace(label="teach-0"))
        self.assertEqual(self.calls, [])
        self.assertEqual(self.files(), before)


class ASecondCallStoresOnlyTheNewRecords(unittest.TestCase):
    """A second call stores only the records that are new."""

    def picked(self, kept, cases, stored):
        """Return the id of each run that the script picks."""
        return [r["run"] for r, _ in cve.runs_to_store(kept, cases, stored)]

    def test_a_first_call_picks_every_run_with_records(self):
        kept = kept_pass("teach", None, [run_result("CVE-2026-2806", "moderate", run="run-1"),
                                         run_result("CVE-2026-2805", "moderate", run="run-2")])
        self.assertEqual(self.picked(kept, [MODERATE, IMPORTANT], set()), ["run-1", "run-2"])

    def test_a_run_that_is_stored_is_left_out(self):
        other = teaching_case("CVE-2026-2807", "tar", severity="low")
        kept = kept_pass("teach", None, [run_result("CVE-2026-2806", "moderate", run="run-1"),
                                         run_result("CVE-2026-2805", "moderate", run="run-2"),
                                         run_result("CVE-2026-2807", "low", run="run-3")])
        self.assertEqual(self.picked(kept, [MODERATE, IMPORTANT, other], {"run-1"}), ["run-2", "run-3"])

    def test_the_picked_runs_carry_their_records(self):
        kept = kept_pass("teach", None, [run_result("CVE-2026-2806", "moderate", run="run-1"),
                                         run_result("CVE-2026-2805", "moderate", run="run-2")])
        picked = cve.runs_to_store(kept, [MODERATE, IMPORTANT], {"run-1"})
        with open(SHARED_RECORDS, encoding="utf-8") as f:
            shared = json.load(f)
        self.assertEqual([(r["run"], records) for r, records in picked], [("run-2", shared["records"])])

    def test_a_pass_that_went_on_since_is_stored(self):
        # An earlier call stored the first 40 runs. The pass got 60 more results since; every
        # fifth of them gave no answer, so 48 of the 60 have records.
        cases = numbered_cases(100)
        results = []
        for n, c in enumerate(cases):
            severity = None if n >= 40 and n % 5 == 0 else "moderate"
            results.append(run_result(c["id"], severity, run=f"run-{n}"))
        kept = kept_pass("teach", None, results)
        stored = {f"run-{n}" for n in range(40)}
        expected = [f"run-{n}" for n in range(40, 100) if n % 5 != 0]
        self.assertEqual(len(expected), 48)
        self.assertEqual(self.picked(kept, cases, stored), expected)

    def test_a_pass_whose_runs_are_all_stored_picks_nothing(self):
        kept = kept_pass("teach", None, [run_result("CVE-2026-2806", "moderate", run="run-1"),
                                         run_result("CVE-2026-2805", "moderate", run="run-2")])
        self.assertEqual(self.picked(kept, [MODERATE, IMPORTANT], {"run-1", "run-2"}), [])


# The 100 teaching cases of the count. Red Hat rates each of them moderate.
TEACH_100 = numbered_cases(100)
RECALL = "recall=cve-lessons"


def teaching_passes(first, without, recall, cases=TEACH_100):
    """The files of the three passes of corrected teach-0 teach-1 teach-2.

    Each argument gives, for each case in order, the severity of its run, None for no answer.
    """
    def kept(severities, slot, label):
        return kept_pass("teach", slot, [run_result(c["id"], s, run=f"{label}-{c['id']}")
                                         for c, s in zip(cases, severities)], label=label)
    return (kept(first, None, "teach-0"), kept(without, None, "teach-1"), kept(recall, RECALL, "teach-2"))


def later(matches, corrected=40, total=100):
    """The severities of a later pass: the first matches of the corrected cases give the Red Hat
    severity, the other corrected cases miss, and every case that was no corrected case matches."""
    return ["moderate"] * matches + ["low"] * (corrected - matches) + ["moderate"] * (total - corrected)


# The first pass of the scenarios: it missed on the first 40 cases and matched the other 60.
MISSED_40 = ["low"] * 40 + ["moderate"] * 60


class TheCountOnTheTeachingCases(unittest.TestCase):
    """The count on the teaching cases shows whether a correction changed the next answer."""

    def test_the_count_names_the_corrected_cases_and_both_matches(self):
        text = cve.corrected_count(*teaching_passes(MISSED_40, later(6), later(19)), TEACH_100)
        self.assertRegex(text, r"\b40 corrected cases\b")
        self.assertRegex(text, r"\b6 of 40 with no recall\b")
        self.assertRegex(text, r"\b19 of 40 with recall\b")

    def test_a_case_that_matched_in_the_first_pass_is_no_corrected_case(self):
        # Every one of the 60 cases that the first pass matched matches in both later passes too.
        # None of them counts: the matches are counted over the 40 corrected cases only.
        text = cve.corrected_count(*teaching_passes(MISSED_40, later(0), later(40)), TEACH_100)
        self.assertRegex(text, r"\b0 of 40 with no recall\b")
        self.assertRegex(text, r"\b40 of 40 with recall\b")

    def test_a_run_with_no_answer_is_no_corrected_case(self):
        # The first pass missed on the first 40 cases. It gave no answer on the next 10: five
        # gave no severity, and five were not delivered. Both later passes match all 100 cases.
        cases = TEACH_100
        first = kept_pass("teach", None, [
            run_result(c["id"], "low" if n < 40 else None if n < 45 else "moderate",
                       status="failed" if 45 <= n < 50 else "delivered", run=f"teach-0-{n}")
            for n, c in enumerate(cases)], label="teach-0")
        _, without, recall = teaching_passes(MISSED_40, ["moderate"] * 100, ["moderate"] * 100)
        text = cve.corrected_count(first, without, recall, cases)
        self.assertRegex(text, r"\b40 corrected cases\b")
        self.assertRegex(text, r"\b40 of 40 with no recall\b")
        self.assertRegex(text, r"\b40 of 40 with recall\b")

    def test_a_run_with_no_answer_in_a_later_pass_is_no_match(self):
        # The pass with recall gives no answer on 3 of the corrected cases that it would match.
        first, without, recall = teaching_passes(MISSED_40, later(6), later(19))
        for r in recall["results"][:3]:
            r["severity"] = None
        text = cve.corrected_count(first, without, recall, TEACH_100)
        self.assertRegex(text, r"\b16 of 40 with recall\b")


HOLDS = r"first half of the done-when holds"
DOES_NOT_HOLD = r"first half of the done-when does not hold"


class TheFirstHalfOfTheDoneWhen(unittest.TestCase):
    """The first half of the done-when holds when recall matches more corrected cases."""

    def test_more_matches_with_recall_hold(self):
        text = cve.corrected_count(*teaching_passes(MISSED_40, later(6), later(19)), TEACH_100)
        self.assertRegex(text, HOLDS)
        self.assertNotRegex(text, DOES_NOT_HOLD)

    def test_equal_counts_do_not_hold(self):
        text = cve.corrected_count(*teaching_passes(MISSED_40, later(8), later(8)), TEACH_100)
        self.assertRegex(text, DOES_NOT_HOLD)
        self.assertNotRegex(text, HOLDS)

    def test_fewer_matches_with_recall_do_not_hold(self):
        text = cve.corrected_count(*teaching_passes(MISSED_40, later(19), later(6)), TEACH_100)
        self.assertRegex(text, DOES_NOT_HOLD)
        self.assertNotRegex(text, HOLDS)


class TheCountRefusesAPassThatItCannotUse(unittest.TestCase):
    """The count on the teaching cases refuses a pass that it cannot use."""

    def passes(self):
        return list(teaching_passes(MISSED_40, later(6), later(19)))

    def test_a_test_pass_is_refused(self):
        for place in range(3):
            with self.subTest(place=place):
                passes = self.passes()
                passes[place] = dict(passes[place], set="test-1", label="test-0")
                with self.assertRaises(ValueError) as caught:
                    cve.corrected_count(*passes, TEACH_100)
                self.assertRegex(str(caught.exception), r"\btest-0\b")
                self.assertRegex(str(caught.exception), r"\btest-1\b")

    def test_a_pass_with_recall_in_the_place_of_the_pass_with_none_is_refused(self):
        passes = self.passes()
        passes[1] = dict(passes[1], slot=RECALL)
        with self.assertRaises(ValueError) as caught:
            cve.corrected_count(*passes, TEACH_100)
        self.assertRegex(str(caught.exception), r"\bteach-1\b")
        self.assertIn(RECALL, str(caught.exception))

    def test_a_first_pass_with_a_slot_is_refused(self):
        passes = self.passes()
        passes[0] = dict(passes[0], slot=RECALL)
        with self.assertRaises(ValueError) as caught:
            cve.corrected_count(*passes, TEACH_100)
        self.assertRegex(str(caught.exception), r"\bteach-0\b")
        self.assertIn(RECALL, str(caught.exception))

    def test_a_third_pass_with_no_slot_is_refused(self):
        passes = self.passes()
        passes[2] = dict(passes[2], slot=None)
        with self.assertRaises(ValueError) as caught:
            cve.corrected_count(*passes, TEACH_100)
        self.assertRegex(str(caught.exception), r"\bteach-2\b")
        self.assertIn("no slot", str(caught.exception))

    def test_a_pass_that_is_not_complete_is_refused(self):
        passes = self.passes()
        passes[2] = dict(passes[2], results=passes[2]["results"][:60])
        with self.assertRaises(ValueError) as caught:
            cve.corrected_count(*passes, TEACH_100)
        self.assertRegex(str(caught.exception), r"\bteach-2\b")
        self.assertRegex(str(caught.exception), r"\b40 cases\b")

    def test_a_first_pass_that_is_not_complete_is_refused(self):
        passes = self.passes()
        passes[0] = dict(passes[0], results=passes[0]["results"][25:])
        with self.assertRaises(ValueError) as caught:
            cve.corrected_count(*passes, TEACH_100)
        self.assertRegex(str(caught.exception), r"\bteach-0\b")
        self.assertRegex(str(caught.exception), r"\b25 cases\b")


def verdict_passes(without, recall, cases):
    """The files of the two passes of verdict plain-0 recall-0, over the set test-1.

    Each argument gives, for each case in order, the severity of its run, None for no answer.
    """
    def kept(severities, slot, label):
        return kept_pass("test-1", slot, [run_result(c["id"], s, run=f"{label}-{c['id']}")
                                          for c, s in zip(cases, severities)], label=label)
    return kept(without, None, "plain-0"), kept(recall, RECALL, "recall-0")


def differing(wins, losses, same=0):
    """The cases and the two passes of verdict for wins, losses and same cases that both passes match.

    Red Hat rates every case moderate. On a win only the pass with recall gives moderate, on a
    loss only the pass with no recall, and on a same case both do.
    """
    cases = numbered_cases(wins + losses + same, teaching=False)
    without = ["low"] * wins + ["moderate"] * losses + ["moderate"] * same
    recall = ["moderate"] * wins + ["low"] * losses + ["moderate"] * same
    return (*verdict_passes(without, recall, cases), cases)


MET = r"\bmark is met\b"
NOT_MET = r"\bmark is not met\b"


class TheWinsAndTheLossesOfRecall(unittest.TestCase):
    """Code counts the wins and the losses of recall."""

    def test_wins_and_losses_are_counted_over_the_differing_cases(self):
        # Both match the first case, neither the second, only recall the third and the fourth,
        # and only the pass with no recall the fifth.
        cases = numbered_cases(5, teaching=False)
        without = ["moderate", "low", "low", "critical", "moderate"]
        recall = ["moderate", "important", "moderate", "moderate", "low"]
        text = cve.verdict_count(*verdict_passes(without, recall, cases), cases)
        self.assertRegex(text, r"\b2 wins\b")
        self.assertRegex(text, r"\b1 loss\b")
        self.assertRegex(text, r"\b2 of 5 (?:matches )?with no recall\b")
        self.assertRegex(text, r"\b3 of 5 (?:matches )?with recall\b")

    def test_a_run_with_no_answer_is_no_match(self):
        # Recall gives no severity on the first case and is not delivered on the second; the pass
        # with no recall matches both. Both passes match the third.
        cases = numbered_cases(3, teaching=False)
        without, recall = verdict_passes(["moderate"] * 3, [None, "moderate", "moderate"], cases)
        recall["results"][1]["status"] = "failed"
        text = cve.verdict_count(without, recall, cases)
        self.assertRegex(text, r"\b0 wins\b")
        self.assertRegex(text, r"\b2 losses\b")
        self.assertRegex(text, r"\b3 of 3 (?:matches )?with no recall\b")
        self.assertRegex(text, r"\b1 of 3 (?:matches )?with recall\b")

    def test_a_run_with_no_answer_in_the_pass_with_no_recall_is_a_win(self):
        cases = numbered_cases(2, teaching=False)
        text = cve.verdict_count(*verdict_passes([None, "moderate"], ["moderate", "moderate"], cases), cases)
        self.assertRegex(text, r"\b1 win\b")
        self.assertRegex(text, r"\b0 losses\b")


class ThePassMark(unittest.TestCase):
    """The pass mark is the chance of nine wins of ten."""

    def test_nine_wins_of_ten_meet_the_mark(self):
        text = cve.verdict_count(*differing(9, 1, same=5))
        self.assertRegex(text, r"\b9 wins are needed\b")
        self.assertRegex(text, MET)
        self.assertNotRegex(text, NOT_MET)

    def test_eight_wins_of_ten_miss_the_mark(self):
        text = cve.verdict_count(*differing(8, 2, same=5))
        self.assertRegex(text, r"\b9 wins are needed\b")
        self.assertRegex(text, NOT_MET)
        self.assertNotRegex(text, MET)

    def test_seven_wins_of_seven_meet_the_mark(self):
        text = cve.verdict_count(*differing(7, 0, same=3))
        self.assertRegex(text, MET)
        self.assertNotRegex(text, NOT_MET)

    def test_fewer_than_seven_differing_cases_miss_the_mark(self):
        text = cve.verdict_count(*differing(6, 0, same=4))
        self.assertRegex(text, NOT_MET)
        self.assertNotRegex(text, MET)
        self.assertRegex(text, r"fewer than 7 cases differ")

    def test_the_count_holds_for_many_differing_cases(self):
        self.assertEqual(cve.wins_needed(100), 62)
        met = cve.verdict_count(*differing(62, 38))
        self.assertRegex(met, r"\b62 wins are needed\b")
        self.assertRegex(met, MET)
        missed = cve.verdict_count(*differing(61, 39))
        self.assertRegex(missed, r"\b62 wins are needed\b")
        self.assertRegex(missed, NOT_MET)

    def test_the_wins_needed_follow_the_table_of_adr_0016(self):
        # Point 10 of docs/milestones/2-feedback/recall-test.md: 7 of 7, 9 of 10, 12 of 14, 13 of 16, 16 of 20, 19 of 25, 22 of 30.
        table = {7: 7, 10: 9, 14: 12, 16: 13, 20: 16, 25: 19, 30: 22}
        for count, needed in table.items():
            with self.subTest(differing=count):
                self.assertEqual(cve.wins_needed(count), needed)

    def test_no_number_of_wins_is_enough_below_seven_differing_cases(self):
        for count in range(7):
            with self.subTest(differing=count):
                self.assertIsNone(cve.wins_needed(count))


class NoVerdictFromPassesThatTheTestDoesNotAllow(unittest.TestCase):
    """No verdict comes from passes that the test does not allow."""

    def test_a_teaching_pass_is_refused(self):
        for place in range(2):
            with self.subTest(place=place):
                without, recall, cases = differing(9, 1)
                passes = [without, recall]
                passes[place] = dict(passes[place], set="teach", label="teach-9")
                with self.assertRaises(ValueError) as caught:
                    cve.verdict_count(*passes, cases)
                self.assertRegex(str(caught.exception), r"\bteach-9\b")
                self.assertRegex(str(caught.exception), r"\bteach\b(?!-)")

    def test_two_passes_with_no_recall_are_refused(self):
        without, recall, cases = differing(9, 1)
        with self.assertRaises(ValueError) as caught:
            cve.verdict_count(without, dict(recall, slot=None), cases)
        self.assertRegex(str(caught.exception), r"\brecall-0\b")
        self.assertIn("no slot", str(caught.exception))

    def test_a_first_pass_with_a_slot_is_refused(self):
        without, recall, cases = differing(9, 1)
        with self.assertRaises(ValueError) as caught:
            cve.verdict_count(dict(without, slot=RECALL), recall, cases)
        self.assertRegex(str(caught.exception), r"\bplain-0\b")
        self.assertIn(RECALL, str(caught.exception))

    def test_passes_over_two_test_sets_are_refused(self):
        without, recall, cases = differing(9, 1)
        with self.assertRaises(ValueError) as caught:
            cve.verdict_count(without, dict(recall, set="test-2"), cases)
        self.assertRegex(str(caught.exception), r"\btest-1\b")
        self.assertRegex(str(caught.exception), r"\btest-2\b")

    def test_a_pass_that_is_not_complete_is_refused(self):
        without, recall, cases = differing(0, 0, same=500)
        recall = dict(recall, results=recall["results"][:480])
        with self.assertRaises(ValueError) as caught:
            cve.verdict_count(without, recall, cases)
        self.assertRegex(str(caught.exception), r"\brecall-0\b")
        self.assertRegex(str(caught.exception), r"\b20 cases\b")

    def test_a_case_whose_start_failed_has_no_result(self):
        # A result with no run id is a case whose loom start failed (design A7).
        without, recall, cases = differing(9, 1)
        for r in without["results"][:3]:
            r["run"] = None
        with self.assertRaises(ValueError) as caught:
            cve.verdict_count(without, recall, cases)
        self.assertRegex(str(caught.exception), r"\bplain-0\b")
        self.assertRegex(str(caught.exception), r"\b3 cases\b")


if __name__ == "__main__":
    unittest.main()
