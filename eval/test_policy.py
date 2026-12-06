"""Tests of policy.py: python3 -m unittest test_policy, from eval/.

No test touches the web or starts loom. A stand-in takes the place of the request to
TED (policy.search) and serves canned notices page by page. Another stand-in takes the
place of the call of loom (policy.loom) and fails when it is called. Each test of a
command points the data folder of the script and its notices file at a temp folder, and
calls a command of the script as the command line does. The tests of the frozen files read
the committed eval/policy/notices.json and eval/policy/README.md and change nothing.
"""

import collections
import contextlib
import datetime
import hashlib
import io
import itertools
import json
import pathlib
import re
import sys
import tempfile
import unittest
from unittest import mock

import policy

# The size of the notices file (spec policy-notices).
FULL = 1400
# The five keys of a notice and the ten names of its fields (spec policy-notices).
KEYS = {"id", "published", "title", "text", "fields"}
TEN = {"country", "contract", "procedure", "category", "buyer", "activity", "framework",
       "eu-funds", "value-eur", "days-to-deadline"}
# The days of the window, 2026-07-01 to 2026-11-30.
FIRST_DAY = datetime.date(2026, 7, 1)
WINDOW_DAYS = [FIRST_DAY + datetime.timedelta(days=d) for d in range(153)]
# The skip rules of the pick, by the word that names each in the output of freeze.
RULES = ("short", "long", "contact", "currency")
# Plain words with no digit and no @, for titles and texts of a known length.
WORDS = ("the contracting authority invites tenders for the provision of professional services "
         "to support its work over the coming years and asks each tenderer to describe the team "
         "the method and the price of the work in full").split()


def words(count):
    """A text of count words."""
    return " ".join(itertools.islice(itertools.cycle(WORDS), count))


def hash_order(ids):
    """The ids in the order of the SHA-256 of the id, as the spec names it."""
    return sorted(ids, key=lambda i: hashlib.sha256(i.encode()).hexdigest())


def ted_notice(number, day=FIRST_DAY, title_words=5, text_words=35, changes=None):
    """One notice of an answer of the TED search API.

    The shape is the record 449445-2026 of evidence/01-record-source/report.md: list values
    where TED gives a list, the estimated value as a string, dates with an offset. Every
    field is filled. changes replaces fields; a field set to None is left out.
    """
    deadline = day + datetime.timedelta(days=30)
    value = {
        "publication-number": number,
        "publication-date": f"{day.isoformat()}+02:00",
        "deadline-receipt-tender-date-lot": [f"{deadline.isoformat()}+01:00"],
        "title-proc": words(title_words),
        "description-proc": words(text_words),
        "notice-type": "cn-standard",
        "contract-nature-main-proc": "services",
        "procedure-type": "open",
        "main-classification-proc": ["79415200"],
        "buyer-country": ["IRL"],
        "buyer-legal-type": ["body-pl-cga"],
        "main-activity": ["health"],
        "framework-agreement-lot": ["none"],
        "eu-fund-lot": ["no-eu-funds"],
        "estimated-value-proc": "75000",
        "estimated-value-cur-proc": "EUR",
    }
    value.update(changes or {})
    return {k: v for k, v in value.items() if v is not None}


def ted_notices(count, start=400000):
    """count notices that the pick takes, with the ids <start>-2026, <start + 1>-2026 and so on."""
    return [ted_notice(f"{start + n}-2026", day=WINDOW_DAYS[n % len(WINDOW_DAYS)]) for n in range(count)]


def ids(notices):
    return [n.get("id", n.get("publication-number")) for n in notices]


class Ted:
    """A stand-in for the request to TED: it serves canned notices page by page.

    The page shape is the paging by page number of the search API (report.md, part 3):
    the body names "page", counted from 1, and "limit", at most 250, and the answer holds
    "notices" and "totalNoticeCount". It keeps each body that it gets.
    """

    def __init__(self, notices):
        self.notices = list(notices)
        self.bodies = []

    def __call__(self, body):
        self.bodies.append(body)
        limit, page = body["limit"], body["page"]
        if not 1 <= limit <= 250:
            raise AssertionError(f"TED refuses the limit {limit}: it is at most 250")
        if page < 1 or page * limit > 15000:
            raise AssertionError(f"TED refuses the page {page} with the limit {limit}")
        start = (page - 1) * limit
        return {"notices": json.loads(json.dumps(self.notices[start:start + limit])),
                "totalNoticeCount": len(self.notices), "timedOut": False}


