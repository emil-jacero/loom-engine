# Result of question 11

2026-11-25. The one-question check that step 4 of `docs/mvp.md` set after the missed scored round. Loom ran on module digest `78c67de8f5a8`, with the figure check in `write`. The owner's verdict was committed in `f221b03` before the key was opened, and the key's SHA-256 matches the one in `round/verdicts.md`.

**It does not pass.** The pass needs Loom to win with no wrong fact that matters. The owner chose the baseline's report, and the agent's verdict on facts chose it too.

| | Loom (A) | First baseline (B) |
|---|---|---|
| Owner's verdict | | chosen |
| Owner's reason | | "Clear to read, less words but more on the point." |
| Wrong facts that matter (agent) | 3 | 0 |
| Words | 2,241 | 1,965 |
| Cost | $7.95 | $0.88 |
| Time | 613 s | 253 s |

## Loom's wrong facts, as the agent lists them

1. An FP8 size of about 3,360 GB for Kimi K3. The cited vLLM page gives no such size, and 2.8T parameters at one byte each is about 2.8 TB.
2. "8-bit hardware not stated" for DeepSeek V4.1-Flash. A vLLM recipe gives it.
3. "No hardware figures" for Kimi K3.1 Pro. A vLLM recipe gives them.

Items 2 and 3 are claims that the sources hold nothing, where a source exists. They are gaps in the research as much as wrong facts. The figure check did not catch item 1.

## Limits

- The owner left the field for wrong facts empty, so the agent's lines stand as the record. The owner's reason does not name the criteria of `judging.md`.
- The arm guess is empty.
- One question is a smoke check, not a measurement.
