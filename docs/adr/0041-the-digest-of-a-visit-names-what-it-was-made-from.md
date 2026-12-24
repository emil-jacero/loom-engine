# The digest of a visit names what it was made from

Status: that a visit has a digest, that it covers the step, the code and what the step took in, and that an answer counts with its time was decided with the plan of the Towpath thread `playback`, approved by the owner on 2026-12-24. The form was decided by the agent, 2026-12-24, in that thread, which builds it.

**Context.** A run can go on from a step of an earlier run. A person who changes one thing wants to know that nothing else changed. A program that compares runs asks the same: which visits had the same start? The digest of a run does not say it. It covers the whole workflow, and it leaves out the modules that a module calls.

## Decided

1. **The start record of each step holds the digest, and its parts beside it** under `made_from`: `form`, `step`, `module`, `visit` and `took`. `took` has a digest for each thing, by its source, such as `input/question` or `step/scope/angles`. The digest is that of this record as JSON.
2. **The number of the visit counts.** Two passes of a loop can take in the same things. They are still two visits.
3. **The answer of a person counts with its time.** What a person says once is not what they say another time. An answer that Loom writes at a gate that is switched off is always the same one, and has no time.
4. **The code is read at the launch,** with every module that it calls through a generated client.
5. **`form` names the rules above.** When they change, the name changes, and no digest of the old form equals one of the new form.

## What it does not cover

- **The model.** The computer chooses it, and the entry of each model call names it.
- **What an outside service answers.** A search can find other pages tomorrow.
- **The version of Dagger, and the values of secrets and connections.**

So two equal digests say that two visits had the same start. They do not say that both gave the same result.

## Considered

- **One digest with no parts.** Rejected: it says that something differs and not what.
- **The digest of the whole bundle.** Rejected: the bundle names the run, so no two runs would have the same one.
- **The time of the last answer in place of the number.** Rejected: a loop with no gate has no answer.

## Consequences

- Good: a reader compares two visits from the journal alone.
- Bad: the kernel reads the folders of the module before each launch.
- Bad: a visit whose code cannot be read has no digest.
- Confirmation: the scenarios of the spec `visit-digest` are tests in `internal/kernel/visit_digest_test.go`.

## Review when

Loom keeps a copy of the code of a step, or a result is used again because its digest is the same.