Result = collections.namedtuple("Result", "code out err")


class Script(unittest.TestCase):
    """A data folder of its own in a temp folder, and the stand-ins for TED and for loom."""

    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.data = pathlib.Path(folder.name) / "policy"
        self.data.mkdir()
        self.notices = self.data / "notices.json"
        self.loom_calls = []

        def loom(*args, **kwargs):
            self.loom_calls.append(args)
            raise AssertionError(f"the script called loom with {args}")

        def no_web(body):
            raise AssertionError(f"the script asked TED with {body}")

        for name, value, create in (("DATA", self.data, False), ("NOTICES", self.notices, False),
                                    ("loom", loom, True), ("search", no_web, False)):
            patch = mock.patch.object(policy, name, value, create=create)
            patch.start()
            self.addCleanup(patch.stop)

    def command(self, *argv, ted=None):
        """Run the command line of the script with argv. Return its exit code, its output and its errors.

        An exit with a message counts as the exit code 1 with the message among the errors.
        """
        out, err = io.StringIO(), io.StringIO()
        code = 0
        with contextlib.ExitStack() as stack:
            stack.enter_context(mock.patch.object(sys, "argv", ["policy.py", *argv]))
            if ted is not None:
                stack.enter_context(mock.patch.object(policy, "search", ted))
            stack.enter_context(contextlib.redirect_stdout(out))
            stack.enter_context(contextlib.redirect_stderr(err))
            try:
                policy.main()
            except SystemExit as stop:
                code = stop.code
        errors = err.getvalue()
        if isinstance(code, str):
            errors += code
            code = 1
        return Result(code or 0, out.getvalue(), errors)

    def freeze(self, answers):
        """Run freeze on the canned answers of TED. Return its result and the stand-in for TED."""
        ted = Ted(answers)
        return self.command("freeze", ted=ted), ted

    def frozen(self, answers):
        """Run freeze on the canned answers of TED, which must pass. Return the notices of the file and the output."""
        result, _ = self.freeze(answers)
        self.assertEqual(result.code, 0, result.err)
        return json.loads(self.notices.read_text(encoding="utf-8")), result.out

    def by_id(self, notices, id):
        found = [n for n in notices if n.get("id") == id]
        self.assertEqual(len(found), 1, f"the file holds {len(found)} notices with the id {id}")
        return found[0]

    def skips(self, out):
        """The count of each skip rule in the output of freeze.

        Assumed form: one line for each rule that starts with "skipped <count> <rule>", where
        <rule> is short, long, contact or currency; more words may follow.
        """
        found = {}
        for line in out.splitlines():
            match = re.match(r"\s*skipped (\d+) (short|long|contact|currency)\b", line)
            if match:
                found[match.group(2)] = int(match.group(1))
        self.assertEqual(sorted(found), sorted(RULES), f"no count of each skip rule in:\n{out}")
        return found

    def assert_examined(self, special, valid):
        """Precondition of the test data: each special id comes before the last valid id in the order
        of the pick, so the pick meets it before the file is full."""
        last = hash_order(ids(valid))[-1]
        for id in special:
            self.assertEqual(hash_order([id, last])[0], id, f"{id} comes after the last valid notice")


