# AI coding tools and the code review bottleneck: what the evidence shows

## Summary

Yes. AI tools raise code output faster than review capacity grows. The strongest numbers come from vendor telemetry. In Faros data, review time rose 91% in 2025 and PRs merged with no review rose 76% by late 2026. In LinearB data, AI-generated PRs wait more than 5x longer for a first reviewer. The independent studies agree on direction. A difference-in-differences study of Cursor adoption found that speed gains faded within two months, while static-analysis warnings (+30%) and code complexity (+41%) stayed high. A randomized trial found experienced developers were 19% slower with AI. Not every result shows quality falling: one controlled experiment found no damage to maintainability. Three review practices have measured backing: small batches, real review coverage by expert reviewers, and AI review bots. The bots shorten review cycles, but no study yet shows they reduce defects.

## Does output outrun review? Vendor telemetry

The companies that sell engineering analytics or review tools have the largest datasets. They all find the same pattern: more code, bigger PRs, and review as the place where work piles up.

- **Faros AI, 2025.** The dataset covered 10,000+ developers on 1,255 teams. High-adoption periods showed 21% more tasks and 98% more merged PRs. Review time rose 91%, PR size rose 154%, and bugs per developer rose 9% ([Faros](https://www.faros.ai/blog/ai-productivity-paradox-report-2025)). Organization-level delivery metrics stayed flat.
- **Faros AI, 2026 ("Acceleration Whiplash").** The dataset covered 22,000 developers on 4,000+ teams, comparing each organization's lowest- and highest-adoption periods. Median review time rose 441.5% and incidents per PR rose 242.7%. PRs merged with no review rose 31.3% ([Faros PDF](https://pages.faros.ai/hubfs/AI_Engineering_Report_2026_The_Acceleration_Whiplash_Faros.pdf)). That 31.3% is a relative increase, not a share of all PRs. By September 2026 the unreviewed-merge figure had reached +76.3% and time in QA was up 300.6%. Incidents per PR had eased to +14.5%, but monthly incidents were up 125.4% ([Faros](https://www.faros.ai/blog/ai-speed-trap-takeaways)).
- **LinearB, 2026.** The benchmark covered 8.1M PRs from 4,800 teams. 32.7% of AI-generated PRs merged within 30 days, against about 84% of manual PRs. AI PRs waited over 16 hours for a first reviewer, against about 200 minutes for manual ones. AI-assisted PRs were about 2.5x larger. Once review started, AI PRs took less time (194 vs. 252 minutes), and LinearB reads that as shallower scanning ([LinearB](https://linearb.io/blog/8-million-prs-engineering-productivity)).
- **Uplevel, 2024.** About 800 developers were compared before and after getting Copilot access. PR cycle time and throughput did not change, and the bug rate rose 41% ([CIO](https://cio.com/article/3540579/devs-gaining-little-if-anything-from-ai-coding-assistants.html)). Critics note the study measured access, not actual use ([DEV](https://dev.to/jasonstcyr/does-github-copilot-actually-raise-bugs-in-code-by-41-1n4f)).

These are observational comparisons by companies whose products are aimed at the problem they describe. Faros itself says the longer review times are partly explained by larger diffs ([Faros](https://www.faros.ai/blog/ai-productivity-paradox-report-2025)).

## Does quality fall? Vendor reports on the code itself

| Source (vendor) | Data | Headline finding | Direction |
|---|---|---|---|
| [GitHub RCT, 2024](https://github.blog/news-insights/research/does-github-copilot-improve-code-quality-heres-what-the-data-says/) | 202 developers, one web-server task | Copilot users 56% more likely to pass all 10 unit tests; 13.6% more lines before readability errors | Quality up |
| [CodeRabbit, Dec 2025](https://www.coderabbit.ai/blog/state-of-ai-vs-human-code-generation-report) | 470 open-source PRs | AI PRs averaged 10.83 issues vs. 6.45 for human PRs (1.7x); 1.4x more critical issues | Quality down |
| [Veracode, 2025](https://www.veracode.com/press-release/ai-generated-code-poses-major-security-risks-in-nearly-half-of-all-development-tasks-veracode-research-reveals/) | 80 tasks, 100+ LLMs | 45% of samples introduced OWASP Top 10 flaws; Java above 70% | Security weak |
| [GitClear, 2025](https://www.devclass.com/ai-ml/2025/02/20/ai-is-eroding-code-quality-states-new-in-depth-report/1626250) | 211M changed lines | In 2024, copy-pasted lines outnumbered moved (refactored) lines for the first time; duplicated 5+ line blocks rose 8x | Maintainability down |
| [GitClear, 2026](https://leaddev.com/ai/code-maintainability-plummets-in-the-ai-coding-era) | 623M changes | Moved code fell from 21% of changes (2022) to 3.8% (2026) | Maintainability down |

Mixed vendor and industry-survey evidence:

- **DORA 2024** (Google-run survey, ~39,000 respondents). Each 25% rise in AI adoption was associated with an estimated 1.5% drop in delivery throughput and a 7.2% drop in delivery stability ([Google Cloud](https://cloud.google.com/blog/products/devops-sre/announcing-the-2024-dora-report); [RedMonk](https://redmonk.com/rstephens/2024/11/26/dora2024/)). The same report found a 3.4% gain in self-reported code quality ([The New Stack](https://thenewstack.io/ai-coding-duplication-rose/)).
- **DORA 2025** (~5,000 respondents). The link between AI and throughput turned positive, but instability kept rising ([InfoQ](https://www.infoq.com/news/2025/09/dora-state-of-ai-in-dev-2025)). DORA's conclusion is that AI "amplifies" an organization's existing strengths and weaknesses ([Google Cloud](https://cloud.google.com/blog/products/ai-machine-learning/announcing-the-2025-dora-report)).

The only vendor study showing a clear quality gain, GitHub's, is also the narrowest: one greenfield task with unit tests that check function only. Studies of real repositories mostly point the other way.

## Independent studies

| Study | Design | Finding |
|---|---|---|
| [METR, Jul 2025](https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/) | RCT; 16 experienced developers, 246 tasks in their own mature repos | 19% slower with AI. Developers expected a 24% speed-up and still believed afterwards they had been 20% faster |
| [He et al., MSR 2026](https://arxiv.org/abs/2511.04427) | Difference-in-differences; 806 repos that adopted Cursor | Lines added rose 3–5x in month one, and the gain faded after two months. Static-analysis warnings +30%, code complexity +41%, both persistent and linked to the later slowdown |
| [Agents vs. AI IDEs, 2026](https://arxiv.org/html/2601.13597v2) | Same approach, applied to coding-agent adoption | Large speed gains only where an agent was the first AI tool used. Warnings up ~18%, cognitive complexity up ~39% |
| [Borg et al., EMSE 2026](https://arxiv.org/abs/2507.00788v3) | Two-phase controlled experiment; 151 participants, 95% professionals | No consistent sign that maintainability declined when others later evolved AI-assisted code |
| [AIDev agentic PR study, 2026](https://arxiv.org/html/2601.18749v1) | Agent-authored PRs on GitHub | Agentic PRs merge at a significantly lower rate than human PRs |
| [Failed agentic PRs, 2026](https://arxiv.org/html/2601.15195) | 33k agent PRs | Docs, CI and build tasks merge most often; bug fixes and performance work merge least |

Caveats: Borg is employed by CodeScene, whose CodeHealth metric the experiment used ([Springer](https://link.springer.com/article/10.1007/s10664-026-10889-1)). The two difference-in-differences papers study open-source projects only. METR warns against generalizing from its sample ([METR](https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/)).

Taken together, the independent work supports two claims. Throughput gains are smaller and shorter-lived than developers believe, and static-analysis signals of quality get worse. On the question of whether AI code is harder for humans to maintain later, the one controlled experiment found no measurable harm.

## Which review practices have measured evidence

| Practice | Evidence | Who measured it | What was measured | Strength |
|---|---|---|---|---|
| Small batches / small PRs | DORA 2025 found working in small batches amplifies AI's positive effect on product performance and reduces friction ([Google Cloud](https://cloud.google.com/blog/products/ai-machine-learning/introducing-doras-inaugural-ai-capabilities-model)). The Cisco study of 2,500 reviews found defect detection falls above ~200–400 LOC per review ([AgileConnection](https://agileconnection.com/article/largest-case-study-code-reviews-ever)) | Google survey; SmartBear (vendor), 2006 | Survey correlation; defect detection rate | Moderate |
| Slow inspection rate | Cisco data: best detection under ~300–500 LOC/hour, and above 1,000 LOC/hour reviewers are "not actually looking" ([SmartBear](https://smartbear.com/resources/white-papers/11-best-practices-for-peer-code-review/)) | Vendor, pre-AI | Defects found | Moderate, dated |
| Review coverage, participation and reviewer expertise | Low coverage and low participation were linked to up to 2 and 5 extra post-release defects per component in Qt, VTK and ITK. Changes without a subject-matter expert were more defect-prone ([McIntosh et al.](https://rebels.cs.uwaterloo.ca/papers/msr2014_mcintosh.pdf); [EMSE extension](https://swag.uwaterloo.ca/publications/an-empirical-study-of-the-impact-of-modern-code-review-practices-on-software-quality.html)). Not replicated at Sony Mobile ([Shimagaki et al.](https://rebels.cs.uwaterloo.ca/papers/icse2016_shimagaki.pdf)) | Academic, pre-AI | Post-release defects | Moderate, context-dependent |
| LLM review bots | Atlassian RovoDev, across 1,900+ repos: median PR cycle time −30.8%, human comments −35.6%. 38.7% of bot comments led to code changes vs. 44.45% of human comments ([arXiv/ICSE 2026](https://arxiv.org/html/2601.01129v1)). At Beko, 73.8% of bot comments were resolved, but average PR closure time rose from 5h52m to 8h20m ([Cihan et al., ICSE-SEIP 2025](https://arxiv.org/abs/2412.18531)). Microsoft reports 10–20% faster median PR completion ([Microsoft](https://devblogs.microsoft.com/engineering-at-microsoft/enhancing-code-quality-at-scale-with-ai-powered-code-reviews/)). Faros links heavy agentic review to lower change-failure rates ([Faros](https://www.faros.ai/blog/ai-speed-trap-takeaways)) | Vendors, plus one industry/academic case | Cycle time, comment resolution; one correlational failure-rate link | Speed: moderate. Quality: weak |
| ML-assisted comment resolution | At Google, the assistant addressed about 7.5% of reviewer comments ([Google](https://research.google/pubs/resolving-code-review-comments-with-machine-learning/)). Meta ran randomized safety trials to confirm AI patches did not lengthen review ([Google blog citing Meta](https://research.google/blog/resolving-code-review-comments-with-ml/)) | Vendors | Adoption, review time | Weak for quality |

How to read this:

1. **Small batches** address the bottleneck directly. AI PRs are 2.5x larger ([LinearB](https://linearb.io/blog/8-million-prs-engineering-productivity)), and review effectiveness falls with size. It is also the only practice that DORA tied specifically to AI outcomes.
2. **Review coverage by people who know the code** has the best pre-AI evidence on post-release defects. Rising unreviewed merges ([Faros](https://www.faros.ai/blog/ai-speed-trap-takeaways)) erode exactly this protection.
3. **AI reviewers** reliably make review faster. But faster review is not the same as better quality, and the one industrial case outside a tool vendor (Beko) saw PRs close more slowly.
4. **Static analysis as a gate** has only indirect support. He et al. show that warnings and complexity are what drag down later velocity ([arXiv](https://arxiv.org/abs/2511.04427)), which justifies tracking them. No study measured the effect of blocking merges on them.

## What is uncertain

- **Cause and effect.** Almost all the large datasets (Faros, LinearB, Uplevel, DORA) are observational. AI adoption overlaps with team size, task mix and organizational change.
- **Defects in production.** Incident and bug figures come mostly from vendor telemetry, and they swing widely: Faros's incidents per PR went from +242.7% to +14.5% in two reports. No independent study has measured post-release defects from AI code at scale.
- **Vendor incentives.** Faros, LinearB, GitClear, CodeRabbit, Uplevel and Veracode all sell tools that address the problem they report. Full methods are often behind a sign-up wall, as with the 2025 Faros report, or are not published at all.
- **Maintainability.** Static metrics get worse ([He et al.](https://arxiv.org/abs/2511.04427)), but the controlled experiment found no maintainability harm ([Borg et al.](https://arxiv.org/abs/2507.00788v3)). It is unclear whether this gap reflects the metrics used, task size or the length of follow-up.
- **Whether AI review improves quality.** Studies measure cycle time and comment resolution, not escaped defects. The Faros link to lower change-failure rates is correlational.
- **Whether pre-AI review evidence still applies.** The Cisco and McIntosh findings predate AI-generated code. Sony Mobile did not replicate McIntosh, and none of these studies has been repeated on AI-heavy codebases.
- **Speed of change.** METR tested early-2025 tools, and the agents paper shows effects depend on which tool came first. Results may not hold for newer models or workflows.
- **Exact definitions.** "PRs merged without review," "acceptance rate" and "AI-generated PR" are defined differently from vendor to vendor. That makes cross-report comparisons unreliable.
