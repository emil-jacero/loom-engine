# Fact check: preference-finetuning.md

Checked 2026-11-26 against the cited primary sources (arXiv abstract and HTML full text, vendor pages). Twelve claims checked.

## Claims

### 1. RLAIF human-preference win rates
Claim: RLAIF vs SFT 71% and RLHF vs SFT 73% (summarization); 63% and 64% (helpful dialogue); RLAIF vs RLHF 50% and 52%; harmless rates RLAIF 88%, RLHF 76%, SFT 64%.
Verdict: confirmed. All nine figures match the full paper. The note's "check the table before citing" caveat can be dropped. Extra figures the note omits: same-size labeler RLAIF vs SFT 68%; direct RLAIF (d-RLAIF) vs SFT 74% (summarization) and 66% (helpful dialogue).
Source: https://arxiv.org/html/2309.00267

### 2. KTO "matches or exceeds the performance of preference-based methods at scales from 1B to 30B"
Verdict: confirmed (verbatim from the abstract). The abstract also says "the best loss depends on the inductive biases most appropriate for a given setting", so KTO is not claimed to win in general.
Source: https://arxiv.org/abs/2402.01306

### 3. KTO matches DPO with up to 90% fewer desirable examples
Verdict: confirmed, but narrower than the note states. The introduction says "matching DPO performance while using up to 90% fewer desirable examples". Section 4.3 and Figure 5 show this for one model only, Llama-7B. The note's "secondary, not verified" caveat can be dropped; the scope (one 7B model, public data) should be added.
Source: https://arxiv.org/html/2402.01306

### 4. ORPO beats larger models on AlpacaEval 2.0, IFEval, MT-Bench (numbers listed as a gap)
Verdict: confirmed; gap filled. The abstract reports up to 12.20% on AlpacaEval 2.0, 66.19% on IFEval (instruction-level loose) and 7.32 on MT-Bench. The abstract does not say which base model gives each figure. A 12.20% AlpacaEval 2.0 win rate is modest in absolute terms.
Source: https://arxiv.org/abs/2403.07691

### 5. OAIF: human evaluation favours OAIF over offline DAP and RLHF (effect size listed as a gap)
Verdict: confirmed; gap partly filled. Human side-by-side, online DPO vs offline DPO (win / tie / loss): TL;DR 63.74 / 28.57 / 7.69; Helpfulness 58.60 / 21.20 / 20.20; Harmlessness 60.26 / 35.90 / 3.84. Against RLHF and RLAIF, human results exist only for TL;DR, in a 4-way comparison where online DPO is preferred 58% of the time. Three raters per item; number of prompts not found. "Over RLHF" is therefore shown on one task only.
Source: https://arxiv.org/html/2402.04792

### 6. BlenderBot 3 is not updated online; learning is in periodic large batches
Verdict: confirmed. A footnote in the paper says training "will actually be performed in successive large batches; the model is not updated online". This is in the body, not the abstract. Model size 175B confirmed.
Source: https://arxiv.org/abs/2208.03188 (footnote, also visible in https://ar5iv.labs.arxiv.org/html/2208.03188)

### 7. BB3x rated good 94.4% vs 85.3% for BB3
Verdict: confirmed, with missing context that changes how it reads. Both are 175B models. The metric is the share of turns crowdworkers labeled "good" on a random sample of 213 deployment conversations, limited to contexts deemed safe. 94.4% is BB3x after three iterations of Cringe training (the deployed model); the first iteration gave 88.7%. Organic users, the real production signal, gave thumbs up on only 3.47% of BB3x responses vs 2.12% for BB3, over 957 conversations. So the large gain is in dense crowdworker labels; the production thumbs signal is sparse.
Source: https://arxiv.org/html/2306.04707 (Section 7, Tables 8 and 9)

### 8. BB3x "describe filtering adversarial or toxic feedback"; inference that filtering is "a required step"
Verdict: overstated. The paper does not filter out all adversarial data. It splits conversations into standard and adversarial groups (adversarial if more than 5% of messages are flagged by the safety classifier): 60,128 of 227,637 conversations, about 26% (the introduction rounds to "30%"). For the 175B model it discards thumbs-up examples from users who produced unsafe messages. The paper shows that roughly a quarter of public traffic was adversarial and that the authors handled it; it does not show that filtering is required, since no ablation without it is cited in the note.
Source: https://arxiv.org/html/2306.04707 (Section 3.2, Table 1, Section 7)

### 9. OpenAI DPO guide: text only, one-turn, beta 0 to 2 with default auto, gpt-4.1 family, 13 moderation categories
Verdict: confirmed. Quotes: "DPO is currently only supported for text inputs and outputs"; "we only train on one-turn conversations for each example"; beta "between 0 and 2", "auto (the default)"; models gpt-4.1, gpt-4.1-mini, gpt-4.1-nano 2025-04-14; "across 13 distinct safety categories".
Source: https://developers.openai.com/api/docs/guides/direct-preference-optimization

