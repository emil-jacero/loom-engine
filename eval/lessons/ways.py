"""The bid desk, and what each way puts beside the notice."""

from __future__ import annotations

import json
import math
import re
from collections import Counter

import cases
import distiller  # puts loom_role on the path

from loom_role.lessons import lessons_section

MODEL, EFFORT, MAX_TOKENS = "claude-haiku-5-5", "high", 16000  # as the step sort of workflows/tender
SIMPLE = ("all reviews", "search")
LEARNING = ("lessons", *SIMPLE)
NEAREST = 8  # reviews that the search gives
EXCERPT = 60  # words of the text of a notice that a review shows

SYSTEM = """\
You work at the bid desk of a company. You read one public tender notice and decide what the company does with it:
- bid: the company makes an offer on its own.
- partner: the company looks for another firm, and they make an offer together.
- watch: the company makes no offer now, and follows what comes of it.
- skip: the company does nothing with it.
The company has fixed rules for this, and you are not told what they are. When the prompt holds lessons, reviews or rules, use them. Where they say nothing, give the answer that fits the company best.

Give your answer with one call of the tool answer, and write no other reply."""

TOOL = {
    "name": "answer",
    "description": "Give your answer for the notice. answer is one of bid, partner, watch and skip. reason says why you give this answer, in one to three sentences.",
    "input_schema": {
        "type": "object",
        "properties": {"answer": {"type": "string"}, "reason": {"type": "string"}},
        "required": ["answer", "reason"],
        "additionalProperties": False,
    },
    "eager_input_streaming": True,
}


def question(company: cases.Company, notice: dict) -> str:
    """What a run gets: the line of the company and what the agent may see of the notice."""
    shown = {k: notice["fields"].get(k) for k in cases.SHOWN}
    return json.dumps({"company": company.line, "id": notice["id"], "title": notice["title"], "text": notice["text"], "fields": shown}, ensure_ascii=False)


def _fields(notice: dict) -> str:
    return "\n".join(f"- {k}: {'none' if notice['fields'].get(k) is None else notice['fields'][k]}" for k in cases.SHOWN)


def prompt(company: cases.Company, notice: dict, beside: str) -> str:
    return (
        f"<company>\n{company.line}\n</company>\n\n<notice>{notice['id']}</notice>\n\n<title>\n{notice['title']}\n</title>\n\n"
        f"<text>\n{notice['text']}\n</text>\n\n<fields>\n{_fields(notice)}\n</fields>{beside}"
    )


def asked(company: cases.Company, notice: dict, beside: str) -> dict:
    """The arguments of the model call for one notice."""
    said = [{"role": "user", "content": [{"type": "text", "text": prompt(company, notice, beside)}]}]
    return {"model": MODEL, "system": SYSTEM, "messages": said, "tools": [TOOL], "effort": EFFORT, "max_tokens": MAX_TOKENS}


def read_answer(reply: dict) -> tuple[str | None, str]:
    """The answer and the reason in a reply, or None and what is wrong with it."""
    calls = [b["input"] for b in reply["content"] if b["type"] == "tool_use" and b["name"] == TOOL["name"]]
    if len(calls) != 1:
        return None, f"the reply holds {len(calls)} calls of the tool answer ({reply['stop_reason']})"
    answer, why = calls[0].get("answer"), calls[0].get("reason")
    if not isinstance(answer, str) or answer.strip().lower() not in cases.ANSWERS:
        return None, f"the answer is {answer!r}"
    return answer.strip().lower(), why.strip() if isinstance(why, str) else ""


def ask(call, company: cases.Company, notice: dict, beside: str) -> dict:
    """One answer of the bid desk. A reply that fails its check is asked for once more."""
    given, bills = asked(company, notice, beside), []
    for _ in range(2):
        reply = call(**given)
        bills.append({"usage": reply["usage"], "cost": reply["cost"], "seconds": reply["seconds"]})
        answer, why = read_answer(reply)
        if answer:
            break
    return {"id": notice["id"], "answer": answer, "reason": why, "content": reply["content"], "bills": bills}


# --- beside the notice -------------------------------------------------------------


def lessons(text: str | None) -> str:
    """The lessons as every role of Loom gets them."""
    return lessons_section({"memory": {"recall": {"content": text or ""}}})


def rules(company: cases.Company, changed: bool) -> str:
    """The true rules, in the place where the lessons stand."""
    return lessons(json.dumps({"lessons": [{"id": "rules", "text": company.rules_text(changed)}]}))


def _reviewed(notice: dict, review: dict) -> str:
    words = notice["text"].split()
    text = " ".join(words[:EXCERPT]) + (" ..." if len(words) > EXCERPT else "")
    why = f"\nReason: {review['reason']}" if review["reason"] else ""
    return f"<review>\nNotice: {notice['title']}\n{text}\n{_fields(notice)}\nThe right answer: {review['right']}{why}\n</review>"


def all_reviews(past: list[tuple[dict, dict]]) -> str:
    """Every past review, oldest first. past holds pairs of a notice and its review."""
    if not past:
        return ""
    return "\n\n<reviews>\nA person reviewed earlier notices of this company, the oldest first. Where two disagree, the later one is more likely to hold.\n\n" + "\n".join(_reviewed(n, r) for n, r in past) + "\n</reviews>"


class Search:
    """The past reviews by likeness to a notice (BM25 over the title, the text and the fields)."""

    def __init__(self, past: list[tuple[dict, dict]]):
        self.past = past
        self.words = [Counter(self._split(n)) for n, _ in past]
        self.lengths = [words.total() for words in self.words]
        self.mean = sum(self.lengths) / len(past) if past else 0
        self.within = Counter(w for words in self.words for w in words)

    @staticmethod
    def _split(notice: dict) -> list[str]:
        fields = [f"{k}={notice['fields'].get(k)}" for k in ("country", "framework", "procedure", "eu-funds")]
        return re.findall(r"\w+", f"{notice['title']} {notice['text']}".lower()) + fields

    def beside(self, notice: dict) -> str:
        wanted = set(self._split(notice))
        scores = []
        for place, words in enumerate(self.words):
            score = 0.0
            for w in wanted:
                if often := words[w]:
                    rare = math.log(1 + (len(self.past) - self.within[w] + 0.5) / (self.within[w] + 0.5))
                    score += rare * often * 2.2 / (often + 1.2 * (0.25 + 0.75 * self.lengths[place] / self.mean))
            scores.append((-score, -place))
        nearest = sorted(-place for _, place in sorted(scores)[:NEAREST])
        if not nearest:
            return ""
        return "\n\n<reviews>\nA person reviewed earlier notices of this company. These are the ones most similar to this notice, the oldest first. Where two disagree, the later one is more likely to hold.\n\n" + "\n".join(_reviewed(*self.past[i]) for i in nearest) + "\n</reviews>"
