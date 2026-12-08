# policy-notices Specification

## Purpose

The frozen notices of the policy test: what a notice holds, the rule that picks the notices from TED, the batches of the file, and the check of the file.

## Requirements

### Requirement: A notice holds what a run and a policy need

A notice in `eval/policy/notices.json` SHALL hold `id`, the publication number of TED, `published`, the date of publication, `title`, `text` and `fields`. `fields` SHALL hold exactly these ten names: `country`, `contract`, `procedure`, `category`, `buyer`, `activity`, `framework`, `eu-funds`, `value-eur` and `days-to-deadline`. A notice SHALL hold no other key.

#### Scenario: A notice holds its five keys and its ten fields
- **WHEN** the freeze makes a notice from an answer of TED
- **THEN** the notice holds `id`, `published`, `title`, `text` and `fields`, and `fields` holds the ten names and no other

#### Scenario: A notice holds no contact and no winner
- **WHEN** the answer of TED also holds a field with the e-mail address of the buyer
- **THEN** the notice holds no key for it

### Requirement: The fields of a notice come from the fields of TED

`category` SHALL be the first two digits of the main classification code. `value-eur` SHALL be the estimated value in euro, as a number. `days-to-deadline` SHALL be the number of whole days from the publication to the deadline for tenders. A field with no value in the notice of TED SHALL be null. Where TED gives a list for a field, the notice SHALL hold the first value.

#### Scenario: A notice is made from an answer of TED
- **WHEN** TED gives a notice with the buyer country `["IRL"]`, the main classification `["79415200"]`, the estimated value `75000` in `EUR`, the publication date 2026-07-01 and the first deadline 2026-08-04
- **THEN** its fields hold `country` with `IRL`, `category` with `79`, `value-eur` with 75000 and `days-to-deadline` with 34

#### Scenario: A value in another currency is given in euro
- **WHEN** TED gives the estimated value `1000000` in `NOK`
- **THEN** `value-eur` holds that value times the fixed rate of `NOK` that `eval/policy/README.md` names

#### Scenario: A missing value is null
- **WHEN** TED gives a notice with no estimated value and no deadline
- **THEN** `value-eur` and `days-to-deadline` are null

### Requirement: The file holds 1,400 notices that the model has not seen

`eval/policy/notices.json` SHALL hold 1,400 notices. Each SHALL be a call for tenders (`cn-standard`) with English as an official language, published from 2026-07-01 to 2026-11-30. No id SHALL be in the file twice.

#### Scenario: The committed file holds the notices of the window
- **WHEN** the committed file is read
- **THEN** it holds 1,400 notices with 1,400 different ids, and each `published` is from 2026-07-01 to 2026-11-30

### Requirement: Code picks the notices in an order that only the ids fix

The pick SHALL take the notices of the window in the order of the SHA-256 of the id, until the file is full. It SHALL skip a notice with no title or no text. It SHALL skip a notice whose title and text together have fewer than 30 words or more than 400 words. It SHALL skip a notice whose title or text holds an e-mail address or a phone number. It SHALL skip a notice whose estimated value is in a currency that has no fixed rate. The command `freeze` SHALL print how many notices each rule skipped.

#### Scenario: The same answers give the same pick
- **WHEN** the pick runs twice on the same answers of TED
- **THEN** both picks hold the same notices in the same order

#### Scenario: A short notice is skipped
- **WHEN** the title and the text of a notice have 12 words together
- **THEN** the pick leaves the notice out, and the count of the short notices rises by one

#### Scenario: A notice with no text is skipped
- **WHEN** a notice of TED has a title and no description
- **THEN** the pick leaves the notice out, and the count of the rule `empty` rises by one

#### Scenario: A notice with an e-mail address is skipped
- **WHEN** the text of a notice holds `tenders@example.org`
- **THEN** the pick leaves the notice out, and the count of the notices with contact data rises by one

#### Scenario: A notice in a currency with no rate is skipped
- **WHEN** the estimated value of a notice is in `PLN`, and the script holds no rate for `PLN`
- **THEN** the pick leaves the notice out

### Requirement: The freeze writes the file once and only when the pick is full

The command `freeze` SHALL download the notices of the window from the search API of TED with no key, and SHALL call no model. It SHALL write the file only when the pick holds 1,400 notices. When the file exists, the command SHALL stop before it downloads anything.

#### Scenario: A frozen file is never written again
- **WHEN** a person runs `freeze`, and `eval/policy/notices.json` exists
- **THEN** the command exits with an error that names the file, and makes no request

#### Scenario: A pick that is not full writes no file
- **WHEN** the answers of TED give 900 notices that the pick takes
- **THEN** the command exits with an error that names the two numbers, and writes no file

### Requirement: The freeze tries a failed request to TED again

The command `freeze` SHALL wait 0.2 seconds before each request to TED. It SHALL try a request again after a network error, a 429 answer or a 5xx answer, up to 4 tries in all. After the last failed try it SHALL exit with an error that names the answer, and write no file.

#### Scenario: A busy answer is tried again
- **WHEN** TED answers the first request with 503 and the second with a page of notices
- **THEN** the command sends the request a second time, and goes on with that page

### Requirement: The freeze refuses answers of TED that it cannot trust

The command `freeze` SHALL exit with an error and write no file when TED names more than 15,000 notices in the window, when an answer timed out or holds no list of notices and no count, when the pages hold fewer different ids than TED names, or when a notice of TED holds no id or no date of publication.

#### Scenario: Pages with fewer ids than the count are refused
- **WHEN** TED names 1,000 notices in the window, and its pages hold 990 different ids
- **THEN** the command exits with an error that names 990 and 1,000, and writes no file

### Requirement: A batch is a fixed part of the file

The notices 1 to 900 of the file SHALL be the six teaching batches, 150 notices each in the order of the file: batch 1 is the notices 1 to 150, and batch 6 is the notices 751 to 900. The notices 901 to 1,400 SHALL be the final batch. Both policies SHALL use the same batches.

#### Scenario: Batch 2 is the second 150 notices
- **WHEN** a round 2 is planned
- **THEN** its notices are the notices 151 to 300 of the file

#### Scenario: The final batch is the last 500 notices
- **WHEN** a pass over the final batch is planned
- **THEN** its notices are the notices 901 to 1,400 of the file

### Requirement: The script refuses a notices file that it cannot use

Every command that reads the notices SHALL refuse a file that holds another number of notices than 1,400, an id twice, a notice that lacks a key, or a notice whose fields are not the ten names. It SHALL also refuse a notice with a key outside the five, a title or a text that is empty, a `published` that is not a date in the form YYYY-MM-DD, and a field value that is not a text, a number or null, or a text in `value-eur` or `days-to-deadline`. The error SHALL name the notice or the number.

#### Scenario: A file with a notice that lacks a field is refused
- **WHEN** one notice of the file has no field `procedure`
- **THEN** the command exits with an error that names the id of that notice and the field `procedure`

#### Scenario: A file with too few notices is refused
- **WHEN** the file holds 1,399 notices
- **THEN** the command exits with an error that names 1,399 and 1,400

### Requirement: The repo names the source and the reuse notice of the notices

`eval/policy/README.md` SHALL name TED as the source, the sentence of its legal notice that allows the reuse, the link, the date of the download, the window, the rule of the pick and the fixed rate of each currency.

#### Scenario: The README names the source
- **WHEN** `eval/policy/README.md` is read
- **THEN** it names TED, holds the words `can be freely reused`, and names a rate for each currency of a notice in the file
