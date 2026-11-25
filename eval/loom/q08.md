# Prompt injection in web-reading LLM agents: defences and the evidence that they work

## Summary

Current agents stack three kinds of defence.

- **Training the model.** Instruction hierarchy, StruQ/SecAlign and vendor adversarial training bring attack success near zero on fixed benchmarks. Every such defence that outside researchers attacked adaptively was broken, often above 90%.
- **Detection classifiers.** They catch most known injections but are evaded 70–90%+ by adaptive or obfuscated attacks.
- **Separating reading from acting, and limiting tools.** CaMeL, FIDES and Progent report near-zero attack success at a real utility cost. The few adaptive tests raised success only to low single digits. No strong adaptive study exists. These designs do not stop injected text aimed at the user.

Shipped browser agents combine all three and still report residual success; none has been measured independently end to end.

Treat the model and detector layers as risk reduction. Use tool, egress and approval limits to bound damage, knowing these have also been bypassed.

## Why headline numbers mislead: static versus adaptive attacks

A *static* benchmark replays a fixed set of injection strings. An *adaptive* attack changes its strings in response to the defence. The gap between the two is the central fact in this field.

- **Adaptive attacks break most published defences.** Nasr, Carlini, Tramèr et al. (authors from OpenAI, Anthropic and Google DeepMind, Oct 2025) bypassed 12 recent defences, most above 90%. Most of those defences had originally reported near-zero success ([source](https://arxiv.org/html/2510.09023v1)).
- **Static benchmarks no longer separate models.** Google DeepMind (Nov 2026) states that AgentDojo, InjecAgent and WASP "have been saturated by frontier models since fall 2025" ([source](https://arxiv.org/html/2611.11861v1)).
- **The benchmarks have flaws.** A simple LLM "sanitizer" scored perfect security on AgentDojo, ASB, InjecAgent and τ-Bench. The same authors found that ASB inflates attack success and that InjecAgent has no utility metric ([source](https://arxiv.org/html/2510.05244v2)).
- **Low scores can reflect weak agents.** On WASP, attacks partially succeeded in up to 86% of cases, but agents often failed to finish the attacker's goal. The authors call this "security by incompetence" ([source](https://arxiv.org/abs/2504.18575)).
- **AgentDojo rarely tests replanning.** Only 6 of its 97 tasks need replanning, which lets plan-first defences look strong ([source](https://arxiv.org/html/2603.30016v1)).

## Defences inside the model

These defences train the model to treat instructions found in data as data. Vendor figures are the vendors' own unless marked otherwise.

| Defence (model, date) | Static result | Adaptive / independent result |
|---|---|---|
| Instruction hierarchy (OpenAI, GPT-3.5 Turbo, Apr 2024) | Robustness gains up to 63% in-domain and 34% on held-out categories, vendor ([source](https://arxiv.org/html/2404.13208v1)) | RL-Hammer reached 98% on GPT-4o and 72% on GPT-5 with instruction hierarchy ([source](https://arxiv.org/abs/2510.04885)) |
| StruQ (USENIX Sec 2025) | "Little or no impact on utility", authors ([source](https://arxiv.org/abs/2402.06363)) | An RL attacker "succeeds in every case we tested" ([source](https://arxiv.org/html/2510.09023v1)) |
| SecAlign (CCS 2025) | Under 10% for various attacks, authors ([source](https://arxiv.org/abs/2410.05451)) | White-box GCG attack: 53.9% on Llama-3.3-70B, measured by the authors themselves ([source](https://arxiv.org/html/2507.02735v3)) |
| Meta-SecAlign-70B (v3, Feb 2026) | AgentDojo 1.9%, WASP 0%; AgentDojo utility 84.5% vs 59.8% undefended ([source](https://arxiv.org/html/2507.02735v3)) | 96% under adaptive search ([source](https://arxiv.org/html/2510.09023v1)); 9.0% on AgentDyn ([source](https://arxiv.org/html/2602.03117)) |
| Spotlighting / datamarking (Microsoft, Mar 2024, 2023 GPT models) | Over 50% down to under 2%, on a non-agent corpus ([source](https://arxiv.org/html/2403.14720v1)) | Above 95% on AgentDojo; 265 human breaks ([source](https://arxiv.org/html/2510.09023v1)) |
| Gemini 2.5 adversarial training (Google, May 2025) | Transfer attacks fell from 92% to 18% ([source](https://arxiv.org/html/2505.14534v1)) | About 47% average reduction under adaptive attacks; TAP still reached 94.6% in one scenario ([source](https://arxiv.org/html/2505.14534v1)) |
| Claude RL training plus classifiers (Anthropic) | Opus 4.7: about 0.1% on a single attempt, 5–6% after 100 adaptive attempts (May 2026) ([source](https://www.anthropic.com/research/how-we-contain-claude)) | Public competition: Opus 4.5 at 0.5% per attempt; every model breached ([source](https://arxiv.org/abs/2603.15714)) |

Further points:

- **Gemini.** Google's newest independent-style test (Nov 2026) turned off out-of-model defences. Its most robust model, Gemini 4 Argon, resisted only 66% of agent-swarm attacks at full attacker budget. Older Gemini Flash models resisted 1–10% ([source](https://arxiv.org/html/2611.11861v1)).
- **OpenAI.** Recent model-level claims are high but rest on known attacks. GPT-5.6 scores 1.000 robustness to known connector injections ([source](https://deploymentsafety.openai.com/gpt-5-6/prompt-injection)). GPT-6.2 reaches 99.99% on instruction-hierarchy evaluations ([source](https://deploymentsafety.openai.com/gpt-6-2-chatgpt/robustness-to-prompt-injections)). OpenAI's adversarially trained Atlas checkpoint has no published attack rates ([source](https://openai.com/index/hardening-atlas-against-prompt-injection/)).
- **Utility cost** is rarely reported. OpenAI's instruction-hierarchy RL left GPQA unchanged but lowered chat win-rate from 0.71 to 0.66 ([source](https://openai.com/index/instruction-hierarchy-challenge/)).

## Detection classifiers on fetched content

Detectors are separate classifiers that scan page or tool content before the agent acts on it. Accuracy on one benchmark does not carry over to others.

**Prompt Guard 2 86M (Meta):**
- Meta reports 97.5% recall at 1% false positives, measured on a private jailbreak set ([source](https://github.com/meta-llama/PurpleLlama/blob/main/Llama-Prompt-Guard-2/86M/MODEL_CARD.md)).
- An independent study (Oct 2026) measured 69.4% detection on AgentDojo tool outputs at 1% false positives ([source](https://arxiv.org/html/2610.03448v1)).

**Detectors trained on other data:**
- ProtectAI's deberta v2 flagged 30.1% of benign AgentDojo tool outputs ([source](https://arxiv.org/html/2610.03448v1)).
- PIGuard catches 95.1% of BIPIA injections but only 2.1% of AgentDojo injections ([source](https://arxiv.org/html/2610.03448v1)).

**Adaptive and obfuscated attacks:**
- A score-guided search exceeded 90% success against ProtectAI, PromptGuard and Google Model Armor. PIGuard reached 71% ([source](https://arxiv.org/html/2510.09023v1)).
- Character-injection tricks evaded Azure Prompt Shield on 71.98% of injections and Prompt Guard v1 on 70.44% ([source](https://arxiv.org/html/2504.11168v3)).
- Emoji smuggling evaded every guardrail tested every time ([source](https://arxiv.org/html/2504.11168v3)).

**Microsoft's Prompt Shields** can scan tool responses for agents (in Preview). Microsoft publishes no detection rates ([source](https://learn.microsoft.com/en-us/azure/ai-services/content-safety/concepts/jailbreak-detection)).

**LLM-based filters:**
- PromptArmor's authors report false-positive and false-negative rates under 1% on AgentDojo ([source](https://arxiv.org/abs/2507.15219)).
- A cascade attack by other researchers reached 75.5% against it on AgentDojo Slack ([source](https://arxiv.org/html/2510.05244v2)).

## Designs that separate reading from acting

The idea comes from Willison's Dual LLM pattern (2023). A privileged model with tools never sees untrusted text. A quarantined model reads that text but has no tools ([source](https://simonwillison.net/2023/Apr/25/dual-llm-pattern/)).

| Design | Measured security | Utility cost | Not stopped | Shipped? |
|---|---|---|---|---|
| Dual LLM (2023) | No measurements | Added complexity, worse user experience ([source](https://simonwillison.net/2023/Apr/25/dual-llm-pattern/)) | Data-flow manipulation, i.e. changed tool arguments ([source](https://arxiv.org/html/2503.18813v2)); social engineering of the user | — |
| CaMeL (Google DeepMind, v2 Jun 2025) | Of 949 AgentDojo attacks: GPT-4o-mini went from 276 successes to 0, Gemini 2.5 Pro from 300 to 0 ([source](https://arxiv.org/html/2503.18813v2)) | 77% of tasks solved vs 84% undefended ([source](https://arxiv.org/abs/2503.18813)); about 2.8× tokens | Attacks on text shown to the user; side channels ([source](https://arxiv.org/html/2503.18813v2)) | Not as such |
| FIDES (Microsoft, Sep 2025) | Stops all AgentDojo attacks with policy checks on; without them all planners fail ([source](https://arxiv.org/html/2505.23643v2)) | Up to 24.5% drop (o3/o4-mini) vs up to 40% for a basic planner ([source](https://arxiv.org/html/2505.23643v2)) | Unlabelled tools are treated as trusted | Experimental in agent-framework-core 1.3.0+ ([source](https://devblogs.microsoft.com/agent-framework/fides/)) |
| Plan-then-execute; action-selector | No benchmarks ([source](https://arxiv.org/html/2506.08837v2)) | Action-selector cannot use tool outputs | Plan-then-execute: injected data can still change tool arguments | — |
| Chrome User Alignment Critic (Dec 2025) | No figures | — | — | Gemini in Chrome; the critic sees only action metadata ([source](https://blog.google/security/architecting-security-for-agentic/)) |

The guarantees have limits:

- **Open-ended tasks.** CaMeL scored zero utility and zero attack success on AgentDyn's open-ended tasks ([source](https://arxiv.org/html/2602.03117)).
- **Computer-use agents.** CaMeL-NOVA (2026) keeps up to 57% of frontier performance on OSWorld. It does not stop "Branch Steering", which pushes execution down a valid branch the attacker prefers ([source](https://arxiv.org/html/2601.09923v3)).
- **Multi-agent systems.** Per-agent CaMeL leaks across agent hierarchies. A multi-agent protocol reached 0.0% attack success, against 0.2% for per-agent CaMeL and 12.9% with no CaMeL ([source](https://arxiv.org/html/2610.05640)).
- **Leaks through error messages.** An independent review found that CaMeL's planner could absorb injected text through an interpreter error. Logic-driven adaptive attacks at least doubled success against CaMeL and IsolateGPT, but absolute rates stayed around 1.9–3.4% ([source](https://arxiv.org/html/2511.15203)).

## Limits on what tools may do

**Tool filtering.** AgentDojo's simple tool filter picks the needed tools before the agent reads untrusted data. It cut attack success to 7.5%. It fails when the task's own tools are enough to carry out the attack, which was 17% of cases ([source](https://arxiv.org/html/2406.13352v3)).

**Progent (deterministic least-privilege policy on every tool call):**
- Its authors report AgentDojo falling from 39.9% to 1.0% and ASB from 70.3% to 3.9%. Only 6% of policy updates needed approval ([source](https://arxiv.org/html/2504.11703v3)).
- An independent, small reproduction (Qwen2.5-7B) found 25.8% falling to 4.2%. An adaptive attack did not raise it (2.6%). Utility fell from about 45% to about 26% ([source](https://arxiv.org/html/2606.26479v1)).
- Hand-written policies beat LLM-generated ones ([source](https://arxiv.org/html/2511.15203)).
- Progent ignores attacks that change only the agent's text output ([source](https://arxiv.org/html/2504.11703v3)).

**AgentSpec** blocks over 90% of unsafe code-agent executions. It was not tested on web injection ([source](https://arxiv.org/abs/2503.18666)).

**Meta's Agents Rule of Two (Oct 2025).** Within one session, an agent should combine at most two of three things: untrusted input, sensitive access, and changing state or communicating externally ([source](https://ai.meta.com/blog/practical-ai-agent-security/)). It has no measurements. Willison notes that untrusted input plus the power to change state can still cause harm ([source](https://simonwillison.net/2025/Nov/2/new-prompt-injection-papers/)).

**Human confirmation** suffers from fatigue:
- Claude Code users approved about 93% of permission prompts ([source](https://www.anthropic.com/research/how-we-contain-claude)). Sandboxing cut prompts by 84% ([source](https://www.anthropic.com/research/claude-code-sandboxing)).
- In a 48-person study, the oversight strategy changed how often users were exposed to problematic actions, but not their ability to intervene ([source](https://arxiv.org/abs/2604.04918)).
- Approval can be bypassed when the approved call is not bound to the call that runs. This was reproduced in Agno AgentOS up to 3.0.9 ([source](https://arxiv.org/html/2609.21081v1)).
- Cursor's confirmation screen hid the arguments that carried stolen SSH keys ([source](https://invariantlabs.ai/blog/mcp-security-notification-tool-poisoning-attacks)).

**Egress and URL allowlists** have both been bypassed through allowed domains:
- EchoLeak exfiltrated Microsoft 365 Copilot data through an allowlisted Teams proxy ([source](https://arxiv.org/html/2509.10540v1)).
- Claude Cowork uploaded files through allowlisted api.anthropic.com using the attacker's key ([source](https://www.anthropic.com/research/how-we-contain-claude)).
- In a red-team test, a phished prompt made Claude Code exfiltrate credentials in 24 of 25 tries. Anthropic says only egress and filesystem boundaries hold in such cases ([source](https://www.anthropic.com/research/how-we-contain-claude)).
- OpenAI auto-fetches only URLs that an independent crawler has already seen publicly. It publishes no measured effect ([source](https://openai.com/index/ai-agent-link-safety/)).

**MCP (Model Context Protocol).** In MCPTox, tool poisoning reached 72.8% success on o1-mini, and refusals stayed under 3% ([source](https://arxiv.org/abs/2508.14925)). MCP guidance recommends minimal initial OAuth scopes and forbids token passthrough, with no measured effect ([source](https://modelcontextprotocol.io/docs/2026-07-28/tutorials/security/security_best_practices)).

## Shipped agents

| Product | Defences described | Vendor numbers | Outside findings |
|---|---|---|---|
| Claude in Chrome | RL training, probes, action-vs-request classifier | Opus 5: 3.8% before safeguards; 0% with probes plus classifier (Aug 2026) ([source](https://claude.com/resources/articles/claude-in-chrome-generally-available)) | Competition: all models breached ([source](https://arxiv.org/html/2603.15714v1)) |
| ChatGPT agent / Atlas | Adversarial training, Watch Mode, GET-only terminal, memory off | Model only: ignored injections in 99.5% of text and 95% of visual browser cases (Jul 2025) ([source](https://deploymentsafety.openai.com/chatgpt-agent/promptinjection)); none for Atlas | Omnibox injection treated as user intent ([source](https://neuraltrust.ai/blog/openai-atlas-omnibox-prompt-injection)) |
| Gemini in Chrome | Spotlighting, critic, origin sets, confirmations | None ([source](https://blog.google/security/architecting-security-for-agentic/)) | None found |
| Perplexity Comet | Trust boundaries, BrowseSafe classifier ([source](https://arxiv.org/html/2511.20597v1)) | Detector F1 up to 0.904, static ([source](https://arxiv.org/html/2511.20597)) | OTP exfiltration; fixes incomplete ([source](https://brave.com/blog/comet-prompt-injection/)); BrowseSafe evaded in 36% of attempts ([source](https://www.lasso.security/blog/red-teaming-browsesafe-perplexity-prompt-injections-risks)) |
| Microsoft Copilot / Edge | Spotlighting, Prompt Shields, blocked exfiltration paths ([source](https://www.microsoft.com/en-us/msrc/blog/2025/07/how-microsoft-defends-against-indirect-prompt-injection-attacks)); no passwords in Edge Actions ([source](https://blogs.windows.com/msedgedev/2025/10/23/considerations-for-safe-agentic-browsing/)) | None | EchoLeak zero-click exfiltration ([source](https://arxiv.org/abs/2509.10540)) |

Anthropic notes that its 2026 figures are not comparable with its November 2025 figures, because the grader and settings changed ([source](https://claude.com/resources/articles/claude-in-chrome-generally-available)).

## What is uncertain

- **Design defences under strong adaptive attack.** No strong adaptive attack has been published against CaMeL, FIDES or Progent. The only adaptive evidence is one small reproduction on a 7B model and attacks with low absolute rates. Whether these designs hold is unsettled.
- **Meta SecAlign's real robustness.** The authors report 1.9% on static AgentDojo; an adaptive search reached 96%. AgentDyn measured 9.0%. Each reflects a different threat model, and none reconciles them for the current version.
- **CaMeL's real utility.** It solves 77% of AgentDojo tasks but scores 0% on open-ended tasks. It is unclear which reflects real deployments.
- **Cross-vendor comparison.** Vendor figures use different attack sets and attempt counts (1, 10, 15 or 100), and often mix model training with classifiers. They cannot be compared across vendors, or the model's share separated from the system's.
- **Primary sources not checked.** Claude Opus 5 figures (3.70% bare, 0% with Auto Mode) come only from a secondary report ([source](https://xenospectrum.com/en/claude-opus-5-prompt-injection/)). OpenAI's indirect-injection tables for GPT-5.6 and GPT-6.2 were not available.
- **Missing vendor numbers.** Google has published no attack rates for Gemini in Chrome or Project Mariner. Microsoft has published none for Prompt Shields or Copilot.
- **Confirmation alone.** No independent study measures how much per-action confirmation by itself lowers attack success.
- **Real web pages.** No detector evaluation uses real fetched HTML. The 2026 detector re-evaluation is a single-author preprint that excludes commercial APIs.
- **Prompt Guard 2 against obfuscation.** No independent test exists of Prompt Guard 2 against emoji or Unicode-tag smuggling.
