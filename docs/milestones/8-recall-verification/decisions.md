# Decisions of milestone 8

The agent that built the first experiment made these on 2026-12-23. The owner had left the choices below the plan to it. The pass marks are not among them: the owner set them on the same day, as they were proposed.

- **The task is a bid desk on public tender notices,** and not the CVE task of `verification-methods.md`. The CVE files in the history of this repo hold no CVSS vector, so code cannot know an answer without a download. The four answers of a bid desk also mean something, so the model has habits that a rule can go against.
- **A correction gives the right answer and at most one fact of the notice,** and never the rule. In the policy test the reason stated the rule, so the lessons only had to copy it.
- **Each way learns from reviews of its own answers.** The corrections that the lessons run into hold only what the lessons still get wrong, and would starve the simple ways.
- **The simple ways have no size limit.** The roadmap asks for the same total cost. One distiller run costs as much as several hundred answers, so at that cost the simple ways can keep every review. The report prints what each way cost.
- **The programs run the code of the distiller themselves,** and start no `loom` run. 28,600 runs of `loom` one after the other would take more than a day. Their requests are compared with those of a real `loom` run instead.
- **A scored run is refused until the marks say who set them and when.** From its start it keeps a copy, and no later run takes other marks.
