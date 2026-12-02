"""Tests of cve.py: python3 -m unittest test_cve, from eval/.

No test touches the web: the pick gets canned rows of the Red Hat list and a
stand-in for the download of a record.
"""

import hashlib
import json
import pathlib
import re
import tempfile
import unittest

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
    def read(self, cases, teaching=False):
        """Write cases as a case file in a folder of its own and read it."""
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        path = pathlib.Path(folder.name) / ("teach.json" if teaching else "test-1.json")
        path.write_text(json.dumps(cases))
        return cve.read_cases(path, teaching=teaching)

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


if __name__ == "__main__":
    unittest.main()
