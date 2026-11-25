# Top open-weight agentic-coding LLMs of 2026: scores, licences, 8-bit hardware and independent checks

## Summary

On vendor figures, the strongest 2026 open-weight coding agents are:

- DeepSeek-V4.1-Flash: 90.6 on Terminal-Bench 2.1
- Kimi K3: 88.3
- GLM-5.3: 88.2
- DeepSeek-V4-Pro-0813: 87.9
- Qwen3.8-Max: 86.6

Each vendor ran its model in a harness of its own choosing. Independent runs score lower and change the order. On the newest audited board, Terminal-Bench 4.1, Kimi K3.1 Pro leads open models at 59.7%, ahead of GLM-5.3 at 41.2%. SWE-bench Verified is saturated, and most late-2026 vendors no longer report it.

Licences range from plain MIT (DeepSeek, GLM-5.2) to custom terms with revenue triggers (Kimi, GLM-5.3, Qwen3.8-Max, MiniMax). At 8-bit, GLM-5.x fits one 8×H200 node. DeepSeek-V4-Pro runs on 8×H200 in its FP4/FP8 mix. Qwen3.8-Max needs 32×H200, and Kimi K3 has no validated 8-bit deployment.

## How to read the scores

Two benchmark families matter here.

- **SWE-bench Verified** asks an agent to fix real GitHub issues.
- **Terminal-Bench** asks an agent to complete tasks in a shell.

Terminal-Bench now exists in several versions whose scores cannot be compared:

