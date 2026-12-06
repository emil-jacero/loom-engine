# The notices of the policy test

The notices in this folder come from TED, Tenders Electronic Daily, the website of the European Union for public purchases: https://ted.europa.eu. The rules of the test are in `docs/milestones/2-feedback/policy-test.md`.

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
