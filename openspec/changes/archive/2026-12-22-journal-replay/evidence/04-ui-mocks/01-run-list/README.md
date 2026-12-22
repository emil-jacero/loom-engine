# Mock of the run viewer: the run list

The first screen of the viewer: the runs of this repo, running and earlier ones, and a tab of the workflows. Open `index.html` in a browser. The page is one file and needs nothing else.

All data is invented. The page keeps everything in memory, so a reload brings back the first state.

![The run list](screenshot.png)

## What to try

| Try | What it shows |
| --- | --- |
| Look at the Status column | The five statuses of the kernel: `ready`, `running`, `waiting`, `delivered`, `abandoned` (`internal/kernel/next.go`). |
| Press a status above the table | The filter. Each button counts its runs. |
| Wait for a minute | Live rows. `r-91f3c2` goes from `ready` to `running` when the fake `loom serve` picks it up, then to `delivered`. `r-e05a17` and `r-7c41e9` are delivered. Duration and tokens tick. |
| Look at `r-2b90d4` | A run that waits at the gate `plan`. The Now column says it waits for you, and names the answers. Its tooltip names `loom answer` and `loom open`. |
| Look at the two abandoned runs | The Now column gives the reason: an invalid step after 2 launches, and a step past its `max_visits`. |
| Press a row | Opens the insight view of the run. The mock holds one recorded run, `r-7c41e9`, so every row opens that one, with a line that says so. |
| Press a workflow name | Opens the drawing of that workflow. |
| Press "Workflows" | One row per folder of `workflows/`: its steps from the entry, its slots, its runs, and the buttons "Drawing" and "Start a run". |
| Press "Start a run" | Opens the start form. |

Words in the address: `?status=waiting` sets the filter, `#workflows` opens the second tab, `?theme=dark`, `?plain` hides the design notes.

## Where each part comes from

| Part | v0 source (`loom-framework-v0`) | loom-engine data |
| --- | --- | --- |
| The table and its columns | `internal/runview/front.html`: Run, Flow, Task, Status, Now, Started, Duration, Tokens; rows from `internal/runs/rows.go:21-40` | `runs` table: `id`, `workflow`, `state`, `status`, `launches` (`internal/kernel/sqlite.go:19-74`); start and end from `loom.run.start` and `loom.run.end` |
| The status filter | `front.html:120-162` | the statuses of `internal/kernel/next.go:24-31`, in place of v0's |
| Live rows | `front.html`, server-sent events from `/api/runs/stream`, a rescan every second | follow the journal of `.loom/loom.db` |
| Tokens | v0 sums `usage` of `finish` and `retry` lines (`rows.go:62-74`) | the sum of `usage` over the per-call records (invented, see below) |
| "Waits for you" | v0's `waiting` flag and review URL (`rows.go:78-99`) | `status = waiting`, and the `answers` of the gate in the manifest |
| The workflows tab | none in v0 | the folders of `workflows/` and their `workflow.json` |

## Round 3

Only the word: under each question, the binding reads `memory recall = ...` where it said `slot`, and the Workflows tab has a "Memory" column.

## Invented or open

- **Invented:** every run, question, time and token count. The token count assumes the new per-call journal records.
- **Invented:** the line "loom serve is running" at the top right. Nothing tells a viewer today whether `loom serve` runs.
- **Open:** what the list shows for runs of another `.loom`, for example a second checkout of the repo, or a `LOOM_HOME` set to another folder. The mock reads only `.loom` of this repo.
- **Open:** two folders name their workflow `deep-research` (`workflows/deep-research` and `workflows/stub`). A run stores the name and the module path, so the list can tell them apart only by the path.
- **Open:** whether the list hides old runs, as v0 hides old-format runs.
- **Not shown:** feedback on delivered runs, and the project artifacts.
