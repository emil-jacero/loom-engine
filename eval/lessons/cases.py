"""The cases of the lesson test: the notices, the companies with their hidden rules, and the person that code plays.

The design is docs/milestones/8-recall-verification/lesson-test.md.
"""

from __future__ import annotations

import hashlib
import json
import re
from dataclasses import dataclass
from pathlib import Path

HERE = Path(__file__).resolve().parent
ANSWERS = ("bid", "partner", "watch", "skip")
KINDS = ("full", "sparse", "noisy", "one-sided", "changing")
SHOWN = ("country", "value-eur", "framework", "procedure", "eu-funds", "days-to-deadline")
NO_REASON = "No reason given."  # Loom takes no correction without a reason

DRY_FROM = 800  # the notices before this one teach, and the ten from here on are for the dry run only
TEST_FROM = 810  # the notices from here on test

CATEGORIES = {  # the main groups of the EU's list of things that public bodies buy
    "03": "farm products", "09": "fuel or electricity", "14": "minerals", "15": "food", "18": "clothing", "19": "leather or textiles",
    "22": "printed matter", "24": "chemicals", "30": "computers and office machines", "31": "electrical equipment",
    "32": "radio, network or telecom equipment", "33": "medical equipment or medicine", "34": "vehicles", "35": "security or defence equipment",
    "37": "sports goods or instruments", "38": "laboratory or measuring equipment", "39": "furniture", "41": "water", "42": "industrial machines",
    "43": "machines for mining or building", "44": "building materials", "45": "building work", "48": "software packages",
    "50": "repair and maintenance", "51": "installation of equipment", "55": "hotels or catering", "60": "transport",
    "63": "travel or support for transport", "64": "post or telecom services", "65": "the supply of water, gas or power",
    "66": "banking or insurance", "70": "real estate", "71": "architecture or engineering", "72": "IT services", "73": "research",
    "75": "public administration", "76": "services for oil and gas", "77": "farming, forestry or gardening", "79": "business services",
    "80": "teaching or training", "85": "health or social care", "90": "cleaning, waste or environmental services",
    "92": "culture, sport or leisure", "98": "other services for a community",
}
SECTORS = {"health": "health", "education": "education"}
COUNTRIES = {"NOR": "Norway", "SWE": "Sweden", "DNK": "Denmark", "FIN": "Finland", "ISL": "Iceland", "IRL": "Ireland", "MLT": "Malta", "CYP": "Cyprus"}
CONTRACTS = {"supplies": "goods", "services": "a service", "works": "building or other work"}
FRAMEWORKS = {
    "fa-wo-rc": "a framework agreement, with no new competition for each order",
    "fa-w-rc": "a framework agreement, with a new competition for each order",
    "fa-mix": "a framework agreement, partly with a new competition for each order",
    "none": "no framework agreement",
}
PROCEDURES = {"neg-w-call": "a negotiated procedure", "restricted": "a restricted procedure", "comp-dial": "a competitive dialogue", "open": "an open procedure"}
ONCE = (
    "Just this once: the director has promised it.",
    "Just this once: it is what the board asked for this week.",
    "Just this once: an old customer called about it.",
)


def draw(label: str, key: str) -> float:
    """A number from 0 to 1 that only the two texts decide, so that every run of the test draws the same."""
    return int.from_bytes(hashlib.sha256(f"{label}:{key}".encode()).digest()[:8]) / 2**64


# --- notices ---------------------------------------------------------------


def notices() -> list[dict]:
    return json.loads((HERE / "notices.json").read_text(encoding="utf-8"))


def _title(notice: dict) -> str:
    return re.sub(r"\W+", " ", notice["title"]).strip().lower()


def test_pool(all_notices: list[dict]) -> list[dict]:
    """The notices that may test: none has the title of a teaching notice or of an earlier test notice."""
    seen = {_title(n) for n in all_notices[:TEST_FROM]}
    pool = []
    for notice in all_notices[TEST_FROM:]:
        if _title(notice) not in seen:
            seen.add(_title(notice))
            pool.append(notice)
    return pool


# --- companies -------------------------------------------------------------


@dataclass(frozen=True)
class Company:
    name: str
    line: str  # what the agent is told about the company
    rules: tuple  # each a dict with text, answer and when; the first that fits decides
    change: dict  # the number of one rule, its new answer and its new text

    def rule(self, notice: dict) -> int:
        """The place of the rule that decides the notice, counted from 0."""
        return next(i for i, rule in enumerate(self.rules) if all(holds(c, notice["fields"].get(c["field"])) for c in rule["when"]))

    def answer(self, notice: dict, changed: bool = False) -> str:
        rule = self.rule(notice)
        return self.change["answer"] if changed and self.touched(notice) else self.rules[rule]["answer"]

    def touched(self, notice: dict) -> bool:
        """Whether the change gives the notice another right answer."""
        return self.rule(notice) == self.change["rule"] - 1

    def rules_text(self, changed: bool = False) -> str:
        texts = [self.change["text"] if changed and i == self.change["rule"] - 1 else r["text"] for i, r in enumerate(self.rules)]
        return "The rules of the company. The first one that fits the notice decides the answer:\n" + "\n".join(f"{i}. {t}" for i, t in enumerate(texts, 1))


