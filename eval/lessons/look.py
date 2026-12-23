"""One run of the lesson test from start to end, and what it keeps on disk.

A run is a folder. Each answer is one line of a file under answers/, and each revision of the
lessons is one file under lessons/, with the price of each call beside it. A run that stopped goes on from there: what is on disk is
never asked again. The rounds go in step for all learners.
"""

from __future__ import annotations

import hashlib
import json
import threading
from concurrent.futures import FIRST_EXCEPTION, ThreadPoolExecutor, wait
from functools import cached_property
from pathlib import Path

import cases
import distiller
import ways

NOTHING = ("nothing 1", "nothing 2")


class Look:
    def __init__(self, folder: Path, shape: cases.Shape, look: int = 1):
        self.folder, self.shape, self.look = Path(folder), shape, look
        self.companies = {name: cases.company(name) for name in shape.companies}
        self.teaching, self.test = cases.batches(shape, cases.notices(), look)
        self.kept: dict[str, dict] = {}
        self.lock = threading.Lock()

    # --- the names of the passes ----------------------------------------------------

    def round_key(self, company: str, kind: str, way: str, n: int) -> str:
        """The file of a teaching round. Learners that cannot differ yet share one."""
        if n == 1:
            return f"{company}/round 1"
        return f"{company}/{self._source(kind, n)}/{way}/round {n}"

    def _source(self, kind: str, n: int) -> str:
        return "full" if kind == "changing" and n <= self.shape.change_after else kind

    def changed(self, kind: str, n: int | None = None) -> bool:
        """Whether the new rule holds in round n, or in the test when n is None."""
        return kind == "changing" and (n is None or n > self.shape.change_after)

    def test_keys(self, company: str) -> dict[str, tuple]:
        """The test passes of a company: key -> (kind or None, way, last round learned from)."""
        rounds = self.shape.rounds
        keys = {f"{company}/test/{way}": (None, way, 0) for way in (*NOTHING, "rules", "rules changed")}
        keys |= {f"{company}/{kind}/{way}/test": (kind, way, rounds) for kind in cases.KINDS for way in ways.LEARNING}
        keys[f"{company}/full/lessons/test before the change"] = ("full", "lessons", self.shape.change_after)
        return keys

    # --- what is on disk --------------------------------------------------------------

    def answers(self, key: str) -> dict[str, dict]:
        """The answers of a pass, by the id of the notice."""
        with self.lock:
            if key not in self.kept:
                self.kept[key] = {}
                path = self.folder / "answers" / f"{key}.jsonl"
                if path.exists():
                    text = path.read_text(encoding="utf-8")
                    if text and not text.endswith("\n"):  # a run was cut off in the middle of a line
                        with path.open("a", encoding="utf-8") as out:
                            out.write("\n")
                    for line in text.splitlines():
                        try:
                            answer = json.loads(line)
                        except json.JSONDecodeError:
                            continue  # the cut-off line: its notice is asked again
                        self.kept[key][answer["id"]] = answer
            return self.kept[key]

    def _keep(self, key: str, answer: dict) -> None:
        path = self.folder / "answers" / f"{key}.jsonl"
        with self.lock:
            path.parent.mkdir(parents=True, exist_ok=True)
            with path.open("a", encoding="utf-8") as out:
                out.write(json.dumps(answer, ensure_ascii=False) + "\n")
            self.kept[key][answer["id"]] = answer

    def _lessons_path(self, company: str, kind: str, n: int) -> Path:
        return self.folder / "lessons" / company / self._source(kind, n) / f"round {n}.json"

    def distilled(self, company: str, kind: str, n: int) -> dict | None:
        path = self._lessons_path(company, kind, n)
        return json.loads(path.read_text(encoding="utf-8")) if path.exists() else None

    def revisions(self, company: str, kind: str, upto: int) -> list[dict]:
        """The revisions of the lessons after round upto, oldest first. A round can add none."""
        found = []
        for n in range(1, upto + 1):
            made = self.distilled(company, kind, n)
            if made and made["text"]:
                found.append({"number": len(found) + 1, "text": made["text"], "why": made["why"], "run": f"r-lessons-{n}", "round": n})
        return found

    def spent(self) -> float:
        total = 0.0
        for path in self.folder.glob("answers/**/*.jsonl"):
            total += sum(b["cost"] for a in self.answers(path.relative_to(self.folder / "answers").as_posix()[:-6]).values() for b in a["bills"])
        for path in self.folder.glob("lessons/**/*.json"):
            total += sum(b["cost"] for b in json.loads(path.read_text(encoding="utf-8"))["bills"])
        # The calls of a distiller run that was stopped were paid too. The run was then made again.
        for path in self.folder.glob("lessons/**/*.calls"):
            costs = [float(line) for line in path.read_text(encoding="utf-8").splitlines()]
            made = path.with_suffix(".json")
            total += sum(costs) - (sum(b["cost"] for b in json.loads(made.read_text(encoding="utf-8"))["bills"]) if made.exists() else 0)
        return total

    # --- what a learner has seen --------------------------------------------------------

    def reviewed(self, company: str, kind: str, way: str, upto: int) -> list[dict]:
        """Each notice that a learner answered up to a round, with its answer and its review, or None."""
        seen = []
        for n in range(1, upto + 1):
            given = self.answers(self.round_key(company, kind, way, n))
            for notice in self.teaching[company][n - 1]:
                answer = given[notice["id"]]
                review = cases.review(kind, self.companies[company], notice, answer["answer"], self.changed(kind, n))
                seen.append({"notice": notice, "round": n, "answer": answer, "review": review})
        return seen

    def past(self, company: str, kind: str, way: str, upto: int) -> list[tuple[dict, dict]]:
        return [(s["notice"], s["review"]) for s in self.reviewed(company, kind, way, upto) if s["review"]]

    def beside(self, company: str, kind: str | None, way: str, upto: int):
        """A function that gives what a way puts beside a notice, after round upto."""
        if way == "lessons":
            revisions = self.revisions(company, kind, upto)
            text = ways.lessons(revisions[-1]["text"] if revisions else None)
        elif way == "all reviews":
            text = ways.all_reviews(self.past(company, kind, way, upto))
        elif way == "search":
            return ways.Search(self.past(company, kind, way, upto)).beside
        elif way.startswith("rules"):
            text = ways.rules(self.companies[company], way == "rules changed")
        else:
            text = ""
        return lambda notice: text

    def snapshot(self, company: str, kind: str, upto: int) -> dict[str, str]:
        """The snapshot folder that the distiller gets after round upto."""
        about, revisions = self.companies[company], self.revisions(company, kind, upto - 1)
        runs = []
        for s in self.reviewed(company, kind, "lessons", upto):
            had = [r for r in revisions if r["round"] < s["round"]]
            beside = ways.lessons(had[-1]["text"]) if had else ""
            notice, answer = s["notice"], s["answer"]
            talk = [{"role": "user", "content": [{"kind": "text", "text": ways.prompt(about, notice, beside)}]},
                    {"role": "assistant", "content": [distiller._block(b) for b in answer["content"]]}]
            runs.append({
                "run": "r-" + hashlib.sha256(notice["id"].encode()).hexdigest()[:8], "question": ways.question(about, notice),
                "answer": answer["answer"], "reason": answer["reason"], "review": s["review"], "revision": had[-1]["number"] if had else 0,
                "conversation": {"model": ways.MODEL, "system": ways.SYSTEM, "tools": ["answer"], "messages": talk},
            })
        return distiller.snapshot(runs, revisions)

    @cached_property
    def learners(self) -> list[tuple[str, str]]:
        return [(company, kind) for company in self.companies for kind in cases.KINDS]

    # --- the run ------------------------------------------------------------------------

    def run(self, call, answers_at_once: int = 8, distillers_at_once: int = 6, say=print) -> None:
        self.folder.mkdir(parents=True, exist_ok=True)
        for n in range(1, self.shape.rounds + 1):
            passes = {}
            for company, kind in self.learners:
                for way in ways.LEARNING:
                    passes[self.round_key(company, kind, way, n)] = (company, kind, way, n - 1, self.teaching[company][n - 1])
            self._answer(call, passes, answers_at_once, f"round {n}", say)
            self._distill(call, n, distillers_at_once, say)
        passes = {}
        for company in self.companies:
            for key, (kind, way, upto) in self.test_keys(company).items():
                passes[key] = (company, kind, way, upto, self.test)
        self._answer(call, passes, answers_at_once, "test", say)

    def _answer(self, call, passes: dict, at_once: int, what: str, say) -> None:
        jobs = []
        for key, (company, kind, way, upto, notices) in passes.items():
            have = self.answers(key)
            missing = [n for n in notices if n["id"] not in have]
            if missing:
                beside = self.beside(company, kind, way, upto)
                jobs += [(key, self.companies[company], notice, beside) for notice in missing]
        say(f"{what}: {len(jobs)} answers to get, in {len(passes)} passes")

        done = iter(range(1, len(jobs) + 1))

        def one(key, company, notice, beside):
            self._keep(key, ways.ask(call, company, notice, beside(notice)))
            with self.lock:
                got = next(done)
            if got % 500 == 0:
                say(f"  {got} of {len(jobs)}")

        _all(at_once, one, jobs)

    def _distill(self, call, n: int, at_once: int, say) -> None:
        jobs = [(c, k) for c, k in self.learners if self._source(k, n) == k and self.distilled(c, k, n) is None]
        say(f"round {n}: {len(jobs)} runs of the distiller")

        def one(company, kind):
            earlier = self.revisions(company, kind, n - 1)
            path = self._lessons_path(company, kind, n)
            path.parent.mkdir(parents=True, exist_ok=True)

            def paid(**given):
                reply = call(**given)
                with path.with_suffix(".calls").open("a", encoding="utf-8") as out:
                    out.write(f"{reply['cost']!r}\n")
                return reply

            made = distiller.distill(paid, self.snapshot(company, kind, n), earlier[-1] if earlier else None)
            with self.lock:
                part = path.with_suffix(".part")
                part.write_text(json.dumps(made, indent=1, ensure_ascii=False) + "\n", encoding="utf-8")
                part.replace(path)
            if made["outcome"] != "done":
                say(f"  {company}, {kind}: no new lessons ({made['outcome']}: {made['error'][:160]})")

        _all(at_once, one, jobs)


def _all(at_once: int, work, jobs: list[tuple]) -> None:
    """Do every job. After the first error no further job starts, and the error is raised."""
    with ThreadPoolExecutor(at_once) as pool:
        futures = [pool.submit(work, *job) for job in jobs]
        try:
            wait(futures, return_when=FIRST_EXCEPTION)
        finally:  # also when the wait itself is broken off
            for future in futures:
                future.cancel()
    for future in futures:
        if not future.cancelled():
            future.result()