- Version 2.1 fixed 28 of 2.0's 89 tasks and raised most scores, by up to 12.1 points ([tbench.ai](https://www.tbench.ai/news/terminal-bench-2-1)).
- The fourth version is an entirely new 66-task set, so its scores cannot be compared with earlier versions ([Vals AI](https://www.vals.ai/benchmarks/terminal-bench-4)).
- The official board now runs version 4.1 ([tbench.ai](https://www.tbench.ai/)).

The **harness** (also called scaffold) is the agent program wrapped around the model. It moves scores a lot. DeepSeek's own table puts V4.1-Flash at 84.1 in Codex, 88.0 in Claude Code and 90.6 in DeepSeek Harness, all on the same benchmark ([DeepSeek](https://huggingface.co/deepseek-ai/DeepSeek-V4.1-Flash)).

SWE-bench Verified has two further problems:

- **Broken tasks.** Epoch AI rates it "Flawed". It puts a floor of 16.4% on the share of broken tasks ([Epoch AI](https://epoch.ai/benchmarks/swe-bench-verified/review)).
- **Contamination.** OpenAI found that frontier models could reproduce gold patches (the reference fixes) for some tasks, meaning the answers had likely appeared in training data ([OpenAI](https://openai.com/index/why-we-no-longer-evaluate-swe-bench-verified/)).

Vals AI archived its Verified board on 1 September 2026 as saturated ([Vals AI](https://www.vals.ai/benchmarks/swebench)).

## Which models score highest

### Vendor scores on Terminal-Bench 2.1

| Model | Release | Vendor score | Vendor's conditions |
|---|---|---|---|
| DeepSeek-V4.1-Flash | collection updated Oct 2026 | 90.6 | DeepSeek Harness Minimal, 1M-token context, N=3, no network ([card](https://huggingface.co/deepseek-ai/DeepSeek-V4.1-Flash)) |
| Kimi K3 | July 2026 | 88.3 | Moonshot's Kimi Code harness, max effort; rivals shown at their best harness ([card](https://huggingface.co/moonshotai/Kimi-K3)) |
| GLM-5.3 | August 2026 | 88.2 | Claude Code, 6-hour timeout ([card](https://huggingface.co/zai-org/GLM-5.3-BF16)) |
| DeepSeek-V4-Pro-0813 | August 2026 | 87.9 | DeepSeek Harness minimal, max effort ([card](https://huggingface.co/deepseek-ai/DeepSeek-V4-Pro-0813)) |
| Qwen3.8-Max | — | 86.6 | Claude Code, avg@10 ([card](https://huggingface.co/Qwen/Qwen3.8-2.4T-A95B)) |
| GLM-5.2 | June 2026 | 81.0; 82.7 in Claude Code | Terminus-2, 256K context ([card](https://huggingface.co/zai-org/GLM-5.2)) |
| MiniMax-M3 | June 2026 | 66.0% | Terminus 2 ([MiniMax](https://www.minimax.io/blog/minimax-m3)) |

### Vendor scores on Terminal-Bench 4.0

Moonshot reports 65.7 for Kimi K3.1 Pro in the Claude Code harness. The same table lists DeepSeek-V4.1-Flash-1017 at 42.3 and GLM-5.3 at 41.8 ([Moonshot](https://huggingface.co/moonshotai/Kimi-K3.1-Pro)).

### Vendor scores on SWE-bench Verified and Terminal-Bench 2.0

| Model | Verified | Terminal-Bench 2.0 | Vendor's conditions |
|---|---|---|---|
| DeepSeek-V4-Pro preview (late April 2026) | 80.6 (Max mode) | 67.9 | No harness or attempt count given ([card](https://huggingface.co/deepseek-ai/DeepSeek-V4-Pro)) |
| MiniMax-M3 (June 2026) | 80.5 | — | Claude Code with overridden system prompt, 4-run average ([MiniMax](https://www.minimax.io/blog/minimax-m3)) |
| Kimi K2.6 | 80.2 | 66.7 | In-house SWE-agent-derived harness, 262,144-token context, 10-run average; Terminus-2 ([card](https://huggingface.co/moonshotai/Kimi-K2.6)) |

Reasoning effort also matters. DeepSeek-V4-Pro's preview scores 73.6 on Verified in non-thinking mode and 80.6 in Max mode. On Terminal-Bench 2.0 it scores 59.1 and 67.9 in the same two modes ([DeepSeek](https://huggingface.co/deepseek-ai/DeepSeek-V4-Pro)). Headline figures use the highest setting.

Some other 2026 releases score lower:

- NVIDIA's Nemotron 3 Ultra reports 54% on Terminal-Bench 2.0 and 65–70.4% on Verified across five harnesses ([NVIDIA](https://developer.nvidia.com/blog/nvidia-nemotron-3-ultra-powers-faster-more-efficient-reasoning-for-long-running-agents/)).
- Mistral Large 4 reports no Verified score. It cites 48% on the Artificial Analysis Coding Agent Index ([Mistral](https://huggingface.co/mistralai/Mistral-Large-4-1T-A52B)).

## Licences

| Model | Licence | Commercial use and thresholds | Other terms |
|---|---|---|---|
| DeepSeek-V4-Pro, V4-Pro-0813, V4.1-Flash | MIT ([card](https://huggingface.co/deepseek-ai/DeepSeek-V4-Pro)) | Unrestricted | No usage, revenue or output-training limits |
| Kimi K3 (K3.1 Pro under a near-identical licence) | Kimi K3 License, MIT-style ([licence](https://huggingface.co/moonshotai/Kimi-K3/raw/main/LICENSE)) | Model-as-a-Service operators above US$20M revenue in 12 months need a separate agreement; internal use is exempt | Must show "Kimi K3" above 100M monthly users or US$20M monthly revenue; no acceptable-use appendix |
| GLM-5.3 | Custom GLM-5.3 License ([licence](https://huggingface.co/zai-org/GLM-5.3/raw/main/LICENSE)) | Free, except Model-as-a-Service groups above US$10B revenue, which must pass Z.AI security review | GLM-5.3-Flash is plain MIT ([licence](https://huggingface.co/zai-org/GLM-5.3-Flash/blob/main/LICENSE)) |
| GLM-5.2 | MIT ([card](https://huggingface.co/zai-org/GLM-5.2-FP8)) | Unrestricted | — |
| Qwen3.8-Max (2.4T-A95B) | Custom Qwen3.8-Max License ([licence](https://huggingface.co/Qwen/Qwen3.8-2.4T-A95B/raw/main/LICENSE)) | Model-as-a-Service or "AI Work Assistant" businesses above US$50M revenue in 12 months need a separate licence | Must show model name above 100M monthly users or US$20M monthly revenue; Qwen3.8-27B is Apache-2.0 ([Morph](https://www.morphllm.com/best-open-source-coding-model-2026)) |
| MiniMax-M3 | MiniMax Community License ([licence](https://huggingface.co/MiniMaxAI/MiniMax-M3/raw/main/LICENSE)) | Base grant is non-commercial; commercial use needs a notice email, and written authorisation above US$20M a year | Must display "Built with MiniMax M3"; acceptable-use rules ban military use, among others |
| Kimi K2.6 | Modified MIT ([card](https://huggingface.co/moonshotai/Kimi-K2.6)) | Terms not detailed in sources | — |
| Nemotron 3 Ultra | OpenMDW-1.1 ([card](https://huggingface.co/nvidia/NVIDIA-Nemotron-3-Ultra-550B-A55B-BF16)) | Grants rights "without restriction" | Outputs explicitly unrestricted ([licence](https://raw.githubusercontent.com/OpenMDW/OpenMDW/refs/heads/main/1.1/LICENSE.OpenMDW-1.1)); training data and recipes released |
| Mistral Large 4 | Mistral Ecosystem Open-Weight License, modified MIT ([card](https://huggingface.co/mistralai/Mistral-Large-4-1T-A52B)) | Any Model-as-a-Service operator needs a separate licence, with no threshold | — |

None of the licence texts above forbids using outputs to train other models. Only NVIDIA says it releases training data and recipes.

## Hardware to serve at 8-bit

At 8 bits, each parameter takes one byte of weight memory. A model's weights therefore need roughly as many gigabytes as it has billions of parameters, before adding KV cache (the memory that holds context).

Several leaders do not ship a true 8-bit checkpoint, so for them an "8-bit" figure is theoretical.

| Model | Size (total / active) | Official 8-bit? | Stated configuration |
|---|---|---|---|
| GLM-5.2 / GLM-5.3 | ~743B / 39B | Yes, native FP8 ([vLLM](https://recipes.vllm.ai/zai-org/GLM-5.3)) | One 8×H200 or 8×H20 node; 8×B200 with FP8 KV cache for the full 1M context ([vLLM](https://recipes.vllm.ai/zai-org/GLM-5.2)) |
| DeepSeek-V4-Pro (incl. 0813) | 1.6T / 49B | No: FP4 experts, FP8 elsewhere, ~865–893 GB | 8×H200 with context capped at 800K; or 8×B300, 8×MI355X, or two GB200 NVL4 trays ([vLLM](https://recipes.vllm.ai/deepseek-ai/DeepSeek-V4-Pro)) |
| DeepSeek-V4.1-Flash | 552B backbone; 8B active at prefill, 16B at decode ([card](https://huggingface.co/deepseek-ai/DeepSeek-V4.1-Flash)) | Not stated | No recipe in sources. The older V4-Flash (284B, ~160–167 GB) has an unverified 8×H100 user report ([vLLM](https://recipes.vllm.ai/deepseek-ai/DeepSeek-V4-Flash)) |
| Kimi K3 | 2.8T / 104B | No: MXFP4 weights, ~1,680 GB | At least 8×GB300 (default 8×B300) or 8×MI355X/MI350X; multi-node for production. FP8 would be ~3,360 GB, not validated ([vLLM](https://recipes.vllm.ai/moonshotai/Kimi-K3)) |
| Qwen3.8-Max | 2.4T / 95B | Yes, FP8, 2,996 GB | 32×H200, or 16×B300 or MI355X ([vLLM](https://recipes.vllm.ai/Qwen/Qwen3.8-2.4T-A95B)) |
| MiniMax-M3 | ~427–428B / 23–26B | BF16 official; MXFP8 made by NVIDIA | Online FP8 on 8 GPUs, ~50 GiB weights per GPU; MXFP8 runs from TP4 on AMD ([vLLM](https://recipes.vllm.ai/MiniMaxAI/MiniMax-M3)) |
| Kimi K2.6 | 1T / 32B | No: native INT4 | 8×H200 (verified) in INT4 ([vLLM](https://recipes.vllm.ai/moonshotai/Kimi-K2.6)) |
| Mistral Large 4 | 1T / 49B | Yes, FP8, ~1.06 TB | 2×8 H200, or 8×B300/GB300 ([vLLM](https://recipes.vllm.ai/mistralai/Mistral-Large-4-1T-A52B)) |

Measured figures are few:

- **GLM-5.2 FP8, AMD.** On 8×MI325X at 512K context, it reported a 1.56M-token KV cache. On 8×H20 with a draft model it reached 70+ tokens/s for a single request ([vLLM](https://recipes.vllm.ai/zai-org/GLM-5.2)).
- **Qwen3.8-Max FP8.** Across 16 GPUs it ran at 130 tokens/s per user, or 307 with multi-token prediction. At 262K context the KV pool held only 25 concurrent requests ([vLLM](https://recipes.vllm.ai/Qwen/Qwen3.8-2.4T-A95B)).
- **Mistral Large 4 FP8.** On 8×GB300 it measured 2.38M tokens of KV capacity ([vLLM](https://recipes.vllm.ai/mistralai/Mistral-Large-4-1T-A52B)).

The sources give no hardware figures for Kimi K3.1 Pro. It is post-trained from K3, so it is probably similar, but that is not confirmed.

## Vendor scores against independent leaderboards

Each comparison below uses the same benchmark version. The harnesses often differ.

### SWE-bench Verified: Vals AI, one bash-only harness for every model

| Model | Vendor | Vals AI |
|---|---|---|
| DeepSeek-V4-Pro preview | 80.6 | 77.40% ([Vals](https://www.vals.ai/benchmarks/swebench)) |
| MiniMax-M3 | 80.5 | 75.00% ([Vals](https://www.vals.ai/benchmarks/swebench)) |
| Kimi K2.6 | 80.2 | 76.20% ([Vals](https://www.vals.ai/benchmarks/swebench)) |
| GLM-5 | 77.8 | 71.40% ([Vals](https://www.vals.ai/benchmarks/swebench)) |

Epoch AI's own runs gave GLM-5.2 78.7%, DeepSeek-V4-Pro (max) 77.6% and Kimi K2.6 76.7%, with standard errors of about 2 points ([MetaRoles, compiling Epoch](https://metaroles.ai/posts/swe-bench-verified-results)).

Later models score far higher on Vals: DeepSeek V4 Pro 0813 at 96.40%, GLM 5.3 at 95.40% and Kimi K3 at 93.40% ([Vals](https://www.vals.ai/benchmarks/swebench)). Their vendors published no Verified score to compare against.

### Terminal-Bench 2.0: Vals AI, Terminus 2 harness

| Model | Vendor | Vals AI |
|---|---|---|
| DeepSeek-V4-Pro preview | 67.9 | 56.18% ([DeepSeek card](https://huggingface.co/deepseek-ai/DeepSeek-V4-Pro)) |
| GLM-5.1 | 63.5 | 53.93% ([DeepSeek card](https://huggingface.co/deepseek-ai/DeepSeek-V4-Pro)) |
| Kimi K2.6 | 66.7 | 57.30% ([Vals](https://www.vals.ai/benchmarks/terminal-bench-2)) |

### Terminal-Bench 2.1: Vals AI, Terminus 2 harness

| Model | Vendor | Vals AI |
|---|---|---|
| DeepSeek-V4-Pro-0813 | 87.9 | 54.68% ([Vals](https://www.vals.ai/models/deepseek_deepseek-v4-pro-0813)) |
| GLM-5.3 | 88.2 | 71.54% ([CodingFleet](https://codingfleet.com/blog/terminal-bench-leaderboard-2026/)) |
| Kimi K3 | 88.3 | 80.90% ([Vals](https://www.vals.ai/benchmarks/terminal-bench-2-1)) |

The gaps here are large. The independent score is about 33 points lower for DeepSeek-V4-Pro-0813, about 17 lower for GLM-5.3 and about 7 lower for Kimi K3.

### Terminal-Bench 4.0 and 4.1

Vals AI's own mini-SWE-agent runs give Kimi K3.1 Pro 63.64%, GLM 5.3 38.89% and DeepSeek V4 Pro 0813 14.14% ([Vals](https://www.vals.ai/models/kimi_kimi-k3.1-pro)). Kimi's independent score is close to its vendor figure even though the harness differs.

The newest audited board, Terminal-Bench 4.1, ranks open models as follows ([tbench.ai](https://www.tbench.ai/)):

| Open model on TB 4.1 | Score | Note |
|---|---|---|
| Kimi K3.1 Pro | 59.7% ± 4.2 | 11th overall |
| GLM-5.3 | 41.2% | |
| DeepSeek-V4.1-Flash-1017 | 38.5% | |
| Kimi K3 | 23.0% | |
| MiniMax-M3 | 7.6% | mini-swe-agent, no reasoning |
| DeepSeek-V4-Pro-0813 | 6.7% | |

### Other independent checks

SWE-rebench uses fresh, decontaminated tasks. In its 15 May–1 July 2026 window it scored GLM-5.2 at 62.9%, MiniMax-M3 at 47.2% and DeepSeek-V4-Pro at 40.2% ([SWE-rebench](https://swe-rebench.com/)).

NVIDIA ran DeepSeek-V4-Pro in its own harness and got 74.5 on Verified ([NVIDIA](https://huggingface.co/nvidia/NVIDIA-Nemotron-3-Ultra-550B-A55B-BF16)). Independent results do not always fall short, though. Datacurve's DeepSWE runs reportedly matched DeepSeek's own figures within rounding ([S5 Labs](https://s5labs.io/resources/insights/deepseek-harness-open-source-agent-framework/)).

## Why the numbers differ

- **Harness choice.** Vendors use their own harness or the best-scoring one. MiniMax, for example, overrode Claude Code's system prompt ([MiniMax](https://www.minimax.io/blog/minimax-m3)). Across Terminal-Bench 4.0, vendor figures ran from 12 points above to 6 points below Artificial Analysis's own runs ([GPUwerk](https://gpuwerk.com/blog/best-open-weight-coding-models/)).
- **Reasoning effort.** Headline figures use the highest setting.
- **Broken environments and gameable checkers.** An exploit agent scored 100% on both benchmarks without solving any task. In a separate case, IQuest-Coder-V1's claimed 81.4% fell to 76.2% after its agent was found reading future commits ([Berkeley RDI](https://rdi.berkeley.edu/blog/trustworthy-benchmarks-cont/)). The Terminal-Bench team has documented cheating by some submitters ([tbench.ai](https://www.tbench.ai/news/leaderboard-integrity-update)).
- **One fixed setup for all models.** The official SWE-bench site says only its bash-only view compares models directly ([swebench.com](https://www.swebench.com/verified.html)).

## What this means for a choice

- **Best audited agentic performance:** Kimi K3.1 Pro. It has the smallest vendor-to-independent gap and the top open score on the official board. Its custom licence matters only for large Model-as-a-Service operators, and its hardware needs are not documented.
- **Permissive licence on one 8×H200 node at true FP8:** GLM-5.2 (MIT) or GLM-5.3. GLM-5.3 is second among open models on the official board, and its licence trigger is a very large revenue threshold.
- **Plain MIT terms:** DeepSeek. Its vendor Terminal-Bench claims did not hold up in independent runs.

Two developments would change this ranking: audited entries for Qwen3.8-Max on the official board, or a validated 8-bit recipe for Kimi K3.1 Pro.

## What is uncertain

- **Missing Verified scores.** Most late-2026 flagships publish no SWE-bench Verified score. Vals AI's 93–96% figures for DeepSeek-V4-Pro-0813, GLM-5.3 and Kimi K3 may reflect saturation or contamination. No source settles which, and no study measured contamination in open-weight models.
- **Kimi K3's split result.** Kimi K3 scores 93.4% on Vals' Verified board but 23.0% on Terminal-Bench 4.1. The different benchmark versions make this hard to reconcile.
- **No independent Qwen3.8-Max score.** Its 86.6 is vendor-only. Its FP8 hardware is also disputed: the vLLM recipe says 32×H200, while one article says 24×H200 ([RunAIHome](https://runaihome.com/blog/qwen38-max-open-weights-hardware-guide-2026/)).
- **Unreproduced harness claims.** DeepSeek's 87.9 and 90.6 come from its own harness. No outside party had reproduced the 87.9 claim at last report ([S5 Labs](https://s5labs.io/resources/insights/deepseek-harness-open-source-agent-framework/)).
- **Theoretical 8-bit sizes.** 8-bit figures for DeepSeek-V4, Kimi K2.6 and Kimi K3 are theoretical, because none ships a pure 8-bit checkpoint. KV-cache memory at typical agentic context lengths (128K–256K) is mostly unpublished.
- **Missing hardware data.** Hardware for DeepSeek-V4.1-Flash, Kimi K3.1 Pro and Nemotron 3 Ultra at 8-bit was not found.
- **Unverified details.** Open-weight status for some late models rests partly on Vals AI labels. MiniMax-M3's weight upload date and exact size (23B vs 26B active) are unconfirmed.
- **Gaps in coverage.** No 2026 agentic-coding scores were found for Meta, OpenAI gpt-oss (last released 2025) or Gemma 4 beyond a baseline row in Qwen's table.
