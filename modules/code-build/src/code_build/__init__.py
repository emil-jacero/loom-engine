"""The step in which a model changes the code of a repo.

It gets the files of one commit, and the task as text. The model has four
tools: read, search, edit and run. At the end the step hands over what
differs from the commit, as change.patch. The model says nothing that counts:
code-check proves the change afterwards.

The model can do no more than this: the step has no connection to the repo,
and its commands reach only the hosts that the person listed (ADR 0047).

The state of the work is this object. A tool that changes something returns a
new one, and Dagger goes on with it. What a tool prints is the answer that
the model gets. An error of Python would reach it as a number only, so a tool
prints what is wrong and returns itself.

After a change of the function list, run `dagger generate -y` twice: the
module's client for itself is one generation behind.
"""

from __future__ import annotations

import asyncio
import json
import time

from dagger import QueryError, field, function, object_type
from dagger_clients.code_build import code_build as this_module
from dagger_clients.core import JSON, Container, Directory, File, Secret, core
from loom_code import about, box, change
from loom_role import lessons, role
from loom_role.chat import Chat

from . import work

NOT_TOOLS = ("run", "begin", "code", "shop")
TOOLS = ("read", "search", "edit", "command")
ANSWER = 12_000  # bytes of what a command printed that the model gets
LARGEST = 2_000_000  # bytes of a file that a tool opens

SEARCH = """
grep -rnIE --exclude-dir=node_modules --exclude-dir=.venv --exclude-dir=__pycache__ -e "$1" -- "$2" > /tmp/found 2> /tmp/why
code=$?
cut -c 1-300 /tmp/found | head -n 200
found=$(wc -l < /tmp/found)
if [ "$code" -gt 1 ]; then sed 's/^grep: //' /tmp/why
elif [ "$found" -eq 0 ]; then echo "Nothing was found."
elif [ "$found" -gt 200 ]; then echo "... and $((found - 200)) more lines"; fi
"""


