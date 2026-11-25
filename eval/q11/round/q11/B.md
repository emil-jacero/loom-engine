# Open-weight coding models of 2026: agentic benchmark leaders, licences, 8-bit hardware and how vendor scores hold up

Kimi K3.1 Pro from Moonshot is the strongest open-weight model of 2026 on current independent agentic-coding tests. It scores 59.7% on the official Terminal-Bench 4.1 board ([tbench.ai](https://www.tbench.ai/leaderboard)) and 67% on Artificial Analysis's Terminal-Bench 4.0 run ([Artificial Analysis](https://artificialanalysis.ai/articles/artificial-analysis-intelligence-index-v5)). Next come GLM-5.3, DeepSeek V4.1-Flash and Kimi K3. On the now-archived SWE-bench Verified board run by Vals, the top open entries are DeepSeek V4 Pro 0813 (96.4%), GLM-5.3 (95.4%) and Kimi K3 (93.4%) ([Vals AI](https://www.vals.ai/benchmarks/swebench)). Only DeepSeek's models and GLM-5.2 use MIT. Kimi and GLM-5.3 use custom licences. All the frontier models need a datacentre node with roughly 0.5–1.6 TB of GPU memory. Qwen3.8-27B is the exception and fits on a single GPU. Vendors mostly report the saturated Terminal-Bench 2.1, where they score 81–91. Independent boards use newer, harder versions, where the same models score 7–67%.

## The benchmark landscape in 2026

The two benchmarks named in the question have both lost much of their value for telling frontier models apart:

- **SWE-bench Verified.** Vals AI archived its board on 1 September 2026, saying "performance on this benchmark has saturated" ([Vals AI](https://www.vals.ai/benchmarks/swebench)). Its scores come from the bash-only mini-SWE-agent harness running the full 500 tasks. Most 2026 open-weight model cards no longer report Verified at all: Kimi K3, Kimi K3.1 Pro, GLM-5.3 and DeepSeek V4.1-Flash all leave it out ([Kimi K3](https://huggingface.co/moonshotai/Kimi-K3), [K3.1 Pro](https://huggingface.co/moonshotai/Kimi-K3.1-Pro), [GLM-5.3](https://huggingface.co/zai-org/GLM-5.3), [V4.1-Flash](https://huggingface.co/deepseek-ai/DeepSeek-V4.1-Flash)).
- **Terminal-Bench.** It has gone through several versions: 2.0 (November 2025), 2.1 (May 2026, which fixed 28 tasks), 3.0 (July), 4.0 (August, which removed saturated tasks) and 4.1 (9 November 2026, which hardened the verifiers against reward hacking) ([tbench.ai](https://www.tbench.ai/news)). The official leaderboard now shows only 4.1 ([tbench.ai](https://www.tbench.ai/leaderboard)). Vendors still headline 2.1, so their numbers and the independent ones are not on the same test.

DeepSWE v1.1 on Mercor's APEX board has become a common independent cross-check for long-horizon coding ([Mercor](https://www.mercor.com/apex/oss-benchmarks/oss-deep-swe-leaderboard/sample-task/)).

## The leading models

| Model (2026 release) | Size (total / active) | Licence | Vendor headline score | Independent score |
|---|---|---|---|---|
| **Kimi K3.1 Pro** (API 23 Oct; weights early Nov) | 2.8T / 104B | Kimi K3.1 Pro License (MIT-style plus conditions that apply at scale) | Terminal-Bench 4.0: 65.7 (Claude Code) | Terminal-Bench 4.1: 59.7%, #11 overall and top open entry; Artificial Analysis Terminal-Bench 4.0: 67% |
| **GLM-5.3** (announced 14 Aug) | ~753B / not stated | Custom "glm-5.3" licence | Terminal-Bench 2.1: 88.2; Terminal-Bench 4.1: 41.2 | Terminal-Bench 4.1: 41.2%; Vals Verified: 95.4%; DeepSWE: 72.0% |
| **DeepSeek V4.1-Flash** (10 Sep; 1017 update) | 552B backbone + 196B Engram / 8–16B | MIT | Terminal-Bench 2.1: 90.6; Terminal-Bench 4.0: 31.2 | Terminal-Bench 4.1: 38.5% (1017); DeepSWE: 71.7% |
| **Kimi K3** (July) | 2.8T / 104B | Kimi K3 License (modified MIT) | Terminal-Bench 2.1: 88.3 (Kimi Code) | Terminal-Bench 4.1: 23.0%; Vals Verified: 93.4%; DeepSWE: 72.9% |
| **DeepSeek V4 Pro** (24 Apr; 0813 update) | 1.6T / 49B | MIT | Verified: 80.6; Terminal-Bench 2.0: 67.9 | Vals Verified: 96.4% (0813); Terminal-Bench 4.1: 6.7%; DeepSWE: 56.3% |
| **Qwen3.8-27B** (Aug) | 27B dense | Apache-2.0 | SWE-bench Pro: 61.7; Terminal-Bench 2.1: 73.0 | Vals Verified: 86.0% |

Sources for the table: [tbench.ai](https://www.tbench.ai/leaderboard), [Vals AI](https://www.vals.ai/benchmarks/swebench), [Mercor](https://www.mercor.com/apex/oss-benchmarks/oss-deep-swe-leaderboard/sample-task/), [Morph on K3.1](https://www.morphllm.com/kimi-k3-1), plus the model cards linked in the sections below.

Other 2026 models score lower. GLM-5.2 (MIT, June) reports 81.0 on Terminal-Bench 2.1 and scores 82.8% on Vals Verified ([GLM-5.2 card](https://huggingface.co/zai-org/GLM-5.2), [Vals AI](https://www.vals.ai/benchmarks/swebench)). MiniMax M3 is covered under the vendor-versus-independent comparison below.

## Model by model

### Kimi K3.1 Pro

- **Scores.** Moonshot reports 65.7 on Terminal-Bench 4.0 and 75.5 on DeepSWE v1.1, both run in Claude Code, and no SWE-bench Verified score ([model card](https://huggingface.co/moonshotai/Kimi-K3.1-Pro)). Artificial Analysis measured 67% on Terminal-Bench 4.0, slightly above the vendor figure. It also ranks the model as the top open-weights model on its Intelligence Index v5, with a score of 46 against the leader's 58 ([Artificial Analysis](https://artificialanalysis.ai/articles/artificial-analysis-intelligence-index-v5)). On the official Terminal-Bench 4.1 board it scores 59.7% ± 4.2, behind proprietary leaders at 64–71% ([tbench.ai](https://www.tbench.ai/leaderboard)).
- **Licence.** The base grant allows use, modification and resale. Two conditions apply at scale:
  - Model-as-a-service businesses with more than $20M in revenue over 12 months need a separate agreement.
  - Products with more than 100M monthly active users or $20M in monthly revenue must display "Kimi K3.1-Pro" in the interface.
  - Internal use is exempt ([Morph](https://www.morphllm.com/kimi-k3-1), [TeamoRouter](https://teamorouter.com/blogs/kimi-k3-1-pro-open-weights)).
  - Artificial Analysis labels it "commercial use restricted" ([i10x](https://i10x.ai/news/moonshot-kimi-k3-1-pro-open-weights)).
- **Hardware.** The weights were trained quantization-aware to MXFP4, with MXFP8 activations, and the download is 1.56 TB ([Morph](https://www.morphllm.com/kimi-k3-1)). vLLM's baseline is one 8-GPU tensor-parallel group, such as an 8× B300 node, two GB300 trays or an 8× MI355X node ([TeamoRouter](https://teamorouter.com/blogs/kimi-k3-1-pro-open-weights)). "8-bit" here effectively means the native checkpoint: the UD-Q8_K_XL GGUF is 1,561.5 GB, almost the same size, because the experts stay at their native precision ([Morph](https://www.morphllm.com/kimi-k3-1)). Converting every weight to 8-bit would need about 2.8 TB (one byte per parameter) and more than one 8-GPU node, with no quality benefit.

### GLM-5.3 (Z.ai)

- **Scores.** Z.ai reports 88.2 on Terminal-Bench 2.1 and 41.2 on Terminal-Bench 4.1 (both in Claude Code), and 66.9 on DeepSWE ([model card](https://huggingface.co/zai-org/GLM-5.3)). The official 4.1 board lists the same 41.2% ([tbench.ai](https://www.tbench.ai/leaderboard)). Mercor measured 72.0% on DeepSWE, above Z.ai's own figure ([Mercor](https://www.mercor.com/apex/oss-benchmarks/oss-deep-swe-leaderboard/sample-task/)). Vals measured 95.4% on Verified ([Vals AI](https://www.vals.ai/benchmarks/swebench)).
- **Licence.** Unlike GLM-5.2 and GLM-5.3-Flash, which use MIT, the flagship ships under a model-specific "glm-5.3" licence. Third-party guides advise checking it before hosting or redistributing the model ([aicybr](https://aicybr.com/blog/glm-5-3-coding-cybersecurity-release-guide), [vdf.ai](https://vdf.ai/blog/glm-5-3-local-deployment/)).
- **Hardware at 8-bit.** The official FP8 weights are about 755.6 GB ([vdf.ai](https://vdf.ai/blog/glm-5-3-local-deployment/)). The vLLM FP8 recipe fits on one 8× H200 node, and a community card reports 131K context working on that setup ([vdf.ai](https://vdf.ai/blog/glm-5-3-local-deployment/), [Hugging Face](https://huggingface.co/dealignai/GLM-5.3-CYBERSECURITY-FP8)). NVIDIA's Dynamo production recipes use 16 GPUs (disaggregated) or 24 GPUs (aggregated) on H200 ([NVIDIA](https://docs.nvidia.com/dynamo/dev/recipes/glm-5-2)).

### DeepSeek V4.1-Flash

- **Scores.** DeepSeek reports 90.6 on Terminal-Bench 2.1, ahead of the 88.3 it lists for Kimi K3. It also reports 31.2 on Terminal-Bench 4.0 and 74.2 on DeepSWE, using its own "DeepSeek Harness" in Minimal mode for the Terminal-Bench runs ([model card](https://huggingface.co/deepseek-ai/DeepSeek-V4.1-Flash)). TNW notes these figures are not independently verified ([TNW](https://thenextweb.com/news/deepseek-v4-1-flash-launch-v4-pro-retired-price-cut)). Independent results:
  - The 1017 update scores 38.5% on Terminal-Bench 4.1 ([tbench.ai](https://www.tbench.ai/leaderboard)).
  - Mercor measured 71.7% on DeepSWE ([Mercor](https://www.mercor.com/apex/oss-benchmarks/oss-deep-swe-leaderboard/sample-task/)).
  - Artificial Analysis gives it 32 on its Intelligence Index, tied with GLM-5.3 ([Artificial Analysis](https://artificialanalysis.ai/articles/artificial-analysis-intelligence-index-v5)).
  - It was released after Vals archived SWE-bench Verified, so it has no Verified score there.
- **Licence.** MIT for both code and weights ([model card](https://huggingface.co/deepseek-ai/DeepSeek-V4.1-Flash)).
- **Hardware.** This is the cheapest frontier option to serve. The native checkpoint is already 8-bit or lower: MXFP4 experts, MXFP8 attention and FP8 Engram tables, about 511 GB in total. vLLM's minimum is 614 GB, which fits one 8× H200 node with room for KV cache. With the Engram tables offloaded to host RAM, it runs on 4× H200 or 2× B200 ([vLLM recipe](https://recipes.vllm.ai/deepseek-ai/DeepSeek-V4.1-Flash)).

### Kimi K3

- **Scores.** Moonshot reports 88.3 on Terminal-Bench 2.1 and 67.5 on DeepSWE, both in its Kimi Code harness ([model card](https://huggingface.co/moonshotai/Kimi-K3)). Independent boards scored it higher on two tests and much lower on the third:
  - Vals measured 93.4% on Verified ([Vals AI](https://www.vals.ai/benchmarks/swebench)).
  - Mercor measured 72.9% on DeepSWE, the top open-weight entry on that page ([Mercor](https://www.mercor.com/apex/oss-benchmarks/oss-deep-swe-leaderboard/sample-task/)).
  - The official Terminal-Bench 4.1 board shows only 23.0% ([tbench.ai](https://www.tbench.ai/leaderboard)).
- **Licence.** Kimi K3 License, a modified MIT ([Kilo](https://kilo.ai/open-source-models)). Its text reportedly matches K3.1 Pro's apart from the model name ([Nowrap](https://nowrap.ai/news/moonshot-kimi-k3-1-pro-launch)).
- **Hardware.** It has the same 2.8T MXFP4 design as K3.1 Pro ([model card](https://huggingface.co/moonshotai/Kimi-K3)), so it should need the same class of 8-GPU Blackwell or MI355X node.

### DeepSeek V4 Pro

- **Scores.** The April model card reports 80.6 on Verified, 55.4 on SWE-bench Pro and 67.9 on Terminal-Bench 2.0, without naming the harness ([model card](https://huggingface.co/deepseek-ai/DeepSeek-V4-Pro)). Independent results vary widely:
  - The 0813 update tops all open models on Vals Verified at 96.4%, second overall ([Vals AI](https://www.vals.ai/benchmarks/swebench)).
  - The same update scores 6.7% on Terminal-Bench 4.1 ([tbench.ai](https://www.tbench.ai/leaderboard)) and 56.3% on DeepSWE ([Mercor](https://www.mercor.com/apex/oss-benchmarks/oss-deep-swe-leaderboard/sample-task/)).
  - DeepSeek's API began routing V4-Pro requests to V4.1-Flash from 14 September ([TNW](https://thenextweb.com/news/deepseek-v4-1-flash-launch-v4-pro-retired-price-cut)).
- **Licence.** MIT ([model card](https://huggingface.co/deepseek-ai/DeepSeek-V4-Pro)).
- **Hardware.** The public checkpoint is mixed FP4 (experts) and FP8. NVIDIA's Dynamo recipe runs it on 8× H200, with context capped at 86K tokens by GPU memory, and uses an NVFP4 checkpoint on 8× or 16× B200 ([NVIDIA](https://docs.nvidia.com/dynamo/latest/recipes/deepseek-v4-pro)). A full 8-bit version would need about 1.6 TB, which means 8× B300 or two H200 nodes.

### Qwen3.8-27B

- **Scores.** Qwen reports 61.7 on SWE-bench Pro, run in Claude Code on a version of the benchmark it corrected itself, and 73.0 on Terminal-Bench 2.1. The card also cites an Artificial Analysis Terminal-Bench 4 score of 5.6 ([model card](https://huggingface.co/Qwen/Qwen3.8-27B)). Vals measured 86.0% on Verified, ahead of many much larger models ([Vals AI](https://www.vals.ai/benchmarks/swebench)).
- **Licence.** Apache-2.0.
- **Hardware.** An official FP8 variant exists ([model card](https://huggingface.co/Qwen/Qwen3.8-27B)). At 8-bit the weights take about 28 GB, so it runs on one 48 GB or 80 GB GPU, the only model here that fits a workstation.

## Vendor scores compared with independent leaderboards

Four patterns stand out:

1. **Different benchmark versions.** Vendors headline Terminal-Bench 2.1, where every leading open model scores 81–91. Independent boards have moved to 4.0 and 4.1, where the same models score 7–67% ([tbench.ai](https://www.tbench.ai/news), [tbench.ai](https://www.tbench.ai/leaderboard)). A Kimi K3 "88.3" and a Kimi K3 "23.0%" are both accurate, but they are results on different test suites.
2. **When scores are on the same test, they often agree.** Kimi K3.1 Pro's vendor 65.7 on Terminal-Bench 4.0 is close to Artificial Analysis's 67% ([Morph](https://www.morphllm.com/kimi-k3-1)). GLM-5.3's vendor 41.2 on 4.1 matches the official board. DeepSWE runs from Mercor came in within about 5 points of vendor figures, sometimes higher (Kimi K3 and GLM-5.3) and sometimes lower (V4.1-Flash) ([Mercor](https://www.mercor.com/apex/oss-benchmarks/oss-deep-swe-leaderboard/sample-task/)).
3. **Harness and checkpoint matter.** Vals's mini-SWE-agent Verified scores for later checkpoints sit far above the vendors' launch figures: 96.4% for DeepSeek V4 Pro 0813 against 80.6% for the April release ([Vals AI](https://www.vals.ai/benchmarks/swebench), [model card](https://huggingface.co/deepseek-ai/DeepSeek-V4-Pro)). MiniMax M3 goes the other way. It reported 80.5% on its own internal harness ([Morph](https://www.morphllm.com/best-open-source-coding-model-2026)), but Vals measured 75.0% ([Vals AI](https://www.vals.ai/benchmarks/swebench)) and it scored 7.6% on Terminal-Bench 4.1 ([tbench.ai](https://www.tbench.ai/leaderboard)).
4. **Vendor harnesses are often their own.** Kimi Code, the DeepSeek Harness and Qwen's corrected SWE-bench Pro are all set up by the vendor. Kilo warns that harness labels differ between vendors, so the results are not a normalised comparison ([Kilo](https://kilo.ai/open-source-models), [GLM-5.2 card](https://huggingface.co/zai-org/GLM-5.2)).

## What is uncertain

- **DeepSeek V4 Pro 0813's 6.7% on Terminal-Bench 4.1** ([tbench.ai](https://www.tbench.ai/leaderboard)) is hard to square with its 96.4% on Vals Verified. The sources do not explain the gap, and a harness or configuration failure cannot be ruled out.
- **Vals Verified scores in the 90s** are far above every vendor's own Verified figure, and the sources do not explain why. Vals also archived the board before V4.1-Flash and K3.1 Pro were released ([Vals AI](https://www.vals.ai/benchmarks/swebench)).
- **Release dates conflict.** Kimi K3's weights are dated 16 July on one source and 27 July on another ([tbench.ai](https://www.tbench.ai/leaderboard), [Kilo](https://kilo.ai/open-source-models)). K3.1 Pro's weights are dated 2 November or 4 November ([Morph](https://www.morphllm.com/kimi-k3-1), [Nowrap](https://nowrap.ai/news/moonshot-kimi-k3-1-pro-launch)).
- **Licence terms were not checked against the original text.** The GLM-5.3 licence has only been summarised by third parties. The Kimi licence terms here also come from secondary summaries.
- **GLM-5.3's active parameter count** is not stated on its model card ([model card](https://huggingface.co/zai-org/GLM-5.3)).
- **Hardware sizing varies by source.** Sources disagree on B200 GPU counts for V4.1-Flash and on whether the 865 GB V4 Pro figure applies to the FP8 checkpoint ([NVIDIA](https://docs.nvidia.com/dynamo/latest/recipes/deepseek-v4-pro)). The 8-bit figures for the Kimi models and V4 Pro use one byte per parameter, not measured deployments.
- **Artificial Analysis summaries conflict.** Different v5 summaries give V4.1-Flash figures of 13% and 28% on different sub-benchmarks ([Artificial Analysis](https://artificialanalysis.ai/articles/artificial-analysis-intelligence-index-v5)).
- **Kimi K3.1 Pro has no independent SWE-bench Verified score**, and no reputable third-party run was found ([Morph](https://www.morphllm.com/kimi-k3-1)).