class ANoticeHoldsWhatARunAndAPolicyNeeds(Script):
    def test_a_notice_holds_its_five_keys_and_its_ten_fields(self):
        notices, _ = self.frozen(ted_notices(FULL))
        self.assertEqual(len(notices), FULL)
        for n in notices:
            self.assertEqual(set(n), KEYS, n.get("id"))
            self.assertEqual(set(n["fields"]), TEN, n["id"])

    def test_a_notice_holds_no_contact_and_no_winner(self):
        contact = ted_notice("500001-2026", changes={
            "organisation-email-buyer": ["procurement.officer@example.org"],
            "buyer-person": ["Mary Example"],
            "winner-name": ["Example Supplies Ltd"],
        })
        notices, _ = self.frozen(ted_notices(FULL - 1) + [contact])
        notice = self.by_id(notices, "500001-2026")
        self.assertEqual(set(notice), KEYS)
        self.assertEqual(set(notice["fields"]), TEN)
        written = json.dumps(notice)
        for value in ("procurement.officer@example.org", "Mary Example", "Example Supplies Ltd"):
            self.assertNotIn(value, written)


# The record 449445-2026 of evidence/01-record-source/report.md. The report cuts the
# description after about 30 words; the rest here is plain words, so that the notice has
# from 30 to 400 words and no contact data.
REPORT_TITLE = "2026 AHRRA RFT for Brand Design and Visual Identity Services"
REPORT_TEXT = ('The Assisted Human Reproduction Regulatory Authority ("AHRRA" or "the Contracting '
               'Authority") invites tenders for the provision of professional design services to '
               'develop: 1) A primary organisational logo for AHRRA 2) A comprehensive set of brand '
               'guidelines for use across all of its channels and documents.')
REPORT_NOTICE = ted_notice("449445-2026", changes={
    "publication-date": "2026-07-01+02:00",
    "dispatch-date": "2026-06-29+01:00",
    "deadline-receipt-tender-date-lot": ["2026-08-04+01:00"],
    "title-proc": REPORT_TITLE,
    "description-proc": REPORT_TEXT,
    "form-type": "competition",
    "procedure-accelerated": "false",
    "electronic-auction-lot": [False],
    "electronic-submission-lot": ["required"],
    "duration-period-value-lot": ["24"],
    "duration-period-unit-lot": ["MONTH"],
})


class TheFieldsOfANoticeComeFromTheFieldsOfTed(Script):
    def test_a_notice_is_made_from_an_answer_of_ted(self):
        notices, _ = self.frozen(ted_notices(FULL - 1) + [REPORT_NOTICE])
        fields = self.by_id(notices, "449445-2026")["fields"]
        self.assertEqual(fields["country"], "IRL")
        self.assertEqual(fields["category"], "79")
        self.assertEqual(fields["value-eur"], 75000)
        self.assertNotIsInstance(fields["value-eur"], (str, bool))
        self.assertEqual(fields["days-to-deadline"], 34)

    def test_each_field_comes_from_its_field_of_ted(self):
        # Design A4 maps each of the ten fields to one field of TED.
        notices, _ = self.frozen(ted_notices(FULL - 1) + [REPORT_NOTICE])
        self.assertEqual(self.by_id(notices, "449445-2026")["fields"], {
            "country": "IRL",
            "contract": "services",
            "procedure": "open",
            "category": "79",
            "buyer": "body-pl-cga",
            "activity": "health",
            "framework": "none",
            "eu-funds": "no-eu-funds",
            "value-eur": 75000,
            "days-to-deadline": 34,
        })

    def test_the_id_the_date_the_title_and_the_text_come_from_ted(self):
        notices, _ = self.frozen(ted_notices(FULL - 1) + [REPORT_NOTICE])
        notice = self.by_id(notices, "449445-2026")
        self.assertEqual(notice["published"], "2026-07-01")
        self.assertEqual(notice["title"], REPORT_TITLE)
        self.assertEqual(notice["text"], REPORT_TEXT)

    def test_a_list_gives_its_first_value(self):
        lots = ted_notice("500001-2026", day=datetime.date(2026, 7, 1), changes={
            "buyer-country": ["IRL", "NOR"],
            "main-classification-proc": ["45000000", "79415200"],
            "framework-agreement-lot": ["fa-wo-rc", "none"],
            "deadline-receipt-tender-date-lot": ["2026-08-04+01:00", "2026-09-30+01:00"],
        })
        notices, _ = self.frozen(ted_notices(FULL - 1) + [lots])
        fields = self.by_id(notices, "500001-2026")["fields"]
        self.assertEqual(fields["country"], "IRL")
        self.assertEqual(fields["category"], "45")
        self.assertEqual(fields["framework"], "fa-wo-rc")
        self.assertEqual(fields["days-to-deadline"], 34)

    def test_a_value_in_another_currency_is_given_in_euro(self):
        # At S4 the rate is the constant of the script; eval/policy/README.md names it from S5 on.
        nok = ted_notice("500001-2026", changes={"estimated-value-proc": "1000000",
                                                  "estimated-value-cur-proc": "NOK"})
        notices, _ = self.frozen(ted_notices(FULL - 1) + [nok])
        value = self.by_id(notices, "500001-2026")["fields"]["value-eur"]
        rates = policy.RATES
        # Design A4: one fixed rate for each of EUR, NOK, SEK and DKK.
        self.assertEqual(set(rates), {"EUR", "NOK", "SEK", "DKK"})
        self.assertEqual(rates["EUR"], 1)
        # A rate from NOK to euro is about 0.085; a rate from euro to NOK (about 11.7) is the wrong way round.
        self.assertTrue(0.05 < rates["NOK"] < 0.15, f"the rate of NOK is {rates['NOK']}")
        self.assertAlmostEqual(value, 1000000 * rates["NOK"], delta=1)

    def test_a_missing_value_is_null(self):
        bare = ted_notice("500001-2026", changes={"estimated-value-proc": None,
                                                   "estimated-value-cur-proc": None,
                                                   "deadline-receipt-tender-date-lot": None})
        notices, _ = self.frozen(ted_notices(FULL - 1) + [bare])
        fields = self.by_id(notices, "500001-2026")["fields"]
        self.assertIn("value-eur", fields)
        self.assertIn("days-to-deadline", fields)
        self.assertIsNone(fields["value-eur"])
        self.assertIsNone(fields["days-to-deadline"])


