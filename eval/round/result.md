# Result of the scored round

2026-11-25. Module digest `c9471f9e8079`. The owner's verdicts were committed in `9c4a284` before the key was opened, and the key's SHA-256 matches the one in `verdicts.md`.

**The pass mark is missed.** Loom wins 8 of the 10 questions against the first baseline and loses one on a wrong fact. The mark needs 9 wins and no loss on wrong facts. **Parity with the second baseline is met.** The stop rule in step 4 of `docs/mvp.md` applies: stop, and rethink the workflow before finishing the kernel.

## Against the first baseline (`claude -p`)

| Question | Loom's copy | Owner's verdict | Result for Loom | Wrong facts that matter |
|---|---|---|---|---|
| q01 | A | A | win | baseline |
| q02 | A | A | win | none |
| q03 | B | A | loss | none |
| q04 | B | B | win | baseline (2) |
| q05 | B | B | **loss on a wrong fact** | Loom |
| q06 | B | B | win | none |
| q07 | B | B first | win | baseline (2), harness (2) |
| q08 | A | A first | win | baseline (2), harness |
| q09 | B | B first | win | baseline (2) |
| q10 | A | A first | win | none |

Wins 8, ties 0, losses 2, of which 1 on a wrong fact.

## Against the second baseline (`/deep-research`), questions 7 to 10

The owner put Loom's report first on all four, and Loom has no wrong fact that matters on them. Wins 4, ties 0, losses 0. The mark is a win or a tie on at least 2 of the 4, and no loss on wrong facts.

## Cost and time

| Arm | Questions | Cost at list prices | Time |
|---|---|---|---|
| Loom | 10 | $74.03 | 69 min |
| First baseline | 10 | $7.11 | 28 min |
| Second baseline | 4 | $32.17 | 33 min |

The cost rule decides only ties, and there are none. The first Loom attempt at q03 to q10 cost $0.07 more before the proxy's 401. The fact checks cost $12.54 and the proposed verdicts on facts $2.95. They are judging aids, not an arm.

## The wrong fact on q05

Loom's report gives Google's implicit caching discounts as 95% for Gemini 4, 90% for Gemini 3 and 2.5, and 75% for Gemini 2, and cites the Vertex context cache overview. That page gives one implicit discount, 90%, and applies 75% only to explicit caching on Gemini 2.0. The owner found the figures in Google's docs elsewhere, but `judging.md` counts a claim that its own cited source does not support as wrong. The report's comparison table rests on these figures. The owner decided on 2026-11-25, after the key was opened, that the claim matters.

A lesson for the workflow: `research` checks that each finding's quote is on its page, but the report put figures under a page that does not hold them. The check does not reach the step where `write` combines findings.

## How this result was reached, and its limits

- **The reasons cite only structure and readability.** Every "Why" in `verdicts.md` is about the headings and how easy the report is to read. `judging.md` puts "length and polish" outside the criteria. On this record, the round shows that the owner prefers how Loom's reports read, more than that its research is better.
- **The facts come from the agent.** The owner wrote no wrong facts in `verdicts.md`. The record of wrong facts is the agent's proposal (`factcheck.py --propose`). Only the q05 claim was checked by hand, by the owner and against its cited page, after the key was opened.
- **Rankings on questions 7 to 10 name only the first place.** That is enough for Loom's results. The order of the two baselines on those questions is not recorded.
- **Look and feel and the arm guess exist for q01 only.** The owner guessed Loom's copy right on q01, so q01 is listed as a question where a report may have given away its arm.
- **One judge and ten questions** give a signal, not a measurement.
