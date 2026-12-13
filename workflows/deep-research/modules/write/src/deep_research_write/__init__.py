"""The step module write of the deep-research workflow: write the report.

run takes the bundle and returns the envelope as a JSON string
(docs/program-design.md). After a change of the function list, run
`dagger generate -y`: the list that Dagger reads is generated.
"""

from __future__ import annotations

import datetime
import json

from dagger import function, object_type
from dagger_clients.core import File
from loom_role import role
from loom_role.chat import Chat

from . import checks, prompts
from .artifacts import report_artifacts

# The model and effort of both baselines (docs/milestones/1-mvp/questions.md).
MODEL = "claude-opus-5-5"
EFFORT = "high"
WRITE_TOKENS = 32000  # for the report, thinking included


async def read(bundle: File) -> dict:
    return json.loads(await bundle.contents())


@object_type
class DeepResearchWrite:
    @function(cache="never")
    async def run(self, bundle: File) -> str:
        """Write the report from the findings."""
        b = await read(bundle)
        findings = b["outputs"]["research"]["findings"]
        urls = {f["url"] for f in findings}
        # One model call for the report, one more if its check fails, one for
        # its length, and one in case a reply is cut off.
        chat = Chat(MODEL, prompts.WRITE_SYSTEM, effort=EFFORT, max_steps=4, max_tokens=WRITE_TOKENS)

        def read_report(reply: str) -> tuple[object, list[str]]:
            report = reply.strip() + "\n"
            return report, checks.check_report(report, urls)

        def read_report_and_figures(reply: str) -> tuple[object, list[str]]:
            report, errors = read_report(reply)
            for m in checks.check_figures(report, findings):
                pages = {checks.page_key(url) for url in m["urls"]}
                errors.append(prompts.figure_error(m, [f for f in findings if checks.page_key(f["url"]) in pages]))
            return report, errors

        # A figure that no finding of its page holds goes back once, like an
        # address. A second report with such a figure is kept, and the output
        # lists the figures, because the rest of the report may serve.
        prompt = prompts.write(b, datetime.date.today().isoformat())
        outcome, report, error = await role.checked(chat, prompt, read_report_and_figures, read_report)
        if outcome != "done":
            return role.envelope(outcome, conversations=[await chat.conversation()], error=error)

        # A request may set word limits, and a model counts badly. So the
        # step counts, and the writer compares the numbers with the request.
        # A shorter report is taken if it passes the same check and has no
        # more unmatched figures.
        unmatched = checks.check_figures(report, findings)
        reply = await chat.send(prompts.length(checks.words(report), checks.words(checks.opening(report))))
        shortened = False
        if reply is not None and reply.strip().rstrip(".").upper() != "OK":
            shorter, errors = read_report(reply)
            shorter_unmatched = checks.check_figures(shorter, findings)
            if not errors and len(shorter_unmatched) <= len(unmatched):
                report, unmatched, shortened = shorter, shorter_unmatched, True

        linked, _ = checks.report_links(report, urls)
        output = {
            "title": checks.title(report),
            "words": checks.words(report),
            "sources": len(linked),
            "shortened": shortened,
        }
        if unmatched:
            output["unmatched_figures"] = unmatched
        artifacts = report_artifacts(report, findings)
        return role.envelope("done", output, artifacts=artifacts, conversations=[await chat.conversation()])
