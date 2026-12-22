# The page checklist

Verify runs this list in a browser, with the Chrome DevTools server, against a temporary `LOOM_HOME` that the fixture of the viewer tests fills. No real model run is used. After each action, take a screenshot into `evidence/05-verify-page/`, read the console for errors, and run the state check named on the line.

The fixture holds a delivered run with a retried step, a running run with an open call, a run that waits at a gate, and a run with a cut call.

1. Open the page. The run list shows the four runs, the newest first. Check: four rows, and the running run is marked as running.
2. Open the delivered run. The steps tree, the lanes and the detail panel show. Check: the retried step shows two launches.
3. Click a model call. The detail panel shows its thinking apart from its text. Check: the thinking block and the text block are two elements.
4. Ask for the raw request of that call. Check: the text shown equals the body that `GET /api/bodies/{digest}` returns.
5. Press play. Check: the lanes show one more entry after each step, and the last frame equals the whole run.
6. Pause, step back one entry, step forward one entry. Check: the entry count goes down by one, then up by one.
7. Open the lanes dropdown in the header of the lanes and pick each view. Check: the lanes change, and the dropdown shows the picked view.
8. Drag the edge between the steps tree and the lanes. Check: the width of the steps tree changes.
9. Drag the edge between the lanes and the detail panel. Check: the width of the detail panel changes.
10. Hide the steps tree with its icon, then show it. Check: it comes back at the width it had.
11. Hide the detail panel with its icon, then show it. Check: it comes back at the width it had.
12. Open the running run. Append a call end entry to the fixture store. Check: the call shows its reply within one second.
13. Open the run that waits at a gate. Check: the gate is shown as waiting, with its answers.
14. Open the run with the cut call. Check: the call is shown as cut off.
15. Open the workflow list, then each workflow. Check: each drawing shows a shape for each kind, and the recall drawing shows its gate with one exit for each answer and its loop with the limit.
16. Open the Start screen, start `stub` with a question. Check: the new run opens and is shown as waiting for `loom serve`.
