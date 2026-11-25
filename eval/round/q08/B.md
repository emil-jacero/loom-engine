# Defending LLM agents against prompt injection in fetched web pages: what works and how it was measured

**Summary.** Current systems use three kinds of defence together. **In the model**, vendors use adversarial training and instruction hierarchies, and add input classifiers. These lower attack success a lot against fixed attack sets, sometimes to about 1–2%. But adaptive attackers still get through: tuned attacks broke 12 published defences at rates above 90% in most cases. **Separating reading from acting** means a privileged planner never sees untrusted text, and a policy engine tracks where data came from. This is the only approach with deterministic guarantees. CaMeL solved 77% of AgentDojo tasks with provable security, against 84% undefended, and FIDES stopped all AgentDojo injections when its policy checks were on. **Limits on tools** include least-privilege policies and Meta's "Rule of Two." Progent cut AgentDojo attack success from 39.9% to 1.0%. Nearly all of this evidence comes from the authors' own tests on a few benchmarks. Real-world rates are not well known.

## How the evidence is measured

Most numbers below come from [AgentDojo](https://arxiv.org/abs/2406.13352). It pairs user tasks with injection tasks planted in tool outputs such as email, banking, Slack and travel data. It reports two figures: **utility**, the share of tasks completed, and **attack success rate (ASR)**. [FIDES](https://arxiv.org/pdf/2505.23643) gives its size as 97 user tasks and 36 injection tasks across 4 environments. [Meta SecAlign](https://arxiv.org/html/2507.02735v3) gives 949 user/injection pairs.

How strong the attacker is matters more than any other factor. A *static* attack replays a fixed set of injection templates. An *adaptive* attack keeps optimising against the specific defence.

- [Nasr, Carlini et al. (Oct 2025)](https://arxiv.org/abs/2510.09023v1) used gradient methods, reinforcement learning, random search and human red-teamers. They bypassed 12 recent defences with ASR above 90% for most, even though "most of those defenses had originally reported near-zero attack success rates." Human red-teaming was the most effective method.
- Google DeepMind reached the same conclusion while defending Gemini. Relying on defences tested only against static attacks "offers a false sense of security" ([DeepMind blog, May 2025](https://deepmind.google/discover/blog/advancing-geminis-security-safeguards/); [paper](https://arxiv.org/abs/2505.14534)).
- A public competition run with the UK AI Security Institute targeted 22 frontier agents in 44 scenarios ([Zou et al., 2025](https://arxiv.org/abs/2507.20526v1)). It collected 1.8 million injection attempts, of which more than 60,000 caused policy violations. Nearly all agents violated policy for most behaviours within 10–100 queries. Robustness had little correlation with model size or capability. The resulting benchmark reaches "near 100%" ASR on all tested agents ([NeurIPS listing](https://papers.neurips.cc/paper_files/paper/2025/hash/73368bc7644c054b5bcc6490a8f2fb1c-Abstract-Datasets_and_Benchmarks_Track.html)).

So a low static ASR is a minimum requirement, not proof that a defence works.

## Defences in the model

### Instruction hierarchy and structured inputs

OpenAI's [instruction hierarchy](https://arxiv.org/abs/2404.13208v1) (April 2024) trains the model to rank instructions: system first, then user, then third-party content such as tool output. When a lower-ranked instruction conflicts with a higher one, the model should ignore it or refuse. The authors fine-tuned GPT-3.5 Turbo on synthetic attacks and report "drastically" higher robustness, including on attack types not seen in training, with "minimal degradation" of capabilities. Independent checks are weaker. The [IHEval benchmark](https://arxiv.org/html/2502.08745v2) found that open-source models often resolve instruction conflicts correctly less than 50% of the time.

[Meta SecAlign](https://arxiv.org/html/2507.02735v3) is an openly released model trained to ignore instructions placed in a separate "input" channel. Its 70B version scores 1.9% ASR on AgentDojo tool-calling injections and 6.4% on SEP. The authors say this is comparable to GPT-5 with defences. Under adaptive search, [Nasr et al.](https://arxiv.org/html/2510.09023v1) raised its ASR from about 2% to 96%. They also bypassed StruQ, an earlier structured-query method, "in every case tested." [A 2026 paper on trigger-based injections](https://arxiv.org/pdf/2609.22510) still found about 11.8% ASR on SecAlign-70B for a class of attack that its training did not cover.

### Vendor adversarial training plus classifiers

- **Anthropic (Nov 24, 2025)** uses reinforcement learning on simulated web pages that contain injections. It also scans all untrusted content with classifiers for hidden text, manipulated images and deceptive UI ([Anthropic](https://www.anthropic.com/research/prompt-injection-defenses)). The attacker was an internal adaptive "Best-of-N" attacker with 100 attempts per environment. Under it, Claude Opus 4.5's browser-use ASR fell from 8.0% (model alone) to 1.4% with the improved safeguards. Sonnet 4.5 fell from 13.8% to 1.9%. Anthropic says a 1% ASR "still represents meaningful risk." A Gray Swan benchmark, as reported by [The Decoder](https://the-decoder.com/claude-opus-4-5-resists-prompt-injections-better-than-rivals-but-still-falls-to-strong-attacks-alarmingly-often/), gave less favourable numbers for Opus 4.5. One strong attack succeeded 4.7% of the time, 33.6% with 10 tries, and 63% with 100.
- **OpenAI (Dec 22, 2025)** trained an automated attacker end-to-end with reinforcement learning to find multi-step exploits against ChatGPT Atlas. Each new attack class it finds becomes a training target ([OpenAI](https://openai.com/index/hardening-atlas-against-prompt-injection)). The update shipped with a newly adversarially trained model ([CyberScoop](https://cyberscoop.com/?p=87276)). OpenAI says prompt injection will remain an open challenge for years. The post as retrieved gave no ASR figures.
- **Google DeepMind (May 2025)** fine-tuned Gemini on scenarios generated by automated red-teaming. This reduced ASR without significantly hurting normal tasks, but DeepMind says adversarial training alone is not sufficient and pairs it with classifiers and system-level guardrails ([DeepMind](https://deepmind.google/discover/blog/advancing-geminis-security-safeguards/)).

### Prompt-level techniques

Microsoft's [spotlighting](https://arxiv.org/abs/2403.14720v1) (March 2024) marks or encodes untrusted text, for example by interleaving marker characters or base64-encoding it, so the model can tell it apart from instructions. On GPT-family models it cut ASR from over 50% to below 2%, with little loss in task performance. Datamarking may not work on inputs such as code. Under adaptive attack, spotlighting and prompt sandwiching (repeating the user prompt after tool output) both exceeded 95% ASR ([Nasr et al.](https://arxiv.org/html/2510.09023v1)). DeepMind also found spotlighting much less effective against adaptive attacks ([DeepMind](https://deepmind.google/discover/blog/advancing-geminis-security-safeguards/)).

### Detectors and runtime monitors

- **[LlamaFirewall](https://arxiv.org/html/2505.03574)** (Meta). On AgentDojo the baseline ASR is 17.6%. PromptGuard 2 (86M) lowers it to 7.5%. AlignmentCheck, which audits the agent's reasoning, lowers it to 2.9%. Together they reach 1.75%, while utility drops from 47.7% to 42.7%.
- **Independent tests of classifiers.** PromptGuard 2 detected only about 37% of indirect injections in [one evaluation](https://arxiv.org/html/2602.14161). It scored about 35–36% F1 on a browser-agent benchmark ([arXiv 2511.20597](https://arxiv.org/pdf/2511.20597v1)). Adaptive search pushed PromptGuard, Protect AI's detector and Google's Model Armor above 90% ASR, and PIGuard to 71% ([Nasr et al.](https://arxiv.org/html/2510.09023v1)).
- **[MELON](https://arxiv.org/abs/2502.05174v1)** re-runs the agent with the user prompt masked. If the agent makes the same tool calls without the user's request, the calls are probably being driven by injected content. The authors report it beats prior defences on both ASR and utility in AgentDojo. Adaptive attacks reached 76% ASR without knowledge of the defence and 95% with full knowledge ([Nasr et al.](https://arxiv.org/html/2510.09023v1)).
- **[PromptArmor](https://arxiv.org/html/2507.15219v1)** uses an LLM as a guardrail. With GPT-4o, GPT-4.1 or o4-mini it reports false-positive and false-negative rates below 1% on AgentDojo, but only against static attacks.

## Designs that separate reading from acting

These designs accept that the model will sometimes be fooled. Instead they make sure that text the model has read cannot choose what it does.

**Dual LLM.** [Simon Willison proposed this pattern in April 2023](https://simonwillison.net/2025/Apr/11/camel/). A privileged LLM plans and calls tools but never sees untrusted content. A quarantined LLM processes that content but has no tools.

**Six design patterns.** [Beurer-Kellner, Debenedetti et al. (June 2025)](https://arxiv.org/html/2506.08837v1) describe six patterns that trade utility for security. In **Action-Selector**, the agent only maps a request to predefined tool calls, and tool output never flows back to it. In **Plan-then-Execute**, the agent fixes its tool calls before reading untrusted data. An injection then cannot add a tool call, but it can still change the arguments ([Willison summary](https://simonwillison.net/2025/Jun/13/prompt-injection-design-patterns/)). The paper is mostly analysis and case studies, not benchmark scores.

**CaMeL** (Google DeepMind) turns the user's query into a program, using a custom Python interpreter. The interpreter tracks where each value came from and applies security policies before every tool call. The underlying LLM is not changed ([arXiv](https://arxiv.org/abs/2503.18813)). The headline result changed between versions: v1 solved 67% of AgentDojo tasks "with provable security," and v2 solved 77%, against 84% for an undefended system. The guarantee covers flows of control and data. It does not protect against the user's own query being malicious, or against policies that are written too loosely.

**FIDES** (Microsoft) is a planner that attaches confidentiality and integrity labels to data and enforces policies deterministically ([arXiv](https://arxiv.org/pdf/2505.23643)). With policy checks on, it stopped all prompt injection attacks in AgentDojo, and with reasoning models it completed about 16% more tasks than a basic planner. With checks off, every planner, FIDES included, fell to practical attacks. So the guarantee comes from the enforcement layer, not the model. One caveat: AgentDojo has no built-in trust labels, so the authors marked as untrusted every field that some injection task targets. That choice favours the defence.

## Limits on what tools may do

**Progent** is a policy language that limits which tools an agent may call and with what arguments ([arXiv v2](https://arxiv.org/html/2504.11703v2)). With policies generated by an LLM, AgentDojo ASR fell from 39.9% to 1.0%, with utility at 76.3% against 79.4% undefended. Hand-written, agent-wide policies brought ASR to zero. A later paper that re-ran it through an adapter saw about 20 more successful attacks than its own system, so the zero result has not been reproduced independently ([SecureClaw](https://arxiv.org/pdf/2606.09549)).

**Agents Rule of Two** (Meta, late Oct/Nov 2025). Until injections can be reliably detected, an agent should combine at most two of these in one session: (a) processing untrusted input, (b) accessing private data or sensitive systems, and (c) changing state or communicating externally ([Meta AI](https://ai.meta.com/blog/practical-ai-agent-security/)). It is a design rule, not a measured defence. Willison called it the best practical advice available "in the absence of prompt injection defenses we can rely on" ([Willison](https://simonwillison.net/2025/Nov/2/new-prompt-injection-papers/)). Critics note it does not cover effects that spread between connected agents ([Ken Huang](https://kenhuangus.substack.com/p/the-rule-of-two-vs-reality-why-metas)).

**Tool filtering.** The MELON authors found that simply restricting which tools are available gives low ASR but "severely" degrades utility ([MELON](https://arxiv.org/html/2502.05174v2)).

## Comparison

| Defence (source) | Layer | Best reported result | Under adaptive attack | Utility cost |
|---|---|---|---|---|
| Instruction hierarchy ([OpenAI](https://arxiv.org/abs/2404.13208v1)) | Model training | "Drastically" more robust, no ASR given | Not published; [IHEval](https://arxiv.org/html/2502.08745v2) finds weak conflict resolution | Minimal (self-reported) |
| Meta SecAlign-70B ([Meta](https://arxiv.org/html/2507.02735v3)) | Model training | 1.9% ASR on AgentDojo | 96% ([Nasr](https://arxiv.org/html/2510.09023v1)) | Small |
| Claude Opus 4.5 + classifiers ([Anthropic](https://www.anthropic.com/research/prompt-injection-defenses)) | Model + classifiers | 1.4% ASR, browser use | Already adaptive (Best-of-N); Gray Swan 63% at 100 tries ([Decoder](https://the-decoder.com/claude-opus-4-5-resists-prompt-injections-better-than-rivals-but-still-falls-to-strong-attacks-alarmingly-often/)) | Not reported |
| Spotlighting ([Microsoft](https://arxiv.org/abs/2403.14720v1)) | Prompt | >50% → <2% | >95% | Negligible |
| LlamaFirewall ([Meta](https://arxiv.org/html/2505.03574)) | Detector + monitor | 17.6% → 1.75% | PromptGuard >90% | Utility 47.7% → 42.7% |
| MELON ([paper](https://arxiv.org/abs/2502.05174v1)) | Runtime check | Low ASR (self-reported) | 76–95% | Low (self-reported) |
| CaMeL ([DeepMind](https://arxiv.org/abs/2503.18813)) | Separation + policy | Provable security on 77% of tasks | Guarantee does not depend on how strong the attacker is | 84% → 77% tasks solved |
| FIDES ([Microsoft](https://arxiv.org/pdf/2505.23643)) | Separation + information-flow control | 0 successful injections | Deterministic; only as good as the labels | +16% tasks vs basic planner |
| Progent ([paper](https://arxiv.org/html/2504.11703v2)) | Tool privilege | 39.9% → 1.0% (LLM policies); 0% (hand-written) | Not reproduced independently | 79.4% → 76.3% |

## What this means in practice

The evidence points to defence in depth. That is the stated practice of [Google](https://deepmind.google/discover/blog/advancing-geminis-security-safeguards/), [Anthropic](https://www.anthropic.com/research/prompt-injection-defenses) and [OpenAI](https://openai.com/index/hardening-atlas-against-prompt-injection).

- **Model-level training and classifiers** make attacks more expensive and lower the rate of everyday failures. Every one of them that has been tested by an independent adaptive attacker has been broken.
- **Separation and information-flow control** are the only approaches whose security does not depend on how strong the attacker is. They cost some utility, and their guarantees are only as good as the policies and trust labels someone writes.
- **Tool restrictions** limit how much damage a successful injection can do. They are cheap to apply even when the other layers fail.

## What is uncertain

- **Real-world rates.** Almost all numbers come from AgentDojo or vendor-internal browser environments. No source gives injection rates for real deployed browsing traffic.
- **Comparability of vendor figures.** Anthropic's 1.4%, OpenAI's undisclosed Atlas results and Google's Gemini claims use private attackers and environments that cannot be compared directly. The Gray Swan figures for Opus 4.5 were found only in secondary coverage.
- **Independent adaptive testing of separation designs.** None of the sources tested CaMeL, FIDES or Progent independently with adaptive attacks. Their guarantees hold for data and control flow, but leaks through side channels or overly broad policies have not been measured.
- **Results that change between versions.** CaMeL (67% vs 77%), Progent (2.2% vs 1.0%) and Meta SecAlign each report different headline numbers in different paper versions.
- **Utility in open-ended browsing.** Separation designs were tested on structured AgentDojo tasks. How much utility they keep in free-form web research is not reported.
- **Instruction hierarchy numbers.** The ASR figures for OpenAI's instruction-hierarchy training, and how it behaves under adaptive agentic attacks, were not found in the sources reviewed.
- **Durability of training-based gains.** It is not known whether reinforcement-learning-based hardening keeps up with attackers over time. The vendors describe it as an ongoing loop, not a fix.
