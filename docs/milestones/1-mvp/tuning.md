# Tuning questions

Status: draft, 2026-11-22. MVP step 4 in `docs/mvp.md`. The owner fixes this list before the first tuning report is read.

The owner reads Loom's reports on these questions to improve the prompts and the search settings. None of them is one of the ten in `questions.md`, and none shares a topic with them, so a tuning report tells the owner nothing about the scored round's answers.

| # | Type | Question |
|---|---|---|
| T1 | Choose between options | gVisor, Firecracker microVMs, Kata Containers or plain rootless containers for running code that an LLM agent wrote: what does each isolate, what does it cost in startup time and memory, and what does it take to run on one Linux server? One person runs the server, and a job lasts minutes and needs network access to a package registry. Compare the options, then recommend one. |
| T2 | Test a claim | Do multi-agent LLM systems give better results than a single agent on the same model? Separate the reports of vendors and framework authors from independent studies, give the numbers and what the gain costs in tokens, and say for which kinds of task the published evidence shows a gain. |
| T3 | Rules and compliance | Under the EU AI Act, what must a company in the EU do when it builds an internal tool on a general-purpose AI model that it calls through a vendor's API, without training or selling a model? What do the regulation, the AI Office's guidelines and the Code of Practice say about who is a provider and who is a deployer, which obligations apply from which date, and what do Anthropic, OpenAI and Google pass on in their terms? |

The three types are the ones the scored set leans on: questions 1 to 6 compare and survey, and questions 7 to 10 weigh evidence and read rules. The owner knows the ground of T1 and T2 well enough to spot a wrong fact.

## Rules

- **The same prompt as a scored run.** The question, an empty line, then the text of `template.md`. `loom_arm.py --tuning T2` runs a tuning question through the kernel. `baseline.py --tuning T2` answers it with the first baseline, saved as `T2-baseline.md`, for comparing the two.
- **Run summaries are in `tuning/runs.md`.** Raw tuning reports were saved in `eval/tuning/` during milestone 1 and removed when `eval/` was cleared (they remain in git history). The plans and findings files of 2026-11-22 carried a digest of `modules/research` only; later digests covered every module.
- **A change is judged on all three questions.** A prompt that helps one question and harms another is not kept.
- **Search settings are tuned here too:** the Brave endpoint and the number of results (`docs/milestones/1-mvp/decisions.md`).
- **Nothing here is scored.** The list in `judging.md` of what makes a report better is the guide: no wrong fact that matters, every part of the question answered, claims traced to their sources, and a report the owner could act on.
