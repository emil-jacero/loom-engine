# AI Coding Tools, Review Bottlenecks and Code Quality: What the Vendor and Independent Evidence Shows

Partly. Vendor data shows teams producing code faster than they review it. Faros AI links high AI adoption to 98% more merged pull requests and 91% longer PR review times, with no gains at company level. Independent trials find less of a speedup: METR measured a 19% slowdown in early 2025 and could not confirm a speedup in late 2025. On quality, an independent Carnegie Mellon study found that Cursor adoption sped up work for about two months, while extra static-analysis warnings (+30%) and code complexity (+42%) stayed. A preregistered experiment found no measurable harm to maintainability. None of the studies here link slower review to defects. Evidence on review practices is thin. AI code reviewers cut PR cycle time by 31% at Atlassian, but no study shows they reduce defects. The practice with the best measurement is giving the AI its static-analysis warnings, which raised the share of security weaknesses it fixed from 31.8% to 55.5%.

## How the evidence splits

Most of the large numbers come from companies that sell analytics, security scanning or AI tools, and nearly all of them are correlations. The independent work is smaller but more often controlled.

| Source | Vendor or independent | Design | Key numbers |
|---|---|---|---|
| [Faros AI, 2025](https://www.faros.ai/blog/ai-productivity-paradox-report-2025) | Vendor (analytics) | Telemetry, 10,000+ devs, 1,255 teams | +21% tasks, +98% PRs merged, +91% review time; no company-level gain |
| [Jellyfish with OpenAI, 2025](https://jellyfish.co/?p=31055) | Vendor (analytics) | Cross-company correlation, no sample size given | PRs/engineer 1.36 → 2.9 (+113%); bug-fix PR share 7.5% → 9.5% |
| [Atlassian survey, 2025](https://www.atlassian.com/teams/software-development/state-of-developer-experience-2025) | Vendor | 3,500 respondents, self-report | 68% save 10+ h/week; 50% lose 10+ h/week to friction |
| [DORA 2024](https://cloud.google.com/blog/products/devops-sre/announcing-the-2024-dora-report) | Vendor-run (Google) | Survey associations per 25% rise in AI adoption | Stability −7.2%, throughput −1.5%, review speed +3.1% |
| [Google RCT](https://arxiv.org/html/2410.12944v2) | Vendor-affiliated | 96 engineers, one task | ~21% faster, adjusted p = .086 |
| [Veracode, 2025](https://www.veracode.com/resources/2025-genai-code-security-report/) | Vendor (security) | Synthetic benchmark, 100+ LLMs | Flaws in 45% of tests |
| [RovoDev, Atlassian](https://arxiv.org/html/2601.01129v1) | Vendor-internal | 1-year deployment, ~86,000 PRs compared | Cycle time −31%; 38.7% of AI comments acted on |
| [METR, 2025](https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/) | Independent | RCT, 16 devs, 246 issues | 19% slower |
| [METR, 2026](https://metr.org/blog/2026-02-24-uplift-update/) | Independent | RCT, 57 devs, 800+ tasks | −18% / −4% time; both CIs include zero |
| [He et al., CMU](https://arxiv.org/abs/2511.04427) | Independent | Diff-in-diff, 806 vs 1,380 repos | Warnings +30.3%, complexity +41.6% |
| [Maintainability experiment](https://arxiv.org/html/2507.00788v3) | Independent | Preregistered, 151 participants | No significant maintainability effect |
| [Fu et al., TOSEM](https://arxiv.org/html/2310.02059v4) | Independent | 733 AI snippets on GitHub | 27.3% weak; fix rate up to 55.5% with warnings |
| [Zhong et al., 2026](https://arxiv.org/html/2603.15911v1) | Independent | 278,790 review threads, 300 projects | AI suggestions adopted 16.6% vs 56.5% human |

## Is output outrunning review?

The clearest sign of a review bottleneck comes from vendor telemetry. Faros AI covers more than 10,000 developers on 1,255 teams. Developers on high-adoption teams completed 21% more tasks and merged 98% more PRs, but PR review time rose 91%, and Faros names human review as the bottleneck ([Faros AI](https://www.faros.ai/blog/ai-productivity-paradox-report-2025)). Faros also "observed no significant correlation between AI adoption and improvements at the company level" in throughput, DORA metrics or quality KPIs ([Faros AI](https://www.faros.ai/blog/ai-productivity-paradox-report-2025)). That fits a bottleneck: teams produce more, but delivery does not speed up. The analysis is correlational, and Faros sells tools aimed at this problem.

Jellyfish, working with OpenAI, reports that PRs per engineer rose 113%, from 1.36 to 2.9, as companies went from 0% to 100% AI adoption ([Jellyfish](https://jellyfish.co/?p=31055)). The page gives no sample size or controls.

Google's DORA 2024 survey is mixed. A 25% rise in AI adoption was associated with 3.1% faster code review. It was also associated with 7.2% lower delivery stability and 1.5% lower delivery throughput ([DORA 2024](https://cloud.google.com/blog/products/devops-sre/announcing-the-2024-dora-report)). Faster review alongside less stable delivery could mean reviews are getting shallower, but the survey does not test that.

Self-reported savings are unreliable. In Atlassian's survey, 99% of respondents said AI saves them time and 68% said it saves more than 10 hours a week. Yet 50% also said they lose more than 10 hours a week to organizational friction ([Atlassian](https://www.atlassian.com/teams/software-development/state-of-developer-experience-2025)).

None of the independent studies here measured review queues or review time directly in AI-adopting teams. The bottleneck claim rests on vendor telemetry.

## Does the speed hold up under controlled conditions?

Independent randomized trials put the vendor throughput numbers in doubt. In METR's early-2025 trial, 16 experienced open-source developers worked on 246 real issues in their own repositories. With AI tools allowed (mainly Cursor Pro with Claude 3.5/3.7 Sonnet), they took 19% longer ([METR, 2025](https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/)). The confidence interval runs from +2% to +39% ([METR, 2026](https://metr.org/blog/2026-02-24-uplift-update/)). The developers had expected a 24% speedup, and afterward they still believed they had been 20% faster ([METR, 2025](https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/)). That gap between perception and measurement undercuts survey data such as Atlassian's.

METR's follow-up began in August 2025, with 57 developers, more than 800 tasks and 143 repositories. It estimated time savings of 18% for returning developers (CI −38% to +9%) and 4% for new recruits (CI −15% to +9%). Both intervals include zero, and METR notes selection bias: developers unwilling to work without AI declined to take part ([METR, 2026](https://metr.org/blog/2026-02-24-uplift-update/)).

Trials run by vendors are more positive but still not conclusive. In Google's trial with 96 engineers doing one C++ task, AI cut time by about 21%. The adjusted estimate was not significant (p = .086), and the study did not measure quality or review ([Google RCT](https://arxiv.org/html/2410.12944v2)). A Microsoft trial with a three-week diary study found that continued use raised how useful developers rated the tools, but did not change their trust in AI-generated code ([Microsoft Research](https://www.microsoft.com/en-us/research/?p=1168062)).

## Does quality fall?

The strongest independent signal comes from Carnegie Mellon. He, Miller, Agarwal, Kästner and Vasilescu compared 806 GitHub repositories that adopted Cursor with 1,380 matched repositories that did not, using data from January 2024 to August 2025. In the first month, lines added rose 281.3% and commits rose 55.4%, but the velocity gain was significant only in the first two months ([He et al.](https://arxiv.org/abs/2511.04427)). The quality costs lasted: static-analysis warnings rose 30.3% and code complexity rose 41.6% (the paper's Discussion gives 25.1%). In the authors' panel model, doubling complexity cuts later lines added by 64.5%, which links the accumulated problems to the slowdown ([He et al.](https://arxiv.org/abs/2511.04427)). It is a single preprint on observational data, and it measures velocity in lines added.

A preregistered experiment found no maintainability harm. In its randomized phase, developers who extended AI-assisted Java code without AI showed no significant difference in completion time or code quality from developers extending code written without AI. A Bayesian analysis found "no consistent warning signs of degraded code-level maintainability" ([maintainability experiment](https://arxiv.org/html/2507.00788v3)). The study missed its target sample, so it could only detect large effects, and it predates coding agents.

On security, Veracode's synthetic benchmark found risky flaws in 45% of tests across more than 100 LLMs ([Veracode](https://www.veracode.com/resources/2025-genai-code-security-report/)). An independent peer-reviewed study of 733 AI-generated snippets in public GitHub projects found weaknesses in 27.3% of them: 29.5% of Python and 24.2% of JavaScript snippets ([Fu et al.](https://arxiv.org/html/2310.02059v4)).

The vendor quality signals are ambiguous. Jellyfish found that bug-fix PRs made up 9.5% of PRs at high-adoption companies versus 7.5% at low-adoption ones. Jellyfish says this could mean more bugs or more fixing of old bugs ([Jellyfish](https://jellyfish.co/?p=31055)).

Taken together, the data shows a lasting rise in warnings and complexity in real projects, non-trivial security flaw rates, and small or undetectable maintainability effects in controlled tests. None of it shows quality falling *because* review fell behind.

## Which review practices have measured evidence?

| Practice | Evidence | Speed effect | Quality effect measured? |
|---|---|---|---|
| AI reviewer on every PR (Atlassian RovoDev) | Vendor-internal, observational | Median cycle time 20.73 h → 14.35 h | No defect or revert data |
| AI review bot (Beko, Qodo PR-Agent) | Academic and industry case study | Mean closure time 5 h 52 m → 8 h 20 m | Perceived only |
| AI review agents in open source | Independent, 300 projects | Not measured | Adopted suggestions raised complexity |
| Agent-involved review, 1.02M PRs | Independent preprint | Faster decisions | Review quality did not improve |
| Static-analysis warnings fed to AI fixer | Independent, peer-reviewed | Not measured | Fix rate 19.3% → 55.5% |

**AI code reviewers** have the most data, but it is mostly about speed. Atlassian's year-long internal deployment of RovoDev (Claude 3.5 Sonnet) covered roughly 86,000 PRs. PRs with AI comments had a median cycle time of 14.35 hours versus 20.73 hours without, and 35.6% fewer human comments. Of the AI comments, 38.7% led to code changes, compared with 44.45% of human comments ([RovoDev](https://arxiv.org/html/2601.01129v1)). The authors are Atlassian staff, the comparison is observational, and the paper reports no defect or revert rates.

At Beko, developers marked 73.8% of an AI bot's comments as resolved. Average PR closure time rose from 5 h 52 m to 8 h 20 m, and survey respondents worried that human reviewers were becoming less thorough ([Cihan et al.](https://arxiv.org/html/2412.18531v2)).

Independent work across open source is less encouraging. Queen's University researchers studied 278,790 inline review threads from 300 GitHub projects. Developers adopted 16.6% of AI review agents' suggestions versus 56.5% of human reviewers' suggestions. The most common reason for rejecting AI suggestions was incorrect code (28.7%), and adopted AI suggestions raised cyclomatic complexity more than human ones ([Zhong et al.](https://arxiv.org/html/2603.15911v1)). A companion study of 1.02 million PRs across 207 projects found that agent-involved reviews reached decisions faster, but "did not translate into better review quality" ([Zhong et al., 2026](https://arxiv.org/abs/2607.13196)).

**Feeding static-analysis warnings to the AI fixer** is the only practice with a controlled comparison. Copilot Chat fixed 19.3% of 295 detected weaknesses with `/fix`, 31.8% with a basic prompt, and 55.5% when the prompt included CodeQL, Bandit or ESLint warnings ([Fu et al.](https://arxiv.org/html/2310.02059v4)). The same tools judged whether the fixes worked, so the test is partly circular. There were no functional tests, and the tooling dates from 2023.

**Tracking warnings and complexity** is supported indirectly. In the Cursor study these metrics rose after adoption and predicted later slowdowns ([He et al.](https://arxiv.org/abs/2511.04427)). No intervention was tested.

**Measuring rather than surveying** is supported by METR's 39-point gap between perceived and measured speed ([METR, 2025](https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/)).

None of the sources here tested smaller PRs, review checklists, mandatory second reviewers or merge gates under heavy AI output.

## What is uncertain

- **Cause versus correlation.** The Faros, Jellyfish and Atlassian RovoDev results are observational. They cannot rule out that faster teams adopted AI first. Jellyfish publishes no sample size.
- **Whether review delay causes defects.** No study connects longer review queues or shallower reviews to production incidents.
- **Whether AI review improves quality.** The AI-reviewer studies measure cycle time and how often comments are acted on. None measures defects that escaped review. The one independent quality result found no improvement.
- **How current the findings are.** Most studies use tools from 2025 or earlier. METR calls its 2025 result out of date, and its 2026 follow-up cannot rule out zero effect. Reported DORA 2025 and Faros 2026 findings were not confirmed against primary sources.
- **Agentic tools.** No controlled quality study tested coding agents at scale.
- **Inconsistent numbers.** The Cursor paper gives two complexity figures (41.6% and 25.1%). The Beko paper's conclusion contradicts its own closure-time table. The maintainability experiment was underpowered.
- **What the quality proxies mean.** Static-analysis warnings and complexity scores are not confirmed defects or exploitable vulnerabilities.
- **Human review practices.** There is no measured evidence on which human practices keep quality up as AI output grows.
