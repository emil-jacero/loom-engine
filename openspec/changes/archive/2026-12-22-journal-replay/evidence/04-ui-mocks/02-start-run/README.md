# Mock of the run viewer: start a run

A form that does what `loom start <workflow> "<question>" [--slot <slot>=<name>[@<revision>]]... [--prompt "<text>"]` does (`cmd/loom/main.go:159-276`). Open `index.html` in a browser. The page is one file and needs nothing else.

All data is invented. A queued run lives only in the memory of the page, until you leave or reload.

![The start form: the lessons section, and a queued run](screenshot.png)

## What to try

| Try | What it shows |
| --- | --- |
| Pick a workflow | The five folders of `workflows/`. The slots, the cost note and the command follow the pick. |
| Type a question and a prompt | The box "The same, as a command" shows the `loom start` line that the form stands for. |
| Read "Memory: lessons from earlier runs" | The memory `recall` (a slot in the workflow file), in plain words: what it holds, one sentence on what the run does with it, and the lessons it uses. The newest version is chosen for you. |
| Open "Use another version, or none" | Pick another lessons file, an older version, or none. With none, the run starts without lessons, and the command has no `--slot`. |
| Pick `recall` | A workflow that reads a snapshot: its question is the name of the workflow to learn from, so the form gives a list. Its lessons are "to read and update", and the fold also offers a new, empty lessons file. |
| Press "Start the run" with no question | The form refuses, as `loom start` does. A prompt of spaces only is refused too. |
| Press "Start the run" | The run is queued as `ready`, with its id. It waits: nothing runs and nothing is spent until `loom serve` picks it up. |
| Press "Mock only: start loom serve" | The run moves to `running` at its first step, and "Open the insight view" appears. |
| Press "See it in the run list" | The list shows the queued run at the top. It goes there in the address, not in storage. |

Words in the address: `?wf=cve` picks a workflow, `?q=...` fills the question, `?theme=dark`, `?plain`.

## Where each part comes from

| Part | Source |
| --- | --- |
| Workflow, question, prompt | `loom start` in `cmd/loom/main.go:28-50` and `:207-276`; the input of a run is `{"question", "prompt"?}` |
| Memory (the slot `recall`) | `openspec/specs/workflow-slots/spec.md`: a declared slot with no flag is empty; a name with no revision binds the newest that counts; only a slot with `write` takes a new name. Every workflow today declares the one slot `recall` |
| The question of `recall` | `cmd/loom/main.go:258-268`: for a workflow that reads a snapshot, the question names the workflow to learn from |
| Models and tokens in the cost note | the module code (`MODEL`, `EFFORT` in each step module, `SEARCH_MODEL` in `modules/tools`) and the invented runs of the list |
| v0 | v0 has no start form: its front page says "start one in a terminal with `loom run <flow>`" (`internal/runview/front.html`) |

## Round 2

The owner asked: "What are slots? I don't understand this concept." The section no longer says "slot", "project artifact" or "revision" in its main text:

- It is headed by what it holds, "Lessons from earlier runs" (or "Lessons to read and update" for `recall`), with `slot recall` small beside the heading.
- One sentence says what the run does with the lessons.
- The newest lessons are bound by default, shown in a green box.
- Another version, or none, is under a fold.
- The technical words are kept in the design note, for the reader who wants them.

## Round 3

The owner picked the word **Memory** for a slot: "It fits best with what recall does". The section is headed "Memory: lessons from earlier runs" (or "Memory: lessons to read and update" for `recall`), and the small tag reads `memory recall`. The design note says that the workflow file still calls it `slots`, and the command `--slot`, until a rename change.

## Invented or open

- **Invented:** the lessons files and their versions (`deep-research-lessons`, `cve-lessons` and so on), the run ids, and the token ranges of "the last runs".
- **Open:** the words. The mock says "version" where the kernel says "revision", and "lessons" because the only slot today holds lessons. A second kind of slot would need its own plain heading.
- **Invented:** the button "Mock only: start loom serve". It only plays what `loom serve` would do.
- **Open: who runs `loom serve`?** A started run waits until `loom serve` executes it. The viewer could start it, ask the person to start it in a terminal, or only say that it is not running. A viewer that starts it holds the model keys and the search key.
- **Open:** a price. Loom records tokens, not money, so the cost note can only give tokens of earlier runs.
- **Open:** whether the viewer may write at all. Today the v0 viewer is read only (any method but GET is refused), and a start is a write to `loom.db`.
- **Not shown:** a cancel for a queued run. The kernel has no such command today.
