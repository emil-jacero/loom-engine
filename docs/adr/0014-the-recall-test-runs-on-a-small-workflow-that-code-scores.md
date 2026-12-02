# The recall test of milestone 2 runs on a small workflow that code scores

Status: decided by the owner, 2026-11-29, in the explore of the choice workflow. Milestone 2 in `docs/roadmap.md`. The first change that builds on it is `add-choice-workflow`. The owner changed point 4 on 2026-11-29, in the explore of `recall-experiment` (ADR 0016), and the count of matches in the Context was corrected then. That change was planned, and its plan is withdrawn (ADR 0017). The owner moved the test to CVEs on 2026-12-01, in the explore of `cve-recall-test` (ADR 0017): point 1 stays, and points 2 to 5 no longer hold for the recall test.

**Context.** Milestone 2 has to show that what people say about a result makes the next run better. The roadmap planned a blind comparison of reports of the deep-research workflow, with recall and without it, on 5 to 10 questions. Three research runs in the default store each recorded 125,000 to 240,000 output tokens, and each read 5 to 12 million tokens from the cache, as a rough sum of their usage fields. Their reports are 3,400 to 6,200 words long, so one review takes long. Most feedback on a report fits that report only (ADR 0012). The store holds no feedback record. The owner finds the deep-research workflow too expensive for this test, and not useful enough yet. The explores of four changes left question ledgers, the explore of the choice workflow among them. An entry there holds a design question, its lettered options and the letter that the owner picked. The ledgers hold 42 such answers, and the recommendation of the agent matched 31 of them.

## Decided

1. **The recall test of milestone 2 runs on a new workflow, and deep research has no part in it.** Recall is developed on that workflow, and it is tested there.
2. **The workflow predicts the choice of the owner.** A run gets one design question with its lettered options. It returns a letter and a reason.
3. **Code scores a run.** It compares the letter of the run with the letter that the owner picked. No person judges a result.
4. **The question set grows with a batch of new questions.** It starts with the 42 answers of the ledgers. The agent drafts new design questions of Loom, and the owner answers them with a letter. ADR 0016 says how many there are, what they are for and when the owner answers them.
5. **A script writes the feedback records from the answers of the owner.** A match gives an accept. A miss gives a correction with the letter and the why of the owner. The author kind of such a record is `person`.

## Considered

- **Develop recall on the new workflow, and prove it on deep research.** This was the agent's recommendation. Rejected by the owner: deep research is too expensive for the test, and it needs more work to be useful.
- **The ledgers only, with a looser pass mark.** Rejected by the owner: of 42 answers about 17 are left to test on, and only a very large gain shows there.
- **The owner types each feedback record.** Rejected by the owner: one pass over 100 questions is 100 commands.
- **A workflow that writes a commit title from a diff.** Not taken: the owner asked for a task that goes deeper.
- **A check of one claim against its source page.** Not taken: its answers have to be labelled first, and pages change.
- **Questions about the store or about the docs, with a list of right answers.** Not taken: each list has to be written first.
- **A small code builder that tests score.** Not taken: tests measure whether the code works, and the feedback of a person is about other things, so recall does not move that score.

## Consequences

- The done-when of milestone 2 in `docs/roadmap.md` changes, and the sentence that the milestone needs only the deep-research workflow goes. The change that adds the workflow edits both.
- The test shows whether recall learns the choices of one person on design questions of Loom. It does not show that feedback improves a research report.
- The roles of deep research read lessons through their slot (ADR 0011). No experiment tests that.
- A record that the script writes is an earlier answer of the owner, and not a reaction to the run. A right letter with a wrong reason gets an accept. The store does not tell such a record from a typed one.
- The agent frames the new questions. An answer there decides nothing in Loom, so less rides on it than on a real decision.
- How often the model is right with no recall is not known before a first run. That number decides how much room the test has.
- The pass mark stays as strict as the MVP's. The change `recall-experiment` sets it before the first scored run, with the rule for which questions teach and which test (ADR 0016).
- Milestone 2 has seven changes. The new workflow is built before `add-recall`.

## Review when

The first score leaves no room for a gain, the question set does not reach the size that a strict pass mark needs, a second person gives answers, or deep research becomes cheap enough to test recall on reports.
