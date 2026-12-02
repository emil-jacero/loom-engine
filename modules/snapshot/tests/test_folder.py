"""Run with: python3 -m unittest discover -s modules/snapshot/tests

The three snapshot tools as plain functions (spec snapshot-tools of the
change add-recall, design A3). Each test hands a function the folder as
plain values: the files of the sample snapshot folder
internal/kernel/testdata/sample-snapshot, read from disk, or texts made in
the test. No test needs Dagger.

The tests read the result of a tool by the forms below, which the code
keeps. Each form is a text that a model reads.

- files: a line "<size> <path>" for each file, the words "holds <n> files"
  for the number of files of the folder.
- read: the lines about the cut, then one empty line, then the cut, to the
  end of the result. The lines about the cut name the path and hold
  "characters <first> to <end> of <length>".
- search: a line "<path>:<position>: <text around the place>" for each
  place, the words "<n> places" for the number of places in all, and the
  words "no file holds" when the text stands nowhere.
- files, read and search: "with the start <n>" names the start of the next
  call. A result with no more to read holds no such words.
"""

import re
import sys
import unittest
from collections.abc import Mapping
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src" / "snapshot"))

import folder  # noqa: E402

SAMPLE = Path(__file__).parents[3] / "internal" / "kernel" / "testdata" / "sample-snapshot"

# The limit of one tool result, in bytes: Dagger cuts a longer one at 48 KiB.
LIMIT = 48_000


def sample_files() -> list[Path]:
    return sorted(p for p in SAMPLE.rglob("*") if p.is_file())


def sample_sizes() -> dict[str, int]:
    """The path of each file of the sample folder, from its top, and its size in bytes on disk."""
    return {p.relative_to(SAMPLE).as_posix(): p.stat().st_size for p in sample_files()}


def sample_texts() -> dict[str, str]:
    """The path of each file of the sample folder, from its top, and its text."""
    return {p.relative_to(SAMPLE).as_posix(): p.read_text(encoding="utf-8") for p in sample_files()}


# The digests of the report of run r-5b2c47 and of two revisions of team-lessons.
COLD_REPORT = "artifacts/31ef2330be1dcc07fbf483b2df9d2115e75c8bff5d98c3df26a2b0eb210921eb"
STYLE_REPORT = "artifacts/493948e037b98fed215bf7f8acbcb3b043141a862829c3cb48a1962a9ab143a2"
REVISION_1 = "artifacts/5e8737e08c542990cf698d1e2e5ec230554595001b6c0db8ab90c7730891b0da"
JOURNAL_A = "journals/r-3fa910.jsonl"
JOURNAL_B = "journals/r-5b2c47.jsonl"


# Readers of the forms of a result.


def next_start(result: str) -> int | None:
    found = re.search(r"with the start (\d+)", result)
    return int(found.group(1)) if found else None


def listed(result: str) -> list[tuple[int, str]]:
    """The size and the path of each file that a result of files lists, in its order."""
    return [(int(size), path) for size, path in re.findall(r"^(\d+) (\S.*)$", result, re.M)]


def file_count(result: str) -> int | None:
    found = re.search(r"holds (\d+) files?", result)
    return int(found.group(1)) if found else None


def cut_of(result: str) -> tuple[str, str]:
    """The lines about the cut, and the cut, of a result of read."""
    head, _, cut = result.partition("\n\n")
    return head, cut


def span(head: str) -> tuple[int, int, int] | None:
    found = re.search(r"characters (\d+) to (\d+) of (\d+)", head)
    return tuple(int(n) for n in found.groups()) if found else None


PLACE = re.compile(r"^(.+?):(\d+): (.*)$", re.M)


def places(result: str) -> list[tuple[str, int]]:
    """The path and the position of each place that a result of search gives, in its order."""
    return [(path, int(pos)) for path, pos, _ in PLACE.findall(result)]


def place_count(result: str) -> int | None:
    head = PLACE.sub("", result)
    found = re.search(r"\b(\d+) places?\b", head)
    return int(found.group(1)) if found else None


