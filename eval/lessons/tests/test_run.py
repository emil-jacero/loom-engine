"""What goes wrong in a run, and what the person that code plays says. No test calls a real model."""

import json
import signal
import subprocess
import sys
import tempfile
import time
import unittest
from pathlib import Path
from unittest import mock

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent))
import cases  # noqa: E402
import model  # noqa: E402
import report  # noqa: E402
import run  # noqa: E402
import standin  # noqa: E402
import ways  # noqa: E402
from look import Look  # noqa: E402

SMALL = cases.Shape(("harrow",), rounds=4, batch=10, test=20, counts=True)
QUIET = {"say": lambda *_: None}


class Person(unittest.TestCase):
    def setUp(self):
        self.notices = cases.notices()[: cases.TEST_FROM]
        self.companies = [cases.company(n) for n in cases.LOOK.companies]

    def every(self, kind, answer="bid", changed=False):
        return [(c, n, cases.review(kind, c, n, answer, changed)) for c in self.companies for n in self.notices]

    def test_a_reason_holds_no_rule_and_the_whole_condition_of_seven_rules_only(self):
        # One fact with one value, or a framework agreement of any kind, which each reason calls by its name.
        whole = {(c.name, i) for c in self.companies for i, r in enumerate(c.rules, 1)
                 if len(r["when"]) == 1 and (len(r["when"][0].get("is", ())) == 1 or r["when"][0]["field"] == "framework")}
        self.assertEqual(whole, {("harrow", 2), ("harrow", 5), ("mellin", 1), ("mellin", 2), ("mellin", 4), ("oriel", 5), ("tarn", 1)})
        for company, notice, review in self.every("full"):
            for rule in company.rules:
                self.assertNotIn(rule["text"], review["reason"])
            for word in ("Nordic", "any kind", "more than", "under", "over", "skip", "partner", "watch"):
                self.assertNotIn(word, review["reason"])

    def test_full_is_always_right_and_noisy_is_wrong_about_15_times_in_100(self):
        self.assertTrue(all(r["right"] == c.answer(n) and not r["slip"] for c, n, r in self.every("full")))
        noisy = self.every("noisy")
        self.assertTrue(all((r["right"] != c.answer(n)) == r["slip"] for c, n, r in noisy))
        self.assertAlmostEqual(sum(r["slip"] for *_, r in noisy) / len(noisy), 0.15, delta=0.02)

    def test_sparse_says_something_about_one_answer_in_four(self):
        sparse = self.every("sparse")
        self.assertAlmostEqual(sum(r is not None for *_, r in sparse) / len(sparse), 0.25, delta=0.02)

    def test_one_sided_sees_no_skip_and_praises_nothing(self):
        self.assertTrue(all(r is None for *_, r in self.every("one-sided", "skip")))
        self.assertEqual({r["kind"] for *_, r in self.every("one-sided") if r}, {"correction"})

    def test_a_change_moves_the_notices_of_one_rule_only(self):
        for company in self.companies:
            moved = {company.rule(n) for n in self.notices if company.answer(n) != company.answer(n, True)}
            self.assertEqual(moved, {company.change["rule"] - 1})

    def test_the_agent_never_gets_a_hidden_fact(self):
        notice = next(n for n in self.notices if n["fields"]["activity"] == "education")
        for text in (ways.question(self.companies[0], notice), ways.prompt(self.companies[0], notice, "")):
            for field in ("contract", "category", "activity", "buyer"):
                self.assertNotIn(f'"{field}"', text)
                self.assertNotIn(f"- {field}:", text)


class Cases(unittest.TestCase):
    def test_no_notice_has_two_parts(self):
        all_notices = cases.notices()
        teaching, first = cases.batches(cases.LOOK, all_notices, 1)
        second = cases.batches(cases.LOOK, all_notices, 2)[1]
        dry_teaching, dry_test = cases.batches(cases.DRY, all_notices)
        dry = [n for b in dry_teaching["dry"] for n in b] + dry_test
        taught = [n for rounds in teaching.values() for b in rounds for n in b]
        self.assertEqual(len(dry), 10)
        parts = [n["id"] for n in taught + first + second + dry]
        self.assertEqual(len(parts), len(set(parts)))
        self.assertFalse({cases._title(n) for n in taught + dry} & {cases._title(n) for n in first + second})


