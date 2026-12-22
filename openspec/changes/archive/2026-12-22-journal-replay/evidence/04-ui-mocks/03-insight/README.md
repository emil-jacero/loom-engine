# Mock of the run viewer: the insight view of a run

The run page of v0, restyled, on a deep-research run of loom-engine. Open `index.html` in a browser. The page is one file and needs nothing else.

All data is invented. The run is `r-7c41e9`: `scope`, the gate `plan` answered `revise`, `scope` again, `plan` answered `approve`, `research` with a failed first launch and a second one, and `write`. When the page opens, the run is live in `write`, and it is delivered about 40 seconds later.

![The insight view, with a researcher and one call raw](screenshot.png)

## What to try

| Try | What it shows |
| --- | --- |
| Wait for 40 seconds | Follow live. The open call of `write` turns into its record, the report is written, and the run is delivered. The live mark turns into "Finished". |
| Drag the scrubber, or press the arrow keys | The playhead. The tree, the lanes, the feed and the panes all show the run as it was then. |
| Press the large round play button | Playback from the start, at 1x to 60x. It turns into a pause button. "Skip idle" plays the long waits at the gate quickly. "Jump to live" goes back to now. |
| Press the arrow left of "Step lanes" | Folds the lanes away, and brings them back. |
| Open the "By time" menu in the lanes header | Switch the lanes to "By tokens": one bar per step visit, as long as the tokens it used up to the playhead, the failed launch in red. |
| Drag the grip under the lanes | Makes the lanes panel taller or shorter. The grip also takes the arrow keys. |
| Drag the edge between the steps and the timeline, or between the timeline and the detail panel | Makes the steps panel or the detail panel wider or narrower. |
| Press the panel icon at the top of the steps panel, or of the detail panel | Hides that panel to a thin strip. The icon on the strip brings it back. |
| Press the chips under the controls | The kind filter: steps and gates, model calls, the search model, thinking, text, tool calls, artifacts, retries. |
| Press a lane, or a row of the tree | One step visit. Under `research`, each launch and each researcher has a row of its own. |
| Look at a model call | One row per call: model, duration, input, output, cache read and cache write tokens, stop reason, request id. The thinking is apart and folded. The text follows. Each tool call sits beside its result, which went out in the next call. |
| Press "Thinking" on a call | Unfolds the thinking. |
| Look at `research`, launch 1 | The failed launch. Its calls are kept, the call that the API refused with 529 among them, and the calls that were cut when Dagger stopped. The `loom.retry` row gives the reason. |
| Look at the rows of `plan` | The gate waits (a row the page derives), then its answer with its method: the annotate page with a comment, then the command. |
| Press "Raw" on a call | The raw view: the request body, the reply as a stream of events, and the journal record. |
| Press "input" or "output" on a step row | The step's bundle and output in the right pane, and the artifacts it wrote. |
| Press "Flow" at the top | The drawing of the workflow, with the path of this run. |

Words in the address: `?lanes=tokens` opens the lanes by tokens, `?notree` and `?nodetail` open with a panel hidden, `?call=research-1.L2.angle-1.2` opens one call raw, `?angle=1` selects a researcher, `?at=1000` sets the playhead in seconds, `?think` unfolds the thinking of the chosen call, `?step=plan-1` selects a step visit, `?done` opens the run after it ended. The screenshot is `?call=research-1.L2.angle-1.2&angle=1&at=1000&think`.

A second picture shows the lanes by tokens, with both side panels hidden: [screenshot-tokens.png](screenshot-tokens.png).

## Round 2

What the owner asked, and what changed:

- "This new look is more clearer than the original. Good!" The step lanes stay as they were.
- "Make this a playbutton that is easy to see." Play is now a large round icon button, the first control of the bar, and it turns into pause.
- "Move this into Lanes and use a dropdown arrow icon." The "Lanes" button is gone. The lanes panel has a header with an arrow that folds it, and a small menu with an arrow icon that switches the view: by time or by tokens.
- "I want to be able to resize this." (the lanes) A grip on the lower edge sets the height.
- "I want to be able to resize this. And i want to be able to hide this." (the steps) A grip on the right edge sets the width; an icon hides the panel to a strip, and the strip brings it back.
- "I want to be able to hide this. Use an icon" and "I want to be able to resize this." (the detail panel) The same: a grip on the left edge, an icon to hide it, a strip to bring it back.