class AnyFolder(unittest.TestCase):
    """Requirement: The snapshot tools are three functions over one folder."""

    # Scenario: A folder that is no snapshot is read the same way.
    TEXTS = {
        "notes.txt": "Buy milk.\nCall the plumber.\n",
        "deep/inner/todo.md": "# Todo\n\nAsk the plumber about the pump.\n",
    }

    def test_files_lists_both_files_of_a_folder_that_is_no_snapshot(self):
        result = folder.files({"notes.txt": 28, "deep/inner/todo.md": 40})
        self.assertEqual(listed(result), [(40, "deep/inner/todo.md"), (28, "notes.txt")])
        self.assertEqual(file_count(result), 2)

    def test_read_returns_a_cut_of_each_file_of_a_folder_that_is_no_snapshot(self):
        for path, text in self.TEXTS.items():
            with self.subTest(path=path):
                head, cut = cut_of(folder.read(self.TEXTS, path))
                self.assertIn(path, head)
                self.assertEqual(cut, text)

    def test_search_finds_a_text_in_each_file_of_a_folder_that_is_no_snapshot(self):
        result = folder.search(self.TEXTS, "plumber")
        self.assertEqual(places(result), [("deep/inner/todo.md", 16), ("notes.txt", 19)])

    # Scenario: A result stays under the limit of a tool result.
    def test_a_read_of_wide_characters_stays_under_the_limit(self):
        texts = {"wide.txt": "€" * 30_000}  # three bytes each in UTF-8
        result = folder.read(texts, "wide.txt")
        self.assertLessEqual(len(result.encode("utf-8")), LIMIT)
        self.assertIn("€" * 100, result)


class Files(unittest.TestCase):
    """Requirement: The function files lists the files with their sizes."""

    # Scenario: The files of a snapshot folder are listed.
    def test_the_files_of_a_snapshot_folder_are_listed_with_their_sizes_sorted_by_path(self):
        on_disk = sample_sizes()
        chosen = ["snapshot.json", JOURNAL_B, JOURNAL_A, STYLE_REPORT, REVISION_1, COLD_REPORT]
        result = folder.files({path: on_disk[path] for path in chosen})
        self.assertEqual(file_count(result), 6)
        self.assertEqual(
            [path for _, path in listed(result)],
            [COLD_REPORT, STYLE_REPORT, REVISION_1, JOURNAL_A, JOURNAL_B, "snapshot.json"],
        )
        for size, path in listed(result):
            self.assertEqual(size, on_disk[path], path)
        self.assertIsNone(next_start(result))

    # The names of a folder of 700 files, given out of order.
    MANY = {f"many/{n:03d}.txt": n + 1 for n in reversed(range(700))}

    # Scenario: A long list is read in parts.
    def test_a_long_list_gives_the_first_300_files_and_the_start_of_the_next_call(self):
        result = folder.files(self.MANY)
        self.assertEqual(file_count(result), 700)
        got = listed(result)
        self.assertEqual(len(got), 300)
        self.assertEqual(got[0], (1, "many/000.txt"))
        self.assertEqual(got[-1], (300, "many/299.txt"))
        self.assertEqual(next_start(result), 300)
        self.assertLessEqual(len(result.encode("utf-8")), LIMIT)

    # Scenario: A call with a start lists from that file on.
    def test_a_call_with_the_start_600_lists_the_last_100_files_and_names_no_next_call(self):
        result = folder.files(self.MANY, 600)
        got = listed(result)
        self.assertEqual(len(got), 100)
        self.assertEqual(got[0], (601, "many/600.txt"))
        self.assertEqual(got[-1], (700, "many/699.txt"))
        self.assertIsNone(next_start(result))


# A text of 50,000 characters in which each position can be told apart: the
# token <00002000> starts at the position 20000.
LONG = "".join(f"<{n:08d}>" for n in range(5000))
SHORT = "0123456789" * 90