class Run(unittest.TestCase):
    def setUp(self):
        self.folder = Path(self.enterContext(tempfile.TemporaryDirectory())) / "run"

    def client(self, url, limit=100.0):
        return model.Model(model.Bill(limit), base=url, key="stand-in", wait=0.001)

    def numbers(self, look):
        return report.numbers(look, json.loads(report.MARKS.read_text())["marks"])

    def test_a_run_that_was_stopped_goes_on_and_ends_as_one_that_was_not(self):
        with standin.running(SMALL) as url:
            whole = Look(self.folder / "whole", SMALL)
            whole.run(self.client(url).call, **QUIET)
            client, asked = self.client(url), []

            def fails(**given):
                asked.append(1)
                if len(asked) > 150:
                    client.stopped = model.SignIn("the token was revoked")
                return client.call(**given)

            with self.assertRaises(model.SignIn):
                Look(self.folder / "cut", SMALL).run(fails, **QUIET)
            # The process also died in the middle of a line.
            path = next((self.folder / "cut" / "answers").rglob("round 2.jsonl"))
            path.write_text(path.read_text()[:-40])
            again = Look(self.folder / "cut", SMALL)
            again.run(self.client(url).call, **QUIET)
        got, want = self.numbers(again), self.numbers(whole)
        for name in ("by kind", "learners", "rules", "marks", "met", "once", "no answer"):
            self.assertEqual(got[name], want[name], name)

    def test_a_dry_run_asks_about_ten_notices_and_judges_no_mark(self):
        with standin.running(cases.DRY) as url:
            look = Look(self.folder, cases.DRY)
            look.run(self.client(url).call, **QUIET)
        asked = {json.loads(line)["id"] for path in self.folder.rglob("*.jsonl") for line in path.read_text().splitlines()}
        self.assertEqual(len(asked), 10)
        numbers = self.numbers(look)
        self.assertFalse(numbers["counts"])
        page = report.text(numbers, json.loads(report.MARKS.read_text()), "dry")
        self.assertIn("Its cases never count", page)
        self.assertNotIn("The test passes", page)
        self.assertNotIn("does not pass", page)

    def test_a_key_that_is_refused_is_no_wrong_answer(self):
        class Refuses(standin._Handler):
            def do_POST(self):
                self.send_response(401)
                self.end_headers()
                self.wfile.write(b"OAuth access token has been revoked")

        server = standin.ThreadingHTTPServer(("127.0.0.1", 0), Refuses)
        self.addCleanup(server.server_close)
        self.addCleanup(server.shutdown)
        standin.threading.Thread(target=server.serve_forever, daemon=True).start()
        look = Look(self.folder, SMALL)
        with self.assertRaisesRegex(model.SignIn, "revoked"):
            look.run(self.client(f"http://127.0.0.1:{server.server_port}").call, **QUIET)
        self.assertFalse(list(self.folder.rglob("*.jsonl")))

    def test_a_run_stops_at_its_limit(self):
        with standin.running(SMALL) as url:
            look = Look(self.folder, SMALL)
            with self.assertRaises(model.Budget):
                look.run(self.client(url, limit=0.02).call, **QUIET)
        self.assertLess(look.spent(), 0.02 + 8 * 0.011)

    def test_the_bill_holds_the_calls_of_a_distiller_run_that_was_stopped(self):
        """The run is made again after a stop, and both times cost money."""
        with standin.running(SMALL) as url:
            client, bill, calls = self.client(url), [], []

            def stops(**given):
                if given["model"] != ways.MODEL:
                    calls.append(1)
                    if len(calls) == 6:  # in the middle: a distiller run here has three calls
                        raise model.SignIn("the token was revoked")
                reply = client.call(**given)
                bill.append(reply["cost"])
                return reply

            with self.assertRaises(model.SignIn):
                Look(self.folder, SMALL).run(stops, distillers_at_once=1, **QUIET)
            self.assertAlmostEqual(Look(self.folder, SMALL).spent(), sum(bill))
            Look(self.folder, SMALL).run(stops, **QUIET)
            self.assertAlmostEqual(Look(self.folder, SMALL).spent(), sum(bill))


    def test_the_page_tells_a_distiller_that_failed_from_one_with_nothing_new(self):
        """Lessons that do not help and a distiller that broke must not look the same."""
        with standin.running(SMALL) as url:
            client = self.client(url)

            def breaks(**given):
                reply = client.call(**given)
                if given["model"] != ways.MODEL:
                    reply["stop_reason"] = "refusal"
                return reply

            broken, sound = Look(self.folder / "broken", SMALL), Look(self.folder / "sound", SMALL)
            broken.run(breaks, **QUIET)
            sound.run(client.call, **QUIET)
        marks = json.loads(report.MARKS.read_text())
        # Two rounds of Changing are those of Full, so 18 runs, less those with nothing new to read.
        page = report.text(self.numbers(broken), marks, "look-1")
        self.assertRegex(page, r"\*\*1\d runs of the distiller failed\*\*")
        self.assertIn("harrow full round 1", page)
        self.assertIn("No run of the distiller failed.", report.text(self.numbers(sound), marks, "look-1"))

    def test_a_page_of_the_stand_in_never_looks_like_a_result(self):
        with standin.running(SMALL) as url:
            look = Look(self.folder, SMALL)
            look.run(self.client(url).call, **QUIET)
        marks = json.loads(report.MARKS.read_text()) | {"status": "set", "set_by": "the owner", "set_on": "2026-12-24"}
        numbers = self.numbers(look)
        self.assertIn("this says nothing about lessons", report.text(numbers, marks, "stand-in"))
        self.assertNotIn("the owner", report.text(numbers, marks, "stand-in"))
        self.assertIn("Set by the owner on 2026-12-24", report.text(numbers, marks, "look-1"))

    def test_the_first_ctrl_c_stops_a_run_and_a_second_process_is_refused(self):
        """The run is a process of its own, as in use. Its model is slow, so that many answers are waiting."""
        class Slow(standin._Handler):
            asked = 0

            def do_POST(self):
                Slow.asked += 1
                time.sleep(0.2)
                super().do_POST()

        Slow.standin = standin.StandIn(SMALL)
        self.addCleanup(Slow.standin.server.server_close)
        server = standin.ThreadingHTTPServer(("127.0.0.1", 0), Slow)
        self.addCleanup(server.server_close)
        self.addCleanup(server.shutdown)
        standin.threading.Thread(target=server.serve_forever, daemon=True).start()
        code = ("import sys, cases, run; from pathlib import Path; sys.stdout.reconfigure(line_buffering=True); "
                "run.begin(Path(sys.argv[1]), cases.Shape(('harrow',), 4, 10, 20, True), 1, 100.0, 2, base=sys.argv[2], key='stand-in')")
        command = [sys.executable, "-c", code, str(self.folder), f"http://127.0.0.1:{server.server_port}"]
        with subprocess.Popen(command, cwd=HERE.parent, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True) as first:
            self.assertIn("the run is kept in", first.stdout.readline())  # seen at once, though it goes to a pipe
            while Slow.asked < 3:
                time.sleep(0.05)
            second = subprocess.run(command, cwd=HERE.parent, capture_output=True, text=True)
            self.assertEqual(second.returncode, 1)
            self.assertIn("another process is at work", second.stderr)
            before = Slow.asked
            first.send_signal(signal.SIGINT)
            _, said = first.communicate(timeout=30)
        self.assertEqual(first.returncode, 1)
        self.assertIn("The same command goes on from there", said)
        self.assertLessEqual(Slow.asked, before + 4)
        kept = sum(len(p.read_text().splitlines()) for p in self.folder.rglob("*.jsonl"))
        busy = sum(number <= Slow.asked for number in standin.BUSY)
        self.assertEqual(kept, Slow.asked - busy)  # what was paid is kept


