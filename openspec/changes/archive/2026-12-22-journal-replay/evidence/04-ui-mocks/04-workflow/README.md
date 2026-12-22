# Mock of the run viewer: the drawing of a workflow

A `workflow.json` drawn as a picture, in three visual languages. Open `index.html` for the drawing, `visuals.html` for the catalog of every element, and `compare.html` for the three side by side. Each page is one file and needs nothing else.

The manifests are copied from loom-engine's `workflows/`, unchanged. The runs and their paths are invented. The page keeps everything in memory.

This mock has variants, by the owner's word in round 2. Switch them with the dark bar at the bottom of the page, its left and right arrows, or the arrow keys. The address keeps the choice: `?variant=A`, `?variant=B` or `?variant=C`.

| Variant | Its language |
| --- | --- |
| **A: Shapes** | Each kind has its own shape: a rounded card for an agent step, a diamond for a gate, a dark dot for the start, pills for the ends. The ways along the workflow are lines; a loop is a return arc with the answer and a visits counter on it; the ways out that nothing maps are a red cluster of outcome marks, then the abandon mark. |
| **B: Cards** | Everything is the same card, told apart by an icon tile and a colour band. The ways out of a step are chips inside its card; a loop is a bracket in the left margin with the answer and the counter; the memory is a rail beside the cards, with a dot where a step reads it. |
| **C: Mix** (round 3) | The cards of B, with the gate as A's diamond and the loop as A's return arc with its counter. |

![Variant A on deep-research, with the path of r-7c41e9](drawing-A.png)

![Variant B on deep-research, with the path of r-7c41e9](drawing-B.png)

![Variant C, the Mix, on deep-research, with the path of r-7c41e9](drawing-C.png)

The catalog, one picture per variant: [visuals-A.png](visuals-A.png), [visuals-B.png](visuals-B.png) and [visuals-C.png](visuals-C.png). `screenshot.png` is the same as `drawing-A.png`.

## The three side by side (round 3)

The owner asked: "Show me one example with each method please". `compare.html` draws the same workflows once in A, once in B and once in the Mix, stacked under clear headings, each with the path of a finished run, and one line on what each language is good and bad at. Nothing to switch. `?only=A`, `?only=B` or `?only=Mix` shows one language alone.

The brief asked for cve, the smaller workflow. cve has one step and no gate and no loop, so on cve alone the Mix looks exactly like B. The page therefore draws cve (run `r-6d2f57`) and, beside it, `recall` (run `r-a1c7f0`), the smallest workflow with a gate and a loop.

![The three languages, stacked](compare.png)

One picture per language, about 900 pixels wide: [compare-A.png](compare-A.png), [compare-B.png](compare-B.png), [compare-Mix.png](compare-Mix.png).

## What to try

| Try | What it shows |
| --- | --- |
| Look at `deep-research` | The start, the steps from the entry, and `deliver`. The gate `plan` goes on with `approve` and back with `revise`. |
| Look at the loop | A: a dashed amber arc from the gate back to `scope`, with `revise` and the counter `max 3`. B: a bracket at the left with the same. The counter is `max_visits` of `scope`. |
| Look at the red marks beside each agent step | The outcomes the step does not map (`ask`, `escalate`, `limit`, `invalid`), each as its own mark, then the abandon mark. Hover a mark for its meaning. |
| Pick "Path of r-7c41e9" | What ran, what runs, what waits, what has not run yet. The counter turns into `2/3`: `scope` used 2 of its 3 visits. `research` shows its launches: a red dot, the retry mark, a green dot. |
| Press a step | The side panel: from the manifest, the module, its Dagger name, secrets, `max_visits` and where each outcome goes; from the module code, the model, the effort, the tools and the budget. For a gate: its answers and its methods. |
| Press the memory `recall` | What the memory is for, whether a step writes it, and how a run binds it. |
| Pick `cve-severity` | A workflow with one step and no loop, in both languages. `recall` reads a snapshot and writes its slot. |
| Press "Visuals" | The catalog: every element once, with its name and its meaning. |
| Press the arrows of the bar at the bottom | Switches the language, here and in the catalog. |

Words in the address: `?wf=cve`, `?run=r-7c41e9`, `?step=research`, `?step=slot:recall` (the memory), `?variant=B`, `?theme=dark`, `?plain`. The pictures are `?wf=deep-research&run=r-7c41e9&step=research&variant=A` (and `B`).

## The elements

What Loom supports today, as `openspec/specs/workflow-manifests/spec.md`, `gate-methods` and `workflow-slots` say. Each has a visual in both languages.

