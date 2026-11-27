# Fact check: few-shot-retrieval.md

Checked 2026-11-26 against the cited arXiv abstract pages and the full HTML text (arxiv.org/html or ar5iv) where numbers sit in tables. Thirteen claims were checked. Verdicts: confirmed, wrong, unsupported, overstated.

## Claims

### 1. Liu et al. (KATE): 41.9% on ToTTo and 45.5% on NQ
- Verdict: confirmed, and the ambiguity the note flags can be resolved.
- Both are relative gains over random selection, computed from the paper's tables. ToTTo dev, BLEU, k=2: random 28.4 ±2.1, KATE (RoBERTa) 40.3. NQ test, exact match, k=64: random 28.6 ±0.3, KATE (NLI+STS-B) 41.6. Model is GPT-3; the engine is not named.
- Source: https://ar5iv.labs.arxiv.org/html/2101.06804

### 2. Liu et al.: fine-tuned sentence encoders retrieve better examples; larger pools help
- Verdict: overstated (encoder part); confirmed (pool part).
- Fine-tuning on NLI/STS-B helped on NQ (EM 40.0 to 41.6) and hurt on ToTTo (BLEU 40.3 to 38.1). The paper blames a mismatch between the fine-tuning objective and the task. Pool size: EM rises as the retrieval pool grows from 1k to 70k, while random stays flat. The exact values are only in a figure.
- Source: https://ar5iv.labs.arxiv.org/html/2101.06804

### 3. EPR "substantially outperforms prior work and multiple baselines"; the abstract gives no numbers
- Verdict: confirmed. The full text gives the numbers.
- GPT-Neo as scoring and inference LM, dev sets (Break LF-EM / MTop EM / SMCalFlow EM): random 1.7 / 7.3 / 8.9; SBERT 21.6 / 48.7 / 43.6; BM25 26.0 / 52.9 / 46.1; EPR 31.9 / 64.2 / 54.3. The gain holds when GPT-3, Codex and GPT-J do the inference (GPT-3: BM25 20.1 / 52.5 / 35.3 vs EPR 25.3 / 62.6 / 46.5). So the large jump is random to any retrieval, and EPR adds about 5 to 11 points over BM25.
- Source: https://ar5iv.labs.arxiv.org/html/2112.08633

### 4. SG-ICL: more consistent performance with lower variance than random training demos; numbers not verified
- Verdict: confirmed, but the note misses the main measured result.
- The abstract says SG-ICL "is generally worth approximately 0.6 gold training samples", on four text classification tasks. Self-generated demos are therefore worth less than one real labeled example.
- Source: https://arxiv.org/abs/2206.08082

### 5. Synapse: 99.2% on MiniWoB++ (64 tasks) with demos from 48 tasks, 10% relative gain; 56% relative step-success gain on Mind2Web
- Verdict: confirmed as figures. The baseline context is missing.
- The 10% is relative to the prior in-context SOTA, RCI, at 90.6% on 54 tasks, so the task sets differ. Mind2Web step success rate (cross-task / cross-website / cross-domain): MindAct GPT-3.5 17.4 / 16.2 / 18.6; Synapse GPT-3.5 30.6 / 24.2 / 26.4. The v1 figure of 98.5% on 63 tasks was not checked.
- Source: https://arxiv.org/abs/2306.07863 ; https://arxiv.org/html/2306.07863v3

### 6. Synapse: memory ablations "were not found"; Synapse is cited (Q3) as the second case-based example of retrieved trajectories helping
- Verdict: wrong (the ablation exists) and overstated (as evidence for retrieval).
- Table 1 of v3 ablates the exemplar memory on Mind2Web. With GPT-3.5, memory adds 29.2 to 30.6, 22.7 to 24.2, and 26.2 to 26.4. With CodeLlama-7B it adds 24.5 to 26.4 and 17.9 to 18.9, and it loses 19.9 to 19.7 cross-domain. Almost all of the gain over MindAct comes from state abstraction and trajectory-as-exemplar prompting, not from retrieving past trajectories. The paper links the weak cross-domain result to a large retrieval distance. No quantitative memory ablation exists for MiniWoB++.
- Source: https://arxiv.org/html/2306.07863v3

### 7. ExpeL HotpotQA: ReAct 28.0 ±1.4, ExpeL 39.0 ±1.7; insights-only 36, retrieve-only 31, ExpeL R3 40, Reflexion R3 39
- Verdict: confirmed.
- Note: retrieve-only (31) is barely above ReAct (28) on HotpotQA, so retrieving past successes alone adds about 3 points there. Table 3 also shows hand-crafted insights at 32.0 and insights with reflections at 29.0.
- Source: https://arxiv.org/html/2308.10144v3

### 8. ExpeL ALFWorld: ReAct 40.0, ExpeL 59.0; insights-only 50, retrieve-only 55, Reflexion R3 54
- Verdict: confirmed.
- Table 2: retrieve-only 54.5 at R0, ReAct+Reflexion 54.4 at R3. Table 3 adds a key control: random sampled successful trajectories 42.5 ±0.8, reasoning-similarity retrieval 48.5 ±2.1, ExpeL's task-similarity retrieval 59.0. Which past examples get retrieved matters a lot.
- Source: https://arxiv.org/html/2308.10144v3

