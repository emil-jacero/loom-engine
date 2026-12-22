# The page checklist

Verify runs this list in a browser, with the Chrome DevTools server, against a temporary `LOOM_HOME` that the fixture of the viewer tests fills, and with `LOOM_WORKFLOWS` set to the repo's `workflows` folder. No real model run is used and no `loom serve` runs. The page of step 8 is `test/modules/stub-page` on a local Dagger engine. After each action, take a screenshot into `evidence/01-verify-page/`, read the console for errors, and run the state check named on the line.

The fixture holds a run of `stub` that waits at its review gate `plan`, a run that waits at a choice gate, a run that waits at a form gate with a required `number` field `budget` and a `one_of` field `model` with the values `small` and `large`, a delivered run that passed a gate, and a run that waits at a review whose page is `test/modules/stub-page`.

1. Open the run that waits at the choice gate. Check: the gate shows the kind `choice`, a button for each answer and a comment box, and no page button.
2. Press an answer, then cancel the confirm. Check: the confirm named the answer; `loom status <run>` still shows `waiting`, and its journal has no new entry.
3. Press the same answer, type the comment `looks right`, and confirm. Check: the page shows the run moved on, and the gate's controls are gone; the last `loom.gate.answer` entry names the method `viewer`, and `loom feedback list <run>` shows the comment.
4. Open the run of `stub` that waits at `plan`. Check: the gate shows the kind `review`, the text of `plan.md` as plain text, the answer buttons and a page button.
5. Open the run of step 4 in a second tab, answer it in the first tab, then press an answer in the second tab and confirm. Check: the second tab shows the message of the refused answer, and the journal has no second answer.
6. Open the run that waits at the form. Check: the gate shows an input for `budget` and a pick of `small` and `large` for `model`.
7. Type `five` into `budget` where the input lets text through, or leave it empty, and confirm an answer. Check: the page shows the message of the refused answer, which names `budget`, and the run still waits. Then type `5`, pick `large` and confirm. Check: the run moved on, and the last `loom.gate.answer` entry holds the fields `budget` 5 and `model` `large`.
8. Open the run that waits at the review with the stub page, and press the page button. Check: a new tab opens on the host of the viewer with the page's port; after the stand-in page sends its result, the run page shows the run moved on, the last `loom.gate.answer` entry names the method `annotate`, and the page's address no longer answers.
9. Replay the delivered run back to the entry where it waited at its gate. Check: the gate shows no answer buttons, no comment box and no page button.