class CodePicksTheNoticesInAnOrderThatOnlyTheIdsFix(Script):
    def test_the_same_answers_give_the_same_pick(self):
        answers = ted_notices(FULL + 50)
        self.frozen(answers)
        first = self.notices.read_bytes()
        self.notices.unlink()
        self.frozen(answers)
        self.assertEqual(self.notices.read_bytes(), first)

    def test_the_pick_takes_the_notices_in_the_order_of_the_hash_of_the_id(self):
        answers = ted_notices(FULL + 50)
        # Precondition of the test data: the order of the answers is not the order of the pick.
        self.assertNotEqual(hash_order(ids(answers))[:FULL], ids(answers)[:FULL])
        notices, _ = self.frozen(answers)
        self.assertEqual(ids(notices), hash_order(ids(answers))[:FULL])

    def test_the_order_of_the_answers_does_not_change_the_pick(self):
        answers = ted_notices(FULL + 50)
        self.frozen(answers)
        first = self.notices.read_bytes()
        self.notices.unlink()
        self.frozen(list(reversed(answers)))
        self.assertEqual(self.notices.read_bytes(), first)

    def test_a_pick_with_no_skipped_notice_counts_none(self):
        _, out = self.frozen(ted_notices(FULL))
        self.assertEqual(self.skips(out), {"short": 0, "long": 0, "contact": 0, "currency": 0})

    def test_a_short_notice_is_skipped(self):
        valid = ted_notices(FULL)
        short = ted_notice("500001-2026", title_words=4, text_words=8)
        self.assert_examined(["500001-2026"], valid)
        notices, out = self.frozen(valid + [short])
        self.assertNotIn("500001-2026", ids(notices))
        self.assertEqual(self.skips(out)["short"], 1)

    def test_a_long_notice_is_skipped(self):
        valid = ted_notices(FULL)
        long = ted_notice("500001-2026", title_words=1, text_words=400)
        self.assert_examined(["500001-2026"], valid)
        notices, out = self.frozen(valid + [long])
        self.assertNotIn("500001-2026", ids(notices))
        self.assertEqual(self.skips(out)["long"], 1)

    def test_a_notice_of_30_or_of_400_words_is_taken(self):
        # The pick skips fewer than 30 words and more than 400, so both bounds are taken.
        least = ted_notice("500001-2026", title_words=3, text_words=27)
        most = ted_notice("500002-2026", title_words=1, text_words=399)
        notices, out = self.frozen(ted_notices(FULL - 2) + [least, most])
        self.assertIn("500001-2026", ids(notices))
        self.assertIn("500002-2026", ids(notices))
        self.assertEqual(self.skips(out)["short"], 0)
        self.assertEqual(self.skips(out)["long"], 0)

    def test_a_notice_with_an_email_address_is_skipped(self):
        valid = ted_notices(FULL)
        mail = ted_notice("500001-2026", changes={
            "description-proc": words(20) + " Send questions to tenders@example.org before the deadline."})
        self.assert_examined(["500001-2026"], valid)
        notices, out = self.frozen(valid + [mail])
        self.assertNotIn("500001-2026", ids(notices))
        self.assertEqual(self.skips(out)["contact"], 1)

    def test_a_notice_with_a_phone_number_is_skipped(self):
        valid = ted_notices(FULL)
        phone = ted_notice("500001-2026", changes={
            "description-proc": words(20) + " Call the buyer on +353 1 234 5678 with any question."})
        self.assert_examined(["500001-2026"], valid)
        notices, out = self.frozen(valid + [phone])
        self.assertNotIn("500001-2026", ids(notices))
        self.assertEqual(self.skips(out)["contact"], 1)

    def test_a_notice_in_a_currency_with_no_rate_is_skipped(self):
        valid = ted_notices(FULL)
        zloty = ted_notice("500001-2026", changes={"estimated-value-proc": "250000",
                                                    "estimated-value-cur-proc": "PLN"})
        self.assert_examined(["500001-2026"], valid)
        notices, out = self.frozen(valid + [zloty])
        # Precondition of the scenario: the script holds no rate for PLN.
        self.assertNotIn("PLN", policy.RATES)
        self.assertNotIn("500001-2026", ids(notices))
        self.assertEqual(self.skips(out)["currency"], 1)

    def test_freeze_prints_the_count_of_each_skip_rule(self):
        valid = ted_notices(FULL)
        skipped = [
            ted_notice("500001-2026", title_words=4, text_words=8),
            ted_notice("500002-2026", title_words=1, text_words=401),
            ted_notice("500003-2026", changes={"title-proc": "Questions to tenders@example.org please"}),
            ted_notice("500004-2026", changes={"description-proc": words(20) + " Phone +47 22 33 44 55 for the documents."}),
            ted_notice("500005-2026", changes={"estimated-value-proc": "250000", "estimated-value-cur-proc": "PLN"}),
        ]
        self.assert_examined(ids(skipped), valid)
        notices, out = self.frozen(valid + skipped)
        self.assertEqual(self.skips(out), {"short": 1, "long": 1, "contact": 2, "currency": 1})
        self.assertEqual([i for i in ids(skipped) if i in ids(notices)], [])
        self.assertEqual(len(notices), FULL)


