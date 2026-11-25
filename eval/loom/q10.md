# AI coding tools are outrunning code review; the quality cost is real but unevenly measured

## Summary

Yes. On balance, AI coding tools raise code volume faster than teams can review it. Vendor telemetry and independent studies agree on the pattern. Pull requests (PRs) get larger, wait longer for a reviewer and more often merge unreviewed. The extra review load falls on senior engineers.

Whether quality falls is less settled. Faros reports more incidents and bugs, while Jellyfish reports no effect. Independent studies find more rework, more requested changes, more static-analysis warnings and many security weaknesses. But the strongest quality result does not hold across methods, and no independent study compares production incidents against a human baseline.

No review practice has controlled evidence that it protects quality on AI-written code. The best-supported controls are CI test gates, static analysis with fixes fed back, small batches, and human rather than AI-only review. All of this evidence is correlational or comes from before AI tools.

## Vendor reports: output, review and quality

Every source in this section sells AI coding, code review or developer-analytics products. Most use telemetry, meaning data logged automatically from developer tools. DORA uses surveys. Google, which publishes DORA, sells AI tools. GitHub and GitLab were research partners on the 2025 DORA report.

| Source (commercial interest) | Data | Output | Review | Quality |
|---|---|---|---|---|
| Faros AI, Jul 2025 (analytics) | Telemetry, 10,000+ devs, 1,255 teams | +21% tasks, +98% PRs merged ([Faros](https://www.faros.ai/blog/ai-software-engineering)) | Review time +91%; PR size +154% | Bugs per dev +9%; no company-level gain in quality KPIs ([Faros](https://www.faros.ai/blog/ai-software-engineering)) |
| Faros AI, Apr 2026 | Telemetry, 22,000 devs, 4,000+ teams; low vs high adoption periods | — | Median time in review +441.5%; unreviewed merges +31.3% ([Faros](https://www.faros.ai/blog/ai-acceleration-whiplash-takeaways)) | Incidents per PR +242.7%; bugs per dev +54%; churn +861% |
| Faros AI, Sep 2026 | Telemetry, latest 12 months | — | Unreviewed merges +76.3%; PR size +71.8%; QA time +300.6% ([Faros](https://www.faros.ai/blog/ai-speed-trap-takeaways)) | Incidents per PR +14.5%; total monthly incidents +125.4% |
| LinearB, Oct 2026 (productivity) | 8.1M PRs, ~4,800 teams | AI PRs 408 lines at P75 vs 157 unassisted ([LinearB](https://linearb.io/library/engineering-benchmarks-and-research)) | Pickup wait 4.6x longer (agentic 5.3x); active review 194 vs 252 min ([LinearB](https://linearb.io/library/engineering-benchmarks-and-research/ai-coding-adoption-statistics)) | 32.7% of AI PRs merge within 30 days vs 84.5% |
| Jellyfish, Dec 2025 (analytics) | ~20M PRs, ~1,000 companies | ~2x PR throughput; 24% shorter cycle time; 18% larger PRs | — | No significant link to bug tickets or reverts ([Jellyfish](https://jellyfish.co/blog/what-data-from-20-million-pull-requests-reveal-about-ai-transformation/)) |
| Jellyfish, Nov 2026 | 113M PRs, 1,300+ companies | Tokens per engineer up ~8x | Median company merges 0.7% of PRs with AI-only review | Bugs per 100 merged PRs fell from 16.6 to 14.1 ([Jellyfish](https://jellyfish.co/ai-engineering-trends/)) |
| GitClear, 2026 (code analytics) | 623M changes, 2023–2026 | Heavy users +25% vs their own past output ([GitClear](https://www.gitclear.com/the_ai_code_quality_maintainability_gap)) | — | Copy/paste +41%, duplicated blocks +81%, error-masking code +47%, two-week churn +15% |
| DORA 2024 (Google) | Survey | Throughput −1.5% | Review 3.1% faster per 25% more AI adoption | Stability −7.2% ([Google Cloud](https://cloud.google.com/blog/products/devops-sre/announcing-the-2024-dora-report)) |
| DORA 2025 (Google) | Survey, ~5,000 people | Throughput now positive | — | Stability still negative ([Google Cloud](https://cloud.google.com/blog/products/ai-machine-learning/announcing-the-2025-dora-report)) |
| GitHub, 2024 RCT (sells Copilot) | 202 experienced devs | 55% faster on one 2022 lab task | Reviewers 5% more likely to approve | 53.2% more likely to pass all unit tests ([GitHub](https://github.blog/news-insights/research/does-github-copilot-improve-code-quality-heres-what-the-data-says/)) |
| CodeRabbit, Dec 2025 (sells AI review) | 470 open-source PRs | — | — | 10.83 vs 6.45 issues per PR, about 1.7x ([CodeRabbit](https://www.coderabbit.ai/blog/state-of-ai-vs-human-code-generation-report)) |

Several points matter when reading the table:

- **Review capacity.** Vendor telemetry consistently shows a review bottleneck. Faros says the rise in unreviewed merges is not deliberate. It attributes the rise to reviewers being unable to keep up ([Faros](https://www.faros.ai/blog/ai-acceleration-whiplash-takeaways)).
- **Time in review.** Faros and LinearB disagree on this. Faros reports time in review up sharply. LinearB finds that AI PRs wait longer to be picked up, then get reviewed faster. LinearB's own reading is that "the largest changes receive the least review time" ([LinearB](https://linearb.io/library/engineering-benchmarks-and-research)).
- **Quality.** Results run in opposite directions. Faros's own numbers also moved a lot: incidents per PR were +242.7% in April 2026 and +14.5% in September 2026 ([Faros](https://www.faros.ai/blog/ai-speed-trap-takeaways)). Faros disputes DORA's survey-based claim that strong engineering foundations protect against AI's downsides. Faros says its high performers show the same decline ([Faros](https://www.faros.ai/blog/ai-acceleration-whiplash-takeaways)).
- **CodeRabbit's study.** CodeRabbit says it could not confirm which PRs were purely human-written.

## Independent studies: is review keeping up?

**Load shifts to senior reviewers.** Tilburg University researchers studied 2,755 repositories around the June 2021 Copilot preview, using a difference-in-differences design (comparing changes in a treated group against an untreated control group). The paper is a working paper from January 2026. After Copilot:

- core developers reviewed 6.5% more code and their own output fell 19% ([Xu et al.](https://arxiv.org/html/2510.10165v3));
- that equals about 10 more PRs reviewed per core contributor per year, at a cost of 164 commits and 9 PRs of their own work;
- peripheral contributors' commits rose 43.5%;
- PR rework rose 2.4%.

**Review becomes the bottleneck in companies.** A Harvard paper by Chen and Stratton (November 2026, not peer-reviewed) used data on 720,542 workers at 655 firms. The data came from Jellyfish, which partnered on the paper. The authors find that "code review becomes the bottleneck": code waits longer, spends longer in review and gets more requested changes ([Chen & Stratton](https://fion.ac/)). A secondary report on the August 2026 version gives the numbers ([ComplexDiscovery](https://complexdiscovery.com/harvard-researchers-find-ai-coding-agents-shifted-the-bottleneck-to-code-review/)):

- time from PR submission to merge rose 49% (3.45 days on a 7.03-day baseline);
- the share of PRs with formal change requests nearly doubled from 13%.

Jellyfish's own posts on an earlier version said quality did not seem to suffer.

**Output does not turn into releases.** An NBER paper (Demirer, Musolff, Yang, 2026) studied more than 500,000 GitHub developers. Autonomous agents raised commits 240% but releases only 30%, which the authors attribute to human bottlenecks ([NBER](https://www.nber.org/papers/w35275)). Two authors are paid Microsoft consultants. Song et al. used GitHub's own Copilot data. They found contributions +5.9% but coordination time +8% ([Song et al.](https://arxiv.org/abs/2410.02091)).

**Open-source maintainers carry the burden.** In 294 popular repositories, 2025 PR volume ran 6.8% above the expected trend, while merge rates for one-time contributors fell 18.18% ([Afroz et al.](https://arxiv.org/html/2607.04003v1)). That study has no control group. The same paper notes that cURL ended its bug bounty in January 2026 after AI-generated reports cut valid submissions to about 5%. PRs flagged as "AI slop" peaked in May 2026 and are usually closed within three days ([Raskin et al.](https://arxiv.org/abs/2611.15159)).

**Much agent code goes unreviewed.** In popular repositories, 61.38% of 33,596 agent PRs got no review. Agent PRs got human-only review far less often than human PRs ([Duma et al.](https://arxiv.org/html/2605.02273v1)). But most human PRs there also go unreviewed: 75.3% of human PRs against 58.2% of agentic PRs ([Li et al.](https://arxiv.org/html/2507.15003)). So skipped review in open source is not specific to AI.

**Counter-evidence.** Polytechnique Montréal studied 220,612 PRs in Python repositories. Agentic PRs got slightly more comments and merged slightly faster, with negligible effect sizes. Their defect-proneness was comparable or lower ([Mazloomzadeh et al.](https://arxiv.org/html/2607.21832v1)).

**Speed itself is in doubt.** METR's 2025 randomized trial with 16 experienced open-source developers found tasks took 19% longer with AI ([METR](https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/)). METR calls its 2026 follow-up data unreliable because of selection effects ([METR](https://metr.org/blog/2026-02-24-uplift-update/)).

## Independent studies: does quality fall?

**Maintainability.** Carnegie Mellon studied 806 repositories that adopted Cursor against 1,380 matched controls. Lines added rose 3–5x in the first month, but the gain was gone after two months. Static-analysis warnings rose 30.3% and code complexity 41.6% ([He et al.](https://arxiv.org/html/2511.04427v3)). Doubling complexity cut later velocity by 64.5%. But a third estimator found no significant rise in warnings or complexity, and the authors urge caution. Agent PRs show more redundant code, yet reviewers react more positively to them than to human PRs ([Huang et al.](https://arxiv.org/abs/2601.21276)).

**Security.** The studies disagree:

- At Stanford, 47 participants with an assistant wrote insecure code more often on four of five tasks ([Perry et al.](https://arxiv.org/html/2211.03622v3)).
- At NYU, 58 students produced critical bugs at no more than 10% above controls ([Sandoval et al.](https://arxiv.org/abs/2208.09727)).
- Copilot reproduced human-introduced vulnerabilities 33% of the time and the fixed code 25% of the time ([Asare et al.](https://arxiv.org/abs/2204.04741)).
- In real projects, 29.5% of Python and 24.2% of JavaScript AI snippets had weaknesses ([Fu et al.](https://arxiv.org/abs/2310.02059)).
- Across 302.6k AI-authored commits, 7.5% (Copilot) to 14.8% (Gemini) introduced at least one issue. The commits introduced about 1.5x as many security issues as they fixed ([Liu et al.](https://arxiv.org/html/2603.28592v3)). This study has no human baseline.

**Review missing problems.** Two studies tie quality problems directly to review:

- In 4,022 agent PRs, review missed 81.1% of genuinely leaked credentials ([Sakib et al.](https://arxiv.org/abs/2607.12428)).
- Maintainers reviewing blind would not merge about half of the AI patches that passed SWE-bench Verified tests. Their merge rates ran about 24 points below the automated grader ([METR](https://metr.org/notes/2026-03-10-many-swe-bench-passing-prs-would-not-be-merged-into-main/)).

**What does not show a decline.** METR's 2025 trial found PR quality similar with and without AI ([METR](https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/)). The Montréal study found no worse defect-proneness.

## Which review practices have measured evidence

| Practice | Measured evidence | Measured on AI code? | Strength |
|---|---|---|---|
| CI gates (automated checks that must pass) | Each failed CI check cuts merge odds of agent PRs by about 15% ([Ehsani et al.](https://arxiv.org/html/2601.15195v1)) | Yes | Correlational; shows CI filters code, not that it prevents shipped defects |
| Required tests | Agents change tests in only 49.6% of PRs; 64.8% of Python PRs have no changed line covered by any test ([Dipongkor et al.](https://arxiv.org/html/2607.18057)) | Yes | Shows "tests pass" alone is a weak gate |
| Static analysis fed back to AI | Fix rate for security issues rose from 19.3% to 55.5% ([Fu et al.](https://arxiv.org/html/2310.02059v3)) | Yes | Lab-style repair setting, not a field study |
| Small batches and PR size | DORA: small batches amplify AI's benefits ([Google Cloud](https://cloud.google.com/blog/products/ai-machine-learning/introducing-doras-inaugural-ai-capabilities-model)). Cisco 2006: defects found per line drop above ~200 lines; 400–500 lines per hour is the limit ([StickyMinds](https://www.stickyminds.com/article/largest-case-study-code-reviews-ever)) | DORA yes; Cisco no | DORA is a survey; Cisco was vendor-run and measures reading, not shipped bugs ([dev.to](https://dev.to/debtdraft/how-many-lines-should-a-pull-request-be-we-traced-the-400-line-rule-to-its-source-398c)) |
| Review coverage, participation, expertise | Linked to fewer post-release defects in Qt, VTK and ITK ([McIntosh et al.](https://kyushu-u.elsevierpure.com/en/publications/an-empirical-study-of-the-impact-of-modern-code-review-practices-/)) | No | Peer-reviewed, pre-AI |
| Human vs AI-only review | AI-only reviewed PRs merged at 45.20% vs 68.37% for human-only, and were abandoned more ([Chowdhury et al.](https://arxiv.org/html/2604.03196v1)). Faros links heavy agentic review to lower change failure rates ([Faros](https://www.faros.ai/blog/ai-speed-trap-takeaways)) | Yes | Both correlational; they point in different directions |
| Number of reviewers | Google's median change is 24 lines with 1 reviewer; earlier cross-company work cited "two reviewers" as optimal ([Sadowski et al.](https://www.readkong.com/page/modern-code-review-a-case-study-at-google-6882815)) | No | Context-dependent |
| Checklists | No strong link to review performance in an experiment with 70 developers ([Gonçalves et al.](https://link.springer.com/article/10.1007/s10664-022-10123-8)) | No | Weak |
| Disclosing AI use | No bias in ratings among 447 Microsoft engineers ([Butler et al.](https://arxiv.org/html/2611.18572)); 48.8% of open-source AI policies require disclosure ([Hora et al.](https://arxiv.org/html/2609.07542)) | Yes | No quality outcome measured |
| Limiting or banning AI use | Policies have been catalogued, but none has a measured quality effect | — | None |

Pair or mob programming has no measured evidence on AI-assisted teams. Older Microsoft work warns that reviews "often do not find functionality issues" and that reviewer skill matters ([Czerwonka & Greiler](https://www.microsoft.com/en-us/research/publication/code-reviews-do-not-find-bugs-how-the-current-code-review-best-practice-slows-us-down/)).

## Do AI code reviewers close the gap?

Not yet, on independent measures:

- **Recall.** On Martian's February 2026 benchmark, no tool found more than 63% of known issues. CodeRabbit had the highest online recall, at 0.54 ([Martian](https://withmartian.com/post/code-review-bench-v0)).
- **Benchmark accuracy.** On SWR-Bench, the best combination reached 19.38% F1, a combined score of precision and recall ([SWR-Bench](https://arxiv.org/html/2509.01494v2)).
- **Acceptance.** Independent studies find AI comments acted on less often than human ones. One found 19.2% for one action against 60.0% for humans ([Sun et al.](https://arxiv.org/html/2508.18771v2)). Another found 36.4% of CodeRabbit comments accepted and 56.3% rejected ([Lin et al.](https://arxiv.org/abs/2607.03316)).
- **Self-reports are more favourable.** Atlassian reports a 38.7% resolution rate against 44.45% for humans ([Atlassian](https://arxiv.org/html/2601.01129v2)). Uber reports 65% of comments addressed against 51% for human comments ([Uber](https://www.uber.com/us/en/blog/ureview/)).
- **Review time.** Results conflict:
  - PR closure time rose from 5h52m to 8h20m in an industrial study ([Cihan et al.](https://arxiv.org/abs/2412.18531)).
  - Google's A/B test found no significant change ([Google](https://arxiv.org/html/2405.13565v1)).
  - Atlassian reports a 31% faster median cycle time, from an observational comparison.
- **Maintainer burden.** GitHub's Copilot reviewer sped review of human PRs but added to total maintainer workload ([Xu et al.](https://arxiv.org/abs/2611.22793)).

No study measures an AI reviewer's effect on post-merge defects.

**What a team can do on this evidence:**

1. Keep human review on every AI-heavy PR. Treat AI review as a first pass, not as approval.
2. Cap PR size. About 200–400 lines per review is the best available reading-effectiveness evidence, even though it predates AI.
3. Gate merges on CI checks, test changes and coverage of the changed lines, not just on passing tests.
4. Run static analysis and feed its warnings back to the assistant.
5. Track three numbers: unreviewed merges, time a PR waits for pickup, and change requests.

Rising unreviewed merges or pickup waits are the early signal reported by Faros, LinearB and Harvard. Firm evidence that a size cap or an AI reviewer lowers production incidents would change these priorities.

## What is uncertain

- **Production incidents.** No independent study compares incident or change-failure rates for AI-assisted code against a human baseline. The incident figures come from Faros, and they fell from +242.7% to +14.5% between two editions six months apart, without a clear explanation.
- **Vendor disagreement.** Faros (more bugs and incidents) and Jellyfish (no effect, falling bug rate) both use telemetry and reach opposite results. Faros (longer time in review) and LinearB (shorter active review) also disagree. Definitions and comparison periods differ.
- **Fragile quality results.** The CMU warnings and complexity rise fails under one estimator. The Tilburg rework rise (2.4%) is small, from 2021–2022 data, and in a working paper. The Harvard change-request figures come from a secondary report.
- **Security.** User studies disagree and used 2021–2022 models. Large mining studies mostly lack a human baseline.
- **Skipped review.** Evidence on skipped or shallow review inside companies is vendor-only. Independent data come from open source, where most human PRs also go unreviewed.
- **Review practices.** No controlled trial shows that any review practice keeps quality up on AI-generated code. PR size limits, reviewer count and checklists rest on pre-AI or vendor evidence, and DORA's small-batch result is a survey correlation.
- **AI reviewers.** The effect of AI reviewers on shipped defects is unmeasured. Benchmark rankings are unstable: Martian says its offline and online results disagree.
- **DORA.** No 2026 edition of DORA's annual AI report was found. DORA's 2026 ROI figures, including a change failure rate rising from 5% to 6%, are illustrative assumptions, not measurements ([InfoQ](https://www.infoq.com/news/2026/05/dora-roi-ai-assisted-dev-report/)).
