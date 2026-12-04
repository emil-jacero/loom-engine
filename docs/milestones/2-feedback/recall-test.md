# The recall test of milestone 2 runs on CVEs that the Red Hat security data judges

Status: decided by the owner, 2026-12-01, in the explore of `cve-recall-test`. Points 1 to 4 and 7, the cap in point 5 and the 500 test cases in point 6 are answers of the owner. The rest of points 5 and 6, and points 8 and 9, are choices of the agent in that explore, and the plan gate of `cve-recall-test` shows them. Milestone 2 in `docs/roadmap.md`. These rules replace the two earlier plans of the test, which are in `withdrawn-plans.md`: the choice test and the batch rules. Point 1 of the choice test stays: the test runs on a small workflow that code scores, and deep research has no part in it. Points 4, 7 and 9 of the batch rules stay. They are points 10, 11 and 12 here, in the words of the batch rules, so they speak of questions. Points 10 and 12 were choices of the agent in the explore of `recall-experiment`, and the plan gate of that change showed them. Point 11 is an answer of the owner, and its numbered looks were a choice of the agent. The change `cve-recall-test` built the test. This file was ADR 0017 until 2026-12-04. It is not an ADR, because the rules of a test are no architectural decision.

**Context.** Milestone 2 has to show that what people say about a result makes the next run better. The first plan put the test on the choice workflow: a run answers a design question with one letter, and code compares that letter with the letter of the owner. The second plan set its rules: the 42 lettered answers of the owner teach, and 100 drafted questions test. In the simulation of that plan, a recall that fixes half of the wrong answers met the pass mark in 44 of 100 cases, with the model right on 65 questions of 100. The test also costs the owner 100 drafted questions and a letter for each question where the passes differ. The owner asked for another test: a workflow that judges information, on cases that a public record has judged already.

Two public records were checked (`docs/research/recall-test-data/cve-triage-records.md`). The Debian security tracker failed: its minor mark mostly says that a CVE is new and not fixed yet. The Red Hat security data held. Red Hat rates each CVE as low, moderate, important or critical, neither the date nor the package decides the rating, and most records give a written reason, the statement. From July to October 2026 it rated about 14,000 CVEs of 1,711 components. The model of the role, `claude-sonnet-5-5`, was trained on data up to June 2026.

A pilot on 2026-12-01 asked that model for the severity of 150 CVEs of July to October, twice each, with no lessons. Outside the kernel it gave the Red Hat severity on 52 and 57 of 100 CVEs, and one fixed guess gives it on 49. In the kernel it gave it on 24 and 26 of 50, and one fixed guess gives it on 34. Two runs of one CVE differed on 8 of 100. No call was refused. The model rated lower than Red Hat on 37 to 40 of 100, and higher on 6 to 8.

## Decided

1. **The recall test of milestone 2 runs on a new workflow that rates one CVE.** The choice workflow and its pass script stay in the repo as they are, and no test uses them. The plan of the change `recall-experiment` is withdrawn.
2. **The Red Hat security data is the judge.** Code compares the severity of a run with the severity that Red Hat gave. No person judges a result, and the owner answers no test case.
3. **The role sees the id, the title and the text of the CVE.** The title names the component. The role never sees the score of Red Hat, the statement, the fix states or the mitigation.
4. **The workflow has one step, and a run is one model call.** The pass script puts the id, the title and the text into the question of the run. The step returns one of the four severities and a reason. A person corrects the severity.
5. **A component has at most two cases among the teaching cases, and at most two among the test cases.** The kernel is one component, and so is each browser. No component of a teaching case is among the test cases.
6. **Old CVEs teach, and CVEs that the model has not seen test.** 100 teaching cases became public from 2026-01-01 to 2026-06-30, and each has a statement. 500 test cases became public from 2026-07-01 to 2026-10-31. Code picks the cases in the order of the SHA-256 of the CVE id, and no person picks one. The repo holds the picked cases as frozen files, with the attribution that the licence of Red Hat asks for.
7. **Each test case runs once in each of the two test passes.** One pass has no recall. The other has the approved lessons, at one fixed revision. The pass mark is the one of point 10, counted over the cases where exactly one pass gives the Red Hat severity. Code computes the number of wins that is needed for any number of such cases.
8. **A script writes the feedback records of a teaching pass from the Red Hat record.** A match gives an accept. A miss gives a correction with the Red Hat severity as its value and the statement as its reason. The author kind of such a record is `person`. The script writes no record for a run on a test case.
9. **Points 11 and 12 hold for cases as they held for questions.** The same test cases are scored again after a change to recall, each scoring is a look with a number, and the owner calls for a new batch. The same pick gives a new batch. The first half of the done-when is counted on the teaching cases that got a correction.
10. **Code counts the pass mark over the questions where the two test passes differ.** A question differs when one pass gives the letter of the owner and the other does not. Recall wins it when the pass with recall is the one that matches. Recall meets the mark when it wins so many of the differing questions that two equal passes would reach that count at most 11 times in 1,024. That is the chance of the MVP's 9 wins of 10. It gives 7 of 7, 9 of 10, 12 of 14, 13 of 16, 16 of 20, 19 of 25 and 22 of 30. With fewer than 7 differing questions the mark is not met.
11. **The same batch is scored again after a change to recall, and the owner calls for a new batch.** Each scoring of a batch is a look with a number, and the record of a result names its look. The pass mark is the same for each look.
12. **The first half of the done-when is counted on the teaching questions.** After the lessons are approved, the teaching questions run twice more: with no recall, and with recall. For the questions that got a correction, code counts how many give the letter of the owner in each pass. The half holds when the pass with recall gives it on more of them. The two counts are also the reported number of how often a correction comes back.

