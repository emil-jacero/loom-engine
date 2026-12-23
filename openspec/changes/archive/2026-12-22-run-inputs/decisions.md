# Decisions

The context tool printed this file from the log. Do not edit it: the next print writes it again.

## Least confident

### Who is the maker of the three new artifacts?

> The person who started the run

**Doubt:** When an automation starts a run later, person is no longer true, and a third maker is needed.

## Product design

| Decision | Decided | By |
| --- | --- | --- |
| Can a step hand over a file that is no text in this change? | No, in the fourth change, with what a step gives out | owner |
| How far does this change go? | Only names for what a run takes in already | owner |
| How does a person give a run a thing to work on? | Put off until a workflow needs it | agent |
| What does a step get when an input is a git commit or an OCI artifact? | Put off until a workflow needs it | agent |
| Can a start take a source from outside directly? | Put off until a workflow needs it | agent |
| Can an input also be an artifact that another run wrote? | Put off until a workflow needs it | agent |
| Can a workflow say that an input may be missing? | Put off until a workflow needs it | agent |
| When does Loom fetch the files of a commit or an OCI artifact? | Put off until a workflow needs it | agent |
| Which workflow uses an input in this change? | Put off until a workflow needs it | agent |
| Does the data that a step hands to the next step become an artifact in this change? | No, in the fourth change, with what a step declares | agent |
| What does a run from before this change show? | Nothing new: its question and prompt stay in the record of the run | agent |
| Does a step read the question and the prompt in another way? | No, a step gets the same bundle as today | agent |
| Which names do the question, the prompt and the snapshot of a run get? | question, prompt and snapshot | owner |
| Who is the maker of the three new artifacts? | The person who started the run | agent |
| What happens when a step returns an artifact named question, prompt or snapshot? | The envelope is refused, and the launch counts as failed | agent |
| Can a person give feedback on the question of a run? | No, feedback stays on what a step returned | agent |

### Can a step hand over a file that is no text in this change?

> No, in the fourth change, with what a step gives out

**Why:** 

**Not chosen:**

- Yes, in this change: This change is about what goes into a run. It gets larger, and the form in which a step returns its results changes twice.

---

### How far does this change go?

> Only names for what a run takes in already

**Why:** 

**Not chosen:**

- Names, and named inputs together with a real workflow that uses them: The change is much larger, because the workflow needs a role, prompts and a check of its quality.
- The plan as it was, proven with the test workflow: We guess the form now, and may have to change it later.

---

### How does a person give a run a thing to work on?

> Put off until a workflow needs it

**Why:** The owner chose on 2026-12-22 that this change gives names to what a run takes in already, and nothing more. The answer that the owner gave earlier stays in the log for the change that takes this up.

**Not chosen:**

- In this change: Named inputs that the workflow declares: No workflow of the repo needs it now, so its form would be a guess.

---

### What does a step get when an input is a git commit or an OCI artifact?

> Put off until a workflow needs it

**Why:** The owner chose on 2026-12-22 that this change gives names to what a run takes in already, and nothing more. The answer that the owner gave earlier stays in the log for the change that takes this up.

**Not chosen:**

- In this change: The files, in a folder that the step can read: No workflow of the repo needs it now, so its form would be a guess.

---

### Can a start take a source from outside directly?

> Put off until a workflow needs it

**Why:** The owner chose on 2026-12-22 that this change gives names to what a run takes in already, and nothing more. The answer that the owner gave earlier stays in the log for the change that takes this up.

**Not chosen:**

- In this change: Also a source from outside, which Loom adds to the artifact store by itself: No workflow of the repo needs it now, so its form would be a guess.

---

### Can an input also be an artifact that another run wrote?

> Put off until a workflow needs it

**Why:** The owner chose on 2026-12-22 that this change gives names to what a run takes in already, and nothing more. The answer that the owner gave earlier stays in the log for the change that takes this up.

**Not chosen:**

- In this change: Yes, an artifact of the project or of a run: No workflow of the repo needs it now, so its form would be a guess.

---

### Can a workflow say that an input may be missing?

> Put off until a workflow needs it

**Why:** The owner chose on 2026-12-22 that this change gives names to what a run takes in already, and nothing more. The answer that the owner gave earlier stays in the log for the change that takes this up.

**Not chosen:**

- In this change: Each input is required, unless the workflow marks it as optional: No workflow of the repo needs it now, so its form would be a guess.

---

### When does Loom fetch the files of a commit or an OCI artifact?

> Put off until a workflow needs it

**Why:** The owner chose on 2026-12-22 that this change gives names to what a run takes in already, and nothing more. The answer that the owner gave earlier stays in the log for the change that takes this up.

**Not chosen:**

- In this change: At the start, and Loom keeps them until the run ends: No workflow of the repo needs it now, so its form would be a guess.

---

### Which workflow uses an input in this change?

> Put off until a workflow needs it

**Why:** The owner chose on 2026-12-22 that this change gives names to what a run takes in already, and nothing more. The answer that the owner gave earlier stays in the log for the change that takes this up.

**Not chosen:**

- In this change: Only the stub workflow, which exists for tests: No workflow of the repo needs it now, so its form would be a guess.

---

### Does the data that a step hands to the next step become an artifact in this change?

> No, in the fourth change, with what a step declares

**Why:** The choice that the owner picked says so. The journal keeps the data, and nobody names it today.

**Not chosen:**

- Yes, in this change: Each step of each run adds an artifact that nobody opens.

