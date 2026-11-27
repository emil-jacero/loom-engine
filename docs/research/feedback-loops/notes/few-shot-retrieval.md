# Few-shot example retrieval from past rated outputs

Scope: neutral survey of retrieving past outputs or trajectories as in-context demonstrations, and the measured evidence. Research date 2026-11-26. Dates are first-posted (arXiv) or venue dates as found. Items marked **[unverified]** were seen only in search snippets or a summarizer's extraction and were not checked against the full text. Numbers come from fetched pages unless noted.

## Key question 1: kNN / similarity-based demonstration selection

### Takeaway
Selecting demonstrations by similarity to the test input (kNN retrieval) reliably beats random selection on GPT-3-era benchmarks, and LM-scored retrieval training (EPR) beats plain similarity. The evidence is about choosing labeled gold examples, not about learning from human ratings.

### Cited Findings
- Liu et al., "What Makes Good In-Context Examples for GPT-3?" first posted 2021-01-17 on arXiv (cs.CL); later DeeLIO 2022. Retrieves training examples semantically similar to the test input (KATE). Reports 41.9% on ToTTo and 45.5% on NQ for the retrieval approach, and says it "consistently outperforms the random baseline." The abstract page does not state whether these are absolute scores or gains, nor the baseline values or the number of examples. [arXiv 2101.06804](https://arxiv.org/abs/2101.06804); [ACL DeeLIO 2022 entry](https://aclanthology.org/2022.deelio-1.10)
- Liu et al. also report that sentence encoders fine-tuned on task data retrieve better examples than generic ones, and that larger candidate pools help. [arXiv 2101.06804](https://arxiv.org/abs/2101.06804) (search snippet, **[unverified]** against full text)
- Rubin, Herzig & Berant, "Learning To Retrieve Prompts for In-Context Learning" (EPR). arXiv v1 2021-12-16, v2 2022-05-08; NAACL-HLT 2022 (pp. 2655-2671). Method: score each candidate training example by the LM's likelihood of the gold output given input plus that candidate; label high-scoring candidates positive and low-scoring negative; train a dense retriever on these labels; retrieve prompts at test time. Evaluated on three seq2seq semantic-parsing style tasks (utterance to meaning representation). Authors claim it "substantially outperforms prior work and multiple baselines across the board." The abstract gives no numbers. [arXiv 2112.08633](https://arxiv.org/abs/2112.08633); [ACL 2022.naacl-main.191](https://aclanthology.org/2022.naacl-main.191). Code: github.com/ohadrubin/epr (named in a search snippet, **[unverified]**).
- LangSmith (LangChain vendor docs, undated pages): a LangSmith dataset can be indexed and queried for the examples whose inputs are most similar to the query input; examples added later are indexed too. The docs describe this as an open-beta, paid-team-plan feature on LangSmith Cloud, and the launch blog post describes an earlier closed beta. Vendor claim only; no measurements found. [LangSmith how-to](https://docs.smith.langchain.com/how_to_guides/datasets/index_datasets_for_dynamic_few_shot_example_selection); [LangChain example selectors](https://python.langchain.com/docs/how_to/example_selectors_langsmith)
- LangChain open-source `SemanticSimilarityExampleSelector` (self-hosted alternative): selects the k examples (default k=4) by embedding similarity through a vector store such as FAISS. Documented API, no measurements. [LangChain reference](https://reference.langchain.com/python/langchain-core/example_selectors/semantic_similarity/SemanticSimilarityExampleSelector)

### Inferences
- The kNN and EPR line uses gold labeled outputs as the demonstration pool. Feedback here is a correctness label per example, derived from a dataset, not a rating from a rater.
- The EPR training signal (LM likelihood of gold output) is a per-candidate credit score. It is the closest published analogue to "which past example actually helped," but it is computed from gold labels, not from user ratings.

### Gaps
- Full-text numbers for Liu et al. and EPR (baselines, k, pool size, model, variance) were not verified. The ToTTo/NQ percentages from the abstract are ambiguous.
- No source found on how many rated examples are needed, or on overfitting to a single rater.

## Key question 2: bootstrapped and self-generated demonstrations

### Takeaway
Bootstrapping demos from a teacher program filtered by a metric (DSPy BootstrapFewShot) and self-generated demos (SG-ICL, Self-ICL) are both documented. The metric or filter is the feedback point, and the measured gains are not verified in this pass.

### Cited Findings
- DSPy `BootstrapFewShot` (official API page, undated): signature `metric=None, metric_threshold=None, teacher_settings=None, max_bootstrapped_demos=4, max_labeled_demos=16, max_rounds=1, max_errors=None`. Runs a teacher program on training examples and keeps traces that pass the metric as demonstrations. The metric takes (example, prediction, trace) and returns bool or float. Demos are per predictor, so multi-step programs get demos per step. [dspy.ai API page](https://dspy.ai/api/optimizers/BootstrapFewShot/) (signature from search snippet; fetch returned only the nav link, so the algorithm description is **[unverified]** against the docs). No DSPy benchmark numbers found in this pass.
- Kim et al., "Self-Generated In-Context Learning" (SG-ICL), arXiv 2206.08082, June 2022; NAACL 2022 workshop. The PLM generates k demonstrations per class label from a manually designed template, so no labeled training pool is needed. Reports more consistent performance with lower variance than randomly selected training demos. Numbers not verified. [arXiv 2206.08082](https://arxiv.org/abs/2206.08082); [ar5iv](https://ar5iv.labs.arxiv.org/html/2206.08082)
- Chen et al., "Self-ICL: Zero-Shot In-Context Learning with Self-Generated Demonstrations," arXiv 2305.15035, May 2023. Removes the need for real inputs and labels. Its comparison table lists SG-ICL as needing labels. [arXiv 2305.15035](https://arxiv.org/abs/2305.15035)
- Synapse (Zheng, Wang, Wang, An; NTU Singapore), "Trajectory-as-Exemplar Prompting with Memory for Computer Control," arXiv 2023-06-13 (v3 2024-01-19), ICLR 2024. Stores full trajectories as exemplars in a memory with embedding-similarity retrieval, plus state abstraction. Reports 99.2% average success on MiniWoB++ (64 tasks) using demonstrations from 48 tasks, a 10% relative gain over the prior result (the paper's v1 reported 98.5% on 63 tasks). Mind2Web: 56% relative improvement in step success over MindAct (GPT-3.5) with the full system. Authors claim trajectory exemplars beat plan-level or multiple-choice exemplars. The ablations (with/without exemplar memory, with/without state abstraction) and absolute baseline numbers were not found in the fetched abstract. [arXiv 2306.07863](https://arxiv.org/abs/2306.07863); [ICLR 2024 poster](https://iclr.cc/virtual/2024/poster/18701)

### Inferences
- Bootstrapped demos (DSPy) and trajectory memory (Synapse) use a pass/fail metric or task success as the filter. This is task success, not a rating, and it is the cheapest feedback signal that can be automated.
- SG-ICL and Self-ICL remove the labeled pool, which removes the dependence on labeled data but gives up the gold signal.

### Gaps
- DSPy bootstrapping gains are not measured in this pass. Vendor docs and community guides are the only sources found.
- Self-ICL/SG-ICL absolute numbers not checked.

## Key question 3: corrected and rated trajectories (agent case-based reasoning)

### Takeaway
ExpeL stores both success and failure trajectories and distills them into natural-language insights, then retrieves successful trajectories as few-shot examples. Measured on three agent benchmarks, both parts help, and their relative value depends on the benchmark.

### Cited Findings
- ExpeL (Zhao et al., Tsinghua), "LLM Agents Are Experiential Learners," arXiv 2308.10144, August 2023; AAAI 2024. Collects success and failure trajectories (ReAct, with Reflexion-style retries on failures). An LLM (gpt-4-0613) maintains an insight list with ADD / EDIT / UPVOTE / DOWNVOTE operations, each insight with an importance count that is removed at zero. At test time, the full insight list plus the top-k similar successful trajectories (Faiss, all-mpnet-base-v2) are given as few-shot context. No weights updated. [arXiv 2308.10144](https://arxiv.org/html/2308.10144v3); [AAAI](https://ojs.aaai.org/index.php/AAAI/article/view/29936)
- ExpeL success rates as quoted in the paper text (gpt-3.5-turbo-0613 policy):
  - HotpotQA (100 validation tasks): ReAct 28.0 ±1.4; ExpeL 39.0 ±1.7 (Table 3). Text: insights-only 36%, retrieve-only 31%, ExpeL at R3 40%, Reflexion R3 39%.
  - ALFWorld (134 solvable tasks): ReAct 40.0 ±0.3; ExpeL 59.0 ±0.3 (Table 3). Text: insights-only 50%, retrieve-only 55%. Reflexion R3 54%.
  - WebShop (100 tasks), score: ReAct 0.666; ExpeL 0.701; insights-only 0.675; retrieve-only 0.67.
- Paper's ablation conclusion: removing either insights or retrieval lowers performance; insights matter more on HotpotQA and retrieved trajectories matter more on ALFWorld. [arXiv 2308.10144](https://arxiv.org/html/2308.10144v3)
- ExpeL is internally inconsistent on ALFWorld: 59.0 in Table 3 vs 54.5 for retrieve-only in Table 2, and the text mixes Reflexion and ExpeL values. Reported here as the paper gives them. Figures come from a summarizer's extraction of the HTML and were not checked line by line. same source
- Synapse (see Q2) is the second published case-based example. Its exemplar memory stores trajectories and retrieves by similarity search. [arXiv 2306.07863](https://arxiv.org/abs/2306.07863)

### Inferences
- ExpeL gives credit at the insight level: each insight accumulates upvotes and downvotes from observed trajectories, so the mechanism behind a regression can be traced to a specific insight. This is a design property of the method. The paper does not measure credit assignment.
- The authors say the stored insights and trajectories are in natural language and can be inspected or removed. This is the only regression-control mechanism described in the paper. It is not measured.

### Gaps
- No measured regression rates or overfitting analysis from ExpeL.
- Training-set size for ExpeL not given (four-fold validation only).

## Key question 4: how many examples, demo quality, negative examples

### Takeaway
Label correctness matters less than expected for classification (Min et al.). Demo format, label space and input distribution matter more. For negative examples, the search in this pass found only the EPR negative labels and ExpeL's DOWNVOTE mechanism. No measured evidence on negative demonstrations was found, and the number of examples needed is not measured in any source here.

### Cited Findings
- Min et al., "Rethinking the Role of Demonstrations: What Makes In-Context Learning Work?" arXiv 2202.12837, February 2022; EMNLP 2022. Replacing gold labels in demonstrations with random labels barely hurts performance on classification and multiple-choice tasks, across 12 models including the GPT-3 family. Label space, input text distribution and format carry most of the effect. [arXiv 2202.12837](https://arxiv.org/abs/2202.12837); [EMNLP 2022](https://aclweb.org/anthology/2022.emnlp-main.759.pdf) (finding from search snippet and abstract, **[unverified]** against the full text for exact per-task numbers)
- EPR (Rubin et al.) labels training examples as positive or negative by LM likelihood and trains the retriever on those labels. Negative examples are used for training the retriever, not as in-prompt negative demonstrations. [arXiv 2112.08633](https://arxiv.org/abs/2112.08633)
- ExpeL's DOWNVOTE and insight removal at count zero are the negative-evidence mechanism for insights. [arXiv 2308.10144](https://arxiv.org/html/2308.10144v3)

### Inferences
- If random labels barely hurt (Min et al.), a retrieved demo that looks similar but has a wrong output may still shift format and label space, so the risk from a bad retrieved demo is not known from these sources.

### Gaps
- Number of rated examples needed: not found in any source surveyed.
- Effect of negative (wrong or rejected) demonstrations as in-prompt examples: no measured source found in this pass. Contrastive in-context learning and similar papers were not searched.
- Rater overfitting, pairwise or free-text feedback, and multi-rater effects: not searched in this pass.

## Limitations of this survey
- About 17 tool calls. Most numbers are from abstracts or from a summarizer's extraction, not from full text. Only the ExpeL table text was extracted in detail.
- Not searched: Reflexion (arXiv 2303.11366), contrastive ICL, LLM self-refine with memory, and any 2025-2026 follow-up work. The "cover work up to today" requirement is not met for recent work.
- No source found that uses human ratings or corrections directly as in-context demos with measured results. All measured work above uses gold labels, task success or LM likelihood.