@object_type
class CodeBuild:
    shop: Container | None = field(default=None)

    @function
    async def read(self, path: str, first: int = 1, lines: int = 500) -> CodeBuild:
        """Read a file of the code, with the number of each line, or list a folder. path begins at the folder of the code, such as src/shop.py. first is the first line to read, and lines is how many."""
        try:
            path = work.place(path)
        except ValueError as err:
            print(err)
            return self
        tree = self.shop.directory(box.CODE)
        try:
            print(work.shown(path, await self.text(path), first, lines))
        except TooLarge as err:
            print(err)
        except QueryError:
            try:
                print(f"The folder {path}:\n" + "\n".join(await tree.entries(path=path)))
            except QueryError:
                print(f"There is no file and no folder {path}.")
        return self

    @function
    async def search(self, pattern: str, path: str = ".") -> CodeBuild:
        """Search the code for a pattern, an extended regular expression as grep -E takes it. path is a file or a folder to search in. The answer has the file, the number and the text of each line."""
        try:
            path = work.place(path)
        except ValueError as err:
            print(err)
            return self
        found = core().container().from_(box.GIT_IMAGE).with_mounted_directory(box.CODE, self.shop.directory(box.CODE)).with_workdir(box.CODE)
        print(await found.with_exec(["bash", "-c", SEARCH, "search", pattern, path], disable_dagger_in_dagger=True).stdout())
        return self

    @function
    async def edit(self, path: str, old: str, new: str) -> CodeBuild:
        """Change a file: replace the text old, which has to be in the file exactly once, by the text new. To make a new file, leave old empty."""
        try:
            path = work.place(path)
            text = await self.text(path)
        except (ValueError, TooLarge) as err:
            print(err)
            return self
        except QueryError:
            text = None
        after, said = work.edited(path, text, old, new)
        print(said)
        if after is None:
            return self
        mode = 0o644
        if text is not None:
            mode = await self.shop.stat(f"{box.CODE}/{path}").permissions() & 0o777
        return CodeBuild(shop=self.shop.with_new_file(f"{box.CODE}/{path}", after, permissions=mode))

    @function
    async def command(self, command: str, seconds: int = 120) -> CodeBuild:
        """Run a shell command in the folder of the code, such as the tests. It is stopped after so many seconds, 600 at most. The answer has the code that it ended with, and what it printed."""
        seconds = min(max(seconds, 1), 600)
        done = await box.ran(self.shop, command, seconds=seconds, keep=ANSWER)
        print(f"It ended with the code {done.code}." + (f" It printed:\n{done.said}" if done.said.strip() else " It printed nothing."))
        return CodeBuild(shop=done.box)

    @function
    def code(self) -> Directory:
        """The code as it is now. For the step, and not for the model."""
        return self.shop.directory(box.CODE)

    @function
    def begin(self, shop: Container) -> CodeBuild:
        """Begin the work in a container. For the step, and not for the model."""
        return CodeBuild(shop=shop)

    @function(cache="never")
    async def run(self, bundle: File, files: Directory, gateway_proxy: Secret | None = None) -> str:
        """Let the model work on the task, and hand over the change."""
        begun = time.monotonic()
        given = json.loads(await bundle.contents())
        try:
            repo, chosen = about.read(given), work.settings(given)
            base, source, so_far = change.given(given)
            learned = lessons.lessons_section(given)
            if not work.texts(given):
                raise ValueError("the step takes no text that says what to do")
            await box.usable(repo)
            history = await box.unpacked(files.file(source["path"]), base["commit"])
            history = await box.applied(history, so_far)
        except box.DoesNotApply as err:
            return role.envelope("invalid", error=f"the earlier change does not fit on its commit: {err}")
        except ValueError as err:
            return role.envelope("invalid", error=str(err))
        shop = box.workshop(repo, history.directory(box.CODE), gateway_proxy, given["run"])
        if repo.setup:
            ready = await box.ran(shop, repo.setup, seconds=600, keep=4000)
            if ready.code != 0:
                return role.envelope("invalid", error=f"the setup of the repo ended with the code {ready.code}: {ready.said.strip()}")
            shop = ready.box
        before = shop.directory(box.CODE)
        history = box.ready(history, before)
        # Beside the model, on a copy: which files a run of the tests writes.
        tested = asyncio.create_task(after_tests(shop, repo))

        meter = work.Meter(chosen)

        async def stop(llm) -> str:
            usage = llm.token_usage()
            now = await asyncio.gather(usage.input_tokens(), usage.cached_token_writes(), usage.cached_token_reads(), usage.output_tokens())
            meter.count(work.Tokens(*now))
            return meter.over()

        system = "\n\n".join(part for part in (work.SYSTEM, chosen.instructions) if part)
        chat = Chat(
            chosen.model, system, effort=chosen.effort, max_steps=chosen.turns, max_tokens=16_000,
            tools=this_module().begin(shop), hide=NOT_TOOLS, tool_names=TOOLS, stop=stop,
        )  # fmt: skip
        summary, outcome, error = "", "done", ""
        minutes = work.time_left(chosen, (time.monotonic() - begun) / 60)
        try:
            async with asyncio.timeout(minutes * 60):
                said = await chat.send(work.prompt(given, repo, await box.names(history), begun=bool(so_far)) + learned)
            if said is None:
                outcome, error = "limit", f"{chat.stopped}, so the work is not finished"
            else:
                summary = said
        except TimeoutError:
            outcome, error = "limit", f"the limit of {chosen.minutes:g} minutes was reached, so the work is not finished"
            if minutes < chosen.minutes:
                error += f". The setup was slow and left {minutes:.0f} of them"
        except QueryError as err:
            if meter.turns == 0:
                tested.cancel()
                raise  # nothing is lost, and the kernel launches the step once more
            outcome, error = "invalid", f"the conversation with the model broke off, so the work is not finished: {err}"

        try:
            diff, changed, left_out = await box.difference(history, await now(chat, before), await tested)
        except box.TooLarge as err:  # the conversation is kept, and no second launch pays for the same again
            diff, changed, left_out, outcome, error = "", {}, [], "invalid", str(err)
        output = {"summary": summary + work.left_out(left_out), "changed": changed, "spent": {"turns": meter.turns, "dollars": round(meter.dollars, 4)}}
        calls: dict[str, int] = {}
        for name, _ in await chat.tool_calls():
            calls[name] = calls.get(name, 0) + 1
        why = f"The change of {chosen.model}" + (f", which is not finished: {error}." if error else ".")
        return role.envelope(outcome, output, artifacts=[change.artifact(base, diff, why)], conversations=[await chat.conversation()], tool_calls=calls, error=error)

    async def text(self, path: str) -> str:
        """The text of a file. QueryError means that there is none."""
        file = self.shop.file(f"{box.CODE}/{path}")
        if (size := await file.size()) > LARGEST:
            raise TooLarge(f"{path} has {size} bytes, which is too much for this tool. Use a command.")
        return await file.contents()


class TooLarge(Exception):
    """A file is too large for a tool."""


async def after_tests(shop: Container, repo: about.Repo) -> Directory | None:
    """The code after a run of the tests, or None when that breaks off: the work of the model must not be lost for it."""
    try:
        return await (await box.ran(shop, repo.test, seconds=300, keep=4000)).box.directory(box.CODE).sync()
    except QueryError:
        return None


async def now(chat: Chat, before: Directory) -> Directory:
    """The code as the last tool of the model left it."""
    left = chat.llm.artifacts(include=["code-build/code"])
    if not await left.items():
        return before  # the model called no tool
    # The generated client refuses its own default for arguments, so it is given.
    value = left.one().value(arguments=JSON("{}"))
    return Directory(value._ctx.select_id("Directory", await value.id()))
