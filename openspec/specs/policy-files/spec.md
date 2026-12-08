# policy-files Specification

## Purpose

The policies of the policy test: the form of a policy file, how code finds the bin of a notice, the text of a clause, the check of a policy, and the size limit of the lessons that comes from the large policy.

## Requirements

### Requirement: A policy is a list of clauses in a fixed order

A policy file `eval/policy/<name>.json` SHALL hold `name` and the list `clauses`. A clause holds `bin`, one of `alder`, `birch`, `cedar` and `maple`, and `when`, a list of conditions. A condition names a `field` of a notice and one test: `is` with a list of values, `over` with a number, `under` with a number, or `missing` with true. The last clause SHALL have no condition, and it is the default clause. Every other clause SHALL have at least one condition.

#### Scenario: A policy with two clauses is read
- **WHEN** a policy holds a clause with the condition `contract` is `works` and the bin `birch`, then a clause with no condition and the bin `alder`
- **THEN** the script reads a policy of two clauses, and the second is the default clause

### Requirement: The first clause that fits decides the bin

The right bin of a notice SHALL be the bin of the first clause whose conditions all hold for the fields of the notice. `is` holds when the value of the field is in the list. `over` and `under` hold when the value is a number above or below the number of the condition. `missing` holds when the value is null. No other test SHALL hold for a null value.

#### Scenario: The first of two fitting clauses wins
- **WHEN** clause 1 sends `contract` is `works` to `birch`, clause 2 sends `country` is `IRL` to `cedar`, and a notice for works comes from Ireland
- **THEN** its right bin is `birch`

#### Scenario: A notice that no clause fits gets the default bin
- **WHEN** no clause before the default clause fits a notice, and the default clause names `alder`
- **THEN** its right bin is `alder`

#### Scenario: A clause needs all of its conditions
- **WHEN** a clause holds `contract` is `works` and `value-eur` over 5000000, and a notice for works has the value 2000000
- **THEN** the clause does not fit the notice

#### Scenario: A null value fits only the test missing
- **WHEN** the `value-eur` of a notice is null
- **THEN** a condition `value-eur` under 100000 does not hold, and a condition `value-eur` missing holds

### Requirement: Code writes the text of a clause

The script SHALL write the text of a clause from its bin and its conditions, as one English sentence that names each field, each test and each value of the clause. The same clause SHALL always give the same text. The text of the default clause SHALL say that it holds for a notice that no other clause fits. No policy file SHALL hold a text of its own for a clause.

#### Scenario: The text names the conditions and the bin
- **WHEN** a clause holds `contract` is `works`, `value-eur` over 5000000 and the bin `birch`
- **THEN** its text names `contract`, `works`, `value-eur`, 5000000 and `birch`

#### Scenario: The text of the default clause names its bin
- **WHEN** the default clause names `alder`
- **THEN** its text says that a notice that no other clause fits goes to `alder`

### Requirement: The script refuses a policy that it cannot use

Every command that reads a policy SHALL refuse a policy with a field that is not one of the ten fields of a notice, a bin outside the four, a condition with no test or with two tests, a last clause with a condition, or an earlier clause with no condition. The error SHALL name the clause by its number.

#### Scenario: A clause with an unknown field is refused
- **WHEN** clause 2 of a policy names the field `colour`
- **THEN** the command exits with an error that names clause 2 and `colour`

#### Scenario: A policy with no default clause is refused
- **WHEN** the last clause of a policy holds a condition
- **THEN** the command exits with an error that says that the last clause must have no condition

### Requirement: The script refuses a policy file of another form

Every command that reads a policy SHALL refuse a policy file with keys other than `name` and `clauses`, a `name` that is not the name of its file, an empty list of clauses, a clause with keys other than `bin` and `when`, a condition with a key other than `field` and its test, an `is` test that is not a list of texts and numbers that is not empty, an `over` or `under` test that is not a number, and a `missing` test that is not `true`.

#### Scenario: A policy whose name is not the name of its file is refused
- **WHEN** the `name` of the policy file `small.json` is `large`
- **THEN** the command exits with an error that names `large` and `small`

### Requirement: Every command refuses a policy name that is no plain name

Every command that takes a policy SHALL refuse a policy name with characters other than letters, digits, dots, dashes and underscores, or one that does not start with a letter or a digit, before it reads a file.

#### Scenario: A policy name with a slash is refused
- **WHEN** a person runs `check ../small`
- **THEN** the command exits with an error that names `../small`

### Requirement: The check shows what a policy does with the notices

The command `check <policy>` SHALL print, for each clause, its text and the number of the 1,400 notices that it decides, and for each bin the number of notices that it gets. It SHALL print the size limit of the lessons. It SHALL exit with an error when a clause decides fewer than 4% of the notices, or when a bin gets fewer than 15% or more than 35% of the notices. It calls no model and no `loom`.

#### Scenario: A balanced policy passes
- **WHEN** each clause of a policy decides at least 4% of the notices, and each bin gets from 15% to 35% of them
- **THEN** the command prints one line for each clause and one for each bin, and exits with no error

#### Scenario: A clause that decides too few notices fails the check
- **WHEN** clause 3 of a policy decides 20 of the 1,400 notices
- **THEN** the command exits with an error that names clause 3 and its count

#### Scenario: A bin that gets too many notices fails the check
- **WHEN** the bin `alder` gets 600 of the 1,400 notices
- **THEN** the command exits with an error that names `alder` and its count

### Requirement: The repo holds a small and a large policy

`eval/policy/small.json` SHALL hold 4 clauses and `eval/policy/large.json` SHALL hold 10 clauses. Both SHALL pass the check on the committed notices. In the large policy, at least one clause SHALL hold two conditions, and at least 4% of the notices SHALL fit more than one clause before the default clause with different bins.

#### Scenario: The committed policies pass the check
- **WHEN** `check small` and `check large` run on the committed files
- **THEN** both exit with no error, and they print 4 and 10 clauses

#### Scenario: The order of the clauses matters in the large policy
- **WHEN** the committed large policy is applied to the committed notices
- **THEN** at least 56 notices fit two or more clauses before the default clause whose bins differ

### Requirement: The size limit of the lessons comes from the large policy

The size limit SHALL be twice the number of words in the texts of all clauses of `eval/policy/large.json`, rounded up to the next multiple of 50. A word is a run of characters with no white space. The same limit SHALL hold for both policies.

#### Scenario: The limit is rounded up to the next 50
- **WHEN** the texts of the clauses of the large policy have 187 words together
- **THEN** the size limit is 400 words

#### Scenario: The small policy has the limit of the large one
- **WHEN** `check small` prints the size limit
- **THEN** it prints the number that `check large` prints