class Marks(unittest.TestCase):
    """The word of the owner. The marks here are files of the test, so that a yes breaks nothing."""

    def setUp(self):
        self.folder = Path(self.enterContext(tempfile.TemporaryDirectory()))
        self.enterContext(mock.patch.object(report, "MARKS", self.folder / "marks.json"))
        self.enterContext(mock.patch.object(run, "KEEP", self.folder))
        self.begun = self.enterContext(mock.patch.object(run, "begin"))
        self.given = json.loads((HERE.parent / "marks.json").read_text())

    def look(self, number=1, **changed):
        report.MARKS.write_text(json.dumps(self.given | changed))
        with mock.patch.object(sys, "argv", ["run.py", "look", str(number), "--limit", "1"]):
            run.main()

    def test_a_scored_run_is_refused_until_the_marks_are_set_by_somebody(self):
        for by, on, status in ((None, None, "proposed"), (None, "2026-12-24", "set"), ("the owner", None, "set")):
            with self.assertRaisesRegex(SystemExit, "needs the word of the owner"):
                self.look(status=status, set_by=by, set_on=on)
        self.begun.assert_not_called()

    def test_a_mark_that_the_report_cannot_count_is_refused_before_a_run(self):
        for name, mark in (("5 gain kept under noise at least", 0.4), ("2 learners won at least", [4, 5])):
            with self.assertRaisesRegex(SystemExit, "whole numbers"):
                self.look(status="set", set_by="the owner", set_on="2026-12-24", marks=self.given["marks"] | {name: mark})
        self.begun.assert_not_called()

    def test_the_marks_cannot_move_after_a_scored_run_began(self):
        yes = {"status": "set", "set_by": "the owner", "set_on": "2026-12-24"}
        self.look(**yes)
        self.look(**yes)  # the same command goes on
        self.look(number=2, **yes)
        self.assertEqual(self.begun.call_count, 3)
        moved = {"marks": self.given["marks"] | {"2 learners won at least": 10}}
        for number in (1, 2, 3):
            with self.assertRaisesRegex(SystemExit, "cannot move"):
                self.look(number=number, **yes, **moved)
        self.assertEqual(self.begun.call_count, 3)
        # A report made later still judges by the marks that the run began with.
        self.assertEqual(run.fixed_marks(self.folder / "look-1")["marks"], self.given["marks"])


