# Runs on the tuning questions

2026-11-22, MVP step 4. Costs are at list prices: `claude-opus-5-5` at $4 and $20 per million tokens, cache reads at $0.20 and cache writes at $5, `claude-haiku-5-5` at $0.10 and $0.50, and Brave at $5 per 1,000 searches. The model calls went through a local proxy of the owner's, so what was paid may differ.

## The whole flow through the kernel

Module digest `ef84c9ee1f46`. Each run was delivered, and the plan was approved at the gate without a comment. The findings are in `T1-findings-ef84c9ee1f46.md` and the two files like it.

| Question | Angles | Findings / gaps / dropped | Searches / fetches | Fetches refused | Time: scope + research + write | Cost: scope + research + write |
|---|---|---|---|---|---|---|
| T1 | 5 | 107 / 41 / 0 | 45 / 143 | 3 | 25 + 275 + 92 = 392 s | 0.05 + 6.69 + 0.37 = $7.10 |
| T2 | 4 | 82 / 31 / 0 | 29 / 86 | 4 | 27 + 263 + 91 = 381 s | 0.05 + 5.03 + 0.35 = $5.43 |
| T3 | 5 | 110 / 38 / 0 | 38 / 140 | 5 | 32 + 260 + 92 = 384 s | 0.07 + 6.24 + 0.39 = $6.69 |

The refused fetches were four 403 answers, one 404, one 429, two PDF files and four addresses that were not http or https.

## The reports

Module digest `c9471f9e8079`. After the runs above, `write` got a step that counts the report's words and lets the writer shorten it. The reports here were written by that `write` from the research output of the runs above, called on its own and not through the kernel. They are in `T1-report-c9471f9e8079.md` and the two files like it.

| Question | Words | Words before the second heading | Findings' pages linked | Shortened | Cost of `write` |
|---|---|---|---|---|---|
| T1 | 2,287 | 150 | 64 | no | $0.30 |
| T2 | 2,218 | 142 | 35 | no | $0.31 |
| T3 | 2,426 | 142 | 56 | yes, from 2,557 | $0.52 |

Words are counted as a reader counts them: a link's address and a table's rule are not words. The ten one-prompt baseline reports have 1,604 to 2,386 words by the same count, and the four harness reports 1,868 to 2,226. Only their length was read.

## The rehearsal of the scored round

2026-11-23, module digest `c9471f9e8079`, commit `f5e5211`, run `r-99c209`. `loom_arm.py --tuning T2` ran the whole flow through the kernel, as a scored run does: the first plan approved unchanged, and the final `write` on a real model. Delivered, nothing failed. The findings are in `T2-findings-c9471f9e8079-r-99c209.md`, the report in `T2-report-c9471f9e8079-r-99c209.md`.

| Question | Angles | Findings / gaps / dropped | Searches / fetches | Words | Pages linked | Time: scope + research + write | Cost: scope + research + write |
|---|---|---|---|---|---|---|---|
| T2 | 5 | 114 / 42 / 0 | 40 / 102 | 2,211 | 35 | 30 + 211 + 73 = 314 s | 0.06 + 5.94 + 0.39 = $6.39 |

Words are counted here by `split()`, as `loom_arm.py` counts them.

## Against the one-prompt baseline

On 2026-11-23 the first baseline answered T2 with `baseline.py --tuning T2`: claude-opus-5-5 at effort high, Claude Code 2.1.330, 2,157 words by `split()`, $0.52, 164 seconds. It is in `T2-baseline.md`. The owner read it next to `T2-report-c9471f9e8079.md`, not blind.

- **Verdict: Loom better.** Loom keeps the reports of vendors and framework authors apart from independent studies, as the question asks. Both reach the same conclusion. The owner found Loom easier to follow.
- **Cost:** Loom about $5.74 (research $5.43, `write` $0.31), about 11 times the baseline, so a tie would have been a loss under rule 2.
- **What it shows:** Loom beats the baseline on one question on a point the question asks for. It says nothing yet about 9 of 10.