---

### What does a run from before this change show?

> Nothing new: its question and prompt stay in the record of the run

**Why:** The change writes the artifacts at a start, and changes no run that exists.

**Not chosen:**

- Loom adds the artifacts to old runs: It writes into finished runs, for a use that nobody asked for.

---

### Does a step read the question and the prompt in another way?

> No, a step gets the same bundle as today

**Why:** No step module has to change, and the measured workflows stay comparable.

**Not chosen:**

- A step gets them as artifacts: It changes each module, and the fourth change designs what a step gets.

---

### Which names do the question, the prompt and the snapshot of a run get?

> question, prompt and snapshot

**Why:** 

**Not chosen:**

- question.txt, prompt.txt and snapshot.json: Longer, and a step can more easily choose the same name.

---

### Who is the maker of the three new artifacts?

> The person who started the run

**Why:** A start is a command of a person, and the maker of a revision is a run and its step, or a person. No step made these.

**Not chosen:**

- The run: A revision of a run names its step, and no step made these.

---

### What happens when a step returns an artifact named question, prompt or snapshot?

> The envelope is refused, and the launch counts as failed

**Why:** The three names say what the run took in, so a step must not add a revision to them. No step in the repo uses one of the names.

**Not chosen:**

- The step adds revision 2: The name would no longer say what the run took in.

---

### Can a person give feedback on the question of a run?

> No, feedback stays on what a step returned

**Why:** Nobody asked for it, and the question does not change within a run.

**Not chosen:**

- Yes: It widens the feedback commands for no known use.

### Critical behaviours

| Behaviour | Criterion | Why | Marked by |
| --- | --- | --- | --- |
| A person lists the artifacts of a run | public-contract | The output of the command gets new lines, and a program can read it. | agent |
| The names question, prompt and snapshot of a run belong to Loom | public-contract | A step module that returns one of the names is refused from now on. | agent |

## Architecture design

| Decision | Decided | By |
| --- | --- | --- |
| Which parts does the change have? | Two: the start with the store and the artifact commands, and the check of an envelope | agent |
| Test seam of the start and the artifact commands: where do their tests go? | The command entry of cmd/loom on a real store in a temporary folder | agent |
| Test seam of the check of an envelope: where do its tests go? | The kernel loop with the fake runner | agent |

### Which parts does the change have?

> Two: the start with the store and the artifact commands, and the check of an envelope

**Why:** The start hands the store what the run takes in, and the store writes it with the run. The commands that show, list and print facts read a revision already. The check of an envelope refuses the three names.

**Not chosen:**

- Artifacts that are worked out from the record of the run when somebody asks: Each command that reads a revision needs a second way to read, and the artifact is stored nowhere.

---

### Test seam of the start and the artifact commands: where do their tests go?

> The command entry of cmd/loom on a real store in a temporary folder

**Why:** The commands and their output are a public contract, and the repo tests them there. The tests catch the names, the content, the media type, the maker, the order in the list, and that a refused start adds nothing. They miss nothing that the store alone would show. No outside system is reached.

**Not chosen:**

- The store functions alone: They miss what a person sees.

---

### Test seam of the check of an envelope: where do its tests go?

> The kernel loop with the fake runner

**Why:** The loop tests use the fake runner already. The tests catch that a step with one of the names gets a failed launch, a second one ends the step as invalid, and no revision is added. They miss a real Dagger launch, which other tests prove. No outside system is reached.

**Not chosen:**

- The check as a function alone: It misses that the launch counts as failed.

## Program design

| Decision | Decided | By |
| --- | --- | --- |
| How does the start hand the store what the run takes in? | As a list of artifact references on the run, written by the function that creates the run | agent |
| Does the start record of the journal list the new artifacts? | No | agent |
| Which media types do the three get? | text/plain for the question and the prompt, and application/json for the snapshot | agent |
| Does the change add a library? | No | agent |

### How does the start hand the store what the run takes in?

> As a list of artifact references on the run, written by the function that creates the run

**Why:** The content is stored under its digest first, as the frozen file is today, and one transaction writes the run, its start record and the revisions. A file that no run names harms nothing.

**Not chosen:**

- A second call after the run is created: A crash between the two calls leaves a run without its artifacts.

---

### Does the start record of the journal list the new artifacts?

> No

**Why:** The start record holds the text of the question and the prompt and the digest of the snapshot already, and the names are fixed.

**Not chosen:**

- Yes, as the end record of a step lists its artifacts: It says the same thing twice in the journal.

---

### Which media types do the three get?

> text/plain for the question and the prompt, and application/json for the snapshot

**Why:** The question is free text for Loom, also when a workflow reads JSON in it. The frozen file is JSON.

**Not chosen:**

- application/json for a question that is JSON: The kernel would have to read the question, which the rules of the prompt and principle 7 do not want.

---

### Does the change add a library?

> No

**Why:** The standard library and the store do all of it.

**Not chosen:**

- Yes: Nothing needs one.

## Slices and tests

| Decision | Decided | By |
| --- | --- | --- |
| How is the change cut? | Two slices: the question and the prompt with the check of the names, and then the snapshot | agent |

### How is the change cut?

> Two slices: the question and the prompt with the check of the names, and then the snapshot

**Why:** The first slice crosses the start, the store, the commands and the check. The second adds the frozen file to what is there, and holds the docs.

**Not chosen:**

- One slice: It works too, but the snapshot needs a run of a workflow that learns, which would make the first step larger.
