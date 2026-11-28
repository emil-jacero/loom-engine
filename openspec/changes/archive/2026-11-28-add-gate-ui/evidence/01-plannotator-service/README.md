# Evidence 01: Plannotator as a Dagger service

A throwaway prototype of 2026-11-26 and 2026-11-27. It is evidence, not product code. No command of the repo loads it.

**Question.** Does Plannotator 0.28.32 run in a container as a Dagger service, does its page reach the browser of the host, and what does its result hold?

**Finding.** Yes. The result is `{"decision": ..., "feedback": "<Markdown>"}`. Each comment comes with its line and its selected text, inside one Markdown text. `run2/host-result.json` is a real result with a general comment, a comment on a selection and a deletion. The Dagger command that serves the page does not exit when Plannotator exits.

**Files.** `prototype.md` is the prototype's own note, with the command to run it. `review.dagger`, `wrap.sh`, `read-result.dagger`, `callback.py` and `plan.md` are its inputs. `run1/` and `run2/` hold the results of the two runs.

**Left out.** The Plannotator binary of 198 MB, which was a copy of the owner's installed program. To run the prototype again, copy that binary beside `review.dagger` as `plannotator`. The top-level logs and the file `nonce` are left out too: `run1/` and `run2/` hold the same results.
