# The policy test of milestone 2 sorts public notices by a policy that the agent never sees

Status: decided by the owner, 2026-12-04 and 2026-12-05, in the explore of `recall-policy-test`. Points 2, 5, 6, 8, 10, 12 and 13 are answers of the owner. So are the model in point 3, the number and the sizes of the policies in point 4, and the number, the place and the rule of the limit in point 9. The rest of points 3, 4 and 9, and points 1, 7, 11 and 14, are choices of the agent in that explore, and the plan gate of the change shows them. Milestone 2 in `docs/roadmap.md`. The test stands beside the CVE test of `recall-test.md` and replaces none of its rules.

**Context.** Look 1 of the CVE test met its pass mark on 2026-12-04. Two questions stayed open. The test could not tell a learned rule from a shift to the most common answer. Its best possible score is unknown, because the agent cannot know all that Red Hat knew. The owner asked for a second test with a task that has no right answer before the test starts, on data that is large, structured and newer than what the model learned from.

In this test we write a policy and never show it to the agent. The policy sorts each record into one of four bins. Code knows the right bin of every record, so the best possible score is 100%. The agent starts with no way to know the policy, so every gain comes from the corrections and the lessons.

A research note compared five public sources on 2026-12-04. The change holds it as evidence. The notices of TED, the public website of the European Union for government purchases, came first. Its calls for tenders in English number 8,290 from 2026-07-01 to 2026-11-30. A notice has 15 or more well-filled fields, the API needs no key, and the site says that the notices can be freely reused.

## Decided

1. **The task is to sort one notice into one of four bins.** A run gets one notice and answers with one bin. The names of the bins say nothing about their meaning.
2. **The records are the calls for tenders in English that TED published from 2026-07-01 to 2026-11-30.** A script fetches them once and writes a frozen copy. The copy holds no contact field and no winner field. Point 14 holds for the free text.
3. **The agent runs on `claude-haiku-5-5`, in a new workflow of one step.** The workflow is a module of its own, in the form of the CVE module. A run is one model call. The slot `recall` holds the lessons. The owner on the model: "It is cheap. If we can improve haiku we could probably improve sonnet and opus".
4. **The test runs two policies on the same notices: one of 4 clauses and one of 10 clauses.** A policy is a list of clauses in a fixed order. The first clause that fits a notice decides its bin, and the last clause is the default bin. A clause names only fields of a notice, so code computes the right bin with no doubt. Each policy has a store of its own and lessons of its own. Neither the agent nor the distiller ever gets the policy.
5. **Code plays the person and states the clause.** After a batch is scored, a script writes one correction for each wrong answer. The correction gives the right bin, and its reason is the clause that decided that notice. A right answer gets an accept.
6. **A policy gets 6 rounds of 150 new notices each.** In a round the agent sorts the batch with the lessons so far, and round 1 has none. Code scores the batch before it corrects it. Then the distiller writes the next lessons from the corrections.
7. **The score of a teaching batch is one point of the curve.** No lesson came from the notices of a batch when the agent sorts them. So the six batches and the final batch give seven points, and the test has no separate tuning set.
8. **A final batch of 500 notices is scored twice, after the last distiller run.** One pass has no lessons and one has the last lessons. No lesson came from these notices. The pass with no lessons runs in a store of its own, because the distiller reads every run of the store that it works on.
9. **The lessons have a size limit, and the script enforces it at the review.** The limit is twice the word count of the large policy as we write it, rounded up to the next 50. One limit holds for both policies. The prompt at the start of a recall run states it. The script counts the words of all lesson texts of a draft. Over the limit it answers `revise` with one fixed comment, and otherwise `approve`. When the third draft is over the limit, the round keeps the earlier lessons, and the record says so. No code of Loom limits the size, so the decision of 2026-11-28 in `decisions.md` stands.
10. **The test has no pass mark.** It reports numbers: the curve of each policy, the wins and the losses on the final batch, the share of right bins for each clause, and the word count of the lessons after each round.
11. **Each clause has probes.** A probe is a pair of made notices that differ only in the fact that the clause names, so the two have different right bins. The agent sorts the probes once with no lessons and once with the last lessons. A pair that the agent sorts right shows that it applies the clause, and not that it moved to the most common bin.
12. **The test is an extra measurement, and the done-when of milestone 2 stays as it is.** The owner on making it part of the done-when: "I don't know yet. I might want to do more tests".
13. **The record of a look goes to this folder and is written for a new reader.** It explains each word of the test before the result, and each figure says what its groups are.
14. **The owner decides on the free text before the frozen copy is committed.** The pick skips a notice whose title or text holds an e-mail address or a phone number. The freeze prints how many it skipped, and the build puts the counts to the owner.

## Considered

- **A reason that names one fact of the notice and no clause.** The agent of the explore recommended it first. It tests whether the model of the distiller works a rule out from examples, which Loom does not promise, so a failure is hard to read. A person who corrects says why, and that is the case Loom is built for. It can run later as a second pass on the same notices, where only the text of the reason differs.
- **A reason that reveals nothing.** Rejected with the option above.
- **A size limit in the code of the recall workflow.** It reverses the decision of 2026-11-28 and binds every use of recall.
- **A limit for each policy.** The number then tells the distiller how short the policy is.
- **One policy of 6 clauses, or three policies of 6 clauses.** One policy gives one result with no way to tell whether it holds for a larger policy. Three of one size show only the spread at that size.
- **A pass mark.** The owner chose numbers with no mark.
- **4 rounds.** The owner chose 6. Once the agent is mostly right, a round gives few corrections, so a rare clause can come out late.
- **The choice workflow.** The owner decided on 2026-12-01 that no test uses it.
- **Other sources.** The Federal Register of the United States has about four fields on four of five documents. The metadata of arXiv has few fields. Issues of GitHub have no licence for a public copy and hold text by private persons. The recalls of openFDA are too few.

## Consequences

- With stated clauses the expected score of a small policy is close to 100%. The numbers that teach are where the lessons fall short, and how the large policy differs from the small one.
- The test does not show that the distiller finds a rule that nobody stated.
- About two of three notices in English come from Norway and Ireland, and the estimated value is missing on about one third. The clauses have to give four bins of similar size on these notices.
- One policy needs about 2,200 runs, which is under 3 hours at 4.5 seconds for one run.
- Not verified: that the prompt of the distiller in round 1 fits its budget. It holds up to 150 corrections, each with its notice. The first distiller run of a look shows it.
- Not verified: the fill rates of the fields beyond a sample of 750 notices, and the paging of the TED API.

## Review when

A policy of 10 clauses reaches a score close to 100% in round 1, so the test teaches nothing more. The distiller cannot read the store of a late round. TED changes its reuse notice or its API. The agent moves to a model whose training covers the notices. The owner makes the test part of the done-when, which needs a pass mark that is set before the first run.
