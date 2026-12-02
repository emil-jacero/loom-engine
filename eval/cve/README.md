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