class TheFreezeWritesTheFileOnceAndOnlyWhenThePickIsFull(Script):
    def test_a_frozen_file_is_never_written_again(self):
        self.notices.write_text("[]")
        result, ted = self.freeze(ted_notices(FULL))
        self.assertNotEqual(result.code, 0)
        self.assertIn("notices.json", result.err)
        self.assertEqual(ted.bodies, [])
        self.assertEqual(self.notices.read_text(), "[]")

    def test_a_pick_that_is_not_full_writes_no_file(self):
        result, _ = self.freeze(ted_notices(900))
        self.assertNotEqual(result.code, 0)
        self.assertRegex(result.err, r"\b900\b")
        self.assertRegex(result.err, r"\b1,?400\b")
        self.assertFalse(self.notices.exists())
        self.assertEqual(list(self.data.iterdir()), [])

    def test_the_freeze_asks_ted_for_the_calls_for_tenders_in_english_of_the_window(self):
        _, ted = self.freeze(ted_notices(FULL))
        self.assertTrue(ted.bodies, "the freeze asked TED nothing")
        for body in ted.bodies:
            query = body["query"]
            self.assertRegex(query, r"2026-?07-?01")
            self.assertRegex(query, r"2026-?11-?30")
            self.assertIn("cn-standard", query)
            self.assertIn("ENG", query)

    def test_the_freeze_calls_no_loom(self):
        self.frozen(ted_notices(FULL))
        self.assertEqual(self.loom_calls, [])


