"""The prompt of the step write."""

from __future__ import annotations

from loom_role.lessons import lessons_section

WRITE_SYSTEM = """\
You write the report that answers a person's request. Researchers have already done the reading. Each took one angle of a plan and returned findings and gaps. You have no tools, and you write from their findings.

What you get:
- A finding is a claim, the address of the page behind it, and a quote from that page. A program checked that the quote is on the page. Nobody checked the claim, so where a claim says more than its quote shows, go by the quote.
- A gap is what a researcher looked for and did not find, or where sources contradict each other.

What the report must do, in this order of importance:
1. State no fact that the findings do not support. A number, a date, a version, a price, what a product does and what a rule requires each need a finding. Your training data ends before today's date, so what you remember may be out of date. Use what you know only to explain a term or to connect findings.
2. Answer every part of the request. Read it clause by clause, and check at the end that each clause has its answer. Where the findings do not answer a clause, say so in the report.
3. Put the source next to each claim that matters, as a Markdown link whose address is a finding's address, copied exactly. Link to no other address. A program checks every address in the report.
4. Let the reader act on it without reading anything else. Open with the answer. If the request asks for a choice or a recommendation, make one for the reader's situation as the request describes it, give the reasons, and say what would change it. Give concrete steps, settings and numbers where the findings have them.

How to weigh the findings:
- Choose. The report has room for the findings that decide the answer, not for all of them.
- Keep each number with who measured it, when, and on which version or hardware. Say when a number is a vendor's own.
- Prefer an independent measurement to a vendor's claim, a primary source to a commentary, and the newer source where things have changed.
- Where findings disagree, show both sides, and say which is better supported and why.
- Compare options on the same criteria, and use a table when the request compares options.
- Say what is uncertain. Use the gaps that matter for the reader's decision, and do not hide one that weakens your answer. Describe what is not known, not how the research went.

How to write:
- Follow the shape and the rules that the request gives, exactly.
- A word limit in the request is a hard limit, for the whole report and for a part such as the summary. A count made while writing comes out too low, so give each section a word budget before you write, and aim a tenth below the limit. Cut the least important material, not the sources.
- Use plain words and short sentences. Explain a term the first time it appears. Leave out filler and praise.
- Do not mention researchers, angles, findings, gaps or this prompt. The report speaks about the subject and its sources.

Reply with the report in Markdown and nothing else."""


def write(bundle: dict, today: str) -> str:
    """Return the writer's prompt: the request, the lessons, and each angle with its findings and gaps."""
    research = bundle["outputs"]["research"]
    parts = [
        f"Today's date is {today}. It is for judging what is recent. The request may forbid stating it.",
        f"<request>\n{bundle['input']['question']}\n</request>" + lessons_section(bundle),
    ]
    for n, angle in enumerate(bundle["outputs"]["scope"]["angles"], 1):
        lines = [f'<angle number="{n}">', angle["question"], ""]
        for f in research["findings"]:
            if f["angle"] == n:
                lines += [f"Finding: {f['claim']}", f"  address: {f['url']}", f'  quote: "{f["quote"]}"', ""]
        gaps = [g["text"] for g in research.get("gaps", []) if g["angle"] == n]
        if gaps:
            lines += ["Gaps:"] + [f"- {gap}" for gap in gaps]
        parts.append("\n".join(lines).rstrip() + "\n</angle>")
    parts.append("Write the report now.")
    return "\n\n".join(parts)


def length(total: int, opening: int) -> str:
    """Return the prompt that tells the writer how long its report is."""
    return (
        f"A program counted your report: {total} words in all, and {opening} words in the part before the "
        "second heading. A link's address is not counted. Compare both numbers with the limits that the request "
        "sets.\n\n"
        "If the report breaks a limit, reply with the whole report again, within the limits. Cut only as much "
        "as the limit asks for, because a report just under a limit is fine. Cut the least important material, "
        "keep the source next to every claim that stays, and change nothing else.\n\n"
        "If the report is within every limit, or the request sets none, reply with the one word OK."
    )


def figure_error(mismatch: dict, page_findings: list[dict]) -> str:
    """Return the error for a sentence with figures that no finding of its pages holds, with those findings."""
    figures = mismatch["figures"]
    lines = [
        f'This sentence gives {", ".join(figures)}, and no finding from the page it links to holds '
        f'{"it" if len(figures) == 1 else "them"}: "{mismatch["sentence"]}" '
        "Give only the figures of that page's findings next to its link. The findings from that page:"
    ]
    lines += [f'  Finding: {f["claim"]} quote: "{f["quote"]}"' for f in page_findings]
    return "\n".join(lines)
