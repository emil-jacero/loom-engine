# The notices of the policy test

This note records the data source, reuse notice, pick rules, currency rates and probe limit of the milestone 2 policy test. The eval script (`eval/policy.py`), frozen notices file (`notices.json`), policy JSON files and raw pass dumps were removed on 2026-12-13 after milestone 2 closed; they remain in git history.

The notices came from TED, Tenders Electronic Daily, the website of the European Union for public purchases: https://ted.europa.eu. The rules of the test are in `docs/milestones/2-feedback/policy-test.md`.

The legal notice of TED allows the reuse of the notices. Its section "Copyright notice" says:

> "Unless otherwise noted, the procurement notices published in the Supplement to the Official Journal of the European Union can be freely reused, for commercial or non-commercial purposes."

Source: https://ted.europa.eu/en/legal-notice, read 2026-12-04. The same page says that a person may need to clear more rights for content that shows a private person. So the pick skips a notice with contact data in its title or text.

The command `python3 eval/policy.py freeze` downloaded the notices on 2026-12-06 and wrote `notices.json`. It asked the search API of TED, `https://api.ted.europa.eu/v3/notices/search`, with no key. It called no model. The file is frozen: the command never writes it again.

`notices.json` holds 1,400 notices. Each is a call for tenders (`cn-standard`) with English as an official language, published from 2026-07-01 to 2026-11-30. A notice holds its id, which is the publication number of TED, the date of its publication, its title, its text and ten fields. The fields are `country`, `contract`, `procedure`, `category`, `buyer`, `activity`, `framework`, `eu-funds`, `value-eur` and `days-to-deadline`. A field with no value in TED is null. The download asked TED for no contact field and no winner field.

## The rule of the pick

Code picked the notices, and no person chose one.

- The download took every call for tenders in English of the window: 8,290 notices of TED, in 34 requests.
- The pick takes the notices in the order of the SHA-256 of the id, until the file holds 1,400 notices. So only the ids fix the notices.
- It skips a notice with no title or no text.
- It skips a notice whose title and text have fewer than 30 words or more than 400 words together.
- It skips a notice whose title or text holds an e-mail address or a phone number.
- It skips a notice whose estimated value is in a currency with no fixed rate in the table below. A notice with no estimated value is taken.

The pick met 1,869 notices before the file was full. It skipped 469 of them: 0 with no title or no text, 378 with too few words, 66 with too many words, 5 with contact data and 20 with a currency that has no rate.

## The rates

The field `value-eur` is the estimated value of the notice times the rate of its currency. The rate is the euros that one unit of the currency buys. These are the fixed rates of the test, not official rates. The build chose them close to the market rates of late 2026, and no source fixed them. They are the rates in `RATES` of `eval/policy.py`.

| Currency | Euros for one unit |
| --- | --- |
| EUR | 1 |
| NOK | 0.0855 |
| SEK | 0.0909 |
| DKK | 0.1340 |

## The steps of a look

A look runs the test for one policy, `small` or `large`. Run its steps from the root of the repo, in this order. Each step is a command of `eval/policy.py`.

1. `python3 eval/policy.py check <policy>` shows the clauses, the bins and the size limit of the lessons.
2. For n from 1 to 6, run three commands:
   1. `python3 eval/policy.py round <policy> <n>` sorts teaching batch n with the lessons so far.
   2. `python3 eval/policy.py correct <policy> <n>` stores the feedback records of round n.
   3. `python3 eval/policy.py distill <policy> <n>` distills the lessons of round n and closes the round.
3. Run the final passes, then the probes:
   1. `python3 eval/policy.py final <policy> base` sorts the final batch with no lessons.
   2. `python3 eval/policy.py final <policy> recall` sorts the final batch with the last lessons.
   3. `python3 eval/policy.py probes <policy> base` sorts the twins of the probes with no lessons.
   4. `python3 eval/policy.py probes <policy> recall` sorts the twins of the probes with the last lessons.
4. `python3 eval/policy.py report <policy> --json <file>` prints the numbers of the policy and writes them to the file.

The first run of round 1 is the wiring try. Steps 2 and 3 need the owner's word. `round`, `distill`, `final` and `probes` start real model runs, which cost money. `correct` calls no model, but it writes the feedback records into the store through loom, as a part of step 2. The key and `ANTHROPIC_BASE_URL` come from the environment of the script. `check` and `report` call no model and no loom. The command `freeze` calls no model, but it downloads from TED, so it needs the owner's word too. The notices file is frozen, so a look never runs it.

A step that stopped goes on: run the same command again. The report refuses a round that is not closed, and a final pass or a probe pass that has no result for a notice or a twin. It names each missing part.

## The limit of the probes

A probe is a notice of the final batch and its twin. The twin is a copy in which only the field of one condition has another value, so that its right bin changes. The title and the text of the twin stay those of the notice. So the text of a twin can speak against the changed field: for example a text on building works with the contract `services`. A twin that the lessons sort wrong may follow its text and not miss the clause. The record of a look names this limit beside the numbers of the probes.

## The looks

- **Look 1, 2026-12-08 to 2026-12-11.** The large policy ran in full. With no lessons the agent got 134 of the 500 notices of the final batch right, and with the lessons 500 of 500. The lessons won 366 notices and lost none, and 50 of 50 probes are right with the lessons. The small policy stopped after round 2, at 150 of 150. The record and its figures are in `result.md` in this folder.