def notice(number, day=FIRST_DAY):
    """One notice as the notices file holds it."""
    return {
        "id": f"{number}-2026",
        "published": day.isoformat(),
        "title": words(5),
        "text": words(35),
        "fields": {
            "country": "IRL", "contract": "services", "procedure": "open", "category": "79",
            "buyer": "body-pl-cga", "activity": "health", "framework": "none",
            "eu-funds": "no-eu-funds", "value-eur": 75000, "days-to-deadline": 34,
        },
    }


def notices_file(count=FULL):
    """count notices that a notices file can hold, with different ids."""
    return [notice(600000 + n, WINDOW_DAYS[n % len(WINDOW_DAYS)]) for n in range(count)]


# A policy of one default clause in the form of spec policy-files, so that the check finds a
# policy it can read, whatever it reads first. The S4 tests need only the refusal of the notices.
ONE_CLAUSE = {"name": "small", "clauses": [{"bin": "alder", "when": []}]}


class TheScriptRefusesANoticesFileThatItCannotUse(Script):
    def check(self, notices):
        """Write notices as the notices file and run check small, which must fail. Return its errors
        with the path of the temp folder taken out, so that a check of a number leaves it out."""
        (self.data / "small.json").write_text(json.dumps(ONE_CLAUSE))
        self.notices.write_text(json.dumps(notices))
        result = self.command("check", "small")
        self.assertNotEqual(result.code, 0, f"check took the file:\n{result.out}")
        return result.err.replace(str(self.data), "")

    def test_a_file_with_a_notice_that_lacks_a_field_is_refused(self):
        notices = notices_file()
        del notices[700]["fields"]["procedure"]
        err = self.check(notices)
        self.assertIn("600700-2026", err)
        self.assertIn("procedure", err)

    def test_a_file_with_too_few_notices_is_refused(self):
        err = self.check(notices_file(FULL - 1))
        self.assertRegex(err, r"\b1,?399\b")
        self.assertRegex(err, r"\b1,?400\b")

    def test_a_file_with_too_many_notices_is_refused(self):
        err = self.check(notices_file(FULL + 1))
        self.assertRegex(err, r"\b1,?401\b")
        self.assertRegex(err, r"\b1,?400\b")

    def test_a_file_with_an_id_twice_is_refused(self):
        notices = notices_file()
        notices[900]["id"] = notices[100]["id"]
        err = self.check(notices)
        self.assertIn("600100-2026", err)

    def test_a_notice_that_lacks_a_key_is_refused(self):
        notices = notices_file()
        del notices[700]["text"]
        err = self.check(notices)
        self.assertIn("600700-2026", err)
        self.assertIn("text", err)

    def test_a_notice_with_a_field_outside_the_ten_is_refused(self):
        notices = notices_file()
        notices[700]["fields"]["colour"] = "red"
        err = self.check(notices)
        self.assertIn("600700-2026", err)
        self.assertIn("colour", err)


# The committed data folder of the policy test, beside this file.
COMMITTED = pathlib.Path(__file__).resolve().parent / "policy"
# The first and the last day of the window, both included (spec policy-notices).
WINDOW_FIRST = datetime.date(2026, 7, 1)
WINDOW_LAST = datetime.date(2026, 11, 30)
# The currencies of an estimated value that have a fixed rate (design A4).
CURRENCIES = {"EUR", "NOK", "SEK", "DKK"}
# A rate row of the README: a table row whose first cell is the code of a currency and whose
# second cell is the euros that one unit buys, such as "| NOK | 0.0855 |". The code may stand
# in backticks.
RATE_ROW = re.compile(r"^\s*\|\s*`?([A-Z]{3})`?\s*\|\s*([0-9]+(?:\.[0-9]+)?)\s*\|")