Panel sizes, the hidden panels and the lanes view live in memory only, so a reload brings back the first layout. A real build could keep them in localStorage.

## Round 3

The word slot became **Memory**. The header reads `memory recall = deep-research-lessons@4`, the run start row says the same, and the run pane heads the binding "Memory", with a line that the journal still calls it `slots` until a rename change.

## Where each part comes from

All v0 paths are in `loom-framework-v0/internal/runview/`. The v0 analysis is `../01-v0-runview-format/findings.md`, the loom-engine journal is `../02-engine-journal-format/findings.md`.

| Part | v0 source | loom-engine data |
| --- | --- | --- |
| Header, status, live mark | `page.html:366-374`, `:1939-1957` | `runs.status`; live while not `delivered` or `abandoned` |
| Scrubber and event marks | `page.html:375-378`, `:900-945` | the `time` of each journal record |
| Playback: play, speed, skip idle, follow, jump to live, newest first | `page.html:379-390`, `:949-990`, `:3005-3045` | same |
| Kind filter | `page.html:1293-1327` | the six record kinds, plus the parts of a model call |
| Step lanes, by time or by tokens | `page.html:2101-2290`; the tokens view is v0's "Tokens" icicle, `page.html:795-830` | one lane per step visit, from `loom.step.start` to `loom.step.end`, a gate from the end of the step before it to `loom.gate.answer`; launches from `attrs.launch` |
| Steps tree, a row per launch | `page.html:2738-2797`, `tree.go` | step visits; launches 1 and 2 (`MaxLaunches`); one row per conversation, named as `chat.py` names it |
| Timeline feed | `page.html:2960-3001`, `timeline.go` | the journal records, and the new per-call records |
| Thinking, text, tool calls paired with results | v0 kinds `thought`, `message`, `tool-call`, `tool-result` with `pair` | the blocks `thinking`, `text`, `tool_call`, `tool_result` of `chat.py`, linked by `call_id` |
| Gate answers and methods | v0 `gate-verdict` | `loom.gate.answer` with `attrs.answer` and `attrs.method` |
| Artifacts written, in place of v0's commit diffs | `page.html:2937-2946` | `artifacts` of `loom.step.end`: name, media type, digest, revision, why |
| Step input and output panes | `page.html:1250-1266`, `:2951-2958` | the bundle of `loom.step.start`, the `output` of `loom.step.end` |
| Raw view, in place of v0's `wire.log` | `runview.go:205-233`, the wire link in the tree | the raw request body and reply body that the kernel's model proxy sees (`internal/kernel/proxy.go`) |

## Invented or open

- **Invented:** the record kind `loom.model.call` and its fields: `launch`, `conversation`, `call`, `model`, `started`, `duration_ms`, `stop_reason`, `usage`, `request_id`, `error`; a body with `thinking`, `text`, `tool_calls` and the digests of the raw request and reply. The owner decided one record per call; the names are the mock's.
- **Invented:** where the raw bodies live. The mock names them by digest, as if they were in the artifact folder. Inline in the record is the other choice.
- **Invented:** the fields of the request body, `thinking` and `output_config` among them. Nobody checked what Dagger sends.
- **Open:** the request id is a header of the reply (`request-id`). The owner decided to keep bodies only, so the kernel must copy the id out before it drops the headers. The body has only the message id.
- **Open:** an open call. With one record per call, written at its end, the viewer knows only that a launch is open. The mock shows "call 1, open for ...". A record at the start of a call would let the viewer show more.
- **Open:** the calls of a failed launch. The mock keeps them, since the proxy sees them; today a failed launch keeps only its reason. The mock also gives a record to a call cut when Dagger stopped (stop reason `none`).
- **Open:** the gate wait has no record. The mock derives it from the step end before the gate.
- **Open:** the search model's calls run inside the tools module, under the research launch. The mock files them under the launch, and links each to the tool call that caused it. Whether the proxy can tell that link is not checked.
- **Open:** the steps tree does not yet show steps that never ran, as v0 does with grey rows.
- **Not shown:** the context counter and the context panel of v0, and the detail levels (summary, items, full).
