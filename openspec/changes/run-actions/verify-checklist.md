# The page checklist

Verify runs this list in a browser, with the Chrome DevTools server, against a temporary `LOOM_HOME` that the fixture of the viewer tests fills, and with `LOOM_WORKFLOWS` set to the repo's `workflows` folder. No real model run is used and no `loom serve` runs. After each action, take a screenshot into `evidence/01-verify-page/`, read the console for errors, and run the state check named on the line.

The fixture holds a run of `stub` that waits at the gate `plan`, a ready run of `stub`, a running run, a stopping run, a delivered run, a run of `stub` that was started with a question, a prompt and a memory and then abandoned with `loom abandon --reason "no longer needed"`, and a run started from a workflow folder outside `LOOM_WORKFLOWS`.

1. Open the waiting run. Check: the header shows an Abandon button.
2. Press Abandon, then cancel the dialog. Check: the dialog named the run; `loom status <run>` still shows `waiting`, and its journal has no new entry.
3. Press Abandon, type the reason `wrong memory`, and confirm. Check: the header shows `abandoned` and no Abandon button; `loom status <run>` shows `abandoned`, and the last journal entry is `loom.run.end` with who asked `viewer` and the reason `wrong memory`.
4. Open the ready run, press Abandon and confirm with no reason. Check: the header shows `abandoned`, and the end entry holds no reason.
5. Open the running run, press Abandon and confirm. Check: the header shows `stopping` with the note that `loom serve` ends it, and no Abandon button; `loom status <run>` shows `stopping`.
6. Open the run list. Check: the stopping run shows the status `stopping`.
7. Open the delivered run and the stopping run. Check: neither shows an Abandon button.
8. Open the run in the page of step 1 in a second tab before step 3, then press Abandon there after step 3 and confirm. Check: the page shows the message of the refused abandon, and the run's journal has no new entry.
9. Open the run that was abandoned with `loom abandon`. Check: the header shows that `cli` ended it, with the reason `no longer needed`.
10. Press Start again on that run. Check: the Start screen shows `stub`, the run's question, its prompt and its memory, and `loom status` lists no new run.
11. Change the question and start the run. Check: the new run opens, is shown as waiting for `loom serve`, and `loom status` lists it with the new question.
12. Open the run of the folder outside `LOOM_WORKFLOWS`. Check: the page says that it cannot be started again from the viewer, and Start again fills no Start screen.
13. Open the waiting run of a fresh fixture, press Abandon, and with the dialog open go back to the run list. Check: the dialog is closed, and `loom status <run>` still shows `waiting` with no new journal entry.
14. Open the waiting run of step 1 in a fresh fixture, and replay it back to the entry where its first step was still running. Check: the header still shows the Abandon button. Then replay the delivered run back to its first step. Check: the header shows no Abandon button.