class Read(unittest.TestCase):
    """Requirement: The function read returns a cut of one file."""

    TEXTS = {"short.txt": SHORT, "long.txt": LONG, "wide.txt": "€" * 30_000}

    # Scenario: A short file is returned whole.
    def test_a_short_file_is_returned_whole_and_names_no_next_call(self):
        head, cut = cut_of(folder.read(self.TEXTS, "short.txt"))
        self.assertEqual(cut, SHORT)
        self.assertIn("short.txt", head)
        self.assertEqual(span(head), (0, 900, 900))
        self.assertIsNone(next_start(head))

    # Scenario: A long file is cut.
    def test_a_long_file_is_cut_after_20000_characters_and_names_the_start_20000(self):
        head, cut = cut_of(folder.read(self.TEXTS, "long.txt"))
        self.assertEqual(len(cut), 20_000)
        self.assertTrue(cut.startswith("<00000000>"))
        self.assertTrue(cut.endswith("<00001999>"))
        self.assertEqual(span(head), (0, 20_000, 50_000))
        self.assertEqual(next_start(head), 20_000)

    # Scenario: A cut starts at the given position.
    def test_a_cut_begins_with_the_character_at_the_start(self):
        head, cut = cut_of(folder.read(self.TEXTS, "long.txt", 20_000))
        self.assertTrue(cut.startswith("<00002000>"), cut[:20])
        self.assertEqual(span(head)[0], 20_000)

    # Scenario: A cut of wide characters names where to read on.
    def test_a_cut_of_wide_characters_names_the_position_after_its_last_character(self):
        head, cut = cut_of(folder.read(self.TEXTS, "wide.txt"))
        self.assertGreater(len(cut), 0)
        self.assertLess(len(cut), 20_000)
        self.assertEqual(cut, "€" * len(cut))
        self.assertEqual(next_start(head), len(cut))

    # Scenario: A start after the end gives no text.
    def test_a_start_after_the_end_gives_no_text_and_the_length_of_the_file(self):
        result = folder.read(self.TEXTS, "short.txt", 5000)
        _, cut = cut_of(result)
        self.assertEqual(cut, "")
        self.assertNotIn("0123456789", result)
        self.assertRegex(result, r"\b900\b")


class ReadRefuses(unittest.TestCase):
    """Requirement: The function read refuses a path that is no file of the folder."""

    # Scenario: An unknown path is named.
    def test_an_unknown_path_is_named_and_the_call_does_not_fail(self):
        result = folder.read(sample_texts(), "journals/r-none.jsonl")
        self.assertIn("journals/r-none.jsonl", result)
        self.assertRegex(result.lower(), r"holds no (such )?file")

    # Scenario: A path that leaves the folder is refused.
    def test_a_path_that_leaves_the_folder_is_refused(self):
        result = folder.read(sample_texts(), "../bundle.json")
        self.assertIn("../bundle.json", result)
        self.assertRegex(result.lower(), r"holds no (such )?file")

    def test_a_path_that_leaves_the_folder_is_refused_whatever_the_reader_of_the_folder_returns(self):
        class Everywhere(Mapping):
            """A reader of the folder that returns a text for any path, also one outside the folder."""

            def __getitem__(self, path):
                return '{"secret": "outside"}'

            def __contains__(self, path):
                return True

            def __iter__(self):
                return iter(())

            def __len__(self):
                return 0

        for path in ("../bundle.json", "journals/../../bundle.json", "/etc/hostname"):
            with self.subTest(path=path):
                result = folder.read(Everywhere(), path)
                self.assertIn(path, result)
                self.assertNotIn("outside", result)
                self.assertRegex(result.lower(), r"holds no (such )?file")


class Search(unittest.TestCase):
    """Requirement: The function search says where a text stands in the files."""

    # Two wide characters and a space stand before NEEDLE: the position is in characters.
    TEXTS = {
        "snapshot.json": '{"workflow": "toy"}\n',
        "journals/r-1.jsonl": '{"seq":1,"body":"°° NEEDLE and more"}\n',
    }

    # Scenario: A text is found with its position.
    def test_a_text_is_found_with_a_position_that_read_takes(self):
        result = folder.search(self.TEXTS, "NEEDLE")
        self.assertEqual(places(result), [("journals/r-1.jsonl", 20)])
        _, cut = cut_of(folder.read(self.TEXTS, "journals/r-1.jsonl", 20))
        self.assertTrue(cut.startswith("NEEDLE"), cut)

    # Scenario: Upper and lower case do not matter.
    def test_upper_and_lower_case_do_not_matter(self):
        result = folder.search({"notes.txt": "A Needle in the hay."}, "needle")
        self.assertEqual(places(result), [("notes.txt", 2)])

    # Scenario: A search in one folder leaves the other files out.
    def test_a_search_in_one_folder_leaves_the_other_files_out(self):
        texts = {"snapshot.json": '{"note": "NEEDLE"}\n', "journals/r-1.jsonl": '{"body": "NEEDLE"}\n'}
        result = folder.search(texts, "NEEDLE", "journals")
        self.assertEqual(places(result), [("journals/r-1.jsonl", 10)])

    def test_a_search_in_one_folder_leaves_out_a_file_whose_name_only_begins_with_the_folder(self):
        texts = {"journals-old.txt": "NEEDLE\n", "journals/r-1.jsonl": "NEEDLE\n"}
        result = folder.search(texts, "NEEDLE", "journals")
        self.assertEqual(places(result), [("journals/r-1.jsonl", 0)])

    def test_a_search_in_one_file_leaves_the_other_files_out(self):
        texts = {"journals/r-1.jsonl": "NEEDLE\n", "journals/r-2.jsonl": "x NEEDLE\n"}
        result = folder.search(texts, "NEEDLE", "journals/r-2.jsonl")
        self.assertEqual(places(result), [("journals/r-2.jsonl", 2)])

    def test_the_text_around_a_place_stands_on_one_line(self):
        result = folder.search({"notes.txt": "first line\nNEEDLE\nlast"}, "NEEDLE")
        around = [text for _, _, text in PLACE.findall(result)]
        self.assertEqual(len(around), 1)
        self.assertIn("first line NEEDLE last", around[0])

    # Scenario: A text that stands nowhere gives no place.
    def test_a_text_that_stands_nowhere_gives_no_place(self):
        result = folder.search(sample_texts(), "zebra")
        self.assertEqual(places(result), [])
        self.assertIn("zebra", result)
        self.assertIn("no file holds", result.lower())

    # Scenario: An empty text is refused.
    def test_an_empty_text_is_refused(self):
        result = folder.search(sample_texts(), "")
        self.assertEqual(places(result), [])
        self.assertIn("needs a text", result.lower())


