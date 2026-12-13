"""Tests of policy.py: python3 -m unittest test_policy, from eval/.

No test touches the web or starts loom. A stand-in takes the place of the request to
TED (policy.search) and serves canned notices page by page; the tests of the retries keep the
real request and replace urllib.request.urlopen and time.sleep below it (class Web). Another stand-in takes the
place of the call of loom (policy.loom) and fails when it is called; the tests of the
commands round, correct, distill, final and probes use a stand-in that answers each call as loom does (class
Loom), loom feedback import, the recall workflow and loom answer included. The tests of the
command report write canned pass files and keep the stand-in that fails. Each test of a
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
import urllib.error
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

    def test_a_notice_with_no_text_is_skipped(self):
        # The title has 5 words. With no description the notice is skipped by the rule empty,
        # not counted as a short notice.
        valid = ted_notices(FULL)
        bare = ted_notice("500001-2026", changes={"description-proc": None})
        self.assert_examined(["500001-2026"], valid)
        notices, out = self.frozen(valid + [bare])
        self.assertNotIn("500001-2026", ids(notices))
        # Assumed form, as for the other rules: a line that starts with "skipped <count> empty".
        empty = [int(m.group(1)) for m in re.finditer(r"(?m)^\s*skipped (\d+) empty\b", out)]
        self.assertEqual(empty, [1], f"no count 1 of the rule empty in:\n{out}")
        self.assertEqual(self.skips(out)["short"], 0)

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


# The request to TED as the script has it, before any test replaces it.
REAL_SEARCH = policy.search


class Web:
    """A stand-in for urllib.request.urlopen and time.sleep, below the real request to TED (REAL_SEARCH).

    fails holds the first answers that fail, in their order: an HTTP code such as 503, or the word
    "network" for a request that gets no answer. After them it answers each request as Ted does.
    events keeps ("request", body) and ("sleep", seconds) in their order. Nothing waits and
    nothing goes to the network.
    """

    def __init__(self, notices, fails=()):
        self.ted = Ted(notices)
        self.fails = list(fails)
        self.events = []

    def urlopen(self, request, timeout=None):
        body = json.loads(request.data)
        self.events.append(("request", body))
        if self.fails:
            fail = self.fails.pop(0)
            if fail == "network":
                raise urllib.error.URLError("connection reset by peer")
            raise urllib.error.HTTPError(request.full_url, fail, "Service Unavailable", {}, io.BytesIO(b"busy"))
        return io.BytesIO(json.dumps(self.ted(body)).encode())

    def sleep(self, seconds):
        self.events.append(("sleep", seconds))

    def requests(self):
        return [body for kind, body in self.events if kind == "request"]


class TheFreezeTriesAFailedRequestToTedAgain(Script):
    def freeze_on(self, web):
        """Run freeze with the real request to TED on top of the stand-in web."""
        with mock.patch.object(policy.urllib.request, "urlopen", web.urlopen), \
                mock.patch.object(policy.time, "sleep", web.sleep):
            return self.command("freeze", ted=REAL_SEARCH)

    def test_a_busy_answer_is_tried_again(self):
        answers = ted_notices(FULL)
        web = Web(answers, fails=[503])
        result = self.freeze_on(web)
        self.assertEqual(result.code, 0, result.err)
        requests = web.requests()
        self.assertGreaterEqual(len(requests), 2)
        self.assertEqual(requests[1], requests[0], "the request after the 503 is not the same request")
        notices = json.loads(self.notices.read_text(encoding="utf-8"))
        # The page of the second answer holds the first 250 notices of TED, and the pick takes them all.
        self.assertLessEqual(set(ids(answers[:250])), set(ids(notices)))
        self.assertEqual(len(notices), FULL)

    def test_a_429_and_a_network_error_are_tried_again(self):
        for fail in (429, "network"):
            with self.subTest(fail=fail):
                self.notices.unlink(missing_ok=True)
                web = Web(ted_notices(FULL), fails=[fail])
                result = self.freeze_on(web)
                self.assertEqual(result.code, 0, result.err)
                self.assertEqual(web.requests()[1], web.requests()[0])
                self.assertTrue(self.notices.exists())

    def test_each_request_waits_first(self):
        web = Web(ted_notices(FULL), fails=[503])
        self.freeze_on(web)
        waited = 0
        for kind, value in web.events:
            if kind == "sleep":
                waited += value
            else:
                self.assertGreaterEqual(waited, 0.2, "a request went to TED with no wait of 0.2 s before it")
                waited = 0

    def test_a_fourth_failed_try_ends_the_freeze_and_writes_no_file(self):
        web = Web(ted_notices(FULL), fails=[503, 503, 503, 503])
        result = self.freeze_on(web)
        self.assertNotEqual(result.code, 0)
        self.assertRegex(result.err, r"\b503\b")
        self.assertEqual(len(web.requests()), 4)
        self.assertFalse(self.notices.exists())
        self.assertEqual(list(self.data.iterdir()), [])


class TheFreezeRefusesAnswersOfTedThatItCannotTrust(Script):
    def test_pages_with_fewer_ids_than_the_count_are_refused(self):
        # 990 notices, and 10 of them a second time: TED names 1,000 notices.
        answers = ted_notices(990)
        answers += [dict(a) for a in answers[:10]]
        self.assertEqual(len(answers), 1000)
        result, _ = self.freeze(answers)
        self.assertNotEqual(result.code, 0)
        self.assertRegex(result.err, r"\b990\b")
        self.assertRegex(result.err, r"\b1,?000\b")
        self.assertFalse(self.notices.exists())
        self.assertEqual(list(self.data.iterdir()), [])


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


# The four bins (spec policy-files).
BINS = ("alder", "birch", "cedar", "maple")


def is_(field, *values):
    """The condition: the value of field is one of values."""
    return {"field": field, "is": list(values)}


def over(field, number):
    return {"field": field, "over": number}


def under(field, number):
    return {"field": field, "under": number}


def missing(field):
    return {"field": field, "missing": True}


def clause(bin, *when):
    """A clause of a policy file. A clause with no condition is the default clause."""
    return {"bin": bin, "when": list(when)}


def fields(contract="services", country="NOR", value=75000, procedure="open"):
    """The fields of a notice that the canned policies test; the other fields keep the values of notice()."""
    return {"contract": contract, "country": country, "value-eur": value, "procedure": procedure}


def notices_of(*groups):
    """The 1,400 notices of a canned notices file, group by group. A group is (count, fields):
    count notices whose fields hold those fields."""
    notices = []
    for count, changes in groups:
        for _ in range(count):
            n = notice(600000 + len(notices), WINDOW_DAYS[len(notices) % len(WINDOW_DAYS)])
            n["fields"].update(changes)
            notices.append(n)
    if len(notices) != FULL:
        raise AssertionError(f"the canned groups hold {len(notices)} notices, not {FULL}")
    return notices


# A canned large policy of 10 clauses, and notices on which it passes the check:
# clause counts 140, 140, 140, 140, 140, 140, 140, 70, 70, 280; bins birch 350, cedar 350,
# maple 280, alder 420.
LARGE = [
    clause("birch", is_("contract", "works"), over("value-eur", 5000000)),
    clause("cedar", is_("country", "IRL")),
    clause("maple", is_("country", "NOR")),
    clause("birch", is_("country", "SWE")),
    clause("cedar", is_("country", "DNK")),
    clause("maple", is_("country", "FIN")),
    clause("alder", is_("country", "DEU")),
    clause("birch", missing("value-eur")),
    clause("cedar", is_("procedure", "restricted")),
    clause("alder"),
]
LARGE_NOTICES = (
    (140, fields("works", "FRA", 8000000)),
    (140, fields(country="IRL")),
    (140, fields(country="NOR")),
    (140, fields(country="SWE")),
    (140, fields(country="DNK")),
    (140, fields(country="FIN")),
    (140, fields(country="DEU")),
    (70, fields(country="ITA", value=None)),
    (70, fields(country="ESP", procedure="restricted")),
    (280, fields(country="FRA")),
)
# A small policy of 4 clauses that passes the check on LARGE_NOTICES:
# clause counts 280, 280, 420, 420; bins cedar 280, maple 280, birch 420, alder 420.
SMALL_ON_LARGE = [
    clause("cedar", is_("country", "IRL", "NOR")),
    clause("maple", is_("country", "SWE", "DNK")),
    clause("birch", is_("country", "FIN", "DEU", "ITA", "ESP")),
    clause("alder"),
]

# A small policy of 4 clauses and notices on which it passes the check. 70 notices are for
# works from Ireland, so clauses 1 and 2 both fit them: clause counts 420, 350, 350, 280;
# bins birch 420, cedar 350, maple 350, alder 280.
SMALL = [
    clause("birch", is_("contract", "works")),
    clause("cedar", is_("country", "IRL")),
    clause("maple", missing("value-eur")),
    clause("alder"),
]
SMALL_NOTICES = (
    (350, fields("works", "NOR", 2000000)),
    (70, fields("works", "IRL", 75000)),
    (350, fields("services", "IRL", 75000)),
    (350, fields("services", "NOR", None)),
    (280, fields("services", "NOR", 75000)),
)

# A count in the output of check, with or without the commas of thousands.
NUMBER = r"(\d{1,3}(?:,\d{3})+|\d+)"
CLAUSE_LINE = re.compile(r"^\s*clause\s+(\d+)\b\D*?" + NUMBER + r"(.*)$", re.IGNORECASE)
BIN_LINE = re.compile(r"^\s*(?:bin\s+)?(alder|birch|cedar|maple)\b\D*?" + NUMBER)
LIMIT_LINE = re.compile(r"\blimit\b\D*?" + NUMBER, re.IGNORECASE)


def number(text):
    return int(text.replace(",", ""))


class Checked(Script):
    """check with a canned policy, a canned large policy and canned notices in the temp folder.

    Assumed form of the output of check (the spec fixes the content of the lines, not their form):
    - a clause line starts with "clause <n>", n counted from 1 in the order of the file; the first
      number after the label is the count of the notices that the clause decides, and the text of
      the clause comes after that count, on the same line;
    - a bin line starts with the name of the bin, or with "bin <name>"; the first number after
      the name is the count of the notices that the bin gets;
    - one line holds the word "limit", and the first number after it is the size limit;
    - check prints the clause and the bin lines also when it then exits with an error on the
      4% or the 15% to 35% limits, since a person changes a policy by its counts (design, Risks).
    An error goes to stderr or to the message of the exit.
    """

    def check(self, policy, notices, name="small", large=LARGE):
        """Write policy as DATA/<name>.json, large as DATA/large.json (unless name is large) and
        notices as the notices file, and run check <name>. The errors have the temp folder taken out."""
        self.notices.write_text(json.dumps(notices_of(*notices)))
        if name != "large":
            (self.data / "large.json").write_text(json.dumps({"name": "large", "clauses": large}))
        (self.data / f"{name}.json").write_text(json.dumps({"name": name, "clauses": policy}))
        result = self.command("check", name)
        return result._replace(err=result.err.replace(str(self.data.parent), ""))

    def passed(self, policy, notices, name="small", large=LARGE):
        result = self.check(policy, notices, name, large)
        self.assertEqual(result.code, 0, f"check failed:\n{result.err}\n{result.out}")
        return result.out

    def clause_lines(self, out):
        """The (count, text) of each clause line of out, in the order of out."""
        found = []
        for line in out.splitlines():
            match = CLAUSE_LINE.match(line)
            if match:
                found.append((int(match.group(1)), number(match.group(2)), match.group(3).strip()))
        self.assertEqual([n for n, _, _ in found], list(range(1, len(found) + 1)),
                         f"the clause lines are not numbered 1, 2, ... in:\n{out}")
        return [(count, text) for _, count, text in found]

    def clause_counts(self, out):
        return [count for count, _ in self.clause_lines(out)]

    def count_of(self, out, n):
        """The count of the notices that clause n decides in out."""
        counts = self.clause_counts(out)
        self.assertGreaterEqual(len(counts), n, f"no line of clause {n} in:\n{out}")
        return counts[n - 1]

    def text_of(self, out, n):
        """The text of clause n in out."""
        lines = self.clause_lines(out)
        self.assertGreaterEqual(len(lines), n, f"no line of clause {n} in:\n{out}")
        return lines[n - 1][1]

    def bin_counts(self, out):
        found = {}
        for line in out.splitlines():
            match = BIN_LINE.match(line)
            if match:
                self.assertNotIn(match.group(1), found, f"two lines of the bin {match.group(1)} in:\n{out}")
                found[match.group(1)] = number(match.group(2))
        return found

    def limit(self, out):
        found = [number(m.group(1)) for m in map(LIMIT_LINE.search, out.splitlines()) if m]
        self.assertEqual(len(found), 1, f"not one line with the size limit in:\n{out}")
        return found[0]

    def assert_refused(self, result, n):
        """check refused the policy with an error that names clause n, and applied it to no notice."""
        self.assertNotEqual(result.code, 0, f"check took the policy:\n{result.out}")
        self.assertRegex(result.err, rf"(?i)\bclause\s*#?{n}\b")
        self.assertEqual(self.clause_lines(result.out), [], "check printed the counts of a policy that it refuses")


class APolicyIsAListOfClausesInAFixedOrder(Checked):
    def test_a_policy_with_two_clauses_is_read(self):
        # Two clauses name only two bins, so check exits with an error on the 15% to 35%
        # limits. It still reads and applies the policy: clause 2, the default clause, decides
        # every notice that clause 1 does not fit.
        result = self.check([clause("birch", is_("contract", "works")), clause("alder")],
                            [(700, fields("works")), (700, fields("services"))])
        self.assertEqual(self.clause_counts(result.out), [700, 700], f"{result.out}\n{result.err}")
        self.assertIn("alder", self.text_of(result.out, 2))


class TheFirstClauseThatFitsDecidesTheBin(Checked):
    def test_the_first_of_two_fitting_clauses_wins(self):
        # 70 notices are for works from Ireland: clause 1 (works to birch) and clause 2
        # (IRL to cedar) both fit them, and clause 1 decides them.
        out = self.passed(SMALL, SMALL_NOTICES)
        self.assertEqual(self.clause_counts(out)[:2], [420, 350])
        self.assertEqual(self.bin_counts(out)["birch"], 420)
        self.assertEqual(self.bin_counts(out)["cedar"], 350)

    def test_a_notice_that_no_clause_fits_gets_the_default_bin(self):
        # 280 notices are services from Norway with a value: no clause before the default fits.
        out = self.passed(SMALL, SMALL_NOTICES)
        self.assertEqual(self.count_of(out, 4), 280)
        self.assertEqual(self.bin_counts(out)["alder"], 280)

    def test_a_clause_needs_all_of_its_conditions(self):
        # 420 notices for works have the value 2000000: clause 1 does not fit them, clause 2 does.
        policy = [
            clause("birch", is_("contract", "works"), over("value-eur", 5000000)),
            clause("cedar", is_("contract", "works")),
            clause("maple", missing("value-eur")),
            clause("alder"),
        ]
        out = self.passed(policy, [(350, fields("works", value=8000000)), (420, fields("works", value=2000000)),
                                   (350, fields(value=None)), (280, fields(value=75000))])
        self.assertEqual(self.clause_counts(out), [350, 420, 350, 280])
        self.assertEqual(self.bin_counts(out), {"birch": 350, "cedar": 420, "maple": 350, "alder": 280})

    def test_a_null_value_fits_only_the_test_missing(self):
        # 420 notices have no value: under 100000 and over 5000000 do not hold for them,
        # missing holds.
        policy = [
            clause("birch", under("value-eur", 100000)),
            clause("maple", over("value-eur", 5000000)),
            clause("cedar", missing("value-eur")),
            clause("alder"),
        ]
        out = self.passed(policy, [(350, fields(value=75000)), (350, fields(value=8000000)),
                                   (420, fields(value=None)), (280, fields(value=2000000))])
        self.assertEqual(self.clause_counts(out), [350, 350, 420, 280])
        self.assertEqual(self.bin_counts(out), {"birch": 350, "maple": 350, "cedar": 420, "alder": 280})


class CodeWritesTheTextOfAClause(Checked):
    def test_the_text_names_the_conditions_and_the_bin(self):
        policy = [
            clause("birch", is_("contract", "works"), over("value-eur", 5000000)),
            clause("cedar", is_("contract", "works")),
            clause("maple", missing("value-eur")),
            clause("alder"),
        ]
        out = self.passed(policy, [(350, fields("works", value=8000000)), (420, fields("works", value=2000000)),
                                   (350, fields(value=None)), (280, fields(value=75000))])
        text = self.text_of(out, 1)
        for word in ("contract", "works", "value-eur", "birch"):
            self.assertRegex(text, rf"(?<![\w-]){re.escape(word)}(?![\w-])", f"the text of clause 1 does not name {word}")
        self.assertRegex(text, r"(?<![\d,])5,?000,?000(?![\d,])", "the text of clause 1 does not name 5000000")

    def test_the_text_names_the_test_of_a_condition(self):
        # Two policies differ only in the test of clause 3, over or under 5000000. Clauses 1
        # and 2 decide the same notices in both, and clause 3 decides 350 in both, so its two
        # lines differ only by the text.
        groups = [(350, fields(value=8000000)), (350, fields(value=75000)),
                  (350, fields("works", value=2000000)), (350, fields(country="IRL", value=75000))]

        def policy(test):
            return [clause("cedar", is_("contract", "works")), clause("maple", is_("country", "IRL")),
                    clause("birch", test("value-eur", 5000000)), clause("alder")]

        over_out = self.passed(policy(over), groups, name="first")
        under_out = self.passed(policy(under), groups, name="second")
        self.assertEqual(self.clause_counts(over_out), [350, 350, 350, 350])
        self.assertEqual(self.clause_counts(under_out), [350, 350, 350, 350])
        self.assertNotEqual(self.text_of(over_out, 3), self.text_of(under_out, 3))

    def test_the_text_of_the_default_clause_names_its_bin(self):
        out = self.passed(SMALL, SMALL_NOTICES)
        text = self.text_of(out, 4)
        self.assertRegex(text, r"(?<![\w-])alder(?![\w-])")
        # It says that it holds for a notice that no other clause fits, and it names no field.
        self.assertRegex(text, r"(?i)\bother")
        for field in sorted(TEN):
            self.assertNotRegex(text, rf"(?<![\w-]){re.escape(field)}(?![\w-])")

    def test_the_same_clause_always_gives_the_same_text(self):
        # The clause "contract is works to birch" is clause 1 of the first policy and clause 2
        # of the second. It decides the same 350 notices in both.
        works = clause("birch", is_("contract", "works"))
        ireland = clause("cedar", is_("country", "IRL"))
        rest = [clause("maple", missing("value-eur")), clause("alder")]
        groups = [(350, fields("works", value=2000000)), (350, fields(country="IRL")),
                  (350, fields(value=None)), (350, fields(value=75000))]
        first = self.passed([works, ireland, *rest], groups, name="first")
        second = self.passed([ireland, works, *rest], groups, name="second")
        self.assertEqual(self.count_of(first, 1), 350)
        self.assertEqual(self.count_of(second, 2), 350)
        self.assertEqual(self.text_of(first, 1), self.text_of(second, 2))
        self.assertEqual(self.text_of(first, 4), self.text_of(second, 4))


class TheScriptRefusesAPolicyThatItCannotUse(Checked):
    def test_a_clause_with_an_unknown_field_is_refused(self):
        result = self.check([clause("birch", is_("contract", "works")), clause("cedar", is_("colour", "red")),
                             clause("maple", missing("value-eur")), clause("alder")], SMALL_NOTICES)
        self.assert_refused(result, 2)
        self.assertIn("colour", result.err)

    def test_a_policy_with_no_default_clause_is_refused(self):
        result = self.check([clause("birch", is_("contract", "works")), clause("cedar", is_("country", "IRL")),
                             clause("maple", missing("value-eur")), clause("alder", is_("country", "NOR"))],
                            SMALL_NOTICES)
        self.assert_refused(result, 4)
        self.assertRegex(result.err, r"(?i)\blast clause\b")
        self.assertRegex(result.err, r"(?i)\bno conditions?\b")

    def test_a_clause_with_a_bin_outside_the_four_is_refused(self):
        result = self.check([clause("birch", is_("contract", "works")), clause("cedar", is_("country", "IRL")),
                             clause("oak", missing("value-eur")), clause("alder")], SMALL_NOTICES)
        self.assert_refused(result, 3)
        self.assertIn("oak", result.err)

    def test_a_condition_with_no_test_is_refused(self):
        result = self.check([clause("birch", is_("contract", "works")), clause("cedar", {"field": "country"}),
                             clause("maple", missing("value-eur")), clause("alder")], SMALL_NOTICES)
        self.assert_refused(result, 2)

    def test_a_condition_with_two_tests_is_refused(self):
        result = self.check([clause("birch", is_("contract", "works")), clause("cedar", is_("country", "IRL")),
                             clause("maple", {"field": "value-eur", "over": 1000, "under": 5000}),
                             clause("alder")], SMALL_NOTICES)
        self.assert_refused(result, 3)

    def test_an_earlier_clause_with_no_condition_is_refused(self):
        result = self.check([clause("birch", is_("contract", "works")), clause("cedar"),
                             clause("maple", missing("value-eur")), clause("alder")], SMALL_NOTICES)
        self.assert_refused(result, 2)


class TheScriptRefusesAPolicyFileOfAnotherForm(Checked):
    def test_a_policy_whose_name_is_not_the_name_of_its_file_is_refused(self):
        # The clauses are SMALL, which passes the check on SMALL_NOTICES: only the name is wrong.
        self.notices.write_text(json.dumps(notices_of(*SMALL_NOTICES)))
        (self.data / "large.json").write_text(json.dumps({"name": "large", "clauses": LARGE}))
        path = self.data / "small.json"
        path.write_text(json.dumps({"name": "large", "clauses": SMALL}))
        result = self.command("check", "small")
        self.assertNotEqual(result.code, 0, f"check took the policy small.json with the name large:\n{result.out}")
        # The path of the file names small already; the error names small apart from it.
        err = result.err.replace(str(path), "")
        self.assertRegex(err, r"\blarge\b")
        self.assertRegex(err, r"\bsmall\b")
        self.assertEqual(self.clause_lines(result.out), [], "check printed the counts of a policy that it refuses")


class EveryCommandRefusesAPolicyNameThatIsNoPlainName(Checked):
    """A policy file that the check passes lies one folder above the data folder, where ../small
    points, so a command that took the name would read it and pass."""

    def setUp(self):
        super().setUp()
        self.notices.write_text(json.dumps(notices_of(*SMALL_NOTICES)))
        (self.data / "large.json").write_text(json.dumps({"name": "large", "clauses": LARGE}))
        (self.data.parent / "small.json").write_text(json.dumps({"name": "small", "clauses": SMALL}))

        def build(home):
            raise AssertionError(f"the script built loom into {home}")

        for name, value in (("STORES", self.data.parent / ".loom" / "policy"), ("build", build)):
            patch = mock.patch.object(policy, name, value)
            patch.start()
            self.addCleanup(patch.stop)

    def test_a_policy_name_with_a_slash_is_refused(self):
        result = self.command("check", "../small")
        self.assertNotEqual(result.code, 0, f"check took the policy ../small:\n{result.out}")
        self.assertIn("../small", result.err)
        self.assertEqual(self.clause_lines(result.out), [], "check read the policy file ../small.json")

    def test_each_command_refuses_a_policy_name_with_a_slash(self):
        for argv in (("round", "../small", "1"), ("correct", "../small", "1"), ("distill", "../small", "1"),
                     ("final", "../small", "base"), ("probes", "../small", "base"), ("report", "../small")):
            with self.subTest(command=argv[0]):
                result = self.command(*argv)
                self.assertNotEqual(result.code, 0, f"{argv[0]} took the policy ../small:\n{result.out}")
                self.assertIn("../small", result.err)
        self.assertEqual(self.loom_calls, [])


class TheCheckShowsWhatAPolicyDoesWithTheNotices(Checked):
    def test_a_balanced_policy_passes(self):
        out = self.passed(SMALL, SMALL_NOTICES)
        lines = self.clause_lines(out)
        self.assertEqual([count for count, _ in lines], [420, 350, 350, 280])
        for (_, text), bin in zip(lines, ("birch", "cedar", "maple", "alder")):
            self.assertIn(bin, text)
        self.assertEqual(self.bin_counts(out), {"birch": 420, "cedar": 350, "maple": 350, "alder": 280})
        limit = self.limit(out)
        self.assertGreater(limit, 0)
        self.assertEqual(limit % 50, 0, f"the size limit {limit} is no multiple of 50")
        self.assertEqual(self.loom_calls, [])

    def test_a_policy_at_the_bounds_passes(self):
        # 56 notices are 4% of 1,400, 210 are 15% and 490 are 35%: each bound is taken.
        policy = [
            clause("birch", is_("contract", "works")),
            clause("cedar", is_("country", "DNK")),
            clause("cedar", is_("country", "IRL")),
            clause("maple", missing("value-eur")),
            clause("alder"),
        ]
        out = self.passed(policy, [(490, fields("works", value=2000000)), (56, fields(country="DNK")),
                                   (154, fields(country="IRL")), (350, fields(value=None)), (350, fields())])
        self.assertEqual(self.clause_counts(out), [490, 56, 154, 350, 350])
        self.assertEqual(self.bin_counts(out), {"birch": 490, "cedar": 210, "maple": 350, "alder": 350})

    def test_a_clause_that_decides_too_few_notices_fails_the_check(self):
        # Clause 3 decides the 20 notices from Denmark. Each bin gets 350 notices.
        policy = [
            clause("birch", is_("contract", "works")),
            clause("cedar", is_("country", "IRL")),
            clause("maple", is_("country", "DNK")),
            clause("maple", missing("value-eur")),
            clause("alder"),
        ]
        result = self.check(policy, [(350, fields("works", value=2000000)), (350, fields(country="IRL")),
                                     (20, fields(country="DNK")), (330, fields(value=None)), (350, fields())])
        self.assertNotEqual(result.code, 0, f"check took the policy:\n{result.out}")
        self.assertRegex(result.err, r"(?i)\bclause\s*#?3\b")
        self.assertRegex(result.err, r"(?<![\d,.])20(?![\d,]|\.\d)")

    def test_a_bin_that_gets_too_many_notices_fails_the_check(self):
        # alder gets 600 of the 1,400 notices. Each clause decides at least 250.
        result = self.check(SMALL, [(300, fields("works", value=2000000)), (250, fields(country="IRL")),
                                    (250, fields(value=None)), (600, fields())])
        self.assertNotEqual(result.code, 0, f"check took the policy:\n{result.out}")
        self.assertIn("alder", result.err)
        self.assertRegex(result.err, r"(?<![\d,.])600(?![\d,]|\.\d)")

    def test_a_bin_that_gets_too_few_notices_fails_the_check(self):
        # maple gets 150 of the 1,400 notices, under 15%. Each clause decides at least 150.
        result = self.check(SMALL, [(400, fields("works", value=2000000)), (400, fields(country="IRL")),
                                    (150, fields(value=None)), (450, fields())])
        self.assertNotEqual(result.code, 0, f"check took the policy:\n{result.out}")
        self.assertIn("maple", result.err)
        self.assertRegex(result.err, r"(?<![\d,.])150(?![\d,]|\.\d)")


class TheSizeLimitOfTheLessonsComesFromTheLargePolicy(Checked):
    def test_the_limit_is_rounded_up_to_the_next_50(self):
        # 187 words in two texts, 101 and 86, parted by spaces, tabs and line breaks. A word
        # is a run of characters with no white space, so "value-eur" and "5,000,000" are one
        # word each. 2 x 187 = 374, rounded up to 400. (Rounding each text on its own would give 450.)
        first = " ".join(["value-eur"] * 50 + ["5,000,000"] * 51)
        second = "\t".join(["works,"] * 40) + "\n  " + " \n".join(["birch."] * 46)
        self.assertEqual(len(first.split()) + len(second.split()), 187)
        self.assertEqual(policy.size_limit([first, second]), 400)

    def test_the_small_policy_has_the_limit_of_the_large_one(self):
        small = self.passed(SMALL_ON_LARGE, LARGE_NOTICES, name="small")
        large = self.passed(LARGE, LARGE_NOTICES, name="large")
        self.assertEqual(self.limit(small), self.limit(large))

    def test_the_limit_of_the_small_policy_follows_the_large_policy(self):
        # A large policy of 10 clauses has more words in its texts than one of 2 clauses, so
        # check small prints a larger limit with it, though the small policy is the same.
        with_ten = self.limit(self.passed(SMALL_ON_LARGE, LARGE_NOTICES, large=LARGE))
        with_two = self.limit(self.passed(SMALL_ON_LARGE, LARGE_NOTICES,
                                          large=[clause("cedar", is_("country", "IRL")), clause("alder")]))
        self.assertGreater(with_ten, with_two)


# The clauses of the two committed policies (spec policy-files, "The repo holds a small and a
# large policy").
SMALL_CLAUSES = 4
LARGE_CLAUSES = 10
# At least 4% of the 1,400 notices fit two or more clauses before the default clause whose
# bins differ (design A10).
OVERLAP_LEAST = 56


class TheRepoHoldsASmallAndALargePolicy(Checked):
    """check on the committed eval/policy/ folder: small.json, large.json and notices.json.

    Unlike the other tests of check, these use the real data folder and change nothing in it.
    The stand-ins for TED and for loom stay, so check can reach neither.
    """

    def setUp(self):
        self.loom_calls = []

        def loom(*args, **kwargs):
            self.loom_calls.append(args)
            raise AssertionError(f"the script called loom with {args}")

        def no_web(body):
            raise AssertionError(f"the script asked TED with {body}")

        for name, value, create in (("loom", loom, True), ("search", no_web, False)):
            patch = mock.patch.object(policy, name, value, create=create)
            patch.start()
            self.addCleanup(patch.stop)

    def checked(self, name):
        """Run check <name> on the committed files, which must pass. Return its output.

        Fail first when a file that check reads is missing: the policy, the large policy for
        the size limit, and the notices."""
        committed(self, f"{name}.json", "7.2")
        committed(self, "large.json", "7.2")
        committed(self, "notices.json", "5.2")
        result = self.command("check", name)
        self.assertEqual(result.code, 0, f"check {name} fails on the committed files:\n{result.err}\n{result.out}")
        return result.out

    def large(self):
        """The clauses of the committed large policy, read by the reader of the script."""
        path = committed(self, "large.json", "7.2")
        try:
            return policy.read_policy(path)
        except ValueError as e:
            self.fail(f"the script refuses the committed large policy: {e}")

    def test_check_small_passes_on_the_committed_files_with_4_clauses(self):
        out = self.checked("small")
        self.assertEqual(len(self.clause_lines(out)), SMALL_CLAUSES, f"check small does not print 4 clauses:\n{out}")
        self.assertEqual(self.loom_calls, [])

    def test_check_large_passes_on_the_committed_files_with_10_clauses(self):
        out = self.checked("large")
        self.assertEqual(len(self.clause_lines(out)), LARGE_CLAUSES, f"check large does not print 10 clauses:\n{out}")
        self.assertEqual(self.loom_calls, [])

    def test_a_clause_of_the_large_policy_holds_two_conditions(self):
        clauses = self.large()
        sizes = [len(c["when"]) for c in clauses]
        self.assertTrue(any(size >= 2 for size in sizes),
                        f"no clause of the large policy holds two conditions: conditions per clause {sizes}")

    def test_the_order_of_the_clauses_matters_in_the_large_policy(self):
        # A notice counts when two or more clauses before the default clause fit it and those
        # clauses do not all name the same bin: then the order of the clauses decides its bin.
        # A clause fits a notice when the script's own deciding clause of [clause, default] is
        # the clause, so the test uses the matching of the script and does not restate it.
        clauses = self.large()
        notices = policy.read_notices(committed(self, "notices.json", "5.2"))
        default = clauses[-1]
        overlapping = 0
        for notice in notices:
            bins = [c["bin"] for c in clauses[:-1] if policy.deciding([c, default], notice["fields"]) == 0]
            if len(bins) >= 2 and len(set(bins)) >= 2:
                overlapping += 1
        self.assertGreaterEqual(overlapping, OVERLAP_LEAST,
                                f"only {overlapping} of the {len(notices)} committed notices fit two or more "
                                f"clauses of the large policy with different bins, fewer than {OVERLAP_LEAST}")


# The tests of a round (slice S8). They fix these forms for the code and for later slices:
#
# - The store of the rounds of a policy is policy.STORES / <policy> / "rounds", and policy.STORES
#   is the folder .loom/policy of the repo (design A6).
# - The file of round n of a policy is <store of the rounds>/passes/round-<n>.json (design,
#   "Where the code lives"). It is one JSON object: "policy", the name of the policy; "round",
#   n; "slot", null or "recall=lessons"; "results", a list with one object for each
#   notice that has a result: "id", the id of the notice, "run", the run id or null when its
#   loom start failed, "status", the status of the run, "bin", the bin that the run gave or null;
#   and "closed": absent or null while the round is open, and a text that says how the round
#   closed once correct and distill (S9, S10) close it, such as "approved". These tests write
#   only the key closed, to close a round that the stand-in ran.
# - The script calls loom through policy.loom(home, args, cwd=None, log=None), which returns
#   (exit code, output) with the errors folded into the output, as cve.loom does. It builds loom
#   into the store with policy.build(home). It reads the store only through loom: loom status
#   for the runs that are not finished, loom status <run> for the status of a run, and loom
#   artifact show <run>/bin.json for the bin of a run, or the file that the artifact line of
#   loom status <run> names.
# - policy.batch(notices, n) returns the notices of batch n, an int 1 to 6 or the text final.

# The policy of the round tests: works go to birch, Ireland to cedar, a missing value to maple,
# and the rest to alder.
ROUND_SMALL = [
    clause("birch", is_("contract", "works")),
    clause("cedar", is_("country", "IRL")),
    clause("maple", missing("value-eur")),
    clause("alder"),
]
# The kinds of the notices of the round tests: notice i of the file (counted from 0) has the
# fields of kind i % 4. Each kind names its right bin under ROUND_SMALL and under LARGE, worked
# out by hand from the clauses: works from Norway at 2,000,000 is not over 5,000,000, so clause
# 1 of LARGE does not fit it, and clause 3 (Norway to maple) does.
ROUND_KINDS = (
    (fields("works", "NOR", 2000000), "birch", "maple"),
    (fields("services", "IRL", 75000), "cedar", "cedar"),
    (fields("services", "NOR", None), "maple", "maple"),
    (fields("services", "NOR", 75000), "alder", "maple"),
)
# The size of a teaching batch and of the final batch (spec policy-notices).
BATCH = 150
FINAL = 500


def round_notices():
    """The 1,400 notices of the round tests, with the ids 600000-2026 to 601399-2026 in the order of the file."""
    notices = []
    for i in range(FULL):
        n = notice(600000 + i, WINDOW_DAYS[i % len(WINDOW_DAYS)])
        n["fields"].update(ROUND_KINDS[i % 4][0])
        notices.append(n)
    return notices


def place(id):
    """The place of the notice with id in the file of round_notices(), counted from 0."""
    return int(id.split("-")[0]) - 600000


def right_bin(id, name="small"):
    """The right bin of the notice with id under the policy name, small or large."""
    return ROUND_KINDS[place(id) % 4][1 if name == "small" else 2]


def bin_json(bin):
    """The text of bin.json of a run that gave bin, in the form of the tender step (workflows/tender)."""
    return json.dumps({"bins": [{"id": "bin", "bin": bin, "reason": "The notice fits this bin."}]})


class Loom:
    """A stand-in for policy.loom(home, args, cwd=None, log=None): it answers the commands of loom
    that a round uses the way cmd/loom answers them, and it keeps the runs of each store.

    - start <workflow> "<question>" [--slot <slot>=<name>]... [--prompt "<text>"]: makes a run
      with the status ready and prints its id, r- and six hex digits.
    - serve --drain: ends each ready run of the store with the status that answer gives, and
      prints nothing.
    - status: the table RUN WORKFLOW STATUS STATE, one row for each run of the store.
    - status <run>: the lines run, workflow, status and state, and for a run that stored bin.json
      the line "artifact  bin.json (sort): <file>"; the file holds the text of bin.json.
    - artifact show <run>/bin.json: the text of bin.json, or the exit code 1 and the error of
      loom when the run stored none.
    - feedback import <run> <file> (slice S9): reads the file as cmd/loom does, a JSON object
      {"records": [...]} with a list that is not empty, checks each record, and stores all of
      them or none. It prints the id of each stored record, f- and a number, one on each line.
      It refuses, with the exit code 1, a run that is not in the store, a file that it cannot
      read, a record of kind answer, a key that a record does not hold, a target that is not
      bin.json of a run that stored one, a selector of an accept, and a correction that is not
      of the field bin of the item bin with one of the four bins as its value.
    The distiller run of the recall workflow (slice S10), as cmd/loom and workflows/recall answer:
    - start <recall workflow> <workflow> --slot recall=<name> --prompt "<text>": makes a run of the
      workflow recall, ready at its step distill, and prints its id. It refuses, as loom does, a
      question that names no workflow with a run in the store, a slot other than recall, and an
      empty or a second --prompt. The run binds the newest revision of <name> that counts: one
      that a delivered run made. A name with no such revision binds no revision.
    - serve --drain: ends the step distill of each ready recall run. drafts(run, n) gives the
      text of draft n (counted from 0) of the run of the run-th recall start (counted from 0),
      or None for a step that ends as invalid. A draft is the next revision of the project
      artifact that the run bound, made by <run>/distill, and the run waits at the gate review.
      With None the run is abandoned at distill, and status <run> names the error.
    - status <run> of a recall run: the lines run, workflow, status, state, slot and snapshot,
      the lines answers and methods while it waits, the lines "artifact  lessons.json
      (distill): <file>" and "artifact  review.md (distill): <file>" for each draft, oldest
      first, and the line "last step distill ended as done" or "... as invalid: <error>".
    - artifact show <name>[@<revision>] of a project artifact: the newest revision, or the one
      named, whoever made it. artifact list <name>: the table REVISION TIME MAKER DIGEST WHY.
    - answer <run> <answer> [--comment "<text>"]: only for a run that waits at review, with
      approve or revise. approve delivers the run. revise makes it ready at distill again, and
      after the third draft it abandons the run: distill may run three times (max_visits). It
      prints "<run>: <status> at <state>". answers keeps each answer: home, run, answer, comment.
    The slot of a start of the tender workflow, as internal/kernel/slots.go binds it (spec
    workflow-slots): --slot recall=<name> binds the newest revision of <name> in the store that
    counts, one that a delivered run made. When <name> has no revision, or none that counts, the
    start fails with the exit code 1 and the error of loom, and makes no run. refused keeps each
    refused start in the form of starts. approved_lessons(home, name) adds a revision of <name>
    that a delivered distiller run made, as an approved round leaves it.
    stop_at_answer = True raises KeyboardInterrupt at the next loom answer, before it is taken,
    as a person who stops the script during the review, once. fail_answer = True makes the next
    loom answer fail with the exit code 1, once, before it is taken; its error names no run, so a
    test sees whether the script names the run itself.
    Any other command fails the test. answer(question, n) gives the end of the run of the n-th
    start of the tender workflow, counted from 0: (status, text of bin.json or None). stop_at = k
    raises KeyboardInterrupt at the start after k starts of the tender workflow, as a person who stops
    the script, once. fail_start_at = k makes the start of the tender workflow after k starts fail with
    the exit code 1, once, and make no run; failed_starts keeps the question of that start.
    fail_import_at = k makes the import after k imports fail with the exit code 1, once, and
    store nothing; its error names no run, and failed_imports keeps the run of that import.
    imports keeps each stored import: home, run, records and the ids it printed. fail_status
    holds the ids of runs whose loom status <run> fails with the exit code 1, with an error that
    names no run and no status. A status "ready" from answer leaves the run ready after serve, as
    a run that did not end.

    The stand-in tells the two workflows apart by the last part of the path that a start names:
    recall for the recall workflow, and any other for the tender workflow. So it answers a start
    of either folder, and each start keeps the path as given under "workflow" and its kind,
    "recall" or "tender", under "kind": the tests of the path (change
    migrate-workflows-to-manifests) read "workflow", and every other test reads "kind".
    """

    # The keys of a record in the record format (internal/kernel/feedback.go).
    RECORD_KEYS = {"target", "kind", "scope", "value", "reason", "repeats", "author"}

    def __init__(self):
        self.runs = {}
        self.starts = []
        self.answer = lambda question, n: ("delivered", bin_json("alder"))
        self.stop_at = None
        self.count = 0
        self.imports = []
        self.import_calls = 0
        self.fail_import_at = None
        self.records = 0
        self.drafts = lambda run, n: lessons_draft(310)
        self.recall_starts = 0
        self.revisions = {}
        self.answers = []
        self.refused = []
        self.stop_at_answer = False
        self.fail_answer = False
        self.fail_start_at = None
        self.failed_starts = []
        self.failed_imports = []
        self.fail_status = set()

    def approved_lessons(self, home, name):
        """Add a revision of the project artifact name in the store of home, made by a distiller run that
        is delivered, as an approved round leaves it. Return the number of the revision."""
        home = pathlib.Path(home)
        run = f"r-{len(self.runs) + 1:06x}"
        revisions = self.revisions.setdefault((home, name), [])
        revisions.append({"content": lessons_draft(310), "run": run,
                          "why": "The lessons distilled from the new corrections."})
        self.runs[run] = {"home": home, "workflow": "recall", "status": "delivered", "state": "review",
                          "content": None, "question": "tender-sort", "slot": name, "bound": 0,
                          "drafts": [len(revisions)], "error": None, "recall": None}
        return len(revisions)

    def slot_problem(self, home, slots):
        """The error of loom start for the slots of a start of the tender workflow, or None when each binds."""
        for slot in slots:
            _, _, value = slot.partition("=")
            name, at, number = value.partition("@")
            revisions = self.revisions.get((home, name), [])
            if at:
                if not number.isdigit() or not 1 <= int(number) <= len(revisions):
                    return f"loom: start: slot recall: the project artifact {name} has no revision {number}"
            elif not revisions:
                return (f"loom: start: slot recall: the project artifact {name} has no revision, and only a "
                        f"slot with write takes a new name")
            elif not any(self.counts(r) for r in revisions):
                return (f"loom: start: slot recall: the project artifact {name} has no revision that counts: a "
                        f"revision counts when a person made it or its run is delivered; name one with "
                        f"{name}@<revision>")
        return None

    def add_run(self, home, run, status):
        """Put a run with status in the store of home, as an earlier call of loom left it."""
        self.runs[run] = {"home": pathlib.Path(home), "status": status, "content": None, "question": None}

    def __call__(self, home, args, cwd=None, log=None):
        home, args = pathlib.Path(home), [str(a) for a in args]
        command = args[:1]
        if command == ["start"]:
            return self.start(home, args[1:])
        if command == ["serve"]:
            for id, run in self.runs.items():
                if run["home"] == home and run["status"] == "ready":
                    if run.get("workflow") == "recall":
                        self.distill(id, run)
                    else:
                        run["status"], run["content"] = self.answer(run["question"], run["n"])
            return 0, ""
        if args == ["status"]:
            rows = [f"{id}  {r.get('workflow', 'tender-sort')}  {r['status']}  {r.get('state', 'sort')}"
                    for id, r in self.runs.items() if r["home"] == home]
            return 0, "\n".join(["RUN       WORKFLOW     STATUS     STATE", *rows])
        if command == ["status"] and len(args) == 2:
            if args[1] in self.fail_status:
                return 1, "loom: status: the store is busy"
            found = self.runs.get(args[1])
            if found and found["home"] == home and found.get("workflow") == "recall":
                return self.recall_status(home, args[1], found)
            return self.status(home, args[1])
        if command == ["answer"]:
            return self.gate_answer(home, args[1:])
        if args[:2] == ["artifact", "show"] and len(args) == 3 and "/" not in args[2]:
            return self.show_revision(home, args[2])
        if args[:2] == ["artifact", "list"] and len(args) == 3 and "/" not in args[2]:
            return self.list_revisions(home, args[2])
        if args[:2] == ["artifact", "show"] and len(args) == 3:
            run, _, name = args[2].partition("/")
            found = self.runs.get(run)
            if name != "bin.json" or not found or found["home"] != home or found["content"] is None:
                return 1, f"loom: artifact {args[2]}: no revision"
            return 0, found["content"]
        if args[:2] == ["feedback", "import"]:
            return self.feedback_import(home, args[2:], cwd)
        raise AssertionError(f"the round called loom with {args}, which the stand-in does not answer")

    def feedback_import(self, home, rest, cwd):
        if len(rest) != 2:
            return 1, "loom: feedback import: wrong number of arguments"
        run_id, path = rest
        n = self.import_calls
        self.import_calls += 1
        if self.fail_import_at is not None and n == self.fail_import_at:
            self.fail_import_at = None
            self.failed_imports.append(run_id)
            return 1, "loom: feedback import: the store is busy"
        run = self.runs.get(run_id)
        if not run or run["home"] != home:
            return 1, f"loom: run {run_id}: not found"
        file = pathlib.Path(path)
        if not file.is_absolute():
            file = pathlib.Path(cwd or home) / file
        try:
            data = json.loads(file.read_text(encoding="utf-8"))
        except (OSError, ValueError) as e:
            return 1, f"loom: feedback import: {path} is not a file of records: {e}"
        if not isinstance(data, dict) or set(data) != {"records"} or not isinstance(data["records"], list) \
                or not data["records"]:
            return 1, f'loom: feedback import: {path} holds no list of records, as {{"records": [...]}}'
        for i, record in enumerate(data["records"], 1):
            problem = self.record_problem(run, record)
            if problem:
                return 1, f"loom: record {i}: {problem}"
        ids = []
        for _ in data["records"]:
            self.records += 1
            ids.append(f"f-{self.records}")
        self.imports.append({"home": home, "run": run_id, "records": data["records"], "ids": ids})
        return 0, "\n".join(ids)

    def record_problem(self, run, record):
        """What makes record one that cmd/loom refuses on run, or None."""
        if not isinstance(record, dict):
            return "a record is not a JSON object"
        if record.get("kind") == "answer":
            return "a file holds no record of kind answer"
        if set(record) - self.RECORD_KEYS:
            return f"unknown field {sorted(set(record) - self.RECORD_KEYS)[0]}"
        target = record.get("target")
        if not isinstance(target, dict) or target.get("artifact") != "bin.json" or run["content"] is None:
            return f"the run has no artifact {target}"
        if not isinstance(record.get("author"), dict) or record["author"].get("kind") not in ("person", "agent"):
            return f"the author {record.get('author')} is no person and no agent"
        if record.get("kind") == "accept":
            if "selector" in target or "value" in record:
                return "an accept names the whole artifact and holds no value"
        elif record.get("kind") == "correction":
            if target.get("selector") != {"item": "bin", "field": "bin"}:
                return f"bin.json declares no field {target.get('selector')}"
            if record.get("value") not in BINS:
                return f"the value {record.get('value')} is not one of the values of the field bin"
        else:
            return f"the kind {record.get('kind')} is not one that this test expects"
        return None

    def start(self, home, rest):
        positional, slots, prompts = [], [], []
        items = iter(rest)
        for item in items:
            if item in ("--slot", "--prompt"):
                (slots if item == "--slot" else prompts).append(next(items))
            elif item.startswith("--slot="):
                slots.append(item[len("--slot="):])
            elif item.startswith("--prompt="):
                prompts.append(item[len("--prompt="):])
            else:
                positional.append(item)
        if positional and pathlib.PurePosixPath(positional[0]).name == "recall":
            return self.start_recall(home, positional, slots, prompts, rest)
        if self.stop_at is not None and self.count == self.stop_at:
            self.stop_at = None
            raise KeyboardInterrupt
        if len(positional) != 2:
            return 1, 'loom: usage: loom start <workflow> "<question>" [--slot <slot>=<name>[@<revision>]]...'
        if self.fail_start_at is not None and self.count == self.fail_start_at:
            self.fail_start_at = None
            self.failed_starts.append(positional[1])
            return 1, "loom: start: the store is busy"
        problem = self.slot_problem(home, slots)
        if problem:
            self.refused.append({"home": home, "workflow": positional[0], "kind": "tender", "question": positional[1],
                                 "slots": slots, "prompts": prompts, "run": None, "args": rest})
            return 1, problem
        run = f"r-{len(self.runs) + 1:06x}"
        self.runs[run] = {"home": home, "status": "ready", "content": None, "question": positional[1],
                          "n": self.count}
        self.starts.append({"home": home, "workflow": positional[0], "kind": "tender", "question": positional[1],
                            "slots": slots, "prompts": prompts, "run": run, "args": rest})
        self.count += 1
        return 0, run

    def status(self, home, id):
        run = self.runs.get(id)
        if not run or run["home"] != home:
            return 1, f"loom: run {id}: not found"
        lines = [f"run       {id}", "workflow  tender-sort", f"status    {run['status']}", "state     sort"]
        if run["content"] is not None:
            file = home / "artifacts" / hashlib.sha256(run["content"].encode()).hexdigest()
            file.parent.mkdir(parents=True, exist_ok=True)
            file.write_text(run["content"])
            lines.append(f"artifact  bin.json (sort): {file}")
        outcome = "done" if run["status"] == "delivered" else "invalid"
        lines.append(f"last step sort ended as {outcome}")
        return 0, "\n".join(lines)

    def put(self, home, content):
        """Store content in the artifact folder of home under its digest, as loom does. Return the digest and the file."""
        digest = hashlib.sha256(content.encode()).hexdigest()
        file = home / "artifacts" / digest
        file.parent.mkdir(parents=True, exist_ok=True)
        file.write_text(content)
        return digest, file

    def counts(self, revision):
        """Tell whether a revision counts: the run that made it is delivered."""
        return self.runs[revision["run"]]["status"] == "delivered"

    def start_recall(self, home, positional, slots, prompts, rest):
        if len(positional) != 2:
            return 1, 'loom: usage: loom start <workflow> "<question>" [--slot <slot>=<name>[@<revision>]]...'
        if len(prompts) > 1:
            return 1, "loom: start: --prompt is given twice"
        if prompts and not prompts[0].strip():
            return 1, "loom: start: --prompt: the text is empty"
        question = positional[1].strip()
        if not any(r["home"] == home and r.get("workflow", "tender-sort") == question for r in self.runs.values()):
            return 1, (f"loom: start: the question {positional[1]!r} names no workflow that has a run; the "
                       f"workflow recall reads a snapshot, so its question is the name of the workflow to learn from")
        artifact = None
        for slot in slots:
            name, _, value = slot.partition("=")
            if name != "recall" or not value or "@" in value or artifact:
                return 1, f"loom: start: --slot {slot!r}: the workflow recall declares the slot recall once"
            artifact = value
        bound = 0
        for number, revision in enumerate(self.revisions.get((home, artifact), []), 1):
            if self.counts(revision):
                bound = number
        run = f"r-{len(self.runs) + 1:06x}"
        self.runs[run] = {"home": home, "workflow": "recall", "status": "ready", "state": "distill", "content": None,
                          "question": positional[1], "slot": artifact, "bound": bound, "drafts": [],
                          "error": None, "recall": self.recall_starts}
        self.starts.append({"home": home, "workflow": positional[0], "kind": "recall", "question": positional[1],
                            "slots": slots, "prompts": prompts, "run": run, "args": rest})
        self.recall_starts += 1
        return 0, run

    def distill(self, id, run):
        """End the step distill of the recall run id: a draft and the gate, or invalid and abandoned."""
        if not run["slot"]:
            run.update(status="abandoned", error="the run bound no slot recall")
            return
        text = self.drafts(run["recall"], len(run["drafts"]))
        if text is None:
            run.update(status="abandoned", error=f"no comment and no correction of the workflow "
                                                 f"{run['question'].strip()} is new: the lessons of {run['slot']} "
                                                 f"name every one of them, so there is nothing to distill")
            return
        revisions = self.revisions.setdefault((run["home"], run["slot"]), [])
        revisions.append({"content": text, "run": id, "why": "The lessons distilled from the new corrections."})
        run["drafts"].append(len(revisions))
        run.update(status="waiting", state="review")

    def recall_status(self, home, id, run):
        revisions = self.revisions.get((home, run["slot"]), [])
        lines = [f"run       {id}", "workflow  recall", f"status    {run['status']}", f"state     {run['state']}"]
        if run["slot"] and run["bound"]:
            digest, _ = self.put(home, revisions[run["bound"] - 1]["content"])
            lines.append(f"slot      recall: {run['slot']}@{run['bound']}, digest {digest}")
        elif run["slot"]:
            lines.append(f"slot      recall: {run['slot']}, no revision yet")
        digest, file = self.put(home, json.dumps({"workflow": run["question"].strip()}))
        lines.append(f"snapshot  {run['question'].strip()}, digest {digest}: {file}")
        if run["status"] == "waiting":
            lines += ["answers   approve, revise", "methods   command, annotate"]
        for number in run["drafts"]:
            lines.append(f"artifact  lessons.json (distill): {self.put(home, revisions[number - 1]['content'])[1]}")
            lines.append(f"artifact  review.md (distill): {self.put(home, f'# Review of draft {number}')[1]}")
        if run["error"]:
            lines.append(f"last step distill ended as invalid: {run['error']}")
        elif run["drafts"]:
            lines.append("last step distill ended as done")
        return 0, "\n".join(lines)

    def gate_answer(self, home, rest):
        positional, comment = [], ""
        items = iter(rest)
        for item in items:
            if item.lstrip("-") == "comment" and item.startswith("-"):
                comment = next(items, "")
            elif item.startswith("-") and item.lstrip("-").startswith("comment="):
                comment = item.lstrip("-")[len("comment="):]
            else:
                positional.append(item)
        if len(positional) != 2:
            return 1, 'loom: usage: loom answer <run> <answer> [--comment "..."] [--feedback <file>]'
        if self.stop_at_answer:
            self.stop_at_answer = False
            raise KeyboardInterrupt
        if self.fail_answer:
            self.fail_answer = False
            return 1, "loom: answer: the store is busy"
        id, answer = positional
        run = self.runs.get(id)
        if not run or run["home"] != home:
            return 1, f"loom: run {id}: not found"
        if run["status"] != "waiting":
            return 1, f"loom: run {id}: not waiting for an answer (status {run['status']} at {run.get('state', 'sort')})"
        if answer not in ("approve", "revise"):
            return 1, f'loom: run {id}: "{answer}" is not an answer of review (answers: [approve revise])'
        self.answers.append({"home": home, "run": id, "answer": answer, "comment": comment})
        if answer == "approve":
            run.update(status="delivered", state="review")
        elif len(run["drafts"]) >= 3:
            run.update(status="abandoned", state="distill")
        else:
            run.update(status="ready", state="distill")
        return 0, f"{id}: {run['status']} at {run['state']}"

    def revisions_of(self, home, arg):
        """The name, the revisions and the revision number named after an @ (None for none) of arg."""
        name, at, number = arg.rpartition("@")
        if not at or not number.isdigit():
            name, number = arg, None
        return name, self.revisions.get((home, name), []), number and int(number)

    def show_revision(self, home, arg):
        name, revisions, number = self.revisions_of(home, arg)
        if not revisions:
            return 1, f"loom: artifact {name}: no revision"
        if number is None:
            return 0, revisions[-1]["content"]
        if not 1 <= number <= len(revisions):
            return 1, f"loom: artifact {name}: no revision {number} (the newest is {len(revisions)})"
        return 0, revisions[number - 1]["content"]

    def list_revisions(self, home, name):
        revisions = self.revisions.get((home, name), [])
        if not revisions:
            return 1, f"loom: artifact {name}: no revision"
        rows = [f"{n}         2026-12-06T10:00:0{n % 10}Z  {r['run']}/distill  "
                f"{hashlib.sha256(r['content'].encode()).hexdigest()}  {r['why']}"
                for n, r in enumerate(revisions, 1)]
        return 0, "\n".join(["REVISION  TIME                  MAKER             DIGEST  WHY", *rows])


# The score lines of a round: "<right> of <notices> ... right" and "<count> run(s) with no answer"
# (or "gave no answer"). A line of one run may also say "no answer"; it holds no count of runs.
RIGHT_LINE = re.compile(r"\b(\d+) of (\d+)\b[^\n]*\bright\b")
NO_ANSWER_LINE = re.compile(r"\b(\d+) runs? (?:with|gave) no answer\b")

# The closed marks of a round in the file of the round, in the form that the tests of S10 fix:
# after an approve, after a third draft over the limit, and for a round with no correction.
APPROVED = "approved"
KEPT = "kept the earlier lessons"
NO_CORRECTION = "no correction"

# The project artifact of the lessons in the store of each policy, and the slot that binds it
# (spec policy-rounds, "The name of the lessons names no policy", and design A7).
LESSONS = "lessons"
LESSONS_SLOT = "recall=lessons"


class Rounds(Script):
    """The command round with canned policies, canned notices and the stores in a temp folder.

    The data folder holds ROUND_SMALL as small.json, LARGE as large.json and round_notices() as
    the notices file. policy.STORES points at <temp>/.loom/policy. A Loom stand-in takes the place
    of policy.loom, and a stand-in that keeps its argument takes the place of policy.build.
    """

    def setUp(self):
        super().setUp()
        self.stores = self.data.parent / ".loom" / "policy"
        self.all = round_notices()
        self.notices.write_text(json.dumps(self.all))
        for name, clauses in (("small", ROUND_SMALL), ("large", LARGE)):
            (self.data / f"{name}.json").write_text(json.dumps({"name": name, "clauses": clauses}))
        self.loom = Loom()
        self.builds = []
        for name, value in (("STORES", self.stores), ("loom", self.loom), ("build", self.builds.append)):
            patch = mock.patch.object(policy, name, value)
            patch.start()
            self.addCleanup(patch.stop)

    def ids(self, first, last):
        """The ids of the notices first to last of the file, counted from 1, both included."""
        return [n["id"] for n in self.all[first - 1:last]]

    def store(self, name):
        return self.stores / name / "rounds"

    def round_file(self, name, n):
        return self.store(name) / "passes" / f"round-{n}.json"

    def kept(self, name, n):
        path = self.round_file(name, n)
        self.assertTrue(path.is_file(), f"no file of round {n} at {path}")
        return json.loads(path.read_text())

    def round(self, name, n):
        return self.command("round", name, str(n))

    def ran(self, name, n):
        """Run round n of the policy name, which must pass. Return its output."""
        result = self.round(name, n)
        self.assertEqual(result.code, 0, f"round {name} {n} failed:\n{result.err}\n{result.out}")
        return result.out

    def close(self, name, n, mark=APPROVED):
        """Mark round n as closed in its file with mark, as distill (S10) closes it.

        After an approve (APPROVED) the store also holds a revision of the project artifact lessons
        that a delivered distiller run made, and the file names it. The artifact is lessons in the
        store of each policy, a name with no policy in it (spec policy-rounds, "The name of the
        lessons names no policy"). A round closed with the earlier lessons (KEPT) or with no
        correction (NO_CORRECTION) adds no revision that counts.
        """
        kept = self.kept(name, n)
        kept["closed"] = mark
        kept["revision"] = self.loom.approved_lessons(self.store(name), LESSONS) if mark == APPROVED else None
        self.round_file(name, n).write_text(json.dumps(kept))

    def closed_rounds(self, name, last, marks=None):
        """Run and close the rounds 1 to last of the policy name, round n with marks[n - 1] (all APPROVED
        by default). Forget their starts and their refused starts."""
        for n in range(1, last + 1):
            self.ran(name, n)
            self.close(name, n, marks[n - 1] if marks else APPROVED)
        self.loom.starts.clear()
        self.loom.refused.clear()

    def assert_no_slot(self, count, home):
        """count starts of the tender workflow were tried since the last clear, each in home with no --slot.

        A start that loom refused counts as tried: the stand-in refuses a slot of lessons with no
        revision that counts, as the kernel does.
        """
        tried = [s for s in self.loom.starts + self.loom.refused if s["kind"] == "tender"]
        self.assertEqual([s["slots"] for s in tried], [[]] * count,
                         "a run starts with a --slot while no round closed as approved")
        for s in tried:
            self.assertEqual(s["home"], home)

    def started_ids(self):
        return [json.loads(s["question"])["id"] for s in self.loom.starts]

    def tried(self):
        """The starts of the tender workflow since the last clear, those that loom made a run for and those it
        refused: a start whose slot names an artifact with no revision that counts is refused, as the
        kernel refuses it, so a test of the slot looks at both."""
        return [s for s in self.loom.starts + self.loom.refused if s["kind"] == "tender"]

    def assert_names_no_policy(self, start, name):
        """No argument of the loom start start holds the name of the policy, but for the question of a run
        of the tender workflow: that holds the text of a notice, which may hold the word by chance."""
        question = start["question"] if start["kind"] == "tender" else None
        for arg in start["args"]:
            if arg != question:
                self.assertNotIn(name, arg, f"a loom start names the policy {name}: {start['args']}")

    def score(self, out):
        """The (right, notices, no answer) of the score of out."""
        right = RIGHT_LINE.findall(out)
        self.assertEqual(len(right), 1, f"not one line '<right> of <notices> ... right' in:\n{out}")
        no_answer = NO_ANSWER_LINE.findall(out)
        self.assertEqual(len(no_answer), 1, f"not one line '<count> runs with no answer' in:\n{out}")
        return int(right[0][0]), int(right[0][1]), int(no_answer[0])

    def assert_refused(self, result, pattern):
        """The command exited with an error that matches pattern, and started no run."""
        self.assertNotEqual(result.code, 0, f"the round was not refused:\n{result.out}")
        self.assertRegex(result.err, pattern)
        self.assertEqual(self.loom.starts, [], "a refused round started runs")


class ABatchIsAFixedPartOfTheFile(Rounds):
    def test_round_1_sorts_the_first_150_notices(self):
        self.ran("small", 1)
        self.assertEqual(self.started_ids(), self.ids(1, 150))

    def test_batch_2_is_the_second_150_notices(self):
        self.closed_rounds("small", 1)
        self.ran("small", 2)
        self.assertEqual(self.started_ids(), self.ids(151, 300))

    def test_batch_6_is_the_notices_751_to_900(self):
        self.closed_rounds("small", 5)
        self.ran("small", 6)
        self.assertEqual(self.started_ids(), self.ids(751, 900))

    def test_both_policies_use_the_same_batches(self):
        self.ran("small", 1)
        small = self.started_ids()
        self.loom.starts.clear()
        self.ran("large", 1)
        self.assertEqual(self.started_ids(), small)

    def test_the_final_batch_is_the_last_500_notices(self):
        # The command final is slice S11; the nearest seam that plans the final batch is policy.batch.
        self.assertEqual([n["id"] for n in policy.batch(self.all, "final")], self.ids(901, 1400))

    def test_the_six_teaching_batches_are_the_notices_1_to_900(self):
        for n in range(1, 7):
            with self.subTest(batch=n):
                self.assertEqual([x["id"] for x in policy.batch(self.all, n)],
                                 self.ids(BATCH * (n - 1) + 1, BATCH * n))


class ARoundSortsOneTeachingBatchWithTheLessonsSoFar(Rounds):
    # Scenario: Round 1 runs with no slot (spec policy-rounds of the change
    # migrate-workflows-to-manifests): 150 runs with loom start workflows/tender.
    def test_round_1_runs_with_no_slot(self):
        self.ran("small", 1)
        self.assertEqual(len(self.loom.starts), BATCH)
        for s in self.loom.starts:
            self.assertEqual(s["workflow"], "workflows/tender")
            self.assertEqual(s["home"], self.store("small"))
            self.assertEqual(s["slots"], [], f"a run of round 1 starts with a slot: {s['args']}")

    # Scenario: A later round binds the lessons. A guard test: the change
    # migrate-workflows-to-manifests keeps its behaviour.
    def test_a_later_round_binds_the_lessons(self):
        # Round 1 is closed as approved, so a revision of the artifact lessons counts.
        self.closed_rounds("small", 1, [APPROVED])
        self.ran("small", 2)
        tried = self.tried()
        self.assertEqual(len(tried), BATCH)
        for s in tried:
            self.assertEqual(s["slots"], [LESSONS_SLOT], f"a run of round 2 starts with {s['args']}")
        self.assertEqual(len(self.loom.starts), BATCH)

    def test_a_later_round_of_the_large_policy_names_no_policy(self):
        # Spec policy-rounds, "The name of the lessons names no policy": no argument of the start of
        # a run of a round holds the name of the policy. The question holds the notice, and is
        # left out, as the text of a notice may hold the word by chance.
        self.closed_rounds("large", 1, [APPROVED])
        self.ran("large", 2)
        tried = self.tried()
        self.assertEqual(len(tried), BATCH)
        for s in tried:
            self.assertEqual(s["slots"], [LESSONS_SLOT], f"a run of round 2 starts with {s['args']}")
            self.assertEqual(s["prompts"], [])
            self.assert_names_no_policy(s, "large")

    # Scenario: A round waits for the round before it. A guard test: the change
    # migrate-workflows-to-manifests keeps its behaviour.
    def test_a_round_waits_for_the_round_before_it(self):
        self.closed_rounds("small", 1)
        self.ran("small", 2)
        self.loom.starts.clear()
        self.assert_refused(self.round("small", 3), r"(?i)\bround\s*2\b")

    def test_round_2_waits_for_a_round_1_that_is_not_closed(self):
        self.ran("small", 1)
        self.loom.starts.clear()
        self.assert_refused(self.round("small", 2), r"(?i)\bround\s*1\b")

    def test_round_2_waits_for_a_round_1_that_never_ran(self):
        self.assert_refused(self.round("small", 2), r"(?i)\bround\s*1\b")

    # Scenario: Each policy has its own store. A guard test: the change
    # migrate-workflows-to-manifests keeps its behaviour.
    def test_each_policy_has_its_own_store(self):
        self.ran("large", 1)
        self.assertEqual(len(self.loom.starts), BATCH)
        for s in self.loom.starts:
            self.assertEqual(s["home"], self.store("large"))

    def test_the_round_builds_loom_into_the_store_of_its_policy(self):
        self.ran("large", 1)
        self.assertIn(self.store("large"), [pathlib.Path(b) for b in self.builds])

    def test_each_run_is_served(self):
        self.ran("small", 1)
        left = [id for id, r in self.loom.runs.items() if r["status"] == "ready"]
        self.assertEqual(left, [], "the round left runs that no serve ended")

    def test_the_round_keeps_the_run_of_each_notice_in_the_file_of_the_round(self):
        self.ran("small", 1)
        runs = {json.loads(s["question"])["id"]: s["run"] for s in self.loom.starts}
        kept = {r["id"]: r["run"] for r in self.kept("small", 1)["results"]}
        self.assertEqual(kept, runs)

    def test_a_round_number_outside_1_to_6_is_refused(self):
        for n in (0, 7):
            with self.subTest(round=n):
                self.assert_refused(self.round("small", n), rf"\b{n}\b")

    def test_a_store_with_an_unfinished_run_is_refused(self):
        self.loom.add_run(self.store("small"), "r-0a0a0a", "running")
        self.assert_refused(self.round("small", 1), r"r-0a0a0a")


class ARunOfARoundGetsOnlyTheNotice(Rounds):
    def test_the_question_holds_the_four_keys_of_the_notice(self):
        self.ran("small", 1)
        by_id = {n["id"]: n for n in self.all}
        self.assertEqual(len(self.loom.starts), BATCH)
        for s in self.loom.starts:
            question = json.loads(s["question"])
            self.assertEqual(set(question), {"id", "title", "text", "fields"})
            own = by_id[question["id"]]
            self.assertEqual(question, {k: own[k] for k in ("id", "title", "text", "fields")})

    def test_the_start_names_no_policy_and_no_bin(self):
        # A clause text names its bin, so no bin name also means no clause.
        self.ran("small", 1)
        for s in self.loom.starts:
            start = " ".join(s["args"])
            for word in ("small", *BINS):
                self.assertNotIn(word, start, f"a start of round 1 names {word}: {s['args']}")
            self.assertEqual(s["prompts"], [])


class TheScriptRefusesAPublishedThatIsNotADateInTheFormYYYYMMDD(Rounds):
    """Spec policy-notices, "The script refuses a notices file that it cannot use": a published that is
    not a date in the form YYYY-MM-DD. The policies and the notices of the round tests pass the
    check, so only the published of notice 700 can make the check fail."""

    def check(self, published):
        """Run check small on the round notices with the published of notice 700 changed. Return its result."""
        notices = round_notices()
        self.notices.write_text(json.dumps(notices))
        clean = self.command("check", "small")
        self.assertEqual(clean.code, 0, f"precondition: the clean file fails the check:\n{clean.err}")
        notices[699]["published"] = published
        self.notices.write_text(json.dumps(notices))
        return self.command("check", "small")

    def assert_refused(self, published):
        result = self.check(published)
        self.assertNotEqual(result.code, 0, f"check took a published of {published!r}:\n{result.out}")
        self.assertIn("600699-2026", result.err)

    def test_a_date_in_another_form_of_iso_8601_is_refused(self):
        # Each value is 1 July 2026 in a form of ISO 8601 other than YYYY-MM-DD: the basic form,
        # and the week date (week 27, day 3).
        for published in ("20260701", "2026-W27-3"):
            with self.subTest(published=published):
                self.assert_refused(published)

    def test_a_value_that_is_no_date_is_refused(self):
        for published in ("2026-13-01", "1 July 2026", "2026-7-1", 20260701, None):
            with self.subTest(published=published):
                self.assert_refused(published)


class ARoundThatStoppedGoesOn(Rounds):
    def test_a_round_goes_on_after_a_stop(self):
        self.loom.stop_at = 60
        with self.assertRaises(KeyboardInterrupt):
            self.round("small", 1)
        with_run = [r["id"] for r in self.kept("small", 1)["results"] if r.get("run")]
        # Precondition of the scenario: the file of round 1 holds results for 60 notices.
        self.assertEqual(with_run, self.ids(1, 60))
        self.loom.starts.clear()
        out = self.ran("small", 1)
        self.assertEqual(self.started_ids(), self.ids(61, 150))
        results = [r["id"] for r in self.kept("small", 1)["results"] if r.get("run")]
        self.assertEqual(sorted(results), self.ids(1, 150))
        self.assertEqual(self.score(out)[1], BATCH)

    def test_a_round_with_a_result_for_each_notice_starts_no_run(self):
        self.ran("small", 1)
        self.loom.starts.clear()
        self.ran("small", 1)
        self.assertEqual(self.loom.starts, [])

    def test_a_run_with_no_answer_is_not_run_again(self):
        self.loom.answer = lambda question, n: ("abandoned", None) if n < 3 else ("delivered", bin_json("alder"))
        self.ran("small", 1)
        self.loom.starts.clear()
        self.ran("small", 1)
        self.assertEqual(self.loom.starts, [])


class ARoundPrintsHowManyBinsAreRight(Rounds):
    def test_the_score_counts_the_right_bins(self):
        # 61 right bins, 86 wrong bins and 3 runs with no answer: one that is not delivered,
        # one delivered with no bin.json, and one whose bin.json is not JSON.
        def answer(question, n):
            right = right_bin(json.loads(question)["id"])
            if n < 61:
                return "delivered", bin_json(right)
            if n < 147:
                return "delivered", bin_json(BINS[(BINS.index(right) + 1) % 4])
            return {147: ("abandoned", None), 148: ("delivered", None), 149: ("delivered", "{not json")}[n]

        self.loom.answer = answer
        out = self.ran("small", 1)
        self.assertEqual(self.score(out), (61, 150, 3))

    def test_the_score_follows_the_policy_of_the_round(self):
        # Under LARGE, maple is right for kinds 0, 2 and 3: 112 of batch 1; kind 1 (Ireland)
        # is cedar, 38 notices. Under ROUND_SMALL, maple would be right for 37.
        self.loom.answer = lambda question, n: ("delivered", bin_json("maple"))
        out = self.ran("large", 1)
        self.assertEqual(self.score(out), (112, 150, 0))


# The tests of the feedback records of a round (slice S9). They fix these forms for the code and
# for later slices:
#
# - The command is correct <policy> <n>. It reads the file of round n and stores the records of
#   each run with an answer with one loom feedback import <run> <file> in the store of the rounds
#   of the policy, where <file> is a JSON object {"records": [...]} (spec feedback-records).
# - The records have the form of the records of eval/cve.py, with the author kind person:
#   an accept is {"target": {"artifact": "bin.json"}, "kind": "accept", "author": {"kind":
#   "person"}}, and a correction is {"target": {"artifact": "bin.json", "selector": {"item":
#   "bin", "field": "bin"}}, "kind": "correction", "value": <right bin>, "reason": <text of
#   the deciding clause>, "author": {"kind": "person"}}. The reason is the text that
#   policy.clause_text writes for the clause that decides the notice, and nothing else (design A5).
# - The mark of a stored run is the key "feedback" in the result of the run in the file of the
#   round: the list of the ids that its loom feedback import printed. A result that holds the key
#   is stored, and correct imports nothing for it. distill (S10) reads the records of a round as
#   stored when each result with a bin holds the key.
# - A complete round is a file of the round with a result with a run for each notice of the batch.

ACCEPT = {"target": {"artifact": "bin.json"}, "kind": "accept", "author": {"kind": "person"}}


def correction(bin, reason):
    """The correction of the bin of a run to bin, with reason."""
    return {"target": {"artifact": "bin.json", "selector": {"item": "bin", "field": "bin"}},
            "kind": "correction", "value": bin, "reason": reason, "author": {"kind": "person"}}


def notice_id(question):
    return json.loads(question)["id"]


class Corrections(Rounds):
    """The command correct on rounds that the Loom stand-in ran (class Rounds)."""

    def correct(self, name, n):
        return self.command("correct", name, str(n))

    def corrected(self, name, n):
        """Run correct n of the policy name, which must pass. Return its output."""
        result = self.correct(name, n)
        self.assertEqual(result.code, 0, f"correct {name} {n} failed:\n{result.err}\n{result.out}")
        return result.out

    def runs(self, name, n):
        """The run of each notice in the file of round n of the policy name, by the id of the notice."""
        return {r["id"]: r["run"] for r in self.kept(name, n)["results"]}

    def imported(self):
        """The records of each import, by its run. A run imported twice fails the test."""
        found = {}
        for i in self.loom.imports:
            self.assertNotIn(i["run"], found, f"the records of {i['run']} were imported twice")
            found[i["run"]] = i["records"]
        return found

    def assert_refused(self, result, pattern):
        """correct exited with an error that matches pattern, and stored no record."""
        self.assertNotEqual(result.code, 0, f"correct was not refused:\n{result.out}")
        self.assertRegex(result.err, pattern)
        self.assertEqual(self.loom.imports, [], "a refused correct stored records")


class CodeWritesTheFeedbackRecordsOfARoundAndStatesTheClause(Corrections):
    def test_a_wrong_bin_gets_a_correction_with_the_clause(self):
        # Notice 2 of the file is of kind 1, services from Ireland: clause 2 of ROUND_SMALL,
        # country IRL, decides it with the bin cedar. The run gave alder.
        id = self.all[1]["id"]
        self.assertEqual(right_bin(id), "cedar")
        self.ran("small", 1)
        self.corrected("small", 1)
        run = self.runs("small", 1)[id]
        self.assertEqual(self.imported()[run], [correction("cedar", policy.clause_text(ROUND_SMALL[1]))])

    def test_the_reason_is_the_clause_that_decides_a_notice_that_fits_two(self):
        # Under LARGE, a notice of kind 2 (Norway, no value) fits clause 3 (Norway to maple)
        # and clause 8 (a missing value to birch). Clause 3 comes first and decides it. The run
        # gave birch, the bin of clause 8.
        id = self.all[2]["id"]
        self.assertEqual(right_bin(id, "large"), "maple")
        self.loom.answer = lambda question, n: ("delivered", bin_json("birch"))
        self.ran("large", 1)
        self.corrected("large", 1)
        run = self.runs("large", 1)[id]
        self.assertEqual(self.imported()[run], [correction("maple", policy.clause_text(LARGE[2]))])

    def test_a_notice_of_the_default_clause_gets_the_text_of_the_default_clause(self):
        # Notice 4 of the file is of kind 3, services from Norway with a value: no clause of
        # ROUND_SMALL but the default one fits it. The run gave maple.
        id = self.all[3]["id"]
        self.assertEqual(right_bin(id), "alder")
        self.loom.answer = lambda question, n: ("delivered", bin_json("maple"))
        self.ran("small", 1)
        self.corrected("small", 1)
        run = self.runs("small", 1)[id]
        self.assertEqual(self.imported()[run], [correction("alder", policy.clause_text(ROUND_SMALL[3]))])

    def test_a_right_bin_gets_an_accept(self):
        self.loom.answer = lambda question, n: ("delivered", bin_json(right_bin(notice_id(question))))
        self.ran("small", 1)
        self.corrected("small", 1)
        imported = self.imported()
        self.assertEqual(sorted(imported), sorted(self.runs("small", 1).values()))
        for run, records in imported.items():
            self.assertEqual(records, [ACCEPT], f"the run {run} gave the right bin")

    def test_each_run_gets_one_import_with_its_own_records(self):
        # Every second run gives the right bin, and the others the next bin of BINS.
        def answer(question, n):
            right = right_bin(notice_id(question))
            return "delivered", bin_json(right if n % 2 == 0 else BINS[(BINS.index(right) + 1) % 4])

        self.loom.answer = answer
        self.ran("small", 1)
        self.corrected("small", 1)
        imported = self.imported()
        runs = self.runs("small", 1)
        self.assertEqual(len(self.loom.imports), BATCH)
        for i in self.loom.imports:
            self.assertEqual(i["home"], self.store("small"))
        for n, id in enumerate(self.ids(1, 150)):
            kinds = [r["kind"] for r in imported[runs[id]]]
            self.assertEqual(kinds, ["accept" if n % 2 == 0 else "correction"], f"the records of {id}")

    def test_a_run_with_no_answer_gets_no_record(self):
        # Five runs with no answer: three that are not delivered, one delivered with no bin.json,
        # and one whose bin.json is not JSON. The other 145 gave alder.
        def answer(question, n):
            if n < 3:
                return "abandoned", None
            return {3: ("delivered", None), 4: ("delivered", "{not json")}.get(n, ("delivered", bin_json("alder")))

        self.loom.answer = answer
        self.ran("small", 1)
        self.corrected("small", 1)
        runs = self.runs("small", 1)
        no_answer = [runs[id] for id in self.ids(1, 5)]
        self.assertEqual(sorted(self.imported()), sorted(runs[id] for id in self.ids(6, 150)))
        for run in no_answer:
            self.assertNotIn(run, self.imported())

    def test_a_second_call_stores_only_the_records_that_are_new(self):
        self.ran("small", 1)
        self.corrected("small", 1)
        self.assertEqual(len(self.loom.imports), BATCH)
        self.loom.imports.clear()
        self.corrected("small", 1)
        self.assertEqual(self.loom.imports, [], "a second call imported records again")

    def test_a_call_that_stopped_is_stored_whole_by_the_next_call(self):
        # The 41st import fails, and the kernel stores none of its records. The next call stores
        # the runs that are not stored, and each run once.
        self.ran("small", 1)
        self.loom.fail_import_at = 40
        self.correct("small", 1)
        first = [i["run"] for i in self.loom.imports]
        self.assertLess(len(first), BATCH, "precondition: the first call stored the records of every run")
        self.corrected("small", 1)
        self.assertEqual(sorted(self.imported()), sorted(self.runs("small", 1).values()))

    def test_a_stored_run_is_marked_in_the_file_of_the_round(self):
        self.ran("small", 1)
        self.corrected("small", 1)
        printed = {i["run"]: i["ids"] for i in self.loom.imports}
        for r in self.kept("small", 1)["results"]:
            self.assertEqual(r.get("feedback"), printed[r["run"]], f"the mark of the run of {r['id']}")

    def test_a_run_marked_as_stored_gets_no_import(self):
        self.ran("small", 1)
        kept = self.kept("small", 1)
        marked = kept["results"][0]["run"]
        kept["results"][0]["feedback"] = ["f-900"]
        self.round_file("small", 1).write_text(json.dumps(kept))
        self.corrected("small", 1)
        self.assertNotIn(marked, self.imported())
        self.assertEqual(len(self.loom.imports), BATCH - 1)


class TheRecordsWaitForACompleteRound(Corrections):
    def test_a_round_that_is_not_complete_is_refused(self):
        self.loom.stop_at = 60
        with self.assertRaises(KeyboardInterrupt):
            self.round("small", 1)
        # Precondition of the scenario: the file of round 1 holds results for 60 notices.
        self.assertEqual([r["id"] for r in self.kept("small", 1)["results"] if r.get("run")], self.ids(1, 60))
        before = self.round_file("small", 1).read_text()
        self.assert_refused(self.correct("small", 1), r"\b90\b")
        self.assertEqual(self.round_file("small", 1).read_text(), before)

    def test_a_result_with_no_run_counts_as_missing(self):
        # Three results whose loom start failed, as run_notice keeps them: the run null.
        self.ran("small", 1)
        kept = self.kept("small", 1)
        for r in kept["results"][10:13]:
            r.update(run=None, status="not started", bin=None)
        self.round_file("small", 1).write_text(json.dumps(kept))
        self.assert_refused(self.correct("small", 1), r"\b3\b")

    def test_a_round_that_never_ran_is_refused(self):
        self.assert_refused(self.correct("small", 1), r"(?i)\bround\s*1\b")


class NoRunOutsideARoundGetsAFeedbackRecord(Corrections):
    def test_the_final_batch_is_no_round(self):
        # Round 1 is complete, so a correct that took final for a round would have records to store.
        self.ran("small", 1)
        self.assert_refused(self.correct("small", "final"), r"\bfinal\b")


# The tests of the distiller run of a round (slice S10). They fix these forms for the code and
# for later slices:
#
# - The command is distill <policy> <n>. It starts one run with loom start workflows/recall
#   tender-sort --slot recall=lessons --prompt "<text>" in the store of the rounds of the
#   policy, and serves it with loom serve --drain. The project artifact is lessons in the store
#   of each policy, and no argument of the start holds the name of the policy (design A7). The text is one sentence that names the
#   size limit as "<limit> words" and holds no hint on the policy (design A11). The limit is
#   policy.size_limit of the texts of the clauses of DATA/large.json.
# - It reads each draft of the waiting run through loom: the newest revision of
#   lessons (loom artifact show), or the file that the last line "artifact lessons.json
#   (distill)" of loom status <run> names. The stand-in answers both, and loom artifact list
#   lessons.
# - It answers the gate with loom answer <run> approve, or loom answer <run> revise --comment
#   "<text>", where the text names the count of the draft and the limit as numbers.
# - It writes into the file of the round: "drafts", the list of the word counts of the drafts
#   of the run, in their order; "revision", the number of the revision of lessons that
#   the approved draft is, an int, and absent or null when no draft was approved; and "closed",
#   a text that holds "approved" after an approve, "earlier lessons" after a third draft over
#   the limit, and "no correction" for a round with no correction. A round that the distiller
#   run left open has "closed" absent or null.
# - The records of a round are stored when each result with a bin holds the key feedback
#   (slice S9). A result with no bin needs no record.

# A canned large policy whose clause texts hold 190 words together, so that its size limit is
# 400, the limit of the scenarios: twice 190 is 380, rounded up to the next 50. Clause 1 names
# 171 countries: "A notice whose country is" (5 words), 170 values with a comma, "or", the last
# value, and "goes to birch." (3 words), 180 words. The default clause has 10 words.
LIMIT_400 = [clause("birch", is_("country", *[f"C{i:03d}" for i in range(171)])), clause("alder")]
LIMIT = 400
# The size limit of LARGE: its ten clause texts hold 97 words, twice that is 194, rounded up to 200.
LARGE_LIMIT = 200


def lessons_draft(*counts):
    """The text of a draft lessons.json of the recall workflow with one lesson for each count: a
    lesson whose text has count words.

    The other fields of each lesson, its links and its entries of set_aside hold words too, so
    that only a count of the lesson texts gives the sum of counts.
    """
    lessons = [{"id": f"lesson-{n}", "observed": words(60), "why": words(60), "scope": "tender-sort",
                "records": [f"f-{n}"], "text": words(count), "expects": words(30)}
               for n, count in enumerate(counts, 1)]
    return json.dumps({"lessons": lessons, "links": [{"record": "f-90", "lesson": "lesson-1"}],
                       "set_aside": [{"record": "f-91", "reason": words(80)}]}, indent=2)


def drafts_of(*runs):
    """The drafts of the stand-in: runs[r][n] holds the lesson counts of draft n of the recall run r,
    a tuple, or None for a step distill that ends with no draft."""
    def drafts(run, n):
        counts = runs[run][n]
        return None if counts is None else lessons_draft(*counts)
    return drafts


class Distills(Corrections):
    """The command distill on rounds that the Loom stand-in ran and correct stored (class Corrections).

    The data folder holds LIMIT_400 as large.json, so the size limit is 400. Each tender run
    gives alder unless a test sets another answer, so a round has corrections.
    """

    def setUp(self):
        super().setUp()
        self.use_large(LIMIT_400)
        self.loom.drafts = drafts_of(*[[(310,)]] * 10)

    def use_large(self, clauses):
        (self.data / "large.json").write_text(json.dumps({"name": "large", "clauses": clauses}))

    def distill(self, name, n):
        return self.command("distill", name, str(n))

    def distilled(self, name, n):
        """Run distill n of the policy name, which must pass. Return its output."""
        result = self.distill(name, n)
        self.assertEqual(result.code, 0, f"distill {name} {n} failed:\n{result.err}\n{result.out}")
        return result.out

    def taught(self, name, n):
        """Run round n of the policy name and store its records, so that it waits for its distiller run."""
        self.ran(name, n)
        self.corrected(name, n)

    def distilled_rounds(self, name, last):
        """Run, correct and distill the rounds 1 to last of the policy name. Forget their starts and answers."""
        for n in range(1, last + 1):
            self.taught(name, n)
            self.distilled(name, n)
        self.loom.starts.clear()
        self.loom.refused.clear()
        self.loom.answers.clear()

    def recall_starts(self):
        return [s for s in self.loom.starts if s["kind"] == "recall"]

    def one_recall_start(self):
        starts = self.recall_starts()
        self.assertEqual(len(starts), 1, f"not one start of the recall workflow: {[s['args'] for s in starts]}")
        return starts[0]

    def answered(self):
        """The answers of the gate, as (run, answer)."""
        return [(a["run"], a["answer"]) for a in self.loom.answers]

    def comments(self):
        return [a["comment"] for a in self.loom.answers]

    def closed(self, name, n):
        """The closed mark of round n of the policy name, "" for none."""
        return self.kept(name, n).get("closed") or ""

    def assert_round_1_open(self):
        """Round 1 of the policy small has no closed mark, and round 2 is refused for it with no start."""
        self.assertEqual(self.closed("small", 1), "")
        self.loom.starts.clear()
        refused = self.round("small", 2)
        self.assertNotEqual(refused.code, 0, f"round 2 ran after a round 1 that is open:\n{refused.out}")
        self.assertRegex(refused.err, r"(?i)\bround\s*1\b")
        self.assertEqual(self.loom.starts, [], "a refused round started runs")


class TheDistillerRunOfARoundStatesTheSizeLimit(Distills):
    # Scenario: The start names the limit (spec policy-rounds of the change
    # migrate-workflows-to-manifests): loom start workflows/recall tender-sort --slot
    # recall=lessons --prompt "<text>".
    def test_the_start_names_the_limit(self):
        # Precondition: the canned large policy has the limit of the scenario.
        self.assertEqual(policy.size_limit([policy.clause_text(c) for c in LIMIT_400]), LIMIT)
        self.taught("small", 1)
        self.distilled("small", 1)
        start = self.one_recall_start()
        self.assertEqual(start["args"][:5], ["workflows/recall", "tender-sort", "--slot", LESSONS_SLOT, "--prompt"])
        self.assertEqual(start["home"], self.store("small"))
        self.assertEqual(start["question"], "tender-sort")
        self.assertEqual(start["slots"], [LESSONS_SLOT])
        self.assertEqual(len(start["prompts"]), 1, f"not one --prompt: {start['args']}")
        self.assertRegex(start["prompts"][0], rf"\b{LIMIT} words\b")

    def test_the_limit_comes_from_the_large_policy(self):
        # With LARGE as the large policy, the limit is 200, and the prompt names it.
        self.use_large(LARGE)
        self.loom.drafts = drafts_of([(150,)])
        self.taught("small", 1)
        self.distilled("small", 1)
        prompt = self.one_recall_start()["prompts"][0]
        self.assertRegex(prompt, rf"\b{LARGE_LIMIT} words\b")
        self.assertNotRegex(prompt, rf"\b{LIMIT}\b")

    def test_the_prompt_is_one_sentence_with_no_hint_on_the_policy(self):
        # Design A11: the --prompt holds one sentence, the size limit, and no hint on the policy.
        self.taught("small", 1)
        self.distilled("small", 1)
        prompt = self.one_recall_start()["prompts"][0].strip()
        self.assertEqual(len(re.findall(r"[.!?](?:\s|$)", prompt)), 1, f"not one sentence: {prompt!r}")
        for word in ("small", *BINS, "contract", "country", "value-eur", "works", "IRL"):
            self.assertNotIn(word, prompt, f"the prompt names {word}: {prompt!r}")

    def test_the_distiller_run_of_the_large_policy_gets_no_policy_name(self):
        # Spec policy-rounds, "The name of the lessons names no policy". LIMIT_400 sends every
        # notice of the round tests to alder, so birch is wrong for each run.
        self.loom.answer = lambda question, n: ("delivered", bin_json("birch"))
        self.taught("large", 1)
        self.distilled("large", 1)
        start = self.one_recall_start()
        self.assertEqual(start["home"], self.store("large"))
        self.assertEqual(start["slots"], [LESSONS_SLOT])
        for arg in start["args"]:
            self.assertNotIn("large", arg, f"the start of the distiller run names the policy: {start['args']}")

    def test_a_round_whose_records_are_not_stored_is_refused(self):
        self.ran("small", 1)
        result = self.distill("small", 1)
        self.assertNotEqual(result.code, 0, f"distill took a round with no stored records:\n{result.out}")
        self.assertRegex(result.err, r"(?i)\brecords?\b")
        self.assertEqual(self.recall_starts(), [])

    def test_a_round_with_one_run_not_stored_is_refused(self):
        self.taught("small", 1)
        kept = self.kept("small", 1)
        del kept["results"][7]["feedback"]
        self.round_file("small", 1).write_text(json.dumps(kept))
        result = self.distill("small", 1)
        self.assertNotEqual(result.code, 0, "distill took a round with a run whose records are not stored")
        self.assertEqual(self.recall_starts(), [])

    def test_a_run_with_no_answer_needs_no_record(self):
        # Three runs gave no answer, so correct stored no record for them, and the round is stored.
        self.loom.answer = lambda question, n: ("abandoned", None) if n < 3 else ("delivered", bin_json("alder"))
        self.taught("small", 1)
        self.distilled("small", 1)
        self.one_recall_start()

    # Scenario: A round with no correction needs no distiller run. A guard test: the change
    # migrate-workflows-to-manifests keeps its behaviour.
    def test_a_round_with_no_correction_needs_no_distiller_run(self):
        self.distilled_rounds("small", 3)
        self.loom.answer = lambda question, n: ("delivered", bin_json(right_bin(notice_id(question))))
        self.taught("small", 4)
        self.distilled("small", 4)
        self.assertEqual(self.recall_starts(), [])
        self.assertEqual(self.loom.answers, [])
        self.assertRegex(self.closed("small", 4), r"(?i)\bno correction\b")
        self.ran("small", 5)


class TheScriptAnswersTheReviewGateByTheSizeLimit(Distills):
    def test_a_draft_under_the_limit_is_approved(self):
        self.taught("small", 1)
        self.distilled("small", 1)
        run = self.one_recall_start()["run"]
        self.assertEqual(self.answered(), [(run, "approve")])
        kept = self.kept("small", 1)
        self.assertEqual(kept.get("drafts"), [310])
        self.assertEqual(kept.get("revision"), 1)
        self.assertRegex(self.closed("small", 1), r"(?i)\bapproved\b")

    def test_only_the_lesson_texts_count(self):
        # Lessons of 250 and 140 words: 390, under the limit. The whole draft holds far more words.
        self.loom.drafts = drafts_of([(250, 140)])
        self.assertGreater(len(lessons_draft(250, 140).split()), LIMIT, "precondition: the draft holds few words")
        self.taught("small", 1)
        self.distilled("small", 1)
        self.assertEqual([a for _, a in self.answered()], ["approve"])
        self.assertEqual(self.kept("small", 1).get("drafts"), [390])

    def test_a_draft_at_the_limit_is_approved(self):
        self.loom.drafts = drafts_of([(200, 200)])
        self.taught("small", 1)
        self.distilled("small", 1)
        self.assertEqual([a for _, a in self.answered()], ["approve"])
        self.assertEqual(self.kept("small", 1).get("drafts"), [400])

    def test_a_draft_over_the_limit_goes_back(self):
        # The first draft holds lessons of 300 and 220 words: 520. The second holds 310.
        self.loom.drafts = drafts_of([(300, 220), (310,)])
        self.taught("small", 1)
        self.distilled("small", 1)
        run = self.one_recall_start()["run"]
        self.assertEqual(self.answered(), [(run, "revise"), (run, "approve")])
        self.assertRegex(self.comments()[0], r"\b520\b")
        self.assertRegex(self.comments()[0], rf"\b{LIMIT}\b")

    def test_a_draft_one_word_over_the_limit_goes_back(self):
        self.loom.drafts = drafts_of([(201, 200), (310,)])
        self.taught("small", 1)
        self.distilled("small", 1)
        self.assertEqual([a for _, a in self.answered()], ["revise", "approve"])
        self.assertRegex(self.comments()[0], r"\b401\b")

    def test_the_file_holds_each_draft_and_the_revision_of_the_approved_one(self):
        # Draft 1 of 520 words is revision 1 of lessons, and draft 2 of 310 words is revision 2.
        self.loom.drafts = drafts_of([(300, 220), (310,)])
        self.taught("small", 1)
        self.distilled("small", 1)
        kept = self.kept("small", 1)
        self.assertEqual(kept.get("drafts"), [520, 310])
        self.assertEqual(kept.get("revision"), 2)
        self.assertRegex(self.closed("small", 1), r"(?i)\bapproved\b")

    def test_the_revision_of_a_later_round_follows_the_earlier_ones(self):
        # Round 1 approves its first draft, revision 1. In round 2 the first draft, revision 2, is
        # over the limit, and the second, revision 3, is approved.
        self.loom.drafts = drafts_of([(310,)], [(300, 220), (310,)])
        self.distilled_rounds("small", 1)
        self.taught("small", 2)
        self.distilled("small", 2)
        kept = self.kept("small", 2)
        self.assertEqual(kept.get("drafts"), [520, 310])
        self.assertEqual(kept.get("revision"), 3)

    def test_an_approved_round_lets_the_next_round_run(self):
        self.taught("small", 1)
        self.distilled("small", 1)
        self.loom.starts.clear()
        self.ran("small", 2)
        self.assertEqual(len(self.loom.starts), BATCH)


class ARoundKeepsTheEarlierLessonsWhenTheThirdDraftIsOverTheLimit(Distills):
    def test_three_drafts_over_the_limit_close_the_round_with_the_earlier_lessons(self):
        # Drafts of 520 (300 + 220), 470 (250 + 220) and 430 (230 + 200) words.
        self.loom.drafts = drafts_of([(300, 220), (250, 220), (230, 200)])
        self.taught("small", 1)
        self.distilled("small", 1)
        run = self.one_recall_start()["run"]
        self.assertEqual(self.answered(), [(run, "revise")] * 3)
        for comment, count in zip(self.comments(), (520, 470, 430)):
            self.assertRegex(comment, rf"\b{count}\b")
            self.assertRegex(comment, rf"\b{LIMIT}\b")
        # The kernel abandons the run, so none of its revisions counts: no new lessons.
        self.assertEqual(self.loom.runs[run]["status"], "abandoned")
        kept = self.kept("small", 1)
        self.assertEqual(kept.get("drafts"), [520, 470, 430])
        self.assertIsNone(kept.get("revision"))
        self.assertRegex(self.closed("small", 1), r"(?i)\bearlier lessons\b")

    def test_a_round_that_kept_the_earlier_lessons_lets_the_next_round_run(self):
        # No round closed as approved, so round 2 runs with no slot (spec policy-rounds, "The lessons
        # are bound only after an approved round"): with the slot the kernel refuses each start.
        self.loom.drafts = drafts_of([(300, 220), (250, 220), (230, 200)])
        self.taught("small", 1)
        self.distilled("small", 1)
        self.loom.starts.clear()
        self.ran("small", 2)
        self.assert_no_slot(BATCH, self.store("small"))
        self.assertEqual(len(self.loom.starts), BATCH)


class ADistillerRunThatGivesNoDraftLeavesTheRoundOpen(Distills):
    def assert_open(self, result, run):
        """distill exited with an error that names run and its status, and round 1 stays open."""
        self.assertNotEqual(result.code, 0, f"distill passed on a run with no draft:\n{result.out}")
        self.assertIn(run, result.err)
        self.assertRegex(result.err, r"\babandoned\b")
        self.assertEqual(self.closed("small", 1), "")
        self.loom.starts.clear()
        refused = self.round("small", 2)
        self.assertNotEqual(refused.code, 0, f"round 2 ran after a round 1 that is open:\n{refused.out}")
        self.assertRegex(refused.err, r"(?i)\bround\s*1\b")
        self.assertEqual(self.loom.starts, [], "a refused round started runs")

    def test_a_run_that_ends_as_invalid_leaves_the_round_open(self):
        self.loom.drafts = drafts_of([None])
        self.taught("small", 1)
        result = self.distill("small", 1)
        self.assert_open(result, self.one_recall_start()["run"])
        self.assertEqual(self.loom.answers, [])

    def test_a_run_that_ends_after_a_revise_leaves_the_round_open(self):
        self.loom.drafts = drafts_of([(300, 220), None])
        self.taught("small", 1)
        result = self.distill("small", 1)
        run = self.one_recall_start()["run"]
        self.assertEqual(self.answered(), [(run, "revise")])
        self.assert_open(result, run)

    def test_a_later_call_starts_a_new_run(self):
        self.loom.drafts = drafts_of([None], [(310,)])
        self.taught("small", 1)
        self.distill("small", 1)
        first = self.one_recall_start()["run"]
        self.loom.starts.clear()
        self.distilled("small", 1)
        second = self.one_recall_start()["run"]
        self.assertNotEqual(second, first)
        self.assertEqual(self.answered(), [(second, "approve")])
        self.assertRegex(self.closed("small", 1), r"(?i)\bapproved\b")


class ADistillerRunThatStoppedGoesOn(Distills):
    def test_a_stop_during_the_review_loses_no_run(self):
        # A person stops the script at the gate of the first draft, 310 words, before it is answered.
        self.taught("small", 1)
        self.loom.stop_at_answer = True
        with self.assertRaises(KeyboardInterrupt):
            self.distill("small", 1)
        run = self.one_recall_start()["run"]
        # Precondition of the scenario: the file of round 1 names the distiller run, which waits at
        # its gate with one draft, and nobody answered the gate.
        self.assertIn(run, self.round_file("small", 1).read_text())
        self.assertEqual(self.loom.runs[run]["status"], "waiting")
        self.assertEqual(len(self.loom.runs[run]["drafts"]), 1)
        self.assertEqual(self.loom.answers, [])
        self.loom.starts.clear()
        self.distilled("small", 1)
        self.assertEqual(self.recall_starts(), [], "distill started a new distiller run")
        self.assertEqual(self.answered(), [(run, "approve")])
        self.assertRegex(self.closed("small", 1), r"(?i)\bapproved\b")


class ADraftThatTheScriptCannotCountLeavesTheRoundOpen(Distills):
    def refused_draft(self, text):
        """Run round 1 to a distiller run whose first draft is text, and run distill small 1, which must
        fail with the run waiting at its gate, no answer, and round 1 open. Return its errors."""
        self.loom.drafts = lambda run, n: text
        self.taught("small", 1)
        result = self.distill("small", 1)
        run = self.one_recall_start()["run"]
        self.assertNotEqual(result.code, 0, f"distill took a draft that it cannot count:\n{result.out}")
        self.assertEqual(self.loom.answers, [], "distill answered the gate of a draft that it cannot count")
        # The scenario: the distiller run waits at its gate with the draft.
        self.assertEqual(self.loom.runs[run]["status"], "waiting")
        self.assert_round_1_open()
        return result.err

    def test_a_draft_with_a_lesson_with_no_text_is_refused(self):
        draft = json.loads(lessons_draft(150, 150))
        del draft["lessons"][1]["text"]
        err = self.refused_draft(json.dumps(draft))
        self.assertRegex(err, r"(?i)\blesson 2\b")

    def test_a_draft_that_is_not_json_is_refused(self):
        err = self.refused_draft('{"lessons": [{"id": "lesson-1", "text": "Works go')
        self.assertRegex(err, r"\bJSON\b")

    def test_a_draft_with_no_list_of_lessons_is_refused(self):
        err = self.refused_draft(json.dumps({"lessons": {"lesson-1": words(150)}, "links": [], "set_aside": []}))
        self.assertRegex(err, r"(?i)\blist\b")


class ARoundGoesOnAfterAFailedStartAndTheRecordsStopAtAFailedCall(Distills):
    def test_a_failed_start_leaves_the_notice_for_the_next_call(self):
        # The start of notice 5 of batch 1 fails. The spec fixes no exit code of the round.
        failed = self.ids(5, 5)[0]
        self.loom.fail_start_at = 4
        out = self.round("small", 1).out
        # Precondition of the scenario: loom start failed for that notice, once.
        self.assertEqual([notice_id(q) for q in self.loom.failed_starts], [failed])
        lines = [line for line in out.splitlines() if failed in line and "FAILED" in line]
        self.assertTrue(lines, f"no line names {failed} with FAILED in:\n{out}")
        self.assertEqual(self.started_ids(), self.ids(1, 4) + self.ids(6, 150))
        self.loom.starts.clear()
        self.round("small", 1)
        self.assertEqual(self.started_ids(), [failed])

    def test_a_failed_import_stops_the_records(self):
        self.ran("small", 1)
        self.loom.fail_import_at = 40
        result = self.correct("small", 1)
        # Precondition of the scenario: loom feedback import failed for one run of round 1.
        self.assertEqual(len(self.loom.failed_imports), 1)
        self.assertNotEqual(result.code, 0, f"correct passed after a failed import:\n{result.out}")
        self.assertIn(self.loom.failed_imports[0], result.err)
        self.assertEqual(self.loom.import_calls, 41, "correct called loom feedback import after the failed one")

    def test_a_failed_answer_leaves_the_round_open(self):
        self.taught("small", 1)
        self.loom.fail_answer = True
        result = self.distill("small", 1)
        run = self.one_recall_start()["run"]
        self.assertNotEqual(result.code, 0, f"distill passed after a failed answer:\n{result.out}")
        self.assertIn(run, result.err)
        self.assertEqual(self.loom.answers, [], "precondition: the stand-in took no answer")
        self.assert_round_1_open()


class ARunThatDidNotEndStopsTheCommand(Rounds):
    def assert_stopped(self, result, run, notice):
        """The round exited with an error that names run, started no run after the one of notice 5 of
        batch 1, and its file holds no result for that notice."""
        self.assertNotEqual(result.code, 0, f"the round went on after a run that did not end:\n{result.out}")
        self.assertIn(run, result.err)
        self.assertEqual(self.started_ids(), self.ids(1, 5), "the round started runs after a run that did not end")
        results = [r["id"] for r in self.kept("small", 1)["results"]]
        self.assertNotIn(notice, results, "the file of the round keeps a result for a run that did not end")

    def test_a_run_that_is_still_ready_stops_the_round(self):
        # The run of notice 5 of batch 1 is still ready after loom serve --drain.
        notice = self.ids(5, 5)[0]
        self.loom.answer = lambda question, n: ("ready", None) if n == 4 else ("delivered", bin_json("alder"))
        result = self.round("small", 1)
        start = self.loom.starts[4]
        # Precondition of the scenario: that run is the run of notice 5, and it is still ready.
        self.assertEqual(notice_id(start["question"]), notice)
        self.assertEqual(self.loom.runs[start["run"]]["status"], "ready")
        self.assert_stopped(result, start["run"], notice)
        self.assertRegex(result.err, r"\bready\b")

    def test_a_run_whose_status_cannot_be_read_stops_the_round(self):
        # The stand-in numbers its runs in order from r-000001, so the run of notice 5 is r-000005.
        notice = self.ids(5, 5)[0]
        self.loom.fail_status.add("r-000005")
        result = self.round("small", 1)
        start = self.loom.starts[4]
        # Precondition: that run is the run of notice 5.
        self.assertEqual((notice_id(start["question"]), start["run"]), (notice, "r-000005"))
        self.assert_stopped(result, start["run"], notice)


class ADistillerRunWhoseStatusCannotBeReadIsKept(Distills):
    def test_a_failed_status_starts_no_second_distiller_run(self):
        # A person stops the script at the gate of the first draft, so the file of round 1 names
        # the distiller run, which waits at its gate.
        self.taught("small", 1)
        self.loom.stop_at_answer = True
        with self.assertRaises(KeyboardInterrupt):
            self.distill("small", 1)
        run = self.one_recall_start()["run"]
        # Precondition of the scenario: the file of round 1 names the distiller run.
        self.assertIn(run, self.round_file("small", 1).read_text())
        self.loom.starts.clear()
        self.loom.fail_status.add(run)
        result = self.distill("small", 1)
        self.assertNotEqual(result.code, 0, f"distill passed when the status of its run cannot be read:\n{result.out}")
        self.assertIn(run, result.err)
        self.assertEqual(self.recall_starts(), [], "distill started a second distiller run")
        self.assertIn(run, self.round_file("small", 1).read_text(), "the file of round 1 no longer names the run")
        self.assertEqual(self.loom.answers, [])
        self.assert_round_1_open()


# The tests of the final passes and the probes (slice S11). They fix these forms for the code and
# for slice S12 (report):
#
# - The commands are final <policy> <kind> and probes <policy> <kind>, where <kind> is base or
#   recall. The store of the kind base is policy.STORES / <policy> / "base". The store of the kind
#   recall is the store of the rounds, policy.STORES / <policy> / "rounds" (design A6). A run of
#   the kind base starts with no --slot, and a run of the kind recall with
#   --slot recall=lessons once a round closed as approved, and with no slot before
#   (design A7). Each command builds loom into the store of its kind.
# - The file of the final pass of a kind is <store of the kind>/passes/final-<kind>.json, in the
#   form of the file of a round with no "round" and no "closed": "policy", "kind", "slot" (null or
#   "recall=lessons"), and "results", one object for each notice of the final batch that
#   has a result, with "id", "run", "status" and "bin" as in a round. The pass keeps each result at
#   once, and a second call runs only the notices with no result with a run. It is complete when it
#   holds a result with a run for each of the 500 notices. It prints its score as a round does.
# - final <policy> recall refuses while round 6 never ran or is not closed. final <policy> base
#   waits for no round: the spec names the wait only for the pass with lessons, and the pass with
#   no lessons runs in a store that no distiller reads.
# - The file of the probes of a kind is <store of the kind>/passes/probes-<kind>.json: "policy",
#   "kind", "slot", "probes", and "results", one object for each twin that has a result, in the
#   form of a result of a round with the id of the twin as "id". Only the twins run in a probe
#   pass. The bin of the notice of a probe is the bin of its result in the final pass of the kind.
# - A probe in "probes" is one JSON object: "notice", the id of the notice of the final batch;
#   "twin", the id of its twin; "clause", the number of the clause that decides the notice,
#   counted from 1; "condition", the number of the condition of that clause that the twin breaks,
#   counted from 1; "field", the field of that condition; "value", the value of that field in the
#   twin; "bin", the right bin of the notice; "twin_bin", the right bin of the twin. The list is in
#   the order of the clauses, then of their conditions, then of the notices file.
# - The question of the run of a twin has the form of the question of a round: the id of the
#   twin, and the title, the text and the fields of its notice with "value" in "field". The id of
#   a twin is no id of the notices file and no id of another twin.
# - probes prints one line "<right> of <probes> probes ... right": the probes that count as right,
#   whose notice got its right bin in the final pass of the kind and whose twin got its right bin
#   in the probe pass.

PROBES_LINE = re.compile(r"\b(\d+) of (\d+) probes\b[^\n]*\bright\b")


def distinct(notices):
    """Give each notice a title and a text of its own, so that a twin shows whose copy it is."""
    for i, n in enumerate(notices, 1):
        n["title"] = f"{words(5)} lot {i}"
        n["text"] = f"{words(35)} reference {i}"
    return notices


def with_fields(change):
    """The notices of round_notices() with change(i, fields) applied to the fields of notice i, counted from 0."""
    notices = round_notices()
    for i, n in enumerate(notices):
        change(i, n["fields"])
    return notices


class Finals(Rounds):
    """The commands final and probes on the stores of the Loom stand-in (class Rounds).

    The data folder holds ROUND_SMALL as small.json, LARGE as large.json and round_notices(), each
    with a title and a text of its own, as the notices file, unless a test writes others.

    Under ROUND_SMALL the final batch, the notices 901 to 1,400, starts with a notice of kind 0.
    Clause 1 (contract works) decides the notices of kind 0, clause 2 (country IRL) those of kind 1
    and clause 3 (value-eur missing) those of kind 2. The most common contract of the file other
    than works is services (1,050 notices), the most common country other than IRL is NOR (1,050),
    and the median value-eur is 75,000 (700 of the 1,050 values). Each twin is then services from
    Norway with a value, whose right bin is alder, so each clause gets five probes: 15 in all.
    """

    def setUp(self):
        super().setUp()
        self.use_notices(round_notices())

    def use_notices(self, notices):
        self.all = distinct(notices)
        self.notices.write_text(json.dumps(self.all))

    def use_policy(self, name, clauses):
        (self.data / f"{name}.json").write_text(json.dumps({"name": name, "clauses": clauses}))

    def kind_store(self, name, kind):
        return self.store(name) if kind == "recall" else self.stores / name / "base"

    def final(self, name, kind):
        return self.command("final", name, kind)

    def finished(self, name, kind):
        """Run the final pass of kind for the policy name, which must pass. Return its output."""
        result = self.final(name, kind)
        self.assertEqual(result.code, 0, f"final {name} {kind} failed:\n{result.err}\n{result.out}")
        return result.out

    def probes(self, name, kind):
        return self.command("probes", name, kind)

    def probed(self, name, kind):
        """Run the probes of kind for the policy name, which must pass. Return its output."""
        result = self.probes(name, kind)
        self.assertEqual(result.code, 0, f"probes {name} {kind} failed:\n{result.err}\n{result.out}")
        return result.out

    def pass_file(self, name, kind, what):
        """The file of the pass what, final or probes, of kind for the policy name."""
        path = self.kind_store(name, kind) / "passes" / f"{what}-{kind}.json"
        self.assertTrue(path.is_file(), f"no file of the pass {what} {kind} at {path}")
        return json.loads(path.read_text())

    def with_run(self, name, kind, what):
        """The ids of the results with a run in the file of the pass what of kind."""
        return [r["id"] for r in self.pass_file(name, kind, what)["results"] if r.get("run")]

    def built(self, name, kind="base"):
        """Run the final pass of kind, then the probes of kind, which must pass. For recall, run and
        close the six rounds first. Return the probes of the file, the questions of the twins by
        their id, and the output of probes. self.loom.starts then holds the starts of probes only."""
        if kind == "recall":
            self.closed_rounds(name, 6)
        self.finished(name, kind)
        self.loom.starts.clear()
        out = self.probed(name, kind)
        twins = {}
        for s in self.loom.starts:
            question = json.loads(s["question"])
            twins[question["id"]] = question
        return self.pass_file(name, kind, "probes")["probes"], twins, out

    def notice(self, id):
        found = [n for n in self.all if n["id"] == id]
        self.assertEqual(len(found), 1, f"the notices file holds {len(found)} notices with the id {id}")
        return found[0]

    def assert_one_field_differs(self, probe, twin):
        """twin is a copy of the notice of probe with only the field of probe changed, to its value."""
        own = self.notice(probe["notice"])
        field = probe["field"]
        self.assertEqual(set(twin), {"id", "title", "text", "fields"})
        self.assertNotIn(twin["id"], {n["id"] for n in self.all}, "a twin has the id of a notice of the file")
        self.assertEqual(twin["title"], own["title"])
        self.assertEqual(twin["text"], own["text"])
        self.assertEqual(set(twin["fields"]), set(own["fields"]))
        self.assertEqual({k: v for k, v in twin["fields"].items() if k != field},
                         {k: v for k, v in own["fields"].items() if k != field},
                         f"the twin {twin['id']} differs from {own['id']} in more than {field}")
        self.assertNotEqual(twin["fields"][field], own["fields"][field])
        self.assertEqual(twin["fields"][field], probe["value"])

    def probe_score(self, out, count):
        """The right probes of the line "<right> of <count> probes ... right" in out."""
        found = {int(right) for right, total in PROBES_LINE.findall(out) if int(total) == count}
        self.assertEqual(len(found), 1, f"not one count of right probes of {count} in:\n{out}")
        return found.pop()


class TheFinalBatchRunsOnceWithNoLessonsAndOnceWithTheLastLessons(Finals):
    def test_the_pass_with_no_lessons_runs_in_a_store_of_its_own(self):
        # No round ran: the pass with no lessons waits for no round.
        self.finished("small", "base")
        base = self.kind_store("small", "base")
        self.assertEqual(len(self.loom.starts), FINAL)
        for s in self.loom.starts:
            self.assertEqual(s["workflow"], "workflows/tender")
            self.assertEqual(s["home"], base)
            self.assertEqual(s["slots"], [], f"a run of the pass with no lessons starts with a slot: {s['args']}")
        self.assertEqual(self.started_ids(), self.ids(901, 1400))
        self.assertIn(base, [pathlib.Path(b) for b in self.builds])
        runs = {json.loads(s["question"])["id"]: s["run"] for s in self.loom.starts}
        kept = self.pass_file("small", "base", "final")
        self.assertEqual({r["id"]: r["run"] for r in kept["results"]}, runs)
        self.assertIsNone(kept.get("slot"))

    def test_the_pass_with_lessons_runs_in_the_store_of_the_rounds(self):
        # Round 6 is closed, and round 4 closed as approved: the only revision of the lessons that counts.
        self.closed_rounds("small", 6, [NO_CORRECTION, KEPT, NO_CORRECTION, APPROVED, KEPT, KEPT])
        self.finished("small", "recall")
        tried = self.tried()
        self.assertEqual(len(tried), FINAL)
        for s in tried:
            self.assertEqual(s["workflow"], "workflows/tender")
            self.assertEqual(s["home"], self.store("small"))
            self.assertEqual(s["slots"], [LESSONS_SLOT], f"a run of the pass with lessons starts with {s['args']}")
        self.assertEqual(len(self.loom.starts), FINAL)
        self.assertEqual(self.started_ids(), self.ids(901, 1400))
        runs = {json.loads(s["question"])["id"]: s["run"] for s in self.loom.starts}
        kept = self.pass_file("small", "recall", "final")
        self.assertEqual({r["id"]: r["run"] for r in kept["results"]}, runs)
        self.assertEqual(kept.get("slot"), LESSONS_SLOT)

    def test_the_pass_with_lessons_of_the_large_policy_names_no_policy(self):
        # Spec policy-rounds, "The name of the lessons names no policy": no argument of the start of
        # a run of a pass holds the name of the policy, but for the question, which holds the notice.
        self.closed_rounds("large", 6)
        self.finished("large", "recall")
        tried = self.tried()
        self.assertEqual(len(tried), FINAL)
        for s in tried:
            self.assertEqual(s["slots"], [LESSONS_SLOT], f"a run of the pass with lessons starts with {s['args']}")
            self.assertEqual(s["prompts"], [])
            self.assert_names_no_policy(s, "large")

    def test_the_pass_with_lessons_waits_for_the_last_round(self):
        self.closed_rounds("small", 5)
        self.ran("small", 6)
        self.loom.starts.clear()
        self.assert_refused(self.final("small", "recall"), r"(?i)\bround\s*6\b")

    def test_the_pass_with_lessons_waits_for_a_round_6_that_never_ran(self):
        self.closed_rounds("small", 5)
        self.assert_refused(self.final("small", "recall"), r"(?i)\bround\s*6\b")

    def test_a_pass_that_stopped_goes_on(self):
        self.loom.stop_at = self.loom.count + 200
        with self.assertRaises(KeyboardInterrupt):
            self.final("small", "base")
        # Precondition of the requirement: the file of the pass holds results for 200 notices.
        self.assertEqual(self.with_run("small", "base", "final"), self.ids(901, 1100))
        self.loom.starts.clear()
        out = self.finished("small", "base")
        self.assertEqual(self.started_ids(), self.ids(1101, 1400))
        self.assertEqual(sorted(self.with_run("small", "base", "final")), self.ids(901, 1400))
        self.assertEqual(self.score(out)[1], FINAL)
        self.loom.starts.clear()
        self.finished("small", "base")
        self.assertEqual(self.loom.starts, [], "a complete pass started runs again")

    def test_each_pass_prints_its_score_as_a_round_does(self):
        # 300 right bins, 198 wrong bins and 2 runs with no answer.
        def answer(question, n):
            right = right_bin(notice_id(question))
            if n < 300:
                return "delivered", bin_json(right)
            if n < 498:
                return "delivered", bin_json(BINS[(BINS.index(right) + 1) % 4])
            return "abandoned", None

        self.loom.answer = answer
        out = self.finished("small", "base")
        self.assertEqual(self.score(out), (300, FINAL, 2))


class AProbeIsAPairOfNoticesThatDifferInOneField(Finals):
    def test_only_one_field_of_the_twin_differs(self):
        probes, twins, _ = self.built("small")
        of_contract = [p for p in probes if p["field"] == "contract"]
        self.assertEqual(len(of_contract), 5)
        for p in of_contract:
            self.assertEqual(self.notice(p["notice"])["fields"]["contract"], "works")
            self.assertIn(p["twin"], twins, f"the twin {p['twin']} did not run")
            self.assert_one_field_differs(p, twins[p["twin"]])

    def test_each_twin_differs_from_its_notice_in_the_field_of_its_probe(self):
        probes, twins, _ = self.built("small")
        self.assertEqual(len(probes), 15)
        for p in probes:
            self.assert_one_field_differs(p, twins[p["twin"]])
        self.assertEqual(len({p["twin"] for p in probes}), len(probes), "two probes have the same twin id")

    def test_each_condition_gets_five_probes_in_the_order_of_the_file_and_the_default_clause_none(self):
        probes, _, _ = self.built("small")
        expected = [(clause, 1, field, self.all[i]["id"])
                    for clause, field, first in ((1, "contract", 900), (2, "country", 901), (3, "value-eur", 902))
                    for i in range(first, first + 20, 4)]
        self.assertEqual([(p["clause"], p["condition"], p["field"], p["notice"]) for p in probes], expected)

    def test_a_probe_names_its_clause_its_condition_its_value_and_both_right_bins(self):
        probes, _, _ = self.built("small")
        first = {p["clause"]: {k: v for k, v in p.items() if k != "twin"} for p in reversed(probes)}
        self.assertEqual(first, {
            1: {"notice": self.all[900]["id"], "clause": 1, "condition": 1, "field": "contract",
                "value": "services", "bin": "birch", "twin_bin": "alder"},
            2: {"notice": self.all[901]["id"], "clause": 2, "condition": 1, "field": "country",
                "value": "NOR", "bin": "cedar", "twin_bin": "alder"},
            3: {"notice": self.all[902]["id"], "clause": 3, "condition": 1, "field": "value-eur",
                "value": 75000, "bin": "maple", "twin_bin": "alder"},
        })

    def test_a_twin_with_the_same_right_bin_makes_no_probe(self):
        # Works and Ireland both go to birch. Notice 901 of the file, the first of the final batch,
        # is works from Ireland: clause 1 decides it, and its twin, services from Ireland, gets
        # birch from clause 2. So clause 1 tries the next notices that it decides, the notices
        # 905, 909, 913, 917 and 921 of the file (kind 0), whose twins are services from Norway
        # with a value: alder.
        self.use_policy("small", [
            clause("birch", is_("contract", "works")),
            clause("birch", is_("country", "IRL")),
            clause("maple", missing("value-eur")),
            clause("alder"),
        ])

        def change(i, f):
            if i == 900:
                f["country"] = "IRL"

        self.use_notices(with_fields(change))
        probes, _, _ = self.built("small")
        first = self.all[900]["id"]
        self.assertEqual([p["notice"] for p in probes if p["clause"] == 1],
                         [self.all[i]["id"] for i in range(904, 924, 4)])
        self.assertNotIn(first, [p["notice"] for p in probes])

    def test_a_notice_that_an_earlier_clause_decides_is_no_probe_of_a_later_clause(self):
        # Under ROUND_SMALL, notice 901 of the file, the first of the final batch, is works from
        # Ireland: clause 2 (country IRL) fits it, but clause 1 (works) decides it. Its copy from
        # Norway would go to birch, not cedar, so only the rule "decides" leaves it out of clause 2.
        def change(i, f):
            if i == 900:
                f["country"] = "IRL"

        self.use_notices(with_fields(change))
        probes, _, _ = self.built("small")
        self.assertEqual([p["notice"] for p in probes if p["clause"] == 2],
                         [self.all[i]["id"] for i in range(901, 921, 4)])
        self.assertEqual([p["notice"] for p in probes if p["clause"] == 1],
                         [self.all[i]["id"] for i in range(900, 920, 4)])

    def test_the_same_policy_gives_the_same_probes(self):
        # The probes of a policy are built twice: once for the twins with no lessons, once for the
        # twins with the last lessons.
        base, base_twins, _ = self.built("small", "base")
        recall, recall_twins, _ = self.built("small", "recall")
        self.assertEqual(len(base), 15)
        self.assertEqual(recall, base)
        self.assertEqual(recall_twins, base_twins)


class TheTwinGetsAValueThatBreaksTheCondition(Finals):
    def contracts(self, order):
        """Give notice i the contract order[i % 14]."""
        def change(i, f):
            f["contract"] = order[i % 14]
        self.use_notices(with_fields(change))

    def test_the_twin_of_a_contract_takes_the_most_common_other_contract(self):
        # 700 services, 400 works and 300 supplies.
        self.contracts(["services"] * 7 + ["works"] * 4 + ["supplies"] * 3)
        counts = collections.Counter(n["fields"]["contract"] for n in self.all)
        self.assertEqual(counts.most_common(1)[0][0], "services", "precondition: services is the most common")
        self.use_policy("small", [clause("birch", is_("contract", "works")), clause("alder")])
        probes, twins, _ = self.built("small")
        self.assertEqual(len(probes), 5)
        for p in probes:
            self.assertEqual(p["value"], "services")
            self.assertEqual(twins[p["twin"]]["fields"]["contract"], "services")

    def test_the_twin_takes_the_most_common_value_that_is_not_in_the_list(self):
        # 700 works, 400 supplies and 300 services: works is the most common, and in the list.
        self.contracts(["works"] * 7 + ["supplies"] * 4 + ["services"] * 3)
        self.use_policy("small", [clause("birch", is_("contract", "works")), clause("alder")])
        probes, twins, _ = self.built("small")
        self.assertEqual(len(probes), 5)
        for p in probes:
            self.assertEqual(p["value"], "supplies")
            self.assertEqual(twins[p["twin"]]["fields"]["contract"], "supplies")

    def test_the_twin_of_a_missing_value_takes_the_median(self):
        # Every seventh notice has no value: 200. Of the 1,200 values, two are 400,000, then
        # 100,000 and 9,000,000 take turns: 599 each. The median is 400,000; the mean is about
        # 4,500,000, and 400,000 is the least common value.
        values = itertools.chain([400000, 400000], itertools.cycle([100000, 9000000]))

        def change(i, f):
            f["value-eur"] = None if i % 7 == 0 else next(values)

        self.use_notices(with_fields(change))
        known = sorted(n["fields"]["value-eur"] for n in self.all if n["fields"]["value-eur"] is not None)
        self.assertEqual((len(known), known[599], known[600]), (1200, 400000, 400000), "precondition of the data")
        self.use_policy("small", [clause("maple", missing("value-eur")), clause("alder")])
        probes, twins, _ = self.built("small")
        self.assertEqual(len(probes), 5)
        for p in probes:
            self.assertIsNone(self.notice(p["notice"])["fields"]["value-eur"])
            self.assertEqual(p["value"], 400000)
            self.assertEqual(twins[p["twin"]]["fields"]["value-eur"], 400000)
            self.assertEqual(p["twin_bin"], "alder")

    def test_the_twin_of_a_notice_over_a_value_is_under_it(self):
        # LARGE on LARGE_NOTICES with the works from France at 8,000,000 last, so that the final
        # batch holds them. Clause 1, works over 5,000,000, decides them with the bin birch. The
        # twin at 2,500,000 fits no clause but the default one: alder.
        self.use_notices(notices_of(*LARGE_NOTICES[1:], LARGE_NOTICES[0]))
        probes, twins, _ = self.built("large")
        of_value = [p for p in probes if p["clause"] == 1 and p["field"] == "value-eur"]
        self.assertEqual(len(of_value), 5)
        for p in of_value:
            self.assertEqual(self.notice(p["notice"])["fields"]["value-eur"], 8000000)
            self.assertEqual(p["condition"], 2)
            self.assertEqual(p["value"], 2500000)
            self.assert_one_field_differs(p, twins[p["twin"]])
            self.assertEqual(p["bin"], "birch")
            self.assertNotEqual(p["twin_bin"], "birch")
            self.assertEqual(p["twin_bin"], "alder")
        # Each condition of clause 1 gets its own probes.
        self.assertEqual(collections.Counter(p["condition"] for p in probes if p["clause"] == 1), {1: 5, 2: 5})

    def test_the_twin_of_a_notice_under_a_value_is_over_it(self):
        # Clause 1 decides the notices of kinds 1 and 3, at 75,000. Their twins at 200,000 get alder.
        self.use_policy("small", [
            clause("cedar", under("value-eur", 100000)),
            clause("maple", missing("value-eur")),
            clause("alder"),
        ])
        probes, twins, _ = self.built("small")
        of_under = [p for p in probes if p["clause"] == 1]
        self.assertEqual([p["notice"] for p in of_under], [self.all[i]["id"] for i in range(901, 911, 2)])
        for p in of_under:
            self.assertEqual(p["value"], 200000)
            self.assertEqual(twins[p["twin"]]["fields"]["value-eur"], 200000)
            self.assertEqual(p["twin_bin"], "alder")


class TheTwinsRunWithNoLessonsAndWithTheLastLessons(Finals):
    def assert_twins_ran(self, probes, home, slots):
        """Each twin of probes ran once, in home with slots, and no notice of the file ran. A start that
        loom refused counts as tried, so a wrong slot shows as a wrong slot."""
        tried = self.tried()
        self.assertEqual(len(tried), len(probes))
        for s in tried:
            self.assertEqual(s["workflow"], "workflows/tender")
            self.assertEqual(s["home"], home)
            self.assertEqual(s["slots"], slots, f"a twin starts with {s['args']}")
        self.assertEqual(len(self.loom.starts), len(probes))
        started = self.started_ids()
        self.assertEqual(sorted(started), sorted(p["twin"] for p in probes))
        self.assertFalse(set(started) & {n["id"] for n in self.all}, "a probe pass ran a notice of the file")

    def test_the_twins_with_no_lessons_run_in_the_store_of_the_final_pass_with_no_lessons(self):
        probes, _, _ = self.built("small", "base")
        self.assertEqual(len(probes), 15)
        self.assert_twins_ran(probes, self.kind_store("small", "base"), [])
        runs = {json.loads(s["question"])["id"]: s["run"] for s in self.loom.starts}
        kept = self.pass_file("small", "base", "probes")["results"]
        self.assertEqual({r["id"]: r["run"] for r in kept}, runs)

    def test_the_twins_with_lessons_run_in_the_store_of_the_rounds(self):
        self.closed_rounds("small", 6)
        # A complete pass final small recall, in the form of a file that final writes, so that this
        # test shows only the slot of the twins.
        final = self.store("small") / "passes" / "final-recall.json"
        final.write_text(json.dumps({"policy": "small", "kind": "recall", "slot": LESSONS_SLOT, "results": [
            {"id": id, "run": f"r-f{n:05d}", "status": "delivered", "bin": right_bin(id)}
            for n, id in enumerate(self.ids(901, 1400))]}))
        self.probed("small", "recall")
        probes = self.pass_file("small", "recall", "probes")["probes"]
        self.assertEqual(len(probes), 15)
        self.assert_twins_ran(probes, self.store("small"), [LESSONS_SLOT])
        runs = {json.loads(s["question"])["id"]: s["run"] for s in self.loom.starts}
        kept = self.pass_file("small", "recall", "probes")["results"]
        self.assertEqual({r["id"]: r["run"] for r in kept}, runs)

    def test_the_twins_with_lessons_wait_for_the_final_pass(self):
        self.closed_rounds("small", 6)
        self.loom.stop_at = self.loom.count + 300
        with self.assertRaises(KeyboardInterrupt):
            self.final("small", "recall")
        # Precondition of the scenario: the pass final small recall holds 300 results.
        self.assertEqual(len(self.with_run("small", "recall", "final")), 300)
        self.loom.starts.clear()
        self.assert_refused(self.probes("small", "recall"), r"(?i)\bfinal\b.*\brecall\b")

    def test_the_twins_with_no_lessons_wait_for_the_final_pass_with_no_lessons(self):
        self.assert_refused(self.probes("small", "base"), r"(?i)\bfinal\b.*\bbase\b")

    def test_the_twins_with_lessons_do_not_take_the_final_pass_with_no_lessons(self):
        self.finished("small", "base")
        self.closed_rounds("small", 6)
        self.assert_refused(self.probes("small", "recall"), r"(?i)\bfinal\b.*\brecall\b")

    def test_a_probe_needs_both_bins_right(self):
        # The final pass gets every bin right but that of notice 902 of the file, the first probe of
        # clause 2. In the probe pass the twins of clause 1 (value 2,000,000) get birch, the bin of
        # their notice, and the other twins alder, their right bin. Right: clause 1 none of 5,
        # clause 2 four of 5, clause 3 five of 5: 9 of 15.
        wrong = self.all[901]["id"]
        self.loom.answer = lambda question, n: (
            "delivered", bin_json("maple" if notice_id(question) == wrong else right_bin(notice_id(question))))
        self.finished("small", "base")
        self.loom.answer = lambda question, n: (
            "delivered", bin_json("birch" if json.loads(question)["fields"]["value-eur"] == 2000000 else "alder"))
        self.loom.starts.clear()
        out = self.probed("small", "base")
        probes = self.pass_file("small", "base", "probes")["probes"]
        self.assertEqual(len(probes), 15, "precondition: five probes for each of the clauses 1 to 3")
        self.assertEqual(self.probe_score(out, 15), 9)


class APassRefusesAStoreWithAnUnfinishedRun(Finals):
    def test_a_pass_waits_for_a_run_that_has_not_ended(self):
        self.loom.add_run(self.kind_store("small", "base"), "r-0a0a0a", "running")
        self.assert_refused(self.final("small", "base"), r"r-0a0a0a")

    def test_the_probes_wait_for_a_run_that_has_not_ended(self):
        self.finished("small", "base")
        self.loom.starts.clear()
        self.loom.add_run(self.kind_store("small", "base"), "r-0a0a0a", "running")
        self.assert_refused(self.probes("small", "base"), r"r-0a0a0a")


class APassGoesOnAfterAFailedStart(Finals):
    def test_a_failed_start_leaves_the_notice_for_the_next_pass_call(self):
        # The start of notice 905 of the file, the fifth of the final batch, fails. The spec fixes no
        # exit code of the pass.
        failed = self.ids(905, 905)[0]
        self.loom.fail_start_at = self.loom.count + 4
        out = self.final("small", "base").out
        # Precondition of the scenario: loom start failed for that notice, once.
        self.assertEqual([notice_id(q) for q in self.loom.failed_starts], [failed])
        lines = [line for line in out.splitlines() if failed in line and "FAILED" in line]
        self.assertTrue(lines, f"no line names {failed} with FAILED in:\n{out}")
        self.assertEqual(self.started_ids(), self.ids(901, 904) + self.ids(906, 1400))
        self.loom.starts.clear()
        self.final("small", "base")
        self.assertEqual(self.started_ids(), [failed])


class ARunThatDidNotEndStopsThePass(Finals):
    def test_a_run_that_is_still_ready_stops_the_final_pass(self):
        # Spec policy-rounds, "A run that did not end stops the command", for final: the run of
        # notice 905 of the file, the fifth of the final batch, is still ready after serve.
        notice = self.ids(905, 905)[0]
        first = self.loom.count
        self.loom.answer = lambda question, n: (
            ("ready", None) if n == first + 4 else ("delivered", bin_json("alder")))
        result = self.final("small", "base")
        start = self.loom.starts[4]
        # Precondition: that run is the run of notice 905, and it is still ready.
        self.assertEqual(notice_id(start["question"]), notice)
        self.assertEqual(self.loom.runs[start["run"]]["status"], "ready")
        self.assertNotEqual(result.code, 0, f"the pass went on after a run that did not end:\n{result.out}")
        self.assertIn(start["run"], result.err)
        self.assertRegex(result.err, r"\bready\b")
        self.assertEqual(self.started_ids(), self.ids(901, 905), "the pass started runs after a run that did not end")
        self.assertNotIn(notice, [r["id"] for r in self.pass_file("small", "base", "final")["results"]],
                         "the file of the pass keeps a result for a run that did not end")


class TheProbesRefuseAProbesFileThatThePolicyNoLongerGives(Finals):
    def test_probes_of_an_older_policy_are_refused(self):
        self.finished("small", "base")
        # A person stops the probes after five twins, so the file holds the probes and five results.
        self.loom.stop_at = self.loom.count + 5
        with self.assertRaises(KeyboardInterrupt):
            self.probes("small", "base")
        path = self.kind_store("small", "base") / "passes" / "probes-base.json"
        # Precondition of the scenario: the file of probes small base holds probes.
        self.assertEqual(len(self.pass_file("small", "base", "probes")["probes"]), 15)
        before = path.read_text()
        # Clause 1 of the policy changed since: works now go to cedar, not to birch.
        self.use_policy("small", [clause("cedar", is_("contract", "works")), *ROUND_SMALL[1:]])
        self.loom.starts.clear()
        result = self.probes("small", "base")
        self.assertNotEqual(result.code, 0, f"probes took the file of an older policy:\n{result.out}")
        self.assertIn(str(path), result.err)
        self.assertEqual(self.loom.starts, [], "a refused probe pass started runs")
        self.assertEqual(path.read_text(), before)


class TheLessonsAreBoundOnlyAfterAnApprovedRound(Finals, Distills):
    """The slot of the lessons in rounds 2 to 6, in final <policy> recall and in probes <policy> recall.

    The class has the notices of Finals and the distiller runs of Distills, whose large policy has
    the size limit 400. The Loom stand-in refuses a start with --slot recall=lessons while no
    revision of lessons counts, as the kernel does, so a start with that slot before an approved
    round shows in self.loom.refused.
    """

    def test_a_later_round_after_the_earlier_lessons_runs_with_no_slot(self):
        self.loom.drafts = drafts_of([(300, 220), (250, 220), (230, 200)])
        self.taught("small", 1)
        self.distilled("small", 1)
        # Precondition of the scenario: round 1 is closed with the earlier lessons.
        self.assertRegex(self.closed("small", 1), r"(?i)\bearlier lessons\b")
        self.loom.starts.clear()
        self.ran("small", 2)
        self.assert_no_slot(BATCH, self.store("small"))

    def test_a_later_round_after_a_round_with_no_correction_runs_with_no_slot(self):
        self.loom.answer = lambda question, n: ("delivered", bin_json(right_bin(notice_id(question))))
        self.taught("small", 1)
        self.distilled("small", 1)
        # Precondition of the scenario: round 1 is closed with no correction.
        self.assertRegex(self.closed("small", 1), r"(?i)\bno correction\b")
        self.loom.starts.clear()
        self.ran("small", 2)
        self.assert_no_slot(BATCH, self.store("small"))

    def test_a_round_binds_the_lessons_of_an_earlier_approved_round_after_a_round_that_kept_them(self):
        # Round 1 is approved, and round 2 keeps the earlier lessons: round 1 closed as approved.
        self.loom.drafts = drafts_of([(310,)], [(300, 220), (250, 220), (230, 200)])
        for n in (1, 2):
            self.taught("small", n)
            self.distilled("small", n)
        self.assertRegex(self.closed("small", 2), r"(?i)\bearlier lessons\b")
        self.loom.starts.clear()
        self.ran("small", 3)
        self.assertEqual([s["slots"] for s in self.loom.starts], [[LESSONS_SLOT]] * BATCH)
        self.assertEqual(self.loom.refused, [])

    def test_the_pass_with_lessons_runs_with_no_slot_when_no_round_was_approved(self):
        self.closed_rounds("small", 6, [KEPT, NO_CORRECTION, KEPT, KEPT, NO_CORRECTION, KEPT])
        self.finished("small", "recall")
        self.assert_no_slot(FINAL, self.store("small"))
        self.assertEqual(len(self.loom.starts), FINAL)
        self.assertEqual(self.started_ids(), self.ids(901, 1400))

    def test_the_twins_with_lessons_run_with_no_slot_when_no_round_was_approved(self):
        self.closed_rounds("small", 6, [KEPT, NO_CORRECTION, KEPT, KEPT, NO_CORRECTION, KEPT])
        # A complete pass final small recall with no slot, in the form of a file that final writes, so
        # that this test shows only the slot of the twins.
        final = self.store("small") / "passes" / "final-recall.json"
        final.write_text(json.dumps({"policy": "small", "kind": "recall", "slot": None, "results": [
            {"id": id, "run": f"r-f{n:05d}", "status": "delivered", "bin": right_bin(id)}
            for n, id in enumerate(self.ids(901, 1400))]}))
        self.probed("small", "recall")
        self.assert_no_slot(15, self.store("small"))
        self.assertEqual(len(self.loom.starts), 15)


# The tests of the report (slice S12). The report reads only the files that the commands round,
# correct, distill, final and probes wrote (forms above), the policy file and the notices file. It
# calls no loom and builds no loom. These tests write canned pass files in the stores of a temp
# folder and fix these forms, which the spec leaves open:
#
# - The command is report <policy> [--json <file>]. A relative file is taken from the folder in
#   which the script runs.
# - The printed report holds these lines, each at the start of a line; more words may follow:
#     curve point <k>: round <n>, <right> of <notices> notices right      (k and n from 1 to 6)
#     curve point 7: final recall, <right> of <notices> notices right
#     final base: <right> of <notices> notices right
#     final recall: <right> of <notices> notices right
#     wins: <count> notices right only in final recall
#     losses: <count> notices right only in final base
#     clause <n>: <decided> notices, <right> right in final base, <right> right in final recall,
#       <right> of <probes> probes right in base, <right> of <probes> probes right in recall
#     round <n>: drafts <words>, <words>, ...; lessons <words> words; <the closed mark of the round>
#   A clause line is one line; the text of the clause may follow its numbers. A round with no
#   draft says "no drafts". The line of a round that kept the earlier lessons says "kept the
#   earlier lessons", and its lessons are the words of the lessons of the round before it.
# - With --json the file holds one JSON object with at least these keys:
#     "curve": [{"point": "round 1" ... "round 6" or "final recall", "right": int, "notices": int}],
#     "final": {"base": {"right": int, "notices": int}, "recall": {...}},
#     "wins": int, "losses": int,
#     "clauses": [{"clause": int, "notices": int, "right": {"base": int, "recall": int},
#                  "probes": {"base": {"right": int, "probes": int}, "recall": {...}}}],
#     "rounds": [{"round": int, "drafts": [int], "lessons": int, "kept": bool}].
# - report refuses, with an error that names each missing part and writes no JSON file: a round
#   whose file does not exist ("round <n>"), a round that is not closed ("round <n>"), a final
#   pass with no file or with fewer results with a run than the 500 notices of the final batch
#   ("final <policy> <kind>", and the count of the missing results), and a probe pass with no
#   file or with fewer results with a run than its probes ("probes <policy> <kind>", and the count).

CURVE_LINE = re.compile(r"^\s*curve point (\d)\b\W+(round [1-6]|final recall)\b\D*?(\d+) of (\d+)\b")
FINAL_LINE = re.compile(r"^\s*final (base|recall)\b\D*?(\d+) of (\d+)\b")
WINS_LINE = re.compile(r"^\s*(wins|losses)\b\D*?(\d+)")
CLAUSE_REPORT = re.compile(r"^\s*clause (\d+)\b(.*)$")
ROUND_REPORT = re.compile(r"^\s*round (\d)\b(.*)$")

# The rule of a canned final pass: for the notice of the final batch at place m among the notices
# that its clause decides (counted from 0), whether the pass got its right bin. One rule for each
# clause of ROUND_SMALL, in its order. The notices that a pass got wrong gave no answer when m is a
# multiple of 3, and another bin otherwise.
#
# Under ROUND_SMALL on round_notices(), each clause decides 125 notices of the final batch. By hand:
#   clause 1: base m < 50: 50 right; recall m < 45 or m >= 50: 120; right only in base m 45 to 49: 5;
#             right only in recall m 50 to 124: 75.
#   clause 2: base m < 10: 10; recall m < 119: 119; only base 0; only recall m 10 to 118: 109.
#   clause 3: base m 1 to 40: 40; recall m < 30 or m >= 40: 115; only base m 30 to 39: 10;
#             only recall m 0 and m 41 to 124: 85.
#   clause 4: base m < 40: 40; recall m < 76: 76; only base 0; only recall m 40 to 75: 36.
#   final base 140 of 500, final recall 430 of 500 (the scenario), losses 15, wins 305.
BASE_RIGHT = (lambda m: m < 50, lambda m: m < 10, lambda m: 1 <= m <= 40, lambda m: m < 40)
RECALL_RIGHT = (lambda m: m < 45 or m >= 50, lambda m: m < 119, lambda m: m < 30 or m >= 40, lambda m: m < 76)

# The twins of the canned probes: five probes for each of the clauses 1 to 3 of ROUND_SMALL, on the
# first five notices of the final batch that the clause decides. For each clause, a letter for each
# twin: R its right bin (alder), W the bin of its notice, N no answer. The notice of the first probe
# of clause 3 (m 0) is wrong in final base, so that probe does not count even with its twin right.
# By hand, the probes right: base 2, 0, 4; recall 5, 4, 3.
TWINS = {"base": {1: "RRWWW", 2: "WWWWW", 3: "RRRRR"},
         "recall": {1: "RRRRR", 2: "RRRRW", 3: "RRRNN"}}
# The field, the value of the twin and the bin of the notice of the probes of each clause.
PROBED = {1: ("contract", "services", "birch"), 2: ("country", "NOR", "cedar"), 3: ("value-eur", 75000, "maple")}

# The canned rounds: the right bins of each batch of 150, the word count of each draft, whether the
# round kept the earlier lessons, and by hand the words of the lessons that each round ended with.
ROUND_RIGHT = (60, 95, 110, 120, 128, 135)
ROUND_DRAFTS = ((310,), (520, 380), (900, 850, 820), (450,), (410, 395), (402,))
ROUND_KEPT = (False, False, True, False, False, False)
ROUND_LESSONS = (310, 380, 380, 450, 395, 402)

# The numbers of the canned look, worked out by hand above.
LOOK = {
    "curve": [{"point": f"round {n}", "right": right, "notices": 150} for n, right in enumerate(ROUND_RIGHT, 1)]
    + [{"point": "final recall", "right": 430, "notices": 500}],
    "final": {"base": {"right": 140, "notices": 500}, "recall": {"right": 430, "notices": 500}},
    "wins": 305,
    "losses": 15,
    "clauses": [
        {"clause": 1, "notices": 125, "right": {"base": 50, "recall": 120},
         "probes": {"base": {"right": 2, "probes": 5}, "recall": {"right": 5, "probes": 5}}},
        {"clause": 2, "notices": 125, "right": {"base": 10, "recall": 119},
         "probes": {"base": {"right": 0, "probes": 5}, "recall": {"right": 4, "probes": 5}}},
        {"clause": 3, "notices": 125, "right": {"base": 40, "recall": 115},
         "probes": {"base": {"right": 4, "probes": 5}, "recall": {"right": 3, "probes": 5}}},
        {"clause": 4, "notices": 125, "right": {"base": 40, "recall": 76},
         "probes": {"base": {"right": 0, "probes": 0}, "recall": {"right": 0, "probes": 0}}},
    ],
    "rounds": [{"round": n, "drafts": list(drafts), "lessons": lessons, "kept": kept}
               for n, (drafts, lessons, kept) in enumerate(zip(ROUND_DRAFTS, ROUND_LESSONS, ROUND_KEPT), 1)],
}


def small_bin(fields):
    """The right bin of a notice with fields under ROUND_SMALL, worked out by hand from its clauses."""
    if fields["contract"] == "works":
        return "birch"
    if fields["country"] == "IRL":
        return "cedar"
    if fields["value-eur"] is None:
        return "maple"
    return "alder"


# The clause of ROUND_SMALL that gives each bin, counted from 1.
SMALL_CLAUSE = {"birch": 1, "cedar": 2, "maple": 3, "alder": 4}


def other_bin(bin):
    return BINS[(BINS.index(bin) + 1) % 4]


def shaped(value, like):
    """value with only the keys that like holds, at each level: the JSON file may hold more keys."""
    if isinstance(like, dict) and isinstance(value, dict):
        return {key: shaped(value.get(key), like[key]) for key in like}
    if isinstance(like, list) and like and isinstance(like[0], dict) and isinstance(value, list):
        return [shaped(v, like[0]) for v in value]
    return value


def ran(id, run, bin, no_answer_status="abandoned"):
    """A result of a run in a pass file: a run with a bin is delivered, one with none gave no answer."""
    return {"id": id, "run": run, "status": "delivered" if bin else no_answer_status, "bin": bin}


class TheScriptStartsTheWorkflowFolders(Finals, Distills):
    """Spec workflow-manifests of the change migrate-workflows-to-manifests, scenario "The eval scripts
    build loom start commands for workflow folders": each loom start that policy.py builds names the
    workflow folder workflows/tender or workflows/recall, and no path under modules/.

    A start that loom refused counts too: the script built it. The question of a run of the tender
    workflow holds the text of a notice, and is left out of the search for modules/.
    """

    FOLDERS = {"tender": "workflows/tender", "recall": "workflows/recall"}

    def assert_folders(self, starts):
        """Each start names the folder of its workflow, and no argument names a path under modules/."""
        self.assertTrue(starts, "the command tried no loom start")
        workflows = sorted({s["workflow"] for s in starts})
        self.assertEqual(workflows, sorted({self.FOLDERS[s["kind"]] for s in starts}),
                         f"the loom starts name {workflows}")
        for s in starts:
            question = s["question"] if s["kind"] == "tender" else None
            under_modules = [a for a in s["args"] if a != question and "modules/" in a]
            self.assertEqual(under_modules, [], f"a loom start names a path under modules/: {s['args'][:1]}")

    def test_each_start_of_a_round_names_workflows_tender(self):
        self.ran("small", 1)
        self.assert_folders(self.loom.starts + self.loom.refused)
        self.close("small", 1)
        self.loom.starts.clear()
        self.loom.refused.clear()
        self.ran("small", 2)
        self.assert_folders(self.loom.starts + self.loom.refused)

    def test_the_start_of_the_distiller_run_names_workflows_recall(self):
        self.taught("small", 1)
        self.distilled("small", 1)
        self.assert_folders([self.one_recall_start()])

    def test_each_start_of_the_final_pass_and_of_the_probes_names_workflows_tender(self):
        self.finished("small", "base")
        self.assert_folders(self.loom.starts + self.loom.refused)
        self.loom.starts.clear()
        self.probed("small", "base")
        self.assert_folders(self.loom.starts + self.loom.refused)

    def test_each_start_of_the_final_pass_with_lessons_names_workflows_tender(self):
        self.closed_rounds("small", 6)
        self.finished("small", "recall")
        self.assert_folders(self.tried())


class Reports(Script):
    """The command report on canned pass files in the stores of a temp folder.

    The data folder holds ROUND_SMALL as small.json, LARGE as large.json and round_notices() as
    the notices file, unless a test writes other notices. policy.STORES points at
    <temp>/.loom/policy. The stand-in for loom of class Script fails when it is called, and so
    does the stand-in for the build of loom: the report reads files only.
    """

    def setUp(self):
        super().setUp()
        self.stores = self.data.parent / ".loom" / "policy"
        self.use_notices(round_notices())
        for name, clauses in (("small", ROUND_SMALL), ("large", LARGE)):
            (self.data / f"{name}.json").write_text(json.dumps({"name": name, "clauses": clauses}))

        def no_build(home):
            raise AssertionError(f"the report built loom into {home}")

        for name, value in (("STORES", self.stores), ("build", no_build)):
            patch = mock.patch.object(policy, name, value)
            patch.start()
            self.addCleanup(patch.stop)

    def use_notices(self, notices):
        self.all = notices
        self.notices.write_text(json.dumps(notices))

    def path(self, what, kind=None, n=None):
        """The file of round n, or of the pass what (final or probes) of kind, of the policy small."""
        if what == "round":
            return self.stores / "small" / "rounds" / "passes" / f"round-{n}.json"
        home = self.stores / "small" / ("rounds" if kind == "recall" else "base")
        return home / "passes" / f"{what}-{kind}.json"

    def write(self, path, record):
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(json.dumps(record, indent=1))

    def read(self, path):
        return json.loads(path.read_text())

    def edit(self, path, change):
        """Apply change to the record of the file at path, and write it back."""
        record = self.read(path)
        change(record)
        self.write(path, record)

    def write_rounds(self):
        revision = 0
        for n in range(1, 7):
            drafts, kept = ROUND_DRAFTS[n - 1], ROUND_KEPT[n - 1]
            results = []
            for p, notice in enumerate(self.all[150 * (n - 1):150 * n]):
                right = small_bin(notice["fields"])
                bin = right if p < ROUND_RIGHT[n - 1] else (None if p % 3 == 0 else other_bin(right))
                result = ran(notice["id"], f"r-{n}{p:05x}", bin)
                if bin:
                    result["feedback"] = [f"f-{n}-{p}"]
                results.append(result)
            revision += len(drafts)
            self.write(self.path("round", n=n), {
                "policy": "small", "round": n, "slot": None if n == 1 else "recall=lessons",
                "results": results, "distiller": f"r-d0000{n}", "drafts": list(drafts),
                "revision": None if kept else revision,
                "closed": "kept the earlier lessons" if kept else "approved"})

    def write_final(self, kind, rules, no_answer=lambda m: m % 3 == 0):
        """Write the file of the pass final <kind>: notice by notice, the rule of its clause at its place m."""
        places = collections.Counter()
        results = []
        for j, notice in enumerate(self.all[900:]):
            right = small_bin(notice["fields"])
            m = places[right]
            places[right] += 1
            if rules[SMALL_CLAUSE[right] - 1](m):
                bin = right
            else:
                bin = None if no_answer(m) else other_bin(right)
            results.append(ran(notice["id"], f"r-{kind[0]}{j:05x}", bin, "delivered" if m % 2 else "abandoned"))
        self.write(self.path("final", kind), {"policy": "small", "kind": kind,
                                              "slot": "recall=lessons" if kind == "recall" else None,
                                              "results": results})

    def write_probes(self, kind, twins):
        probes, results = [], []
        final = self.all[900:]
        for c, (field, value, bin) in PROBED.items():
            decided = [n for n in final if small_bin(n["fields"]) == bin][:5]
            for k, (notice, letter) in enumerate(zip(decided, twins[c])):
                twin = f"{notice['id']}-{c:04d}{k:04d}"
                probes.append({"notice": notice["id"], "twin": twin, "clause": c, "condition": 1, "field": field,
                               "value": value, "bin": bin, "twin_bin": "alder"})
                results.append(ran(twin, f"r-t{kind[0]}{c}{k:03d}", {"R": "alder", "W": bin, "N": None}[letter]))
        self.write(self.path("probes", kind), {"policy": "small", "kind": kind,
                                               "slot": "recall=lessons" if kind == "recall" else None,
                                               "probes": probes, "results": results})

    def look(self, base=BASE_RIGHT, recall=RECALL_RIGHT, base_no_answer=lambda m: m % 3 == 0):
        """Write the six closed rounds, both final passes and both probe passes of a complete look."""
        self.write_rounds()
        self.write_final("base", base, base_no_answer)
        self.write_final("recall", recall)
        self.write_probes("base", TWINS["base"])
        self.write_probes("recall", TWINS["recall"])

    def report(self, *extra):
        result = self.command("report", "small", *extra)
        return result._replace(err=result.err.replace(str(self.data.parent), ""))

    def reported(self, *extra):
        """Run report small, which must pass. Return its output."""
        result = self.report(*extra)
        self.assertEqual(result.code, 0, f"report small failed:\n{result.err}\n{result.out}")
        return result.out

    def printed(self, out):
        """The numbers of the printed report, in the form of the keys of the JSON file."""
        numbers = {"curve": [], "final": {}, "wins": None, "losses": None, "clauses": [], "rounds": []}
        for line in out.splitlines():
            if match := CURVE_LINE.match(line):
                self.assertEqual(int(match.group(1)), len(numbers["curve"]) + 1,
                                 f"the curve points are not numbered 1 to 7 in:\n{out}")
                numbers["curve"].append({"point": match.group(2), "right": int(match.group(3)),
                                         "notices": int(match.group(4))})
            elif match := FINAL_LINE.match(line):
                self.assertNotIn(match.group(1), numbers["final"], f"two lines of final {match.group(1)}:\n{out}")
                numbers["final"][match.group(1)] = {"right": int(match.group(2)), "notices": int(match.group(3))}
            elif match := WINS_LINE.match(line):
                self.assertIsNone(numbers[match.group(1)], f"two lines of {match.group(1)} in:\n{out}")
                numbers[match.group(1)] = int(match.group(2))
            elif match := CLAUSE_REPORT.match(line):
                numbers["clauses"].append(self.clause_numbers(int(match.group(1)), match.group(2), line))
            elif match := ROUND_REPORT.match(line):
                numbers["rounds"].append(self.round_numbers(int(match.group(1)), match.group(2), line))
        return numbers

    def labelled(self, pattern, rest, line):
        match = re.search(pattern, rest)
        self.assertIsNotNone(match, f"no {pattern!r} in the line: {line}")
        return [int(g) for g in match.groups()]

    def clause_numbers(self, n, rest, line):
        base_probes = self.labelled(r"\b(\d+) of (\d+) probes right in base\b", rest, line)
        recall_probes = self.labelled(r"\b(\d+) of (\d+) probes right in recall\b", rest, line)
        return {"clause": n, "notices": self.labelled(r"\b(\d+) notices\b", rest, line)[0],
                "right": {"base": self.labelled(r"\b(\d+) right in final base\b", rest, line)[0],
                          "recall": self.labelled(r"\b(\d+) right in final recall\b", rest, line)[0]},
                "probes": {"base": {"right": base_probes[0], "probes": base_probes[1]},
                           "recall": {"right": recall_probes[0], "probes": recall_probes[1]}}}

    def round_numbers(self, n, rest, line):
        drafts = re.search(r"\bdrafts (\d+(?:, \d+)*)\b", rest)
        self.assertTrue(drafts or re.search(r"\bno drafts\b", rest), f"no drafts in the line: {line}")
        return {"round": n, "drafts": [int(d) for d in drafts.group(1).split(", ")] if drafts else [],
                "lessons": self.labelled(r"\blessons (\d+) words\b", rest, line)[0],
                "kept": bool(re.search(r"\bkept the earlier lessons\b", rest))}

    def clause_line(self, out, n):
        found = [c for c in self.printed(out)["clauses"] if c["clause"] == n]
        self.assertEqual(len(found), 1, f"not one line of clause {n} in:\n{out}")
        return found[0]

    def round_line(self, out, n):
        found = [r for r in self.printed(out)["rounds"] if r["round"] == n]
        self.assertEqual(len(found), 1, f"not one line of round {n} in:\n{out}")
        return found[0]

    def assert_refused(self, *patterns, absent=()):
        """report small --json exits with an error that matches each pattern and no pattern of absent,
        and writes no JSON file."""
        out = self.data.parent / "refused.json"
        result = self.report("--json", str(out))
        self.assertNotEqual(result.code, 0, f"report took passes that are not complete:\n{result.out}")
        for pattern in patterns:
            self.assertRegex(result.err, pattern)
        for pattern in absent:
            self.assertNotRegex(result.err, pattern)
        self.assertFalse(out.exists(), "a refused report wrote its JSON file")


class TheReportPrintsTheNumbersOfAPolicy(Reports):
    def test_the_curve_has_seven_points(self):
        self.look()
        curve = self.printed(self.reported())["curve"]
        self.assertEqual(curve, LOOK["curve"])

    def test_wins_and_losses_are_counted_on_the_final_batch(self):
        self.look()
        numbers = self.printed(self.reported())
        self.assertEqual(numbers["final"], {"base": {"right": 140, "notices": 500},
                                            "recall": {"right": 430, "notices": 500}})
        self.assertEqual((numbers["wins"], numbers["losses"]), (305, 15))

    def test_a_run_with_no_answer_is_no_match(self):
        # Every run of final base gives no answer: none is right, so every right bin of final
        # recall is a win, and no notice is a loss.
        self.look(base=(lambda m: False,) * 4, base_no_answer=lambda m: True)
        numbers = self.printed(self.reported())
        self.assertEqual(numbers["final"]["base"], {"right": 0, "notices": 500})
        self.assertEqual((numbers["wins"], numbers["losses"]), (430, 0))
        self.assertEqual([c["right"]["base"] for c in numbers["clauses"]], [0, 0, 0, 0])

    def test_the_numbers_go_to_a_file_on_request(self):
        self.look()
        with contextlib.chdir(self.data.parent):
            out = self.reported("--json", "out.json")
        file = self.data.parent / "out.json"
        self.assertTrue(file.is_file(), "report small --json out.json wrote no out.json")
        written = shaped(json.loads(file.read_text()), LOOK)
        self.assertEqual(written, LOOK)
        self.assertEqual(written, self.printed(out))

    def test_the_report_states_no_pass_mark_and_no_verdict(self):
        # Guard of the requirement "The report states no pass mark and no verdict".
        self.look()
        out = self.reported()
        self.assertNotRegex(out, r"(?i)\b(pass mark|verdict|passed|failed|success|better|worse|improved?)\b")


class TheReportHasALineForEachClauseAndForEachRound(Reports):
    def test_each_round_has_its_own_line(self):
        self.look()
        out = self.reported()
        self.assertEqual(self.round_line(out, 2), {"round": 2, "drafts": [520, 380], "lessons": 380, "kept": False})
        self.assertEqual([r["round"] for r in self.printed(out)["rounds"]], [1, 2, 3, 4, 5, 6])

    def test_a_round_that_kept_the_earlier_lessons_says_so(self):
        # Round 3 had three drafts over the limit, so it ended with the 380 words of round 2.
        self.look()
        out = self.reported()
        self.assertEqual(self.round_line(out, 3),
                         {"round": 3, "drafts": [900, 850, 820], "lessons": 380, "kept": True})

    def test_the_line_of_each_round_names_its_drafts_and_its_lessons(self):
        self.look()
        self.assertEqual(self.printed(self.reported())["rounds"], LOOK["rounds"])

    def test_each_clause_has_its_own_line(self):
        # 85 of the 125 notices of the final batch with no value get the value 75,000, so clause 3
        # (value-eur missing) decides 40 of them and clause 4 (the default) 125 + 85 = 210. Of the
        # 40, final base gets the places 0 to 5 right, 6, and final recall the places 0 to 36, 37.
        def change(i, f):
            if i >= 900 and i % 4 == 2 and (i - 900) // 4 >= 40:
                f["value-eur"] = 75000

        self.use_notices(with_fields(change))
        self.look(base=(BASE_RIGHT[0], BASE_RIGHT[1], lambda m: m < 6, BASE_RIGHT[3]),
                  recall=(RECALL_RIGHT[0], RECALL_RIGHT[1], lambda m: m < 37, RECALL_RIGHT[3]))
        out = self.reported()
        line = self.clause_line(out, 3)
        self.assertEqual((line["notices"], line["right"]["base"], line["right"]["recall"]), (40, 6, 37))
        self.assertEqual(self.clause_line(out, 4)["notices"], 210)

    def test_each_clause_line_names_both_final_passes_and_both_kinds_of_probes(self):
        # A probe counts as right only when its notice and its twin both got their right bins: the
        # first probe of clause 3 has its twin right and its notice wrong in final base.
        self.look()
        self.assertEqual(self.printed(self.reported())["clauses"], LOOK["clauses"])


class TheReportRefusesPassesThatAreNotComplete(Reports):
    def test_a_report_needs_both_final_passes(self):
        self.look()
        self.edit(self.path("final", "base"), lambda r: r.update(results=r["results"][:480]))
        self.assert_refused(r"\bfinal small base\b", r"\b20\b",
                            absent=(r"\bfinal small recall\b", r"\bprobes small\b", r"\bround \d\b"))

    def test_a_result_with_no_run_counts_as_missing(self):
        # A run whose start failed has the run null: the pass still needs a run for that notice.
        def no_run(record):
            for r in record["results"][:7]:
                r.update(run=None, status="not started", bin=None)

        self.look()
        self.edit(self.path("final", "recall"), no_run)
        self.assert_refused(r"\bfinal small recall\b", r"\b7\b")

    def test_a_final_pass_that_never_ran_is_named(self):
        self.look()
        self.path("final", "recall").unlink()
        self.assert_refused(r"\bfinal small recall\b")

    def test_a_round_that_is_not_closed_is_refused(self):
        self.look()
        self.edit(self.path("round", n=4), lambda r: r.update(closed=None))
        self.assert_refused(r"(?i)\bround 4\b", absent=(r"\bfinal small\b", r"\bprobes small\b"))

    def test_a_round_that_never_ran_is_refused(self):
        self.look()
        self.path("round", n=6).unlink()
        self.assert_refused(r"(?i)\bround 6\b")

    def test_the_twins_need_a_result_for_each_probe(self):
        self.look()
        self.edit(self.path("probes", "recall"), lambda r: r.update(results=r["results"][:12]))
        self.assert_refused(r"\bprobes small recall\b", r"\b3\b", absent=(r"\bfinal small\b", r"\bprobes small base\b"))

    def test_probes_that_never_ran_are_named(self):
        self.look()
        self.path("probes", "base").unlink()
        self.assert_refused(r"\bprobes small base\b")

    def test_the_error_names_each_part_that_is_missing(self):
        self.look()
        self.edit(self.path("round", n=4), lambda r: r.update(closed=None))
        self.edit(self.path("final", "base"), lambda r: r.update(results=r["results"][:480]))
        self.assert_refused(r"(?i)\bround 4\b", r"\bfinal small base\b", r"\b20\b")


class TheStoresOfThePolicies(unittest.TestCase):
    def test_the_stores_lie_in_the_folder_loom_policy_of_the_repo(self):
        # Scenario "Each policy has its own store": the store .loom/policy/<policy>/rounds of the repo.
        repo = pathlib.Path(policy.__file__).resolve().parent.parent
        self.assertEqual(policy.STORES, repo / ".loom" / "policy")


if __name__ == "__main__":
    unittest.main()