### 9. ExpeL WebShop reward: ReAct 0.666, ExpeL 0.701, insights-only 0.675, retrieve-only 0.67
- Verdict: confirmed (Table 5). Act is 0.599. The text gives success rates of 37% for insights-only and 38% for retrieve-only. It gives none for ReAct. The ExpeL gain on WebShop is small (+0.035 reward).
- Source: https://arxiv.org/html/2308.10144v3

### 10. "ExpeL is internally inconsistent on ALFWorld: 59.0 in Table 3 vs 54.5 for retrieve-only in Table 2"
- Verdict: wrong.
- 59.0 is full ExpeL and 54.5 is retrieve-only. They are different conditions, and 54.5 matches the text's 55%. The real inconsistency is one sentence: it says ExpeL "even outperforms" Reflexion on ALFWorld "(54% at R3 vs. 59%)", which puts the two values in the wrong order.
- Source: https://arxiv.org/html/2308.10144v3

### 11. ExpeL: removing either insights or retrieval lowers performance; insights matter more on HotpotQA, retrieval more on ALFWorld
- Verdict: confirmed (HotpotQA 36 vs 31; ALFWorld 50 vs 55; full ExpeL above both on each).
- Source: https://arxiv.org/html/2308.10144v3

### 12. Min et al.: random labels barely hurt across 12 models; label correctness matters less than expected
- Verdict: confirmed for its scope (classification and multiple-choice, 12 models including GPT-3). Overstated as the note's general takeaway.
- Yoo et al. (2022) find that correct labels matter to varying degrees depending on the setup, with template verbosity and model size as controlling factors. Wei et al. (2023) find that large models do follow flipped labels and override their priors, an ability that emerges with scale. For current large models, wrong outputs in retrieved demos can be copied.
- Sources: https://arxiv.org/abs/2202.12837 ; https://arxiv.org/abs/2205.12685 ; https://arxiv.org/abs/2303.03846

### 13. Gap claims: "DSPy bootstrapping gains are not measured"; "no measured evidence on negative examples or learning from mistakes"
- Verdict: unsupported (the claims hold only for the docs that were searched).
- The DSPy paper reports that self-bootstrapped pipelines beat standard few-shot prompting "by generally over 25% and 65%" with GPT-3.5 and llama2-13b-chat. They also beat expert-written demonstrations by 5 to 46% and 16 to 40%. For mistakes, LEAP has the model make errors on the few-shot examples and distills principles from them. It reports gains over few-shot for GPT-3.5, GPT-4 and Claude-2.1, up to +7.5% on DROP and +3.3% on HotpotQA with GPT-4. These are principles distilled from errors, not negative demos in the prompt.
- Sources: https://arxiv.org/abs/2310.03714 ; https://arxiv.org/abs/2402.05403

## Missing

- **Sarukkai, Xie & Fatahalian, "Self-Generated In-Context Examples Improve LLM Agents for Sequential Decision-Making Tasks"** (arXiv 2505.00234, NeurIPS 2025). This is the closest match to "turn past runs into better future runs". The agent stores its own successful trajectories and retrieves them per decision step. Plain accumulation raises ALFWorld from 73% to 89%, Wordcraft from 55% to 64%, and InterCode-SQL from 75% to 79%. That matches the first agent given two to three attempts per task. Curation adds more: population-based selection of databases, and keeping exemplars by their measured usefulness. It reaches 93% on ALFWorld (91% in arXiv v2). This is measured per-exemplar credit assignment, the thing the note says no source has. Taken from the abstract and search summary; the full text was not read. https://arxiv.org/abs/2505.00234
- **Agent Workflow Memory** (Wang et al., arXiv 2409.07429). It induces reusable workflows from past trajectories instead of replaying whole trajectories. It reports +24.6% relative success on Mind2Web and +51.1% on WebArena, with fewer steps. https://arxiv.org/abs/2409.07429
- **DSPy paper** (Khattab et al., arXiv 2310.03714). These are the measured bootstrapping gains the note says do not exist (see claim 13). https://arxiv.org/abs/2310.03714
- **LEAP, In-Context Principle Learning from Mistakes** (arXiv 2402.05403). This is measured evidence for using failures, as distilled principles (see claim 13). https://arxiv.org/abs/2402.05403
- **Label-correctness counter-evidence** to Min et al.: Yoo et al. 2022 (arXiv 2205.12685) and Wei et al. 2023 (arXiv 2303.03846). For a large model, a wrong rated output that gets retrieved is a real risk.
- **Negative result to carry forward:** in both Synapse (claim 6) and ExpeL on HotpotQA (claim 7), retrieving past trajectories alone gives small gains of about 1 to 3 points. The large gains come from other parts of each system, or from similarity-matched retrieval on in-domain tasks (ExpeL ALFWorld, Sarukkai et al.). Retrieval helps less as the distance between tasks grows (Synapse cross-domain).
