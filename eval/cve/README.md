# The cases of the CVE recall test

The cases in this folder come from the Red Hat security data. Red Hat publishes the data under the licence CC BY 4.0: https://access.redhat.com/security/data

The command `python3 eval/cve.py freeze` downloaded the data on 2026-12-02 and wrote the two files. It called no model. The files are frozen: the command never writes them again.

- `teach.json` holds 100 teaching cases. Each became public from 2026-01-01 to 2026-06-30. Each holds the statement of Red Hat.
- `test-1.json` holds 500 test cases. Each became public from 2026-07-01 to 2026-10-31. No test case holds a statement.

A case holds the id of the CVE, its title, its text, the severity that Red Hat gave, the date on which it became public, and its component. The component is the text of the title before its first colon, in lowercase.

## The rule of the pick

Code picked the cases, and no person chose one.

- The pick takes the CVEs of a window in the order of the SHA-256 of the CVE id.
- It skips a CVE whose record holds a severity outside `low`, `moderate`, `important` and `critical`, no title or no text.
- It takes a CVE while its component has fewer than two cases in the file, until the file is full.
- The teaching pick ran first. It skipped each CVE with no statement.
- The test pick skipped each component of a teaching case. So no component is in both files.

## The rules of the experiment

The experiment tests whether recall makes the next run better (`docs/milestones/2-feedback/recall-test.md`). Each step that runs a model needs the word of the owner. The steps go in this order:

1. One run tries the wiring: `python3 eval/cve.py run teach-0 --set teach --only <one id>`.
2. The teaching pass with no recall: `python3 eval/cve.py run teach-0 --set teach` goes on with the other 99 cases. It gives the first rate through the role, and the time of a run.
3. The records of that pass: `python3 eval/cve.py records teach-0`.
4. One distiller run on the workflow `cve-severity`, with a slot for the lessons, in the store of the passes: `LOOM_HOME=.loom/cve .loom/cve/loom start modules/recall cve-severity --slot recall=<name>` from the root of the repo. The owner reviews and approves the lessons.
5. Two more teaching passes: `python3 eval/cve.py run teach-1 --set teach`, and `python3 eval/cve.py run teach-2 --set teach --slot recall=<name>` at the approved revision. Then `python3 eval/cve.py corrected teach-0 teach-1 teach-2` counts the first half of the done-when.
6. Two test passes: `python3 eval/cve.py run test-0 --set test-1`, and `python3 eval/cve.py run test-1 --set test-1 --slot recall=<name>` at the same revision.
7. The verdict: `python3 eval/cve.py verdict test-0 test-1`. The result is written down with the number of the look.

Steps 1 to 5 touch no test case. No run on a test case gets a feedback record.

The script does not check the revision of the lessons. The person who runs a pass with recall types the flag `--slot recall=<name>` with the approved revision, and the file of the pass keeps the flag.

Each scoring of a batch of test cases is a look with a number. The first verdict on `test-1.json` is look 1. After a change to recall, the same batch is scored again as the next look, and the owner calls for a new batch. The same pick gives a new batch. The record of a result names its look. The pass mark is the same for each look. The script does not count the looks: the person who writes the result gives each look its number.

The pass mark: a case differs when exactly one of the two test passes gives the Red Hat severity. Recall wins a differing case when the pass with recall is the one that matches. Recall meets the mark when two equal passes would reach its number of wins at most 11 times in 1,024. That is the chance of 9 wins of 10. The command `verdict` computes the wins that are needed for any number of differing cases. With fewer than 7 differing cases the mark is not met.

## The looks

- **Look 1, 2026-12-04.** The pass mark is met: recall wins 78 of 106 differing cases, and 66 wins are needed. The record and its figures are in `docs/milestones/2-feedback/cve-look-1/`. The files of the passes, the two revisions of the lessons and the script of the figures stay in `look-1/`.