| Element | Meaning | A | B |
| --- | --- | --- | --- |
| Start | The entry: a run begins here | dark dot with a play mark | card, ink band, play icon |
| Agent step | A Dagger module that runs a model | rounded card, green line | card, green band, spark icon |
| Gate | A person answers, with a closed answer | amber diamond | card, amber band, person icon |
| Deliver, abandon | The two ends of a run | green pill; red dashed pill and a red mark | end cards |
| Outcomes `done`, `ask`, `escalate`, `limit`, `invalid` | What an agent step returns | a mark each: tick, ?, up arrow, loop with a slash, ! | the same marks, in chips |
| Unmapped outcome | No edge, so the run is abandoned | red cluster of marks, then the abandon mark | one red chip of marks, ending in the abandon mark |
| Gate answer | A closed answer and where it leads | a label on the edge | a chip "approve → research" |
| Gate `limit` edge | Optional: where a gate goes past its `max_visits` | dotted red edge with the limit mark | red chip "limit → ..." |
| Methods `command`, `annotate` | How a person answers | terminal and pen icons on a stem from the diamond | the same icons at the corner of the card |
| Loop with `max_visits` | A cycle; past the limit the outcome is `limit` | return arc, answer label, counter `max 3` or `2/3` | bracket at the side, with the same |
| Memory, read or write | A shared file that lives across runs, bound at start | a cylinder by the start, a small cylinder on each step; a pen where a step writes | the memory rail: a memory card, then a dot per step, a pen dot where a step writes |
| Secret | A key handed to a step by name | dashed chip with a key | the same chip |
| Retry, on a run's path | A failed launch, then a second | red dot, retry mark, green dot | the same, on the card |
| Path states | ran, running now, waits, not yet | green line, blue glow, amber glow, dashed and faded | the same on the card |

## Round 2

The owner wrote on the loop footnote: "Instead of text i would like for this to be icons or visuals. Lets design a set of visuals for each step type we want to support for now. Lets mock this."

- The sentence under the loop is gone. The loop is now a visual: a return arc (A) or a bracket (B), with the answer and a visits counter.
- The exits ("ask, escalate, limit, invalid → abandon") are now marks, not words.
- A catalog page, `visuals.html`, shows each element once, with its name and its meaning.
- Two visual languages, A and B, with the switcher of the prototype skill. The drawing uses the same switch, so both show on the real deep-research and cve manifests.

## Round 3

- `compare.html`: the three languages side by side, see above.
- The Mix is variant C of the switcher, on `index.html` and on `visuals.html`.
- The owner picked the word **Memory** for a slot: "It fits best with what recall does". The drawing, the side panel and the catalog say "memory": "Memory, read" and "Memory, write", and in B the memory rail. The workflow file still calls it `slots`, and the command `--slot`, until a rename change.
- A step with more than three tools shows their count ("6 tools"), so its chips fit the card.

## Where each part comes from

| Part | v0 source (`loom-framework-v0/internal/runview/`) | loom-engine data |
| --- | --- | --- |
| The spine from start to end | `page.html:2293-2700` (`flowNode`, `flowEdge`), CSS at `page.html:195-280` | `entry`, `steps`, `on` of the manifest |
| Gate with its answers | `flowFacts`, `answers`, `pass` | `kind: gate`, `answers`, `methods`, `on` |
| Exits | `fexit`: an answer that stops the run | an outcome or answer with no entry in `on` ends the run as abandoned (`workflow-manifests/spec.md`, "Next") |
| Loop and its limit | `loopBack`, `maxLoops`, `.ffoot` | a gate answer that goes back up the spine, and `max_visits` of its target |
| Path of a run | "Show path", `traceAt`, `page.html:1740-1910` | step visits, gate answers and launches from the journal |
| Step details | `flowLine`: name, label, description | the manifest entry; the module code for model, effort and tools |
| Memory | none in v0 | `slots` of the manifest (`workflow-slots/spec.md`); the file still calls it `slots` until a rename change |

## Invented or open

- **Invented:** the paths of the runs, and the run ids. The icons are drawn for the mock.
- **Copied, not from the manifest:** model, effort, tools and budget come from constants in the Python code of each step module.
- **Open:** which language: A, B or the Mix. A and B disagree on where the ways out live: on lines and marks beside the step (A), or in chips inside it (B). The Mix keeps B's chips and takes A's diamond and arc.
- **Open:** the rename of `slots` to memory in the workflow file and in `--slot` needs a change of its own.
- **Open:** the manifest names no model, effort or tools. A real drawing would need them in the manifest, or a record of them at run start.
- **Open:** the drawing finds a loop by an answer that points back up the spine. That fits all five workflows of today; a manifest with branches would need a layout of its own.
- **Open:** v0 draws the run's own copy of the flow. loom-engine copies the topology into `runs.topology` at start, so a drawing of a run should read that copy, not today's `workflow.json`.
- **Not shown:** zoom and "Fit". loom-engine has no nested flows.
