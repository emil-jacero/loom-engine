# UI mocks of the Loom run viewer

A throwaway UI prototype of the Journal Replay run. Open `index.html` in a browser. Each page is one file and needs no server. All data is invented.

## Question

What should the four features of the viewer look like, before any build: the run list, starting a run, the insight view of one run, and the drawing of a workflow? The owner asked for one mock per feature, styled like the mocks of the loom-design repo, so in round 1 no page had variants. In round 2 the owner asked for two visual languages of the workflow drawing, so `04-workflow/` now has variants A and B.

## The mocks

| Folder | Feature | Comes from |
| --- | --- | --- |
| `01-run-list/` | Running and earlier runs from `.loom/loom.db`, a status filter, live rows, and a tab of workflows | v0 `internal/runview/front.html` |
| `02-start-run/` | Pick a workflow, the question, the prompt and the slot bindings; the run waits for `loom serve` | `loom start` in loom-engine `cmd/loom/main.go` |
| `03-insight/` | The v0 run page restyled: scrubber and playback, step lanes, steps tree, one row per model call with the thinking apart, tool calls with their results, gate answers, artifacts, and the raw request and reply of a call | v0 `internal/runview/page.html` |
| `04-workflow/` | A real `workflow.json` drawn as the v0 Flow tab draws a flow, with the path of a run on top | v0 `page.html` Flow tab; loom-engine `workflows/*/workflow.json` |

Each folder holds its own `README.md` (what to try, what is invented or open, the v0 source of each part) and a `screenshot.png` at 1440x900.

## Invented here

- The record kind `loom.model.call` and its fields.
- Raw bodies stored by digest.
- The fields of a request body (the real request of Dagger was not checked).
- The "loom serve is running" mark.

## Open points met while building

- Who runs `loom serve`. A viewer that starts it holds the model keys.
- What the list shows for the runs of another `.loom`.
- The request id stands only in a reply header, so keeping bodies only means the kernel copies the id out first.
- A record written at the end of a call cannot show a call that is still open.
- Whether the calls of a failed launch get records, a call cut off in the middle of its reply included.
- The wait at a gate has no journal record of its own.
- The manifest names no model and no tools.
- Starting a run is a write, and the v0 viewer only read.
- Loom stores no prices.

## Round 2

The owner's feedback on round 1, and what changed. The run list (`01-run-list/`) is unchanged.

| Page | The owner said | What changed |
| --- | --- | --- |
| `03-insight/` | The step lanes: "more clearer than the original. Good!" | Kept as they were. |
| `03-insight/` | "Make this a playbutton that is easy to see." | Play is a large round icon button, the first control of the bar; it turns into pause. |
| `03-insight/` | The "Lanes" button: "Move this into Lanes and use a dropdown arrow icon." | The lanes panel has a header: an arrow that folds it, and a menu with an arrow icon for the view, by time or by tokens. |
| `03-insight/` | The lanes: "I want to be able to resize this." | A grip on the lower edge sets the height. |
| `03-insight/` | The steps: resize it, and hide it. The detail panel: hide it with an icon, and resize it. | A grip on the inner edge of each panel sets its width. An icon hides the panel to a thin strip, and the strip brings it back. Sizes and hidden panels live in memory only; a real build could keep them in localStorage. |
| `04-workflow/` | On the loop footnote: "Instead of text i would like for this to be icons or visuals. Lets design a set of visuals for each step type." | The sentence is gone. Two visual languages, A (a shape per kind) and B (uniform cards with icons and colour bands), cover every element Loom supports today: start, agent step, gate, deliver, abandon, the five outcomes, unmapped outcomes, gate answers and the gate limit edge, the two methods, loops with a visits counter, slots read and write, secrets, and a retry on a run's path. A new catalog page, `visuals.html`, shows each element once with its meaning. A switcher bar at the bottom flips both pages between A and B. |
| `02-start-run/` | "What are slots? I don't understand this concept." | The section is headed "Lessons from earlier runs", with `slot recall` small beside it, and one sentence on what the run does with them. The newest lessons are bound by default; another version, or none, is under a fold. The technical words moved to the design note. |

New pictures: `03-insight/screenshot.png` and `screenshot-tokens.png`, `02-start-run/screenshot.png`, `04-workflow/drawing-A.png`, `drawing-B.png`, `visuals-A.png`, `visuals-B.png` and `screenshot.png`.

## Round 3

| Page | The owner said | What changed |
| --- | --- | --- |
| `04-workflow/compare.html` (new) | On "Which visual language should the workflow drawing use?": "Show me one example with each method please". | The same workflows drawn in A, in B and in a Mix (the cards of B, the gate as A's diamond, the loop as A's return arc with its counter), stacked under clear headings, each with the path of a finished run and one line on what it is good and bad at. The brief asked for cve; cve has no gate and no loop, so on cve alone the Mix looks the same as B. The page draws cve and, beside it, `recall`, the smallest workflow with a gate and a loop. |
| `04-workflow/index.html`, `visuals.html` | | The Mix is variant C of the switcher. |
| Every page | The word slot becomes Memory: "It fits best with what recall does". | Start a run: "Memory: lessons from earlier runs", tag `memory recall`. The drawing and the catalog: "Memory, read", "Memory, write", the memory rail in B. The insight header: `memory recall = deep-research-lessons@4`. The run list: `memory recall = ...` and a "Memory" column. Where a note names the file key, it says the workflow file still calls it `slots` (and the command `--slot`) until a rename change. |

New pictures: `04-workflow/compare.png`, `compare-A.png`, `compare-B.png`, `compare-Mix.png`, `drawing-C.png`, `visuals-C.png`. Retaken with the new word: `02-start-run/screenshot.png`, `03-insight/screenshot.png`, `04-workflow/drawing-A.png`, `drawing-B.png`, `visuals-A.png`, `visuals-B.png`, `screenshot.png`. The run list picture and `03-insight/screenshot-tokens.png` still show the old word in small print.

## Verdict

Rounds 1 and 2 got the owner's feedback on 2026-12-21; round 3 waits for the next, above all on the choice between A, B and the Mix.