def committed(test, name, task):
    """The path of the committed file name of the data folder; fail the test when it does not exist."""
    path = COMMITTED / name
    if not path.is_file():
        test.fail(f"{path} does not exist: task {task} has not committed it")
    return path


class TheFileHolds1400NoticesThatTheModelHasNotSeen(unittest.TestCase):
    def read(self):
        """The notices of the committed file, read by the reader of the script, which checks their form."""
        path = committed(self, "notices.json", "5.2")
        try:
            return policy.read_notices(path)
        except ValueError as e:
            self.fail(f"the script refuses the committed notices file: {e}")

    def test_the_committed_file_holds_1400_notices_with_different_ids(self):
        notices = self.read()
        self.assertEqual(len(notices), 1400)
        self.assertEqual(len({n["id"] for n in notices}), 1400)

    def test_each_notice_of_the_committed_file_is_published_in_the_window(self):
        notices = self.read()
        outside = [(n["id"], n["published"]) for n in notices
                   if not WINDOW_FIRST <= datetime.date.fromisoformat(n["published"]) <= WINDOW_LAST]
        self.assertEqual(outside, [], "notices published outside 2026-07-01 to 2026-11-30")


class TheRepoNamesTheSourceAndTheReuseNoticeOfTheNotices(unittest.TestCase):
    def text(self):
        """The text of the committed README, with each run of white space made one space,
        so that a phrase that a line break parts still counts."""
        path = committed(self, "README.md", "5.3")
        return " ".join(path.read_text(encoding="utf-8").split())

    def rates(self):
        """The rate of each currency that the README names, in the form of RATE_ROW. A currency
        that the README names twice fails the test."""
        path = committed(self, "README.md", "5.3")
        rows = [RATE_ROW.match(line) for line in path.read_text(encoding="utf-8").splitlines()]
        rows = [(m.group(1), float(m.group(2))) for m in rows if m]
        codes = [code for code, _ in rows]
        self.assertEqual(sorted(c for c in set(codes) if codes.count(c) > 1), [],
                         "the README names a rate of these currencies twice")
        return dict(rows)

    def test_the_readme_names_ted(self):
        self.assertRegex(self.text(), r"\bTED\b")

    def test_the_readme_holds_the_reuse_sentence(self):
        self.assertIn("can be freely reused", self.text())

    def test_the_readme_names_a_rate_for_each_currency(self):
        # The pick takes only a notice whose estimated value is missing or in a currency
        # with a fixed rate, so these are the currencies of the notices in the file.
        rates = self.rates()
        self.assertEqual(sorted(CURRENCIES - set(rates)), [], f"no rate row for these currencies in {rates}")
        self.assertEqual(rates["EUR"], 1)

    def test_each_rate_of_the_readme_is_the_rate_of_the_script(self):
        # The value-eur of a notice is its value times the rate that the README names
        # (spec policy-notices, "A value in another currency is given in euro").
        self.assertEqual(self.rates(), {code: float(rate) for code, rate in policy.RATES.items()})

    def test_the_readme_names_the_link_of_the_legal_notice(self):
        # The legal notice of TED that holds the reuse sentence (evidence/01-record-source/report.md, part 5).
        self.assertIn("https://ted.europa.eu/en/legal-notice", self.text())

    def test_the_readme_names_the_window(self):
        text = self.text()
        self.assertIn("2026-07-01", text)
        self.assertIn("2026-11-30", text)

    def test_the_readme_names_the_date_of_the_download(self):
        # The download came after the last day of the window, so its date is a date of the
        # file that is later than 2026-11-30.
        dates = re.findall(r"\b\d{4}-\d{2}-\d{2}\b", self.text())
        self.assertTrue([d for d in dates if d > "2026-11-30"], f"no date of the download in {dates}")

    def test_the_readme_names_the_rule_of_the_pick(self):
        self.assertIn("SHA-256", self.text())


if __name__ == "__main__":
    unittest.main()