class SearchInParts(unittest.TestCase):
    """Requirement: A search with many places is read in parts."""

    # 120 places: 40 in each file, at the positions 0, 7, 14 and on to 273.
    TEXTS = {"c.txt": "NEEDLE " * 40, "a.txt": "NEEDLE " * 40, "b.txt": "NEEDLE " * 40}

    # Scenario: The first call gives the first 50 places.
    def test_the_first_call_gives_the_first_50_places_and_the_start_50(self):
        result = folder.search(self.TEXTS, "needle")
        got = places(result)
        self.assertEqual(len(got), 50)
        self.assertEqual(got[0], ("a.txt", 0))
        self.assertEqual(got[39], ("a.txt", 273))
        self.assertEqual(got[40], ("b.txt", 0))
        self.assertEqual(got[49], ("b.txt", 63))
        self.assertEqual(place_count(result), 120)
        self.assertEqual(next_start(result), 50)
        self.assertLessEqual(len(result.encode("utf-8")), LIMIT)

    # Scenario: A later call gives the rest.
    def test_a_call_with_the_start_100_gives_the_last_20_places_and_names_no_next_call(self):
        result = folder.search(self.TEXTS, "needle", start=100)
        got = places(result)
        self.assertEqual(len(got), 20)
        self.assertEqual(got[0], ("c.txt", 140))
        self.assertEqual(got[-1], ("c.txt", 273))
        self.assertIsNone(next_start(result))


class SampleFolder(unittest.TestCase):
    """The Done when line of slice S2: the three tools on the sample snapshot folder, with no Dagger engine."""

    def test_files_lists_each_file_of_the_sample_folder_with_its_size(self):
        sizes = sample_sizes()
        result = folder.files(sizes)
        self.assertEqual(file_count(result), 13)
        self.assertCountEqual(listed(result), [(size, path) for path, size in sizes.items()])

    def test_read_returns_a_cut_of_a_journal_file_from_a_start_position(self):
        texts = sample_texts()
        # The journal holds the sign ° before this text, so its position in
        # characters is not its position in bytes.
        start = texts[JOURNAL_B].index("2.1 units of heat")
        head, cut = cut_of(folder.read(texts, JOURNAL_B, start))
        self.assertIn(JOURNAL_B, head)
        self.assertTrue(cut.startswith("2.1 units of heat"), cut[:40])
        self.assertEqual(span(head)[0], start)

    def test_search_names_the_file_and_the_position_of_a_text(self):
        result = folder.search(sample_texts(), "2.1 UNITS OF HEAT")
        got = places(result)
        # Once in the report, once in the frozen file and five times in the journal of the run.
        self.assertEqual(place_count(result), 7)
        self.assertIn((COLD_REPORT, 57), got)
        self.assertEqual(sorted({path for path, _ in got}), [COLD_REPORT, JOURNAL_B, "snapshot.json"])


if __name__ == "__main__":
    unittest.main()
