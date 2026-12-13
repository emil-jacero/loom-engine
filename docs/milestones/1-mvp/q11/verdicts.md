# Verdicts of the scored round

Blinded on 2026-11-25. The key is `key.json`, and its SHA-256 is `eb81fadc318e866074cf35481e329568b263dc0fd55c278c839571982dd02d81`. Commit this file before the key is opened. No verdict changes after that.

Judge one question at a time, as `../judging.md` says. A verdict is the better report or a tie. On questions 7 to 10 it is a ranking of the three, and two may share a place. A wrong fact that matters is written with the claim and the source that contradicts it.

## q11 (A, B)

- **Verdict:** B
- **Why:** Clear to read, less words but more on the point.
- **Wrong facts that matter:**
- **Look and feel A:** Was easier to read and follow, but missed information.
- **Look and feel B:** Was clear enough and had better information.
- **Arm guess:**
- **Agent, wrong facts that matter:**
  - A: Kimi K3 MXFP4 ~1,680 GB; FP8 would be ~3,360 GB. The cited vLLM page gives no checkpoint or FP8 size, and at one byte per parameter 2.8T parameters is about 2.8 TB, not 3,360 GB. (<https://recipes.vllm.ai/moonshotai/Kimi-K3>)
  - A: V4.1-Flash 8-bit hardware not stated; no recipe in sources. A vLLM recipe exists: a ~511 GB native sub-8-bit checkpoint, 614 GB minimum, fits one 8×H200 node, or 4×H200/2×B200 with Engram offloaded. (<https://recipes.vllm.ai/deepseek-ai/DeepSeek-V4.1-Flash>)
  - A: Sources give no hardware figures for Kimi K3.1 Pro. A vLLM recipe for K3.1 Pro gives baselines of 8×B300, two GB300 trays or 8×MI355X. (<https://recipes.vllm.ai/moonshotai/Kimi-K3.1-Pro>)
- **Agent, verdict on facts:** B