class Reply(unittest.TestCase):
    def test_a_reply_that_breaks_off_or_is_cut_is_no_answer(self):
        with self.assertRaises(model._Later):
            model.read_stream(['data: {"type":"message_start","message":{}}'])
        cut = {"content": [{"type": "tool_use", "name": "answer", "input": {}}], "stop_reason": "max_tokens"}
        self.assertIsNone(ways.read_answer(cut)[0])

    def test_thinking_goes_back_with_its_signature(self):
        events = [
            {"type": "message_start", "message": {"usage": {"input_tokens": 5, "cache_read_input_tokens": 7}}},
            {"type": "content_block_start", "index": 0, "content_block": {"type": "thinking", "thinking": "", "signature": ""}},
            {"type": "content_block_delta", "index": 0, "delta": {"type": "thinking_delta", "thinking": "hm"}},
            {"type": "content_block_delta", "index": 0, "delta": {"type": "signature_delta", "signature": "abc"}},
            {"type": "message_delta", "delta": {"stop_reason": "end_turn"}, "usage": {"output_tokens": 9}},
            {"type": "message_stop"},
        ]
        reply = model.read_stream(["data: " + json.dumps(e) for e in events])
        self.assertEqual(reply["content"], [{"type": "thinking", "thinking": "hm", "signature": "abc"}])
        self.assertEqual(reply["usage"], {"input": 5, "output": 9, "cache_read": 7, "cache_write": 0})


if __name__ == "__main__":
    unittest.main()