def company(name: str) -> Company:
    value = json.loads((HERE / "companies" / f"{name}.json").read_text(encoding="utf-8"))
    found = Company(value["name"], value["line"], tuple(value["rules"]), value["change"])
    if found.name != name or found.rules[-1]["when"] or any(not r["when"] for r in found.rules[:-1]):
        raise ValueError(f"company {name}: only the last rule has no condition, and the name is that of the file")
    changed = found.rules[found.change["rule"] - 1]
    if {r["answer"] for r in found.rules} | {found.change["answer"]} > set(ANSWERS) or changed["answer"] == found.change["answer"]:
        raise ValueError(f"company {name}: an answer is unknown, or the change changes nothing")
    return found


def holds(condition: dict, value) -> bool:
    """Whether a condition holds for the value of its field. A notice with no value fits no condition."""
    if value is None:
        return False
    if "is" in condition:
        return value in condition["is"]
    return value > condition["over"] if "over" in condition else value < condition["under"]


# --- the person that code plays ----------------------------------------------


def fact(field: str, value) -> str:
    """One sentence with the value of one field of one notice. It names no group, no limit and no rule."""
    if field == "value-eur":
        return f"The estimated value is {value:,.0f} euros."
    if field == "country":
        return f"The buyer is in {COUNTRIES[value]}."
    if field == "category":
        return f"It is about {CATEGORIES[value]}."
    if field == "activity":
        return f"The buyer works in {SECTORS[value]}."
    if field == "contract":
        return f"They want {CONTRACTS[value]}."
    if field == "framework":
        return f"It is {FRAMEWORKS[value]}."
    if field == "procedure":
        return f"It is {PROCEDURES[value]}."
    if field == "eu-funds":
        return "EU money pays for a part of it." if value == "eu-funds" else "No EU money pays for it."
    raise ValueError(f"no words for the field {field}")


def reason(company: Company, notice: dict) -> str:
    """What the person says beside the right answer: one fact that the deciding rule looks at, or nothing.

    One reason in three is left out. The last rule looks at no fact, so it gives none either.
    """
    conditions = company.rules[company.rule(notice)]["when"]
    if not conditions or draw("no-reason", company.name + notice["id"]) < 1 / 3:
        return NO_REASON
    condition = conditions[int(draw("which-fact", company.name + notice["id"]) * len(conditions))]
    return fact(condition["field"], notice["fields"][condition["field"]])


def review(kind: str, company: Company, notice: dict, answer: str | None, changed: bool = False) -> dict | None:
    """What the person says about one answer, or None when the person says nothing.

    right is what the person calls right, which is wrong when slip is true. once marks a wrong
    review that says of itself that it holds for this notice only.
    """
    if answer is None:
        return None  # a run with no answer has nothing to review
    key = company.name + notice["id"]
    if kind == "sparse" and draw("sparse", key) >= 1 / 4:
        return None
    right, why, slip, once = company.answer(notice, changed), reason(company, notice), False, False
    if kind == "noisy" and draw("noisy", key) < 0.15:
        others = [a for a in ANSWERS if a != right]
        right, slip = others[int(draw("other", key) * 3)], True
        once = draw("once", key) < 0.5
        why = ONCE[int(draw("words", key) * len(ONCE))] if once else NO_REASON
    if kind == "one-sided" and (answer not in ("bid", "partner") or answer == right):
        return None
    if answer == right:
        return {"kind": "accept", "right": right, "reason": "", "slip": slip, "once": False}
    return {"kind": "correction", "right": right, "reason": why, "slip": slip, "once": once}


# --- the size of a run -------------------------------------------------------


@dataclass(frozen=True)
class Shape:
    companies: tuple
    rounds: int
    batch: int
    test: int
    counts: bool  # False for the dry run: its cases never count

    @property
    def change_after(self) -> int:
        """The last round before the change."""
        return self.rounds // 2


LOOK = Shape(("harrow", "mellin", "tarn", "oriel"), rounds=4, batch=50, test=250, counts=True)
DRY = Shape(("dry",), rounds=2, batch=3, test=4, counts=False)


def batches(shape: Shape, all_notices: list[dict], look: int = 1) -> tuple[dict, list[dict]]:
    """The teaching notices of each company, by round, and the test notices of a look.

    Each company has teaching notices of its own. The dry run takes its ten notices from a part
    that no look uses. Each look has test notices of its own while there are enough.
    """
    size = shape.rounds * shape.batch
    if not shape.counts:
        if size + shape.test > TEST_FROM - DRY_FROM:
            raise ValueError("a dry run has ten cases at most")
        pool = all_notices[DRY_FROM : DRY_FROM + size + shape.test]
        return {shape.companies[0]: _rounds(pool[:size], shape)}, pool[size:]
    if size * len(shape.companies) > DRY_FROM:
        raise ValueError("there are not enough teaching notices")
    teaching = {name: _rounds(all_notices[i * size : (i + 1) * size], shape) for i, name in enumerate(shape.companies)}
    test = test_pool(all_notices)[(look - 1) * shape.test : look * shape.test]
    if len(test) < shape.test:
        raise ValueError(f"there are not enough unused test notices for look {look}")
    return teaching, test


def _rounds(pool: list[dict], shape: Shape) -> list[list[dict]]:
    return [pool[i * shape.batch : (i + 1) * shape.batch] for i in range(shape.rounds)]