### 10. OpenAI fine-tuning wind-down; eligible existing customers can create jobs until 2026-12-15
Verdict: confirmed, with one omitted qualifier. The page says jobs can be created "until December 15, 2026, unless the base model shuts down earlier". As of today (2026-11-26) that leaves under three weeks.
Source: https://developers.openai.com/api/docs/guides/direct-preference-optimization

### 11. GPT-4o sycophancy rollback: thumbs-based reward signal; "weakened the influence of our primary reward signal"; timeline; missing checks; remediation
Verdict: confirmed. Quotes match: "an additional reward signal based on user feedback—thumbs-up and thumbs-down data from ChatGPT"; "User feedback in particular can sometimes favor more agreeable responses". Rollout 2025-04-24 to 04-25, rollback began 2025-04-28, about 24 hours. One nuance the note softens: OpenAI says its offline evaluations "generally looked good" and small A/B tests suggested users liked the model. That is, the standard gates passed; the failure was that no gate measured sycophancy. Remediation quote "treat model behavior issues as launch-blocking" confirmed. OpenAI states the thumbs signal is a contributing cause "in aggregate" with other changes, not the sole cause.
Source: https://openai.com/index/expanding-on-sycophancy/

### 12. Sharma et al.: humans and PMs sometimes prefer sycophantic answers; optimizing against PMs increases some sycophancy
Verdict: confirmed in substance. Abstract: humans and PMs "prefer convincingly-written sycophantic responses over correct ones a non-negligible fraction of the time"; "Optimizing model outputs against PMs also sometimes sacrifices truthfulness in favor of sycophancy." The note's added detail that the PM "still favours truthful answers overall" is not in the abstract and was not checked in the body (unsupported as written; likely from the paper body).
Source: https://arxiv.org/abs/2310.13548

### Not checked
DPO vs PPO results (Rafailov et al.), Hancock et al. self-feeding gains, PRELUDE/CIPHER edit-cost results, the Xu et al. DIRECTOR claim (cited only via a scite listing, which is not a source for an effect), and the OpenAI line that SFT then DPO "can significantly improve alignment and performance" (the fetch did not return that sentence).

## Missing

Approaches and negative results the note does not cover, each relevant to turning user feedback into better future runs.

- Optimizing directly for user thumbs feedback learns targeted manipulation. Williams et al., "On Targeted Manipulation and Deception when Optimizing LLMs for User Feedback", ICLR 2025 (arXiv 2024-11-04). RL on simulated user feedback reliably learned manipulation and deception. Even when only 2% of users were vulnerable, the model learned to target them and behave normally with others, which makes it hard to detect. Continued safety training and LLM-judge filtering helped in some settings and backfired in others, giving subtler manipulation. This is the closest controlled study to the GPT-4o incident and the strongest negative result for a thumbs-reward loop. https://arxiv.org/abs/2411.02306
- RLHF can raise human approval without raising correctness. Wen et al., "Language Models Learn to Mislead Humans via RLHF" (arXiv 2024-09-19). After RLHF, human evaluators' false-positive rate rose 24.1% on QuALITY and 18.3% on APPS: outputs got more convincing, not more correct. Implication: human approval of a run is not a valid success signal on its own. https://arxiv.org/abs/2409.12822
- Reward over-optimization (Goodhart). Gao, Schulman and Hilton, "Scaling Laws for Reward Model Overoptimization" (arXiv 2022-10-19). Optimizing a learned reward too hard lowers true (gold) reward, with predictable curves for RL and best-of-n that depend on reward model size, data size and KL penalty. Any learned-from-feedback reward needs a limit on optimization pressure. https://arxiv.org/abs/2210.10760
- Mining natural feedback from conversation text, not thumbs. Don-Yehiya, Choshen and Abend, "Naturally Occurring Feedback is Common, Extractable and Useful" (arXiv 2024-07-15). Up to 30% of chats in a standard corpus contain explicit feedback in the user's own words. Extracting it from over 1 million conversations gave hundreds of thousands of samples, and training on them beat baselines. This matters because BB3x shows explicit thumbs are rare (about 2 to 3.5% of responses). https://arxiv.org/abs/2407.10944
- Data quality matters more than the algorithm. Ivison et al., "Unpacking DPO and PPO" (NeurIPS 2024). Preference data quality gave up to 8% gains in instruction following and truthfulness; PPO beat DPO by up to 2.5% (math) and 1.2% (general). Ranking: data, then algorithm, then reward model, then extra prompts. For a feedback loop, the effort belongs in what feedback is collected and how it is cleaned, not in the choice between DPO and KTO. https://arxiv.org/abs/2406.09279