## Considered

- **The choice experiment as a fallback, or both tests.** Rejected by the owner: a plan that waits goes stale, and the choice experiment costs 100 drafted questions and the letters of the owner.
- **No pilot before the plan.** Rejected by the owner: the room for a gain is the claim that the move rests on.
- **The Debian security tracker as the judge.** Rejected by the owner after the check: the record shows the process of the team, and not a judgement on the bug.
- **The owner as the judge, on a system that the owner knows.** Not taken for the first try. It stays the second option. It costs about 45 to 75 verdicts of the owner.
- **An older model in place of the split by date.** Not taken: a pass then shows that recall helps a model that Loom does not use.
- **The kernel left out by name, or in at its natural share of about 40 cases of 100.** Rejected by the owner: one rule for every component is simpler, and the ratings of the kernel move with the age of the CVE.
- **The text of the CVE only, or the text with the names of the Red Hat products.** Rejected by the owner: the id, the title and the text are what a person has when a CVE arrives, and the pilot measured that set.
- **300 test cases with one run each, or 100 with three runs each.** Rejected by the owner: in the simulation, lessons that fix 30% of the wrong answers meet the mark in 91 of 100 tries with 500 cases, in 68 with 300, and in 35 with 100 cases run three times.
- **A module with a second step that reads the record, or the choice workflow with the severities as its options.** Rejected by the owner: the first doubles the Dagger calls, and the second needs a change of the choice role anyway.

## Consequences

- The done-when of milestone 2 in `docs/roadmap.md` names the CVE test. The change edits it, with `README.md` and the note `docs/research/loom-v1/feedback-architecture.md`.
- The test shows whether recall learns how Red Hat rates a CVE. The reasons come from a public record. No person of the project gives feedback in the test, and no record is a reaction to a run.
- The misses of the pilot have one direction: the model rates lower than Red Hat. One lesson about that direction is able to win many cases. A pass then shows that a lesson carries to new cases, and not that recall learns many rules.
- The test says almost nothing about the kernel, where the room for a gain is largest.
- The 42 answers of the owner on design questions stay unused.
- The prompt of the pilot is the agent's. A better prompt of the role is able to close a part of the gap with no lessons. The first teaching pass gives the first rate through the role.
- Not every statement is a good reason. Of 45 sampled records, 38 hold a statement, six of those are a stock line, and two name another severity than the record.
- A record that the script writes is not told apart from one that a person typed. The choice test named the same limit (`withdrawn-plans.md`).
- The Red Hat data is under CC BY 4.0, with attribution to Red Hat and a link (https://access.redhat.com/security/data, read 2026-12-01). That page says nothing about text from another source, such as the description of a CVE.
- Red Hat changes a rating later. The frozen files hold the rating of the day of the download, and a second download gives other cases.
- The test is 1,000 runs, and the teaching passes are 300 more. How long one run through Loom takes is not measured. One call of the pilot cost about 0.44 cents at the list price.
- The owner approves the lessons at the review of a distiller run (ADR 0012). The owner does not know the severities of the test cases. From the second look on, the distiller is able to read the runs on the test cases, with the severity of the model and with no severity of Red Hat.
- The new module imports the shared package of the roles (ADR 0015). Its build starts after `add-recall` is merged. No kernel code changes.
- The files of the pilot move into the change folder as evidence.

## Review when

The first teaching pass gives fewer than about 30 corrections, or a model that is right so often that fewer than 7 differing test cases are likely. The mark is missed twice. The role moves to a model whose training covers the test cases. Red Hat changes the licence or the form of its data. The owner wants a person of the project as the judge. 1,000 runs take longer than is practical.
