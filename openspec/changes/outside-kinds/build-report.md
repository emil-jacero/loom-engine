# Build report: outside-kinds

Base: main

The build ran on the working branch `outside-kinds`, in the worktree `.claude/worktrees/outside-kinds` of loom-engine, on 2026-12-22. The repo rule says that work commits on `main`. The owner chose a worktree and a pull request for this build, because the build of `run-actions` runs in the primary checkout at the same time.

The owner also asked that the build agents commit along the way, so that the progress can be followed in the pull request. So a slice has several tests commits and code commits, the writers made them, and each was pushed to the draft pull request 33 before the final review. Both are changes of the defaults of the flow, and both are the owner's word.

## Set-up

- Check command: exit 0, after the pinned OpenSpec was installed in the worktree with `npm ci --prefix tools/openspec`.
- Test command: exit 1 at first. 15 tests of `cmd/loom` need port 7420, which the owner's own `loom view` held. The owner closed it. The whole suite then passed on a clean checkout of `26fbe9c`.

## Slices and commits

### S1: A person points at a git commit

- Tests commit: `b4f6a7b` test(kernel): cover the text of a git source and of a local file
- Tests commit: `ab15629` test(kernel): cover the read of a commit by the storage kind git
- Tests commit: `55ceff8` test(kernel): cover a revision with a storage kind, a place and a source
- Tests commit: `5744880` test(cli): cover the add, show, list and facts of a git commit
- Code commit: `64d9d99` feat(kernel): read a git source and the commit of a branch
- Code commit: `03f6cf2` feat(kernel): keep the storage kind, place and source of a revision
- Code commit: `999acf4` feat(cli): add and show a pointer to a git commit
- Tasks ticked: `14e4dc4` chore(openspec): tick the tasks of slice 1 of outside-kinds
- Added to the test list: internal/kernel/{facts_store,old_store_facts,step_facts,old_record,memory_write}_test.go, cmd/loom/{artifact_add,old_store}_test.go.
- Not tested: a git record that does not match its id (no scenario; git checks at the fetch); the one transaction of a revision and its rows; the usage text.
- Checks: Test lock holds. Full suite passed (exit 0). Break check: three tests, each red under its break.

### S2: A store from before keeps every revision

- Tests commit: `9e90d8a` test(kernel): cover a store from before storage kinds
- Tests commit: `7b9092d` test(cli): cover the commands on a store from before storage kinds
- Tasks ticked: `39fddfe` chore(openspec): tick the task of slice 2 of outside-kinds

### S3: The names, the limits and the refusals of git

- Tests commit: `27213a4` test(kernel): cover the sources that are refused before any call
- Tests commit: `631c317` test(kernel): cover the names, the places and the safety of git
- Tests commit: `47cbb2d` test(cli): cover the sources that an add refuses before any call
- Tests commit: `f866ef4` test(cli): cover the names, the moves and the refusals of a git commit
- Code commit: `d6b8cad` feat(kernel): take tags and commit ids, and refuse unsafe sources
- Code commit: `06585ae` feat(cli): refuse a media type and an unchanged add for a pointer
- Tasks ticked: `6ade895` chore(openspec): tick the tasks of slice 3 of outside-kinds
- Added to the test list: internal/kernel/{source,git_kind_integration}_test.go, cmd/loom/{artifact_git_integration,storage_kind,artifact_add,artifact_rules,store_before_storage_kinds_integration}_test.go.
- Checks: Test lock holds. Full suite passed (exit 0). Break check: ten tests, each red under its break.

### S4: A person points at an OCI artifact

- Tests commit: `d96f3e5` test(kernel): cover the sources that name an OCI artifact
- Tests commit: `d74969a` test(kernel): cover the read of a manifest by the storage kind oci
- Tests commit: `db8e3f0` test(kernel): cover the logins of docker and podman for a registry
- Tests commit: `d5a9c11` test(kernel): cover which registries are read with encryption
- Tests commit: `fa4b384` test(cli): cover the add and the show of an OCI artifact
- Code commit: `b1399db` feat(kernel): read a source that names an OCI artifact
- Code commit: `7fb87ef` feat(kernel): read the manifest of an OCI artifact with a login
- Code commit: `a659726` feat(cli): add and show an OCI artifact as a pointer
- Code commit: `830465f` docs(cli): name what a source can be in the artifact usage
- Tasks ticked: `05d0792` chore(openspec): tick the tasks of slice 4 of outside-kinds
- Added to the test list: internal/kernel/{source,source_refused}_test.go, cmd/loom/{source_refused,artifact_git_integration,artifact_git_names_integration,artifact_add,artifact_rules}_test.go.
- Not tested: the end after 60 seconds (a constant); a real credential helper; a token address with plain http on another computer; upper case and sha512 digests; a login file that is broken JSON; a refused docker login beside a good podman login; a podman login for a path of a registry.
- Checks: Test lock holds. Full suite passed (exit 0). `go mod verify` and `go mod tidy` clean. Break check: 19 tests, each red under its break.

### S5: A person captures a web page

- Tests commit: `016a631` test(kernel): cover the sources that name a web page
- Tests commit: `db437a9` test(kernel): cover the read of a web page and its limits
- Tests commit: `7a8f8f5` test(cli): cover the capture of a web page
- Code commit: `9afb734` feat(kernel): read a web page with a limit of time and size
- Code commit: `bff4da1` feat(cli): add a web page as a capture
- Tasks ticked: `bc7368e` chore(openspec): tick the tasks of slice 5 of outside-kinds
- Added to the test list: none.
- Not tested: the default values of 60 seconds and 100 MiB (read in the code). Leads: no limit on the length of the media type that a server names; compressed bytes that nobody asked for; a redirect from https to http; no largest number of redirects in the spec.
- Checks: Test lock holds. Full suite passed (exit 0). Break check: 15 tests, each red under its break. The session read the two default limits: 60 seconds and 100 << 20 bytes.

### S6: The other readers handle a pointer

- Tests commit: `fbbb46d` test(cli): cover a start and an edit on a pointer
- Tests commit: `f8fce1a` test(cli): cover a snapshot with a pointer among the revisions
- Tests commit: `6ced200` test(recall): cover a pointer among the revisions of the lessons
- Tests commit: `7c324a1` test(kernel): cover the distill step on a folder with a pointer
- Code commit: `c164e1b` feat(kernel): refuse a pointer at the start of a run
- Code commit: `2531f8d` feat(cli): refuse a pointer in artifact edit
- Code commit: `26d70c9` feat(kernel): list a pointer in a snapshot with no file
- Code commit: `6c1d847` feat(recall): skip a pointer among the revisions of the lessons
- Tasks ticked: `14b79ab` chore(openspec): tick the tasks of slice 6 of outside-kinds
- Checks: Test lock holds. Full suite passed (exit 0). `dagger generate -y` had nothing to write. No critical requirement, so no break.

### S7: A broken address is refused as broken

- Tests commit: `bbd65c0` test(kernel): cover a broken address with a revision number
- Tests commit: `ecdd886` test(cli): cover the commands on a broken address with revision 0
- Code commit: `3c9e90a` fix(kernel): refuse a broken address before its revision number
- Tasks ticked: `5139d17` chore(openspec): tick the tasks of slice 7 of outside-kinds
- Checks: Test lock holds. Full suite passed (exit 0). No critical requirement, so no break.

### S8: Docs and records

- Commit, text only: `46ed56b` docs(kernel): describe the sources outside loom
- The docs writer showed the examples on local servers and a local repository; the https, ssh and public registry forms, the refusal of a start, real logins and the limits were not run by it (they come from the code, the specs and the tests).

### S9: A page behind ten redirects is read

- Tests commit: `c112400` test(kernel): cover a page behind ten and eleven redirects
- Code commit: `27f744b` fix(kernel): follow ten redirects of a web page
- Tasks ticked: `8964547` chore(openspec): tick the task of slice 9 of outside-kinds
- Checks: Test lock holds. Full suite passed (exit 0). The Done when line was run by hand with the built program: /hop/10 gives `loom:r10@1 capture`, /hop/11 exits 1 with the message.

The plan of the fix slice S9 is the commit `2f9ceea` chore(openspec): add the fix slice 9 to outside-kinds.

## Assumptions

No answer of the owner covers these. The writers and the session chose them.

- S1, Assumptions of the test writer: Source.Type is a SourceType and Revision.StorageKind a plain string; `git+` with another transport (git+ftp) and `git+file:/` with one slash are local files, by "Any other text is a local file"; an empty storage kind counts as file; tests of the old store change in S1 because the new fact breaks their exact lists.
- S1, Assumptions of the code writer: `http(s)://` and `oci://` are local files until S4 and S5; a local file gets no row for its storage kind; a git source with no name fails with `no branch ""` until S3; ProjectArtifacts fills the facts and the new fields; git also gets GIT_ASKPASS empty, SSH_ASKPASS_REQUIRE=never, GCM_INTERACTIVE=never, no GIT_DIR variables and no auto maintenance.
- S2, Assumptions: the facts of a run's revision must stay too; the readers that count are Revisions, ProjectArtifacts and RunRevisions; the dump holds rows and no artifact files.
- S3, Assumptions of the test writer: a lone user name in git+https and git+http is refused too (kept by the session, named to the owner in the slice report); a hyphen message holds the word "hyphen"; another why makes no new revision; the limit counts characters and not bytes; --media-type is refused for a pointer whatever its value; a password in an oci:// source is refused in this slice.
- S3, Assumptions of the code writer: a port that is no number is refused in every outside source; `https://me:12/34@host` is a host with a port and a path; a lone user name in `oci://` and `git+file://` is taken (S4 must look at oci); `%3a` in an ssh user name counts as a password; an upper-case full id is lower-cased; 4 to 63 hex digits that match no name count as a short commit id; `WithoutLogin` is exported, which the interface sheet does not name.
- S4, Assumptions of the test writer: a tag and a digest together are refused; the place is `<registry>/<repository>` without `oci://`; tag and repository hold the characters of the OCI rules; the limit reads `4 MiB`; a registry that names a wrong digest for a tag may be refused or the digest of the bytes taken; a user name in an OCI source is refused.
- S4, Stricter than the words of the spec, by the session: http only to this computer also for a redirect and for the token address. The token address has no test; the code writer checked it by hand with a proxy, and the session read the guard in the transport.
- S4, Assumptions of the code writer: a digest may be sha256, sha384 or sha512, and a tag always gives sha256; REGISTRY_AUTH_FILE replaces the other two files of podman; a login file that cannot be read is passed over and named only when a login is needed; a missing or malformed media type is `application/octet-stream`; the OCI artifact manifest is asked for too; a message shows only a status code or a local network error.
- S5, Assumptions of the test writer: a success is a status of 200 to 299; the size limit is named in whole MiB; a message at the time limit holds the address and the word "time"; a failed redirect names the address as typed; a redirect to an address with a login is refused or followed without it; an endless redirect ends by a count or by the time; the size counts the bytes after decompression.
- S5, Assumptions of the code writer: at most 10 redirects; when a redirect address holds an at sign and the read fails, the message gives a general cause; a proxy of the environment is used, with its login if it has one; an encoding that nobody asked for is stored as sent; the media type of a server is stored as sent; the connection has 30 seconds and the TLS handshake 10.
- S6, Assumptions of the test writer: a run takes in an artifact only by `--memory` and by the form of the viewer; a pointer always counts, because only a person adds one; the messages name the artifact, the revision and the word pointer.
- S6, Assumptions of the code writer: the refusal of a start suggests a revision that is a file; the usage text of edit does not name the refusal; edit checks EDITOR first.
- S7, Assumptions of the test writer: the error holds the address, "broken" and "percent form"; `facts` and `list` follow the scenario of `show`; a number that is too large is treated like 0.
- S7, Assumptions of the code writer: an address with no name and the revision 0 now says that it names no artifact, as with the revision 1; the message for a number that is too large shows the raw text, as before.
- S8, Assumption: the README names the second change as built. The status "waits for the owner's review (pull request 33)" in the milestone README must change at Ship.

## Bugs fixed, fix slices and leads

- **Bug fixed, S7:** a broken address with the revision 0, such as `loom:no%zz@0`, was refused for its number and not as broken. It is the debt entry D30, from the change `artifact-model`.
- **Bug fixed, fix slice S9:** the web reader of S5 followed nine redirects and its message said ten. The docs writer of S8 found it.

Leads, which no scenario covers:

- S3: a mistyped start with a password that holds a space, a quote or a slash, such as `HTTPS://me:a b@host/p`, is a local path by the spec. The error can print the password on the person's own screen. Nothing is stored.
- S3: a git record over 4 MiB is refused by code that no test reaches.
- S1 to S7: no test reads the exit code 1 itself. The tests read the error that `main` turns into it.
- S4: no rule and no test for a login file that is broken JSON, a refused docker login beside a good podman login, and a podman login for a path of a registry. A real private registry was not tried.
- S4: the refusal of a token address with plain http on another computer has no automatic test. It was checked by hand.
- S5: no limit on the length of a media type that a server names. An encoding that nobody asked for is stored as sent.
- S5: a web page that is named with `https://` may lead to plain `http`. Loom follows it, and `docs/reference.md` says so. The spec says only that a redirect is followed, and names no largest number.
- S7: the spec does not say which message an address with no name and the revision 0 gives. It now says that the address names no artifact.
- Docs pass: `AGENTS.md`, "Tests and checks", says that the test command needs a running Dagger engine. It now needs `git` too. The file holds the instructions of the agents, so the build left it to the owner.
- S8: the status line of `docs/milestones/4-artifacts/README.md` says that the change waits for the owner's review. It goes stale at the merge.

## Disputed tests

None.

## Guard tests

A guard passes at the red check, because the behaviour exists already.

- S1: `TestArtifactAddOfALocalFilePrintsOnlyTheAddressWithTheNumber`, for "Any other text is a local file".
- S2: all seven tests, for the scenarios of a store from before the storage kinds. Each was red under a break.
- S3: 23 of 45 tests. Each was red under its break.
- S4: two subtests, `a_short_name` and the refusal of a login with an empty password. The session ran their breaks in a scratch copy. Both failed as they should.
- S6: six tests: a file beside a pointer, a capture that is text and one that is not at a start, a file above a pointer and a capture in the editor, and a missing file of a revision that is no pointer in the distill step.
- S7: four tests: a broken form with a good number, the revision 0 of a good text, a number that is too large after a good address, and `loom artifact show` with the revision 0.
- S9: `TestWebReaderRefusesAPageBehindElevenRedirects`.

## Base failures and checkout failures

None open. The failure of the test command at the start came from port 7420, as Set-up says. No command ran in a changed form.

## Failed checks

- S4: the first break check of the two guard subtests did not compile and showed nothing. It was run again in a scratch copy and passed.
- Every red check, test lock, test command and check command of the slices passed in round 1.

## Stops

- Set-up: the test command failed on port 7420. The owner answered "I close the viewer", and the build went on.
- S6: the permission check of the agent tool denied one command of the test writer, which held commits, pushes and the removal of its own scratch copy. The commits were made without a push. The owner answered "Yes, push to that branch until the build ends". The work did not stop meanwhile.

## Departures

None. No writer departed from a choice in `decisions.md`.

## Project rules

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

## Check command

Check command: `sh scripts/check.sh`, exit 0 before each code commit, at each commit that ticks the tasks, at the commit of S8, at the docs commit and after it.

## Docs commit

- `4b2dd58` docs(kernel): name git for the tests and a redirect to plain http

The docs pass made four small corrections in `README.md` and `docs/reference.md`. The whole suite and the check command passed after it.

## Numbers

| Slice | Scenarios | Tests | Seconds of its test list |
| --- | --- | --- | --- |
| S1 | 7 | 18 | 61.7 |
| S2 | 2 | 7 | 58.4 |
| S3 | 21 | 45 | 64 |
| S4 | 18 | 50 | 64.2 |
| S5 | 14 | 39 | 61.8 |
| S6 | 6 | 20 | 72.9 |
| S7 | 3 | 8 | 8.1 |
| S9 | 1 | 2 | 4.5 |

| Stage | Seconds of the whole suite |
| --- | --- |
| Set-up | 57.1 |
| Set-up | 76.5 |
| Whole suite and docs | 72.3 |
| Whole suite and docs | 135.9 |

## Fix round

Round 1, after pass 1 of verify (full, `26fbe9c..fc36be8`), which had 17 open findings of 14 different points. Every one is closed.

| Finding | What it said | Route | Outcome |
| --- | --- | --- | --- |
| F1, F2, F3 | Three indirect libraries were missing in the section Libraries of `design.md` | Fix | Fixed: `design.md` names them. ADR 0027 already did |
| F4, F30 | A lone user name is refused in a git web address and an OCI source, and the spec did not say so | Owner, then Test first | Answered: keep it, and the spec says so |
| F5 | A manifest with no media type gets the general one, and the spec did not say so | Owner, then Test first | Answered: keep it, and the spec says so |
| F6 | A login file that cannot be read is passed over, and the spec did not say so | Owner, then Test first | Answered: keep it, and the spec says so |
| F9, F15, F32 | ADR 0025 said that the caller checks a record | Owner, then Docs | Fixed: the storage kind checks it |
| F10, F11 | The titles of two past commits break a commit rule | Past commit | Answered: keep both |
| F12 | The limit of ten redirects stood in the docs and not in the spec | Owner, then Test first | Fixed: the spec has the limit and two scenarios |
| F13, F14 | Task 9.1 named no scenario, and slice S9 had a field too many | Fix | Fixed in `tasks.md` and `design.md` |
| F16 | `docs/test-strategy.md` did not name git for the integration tests | Docs | Fixed there, in `README.md` and in `docs/reference.md` |
| F21 | The fetch of a commit downloaded all its files with no limit of size (CWE-770) | Owner, then Test first | Fixed: Loom asks for the commit without its files, and a download stops at 100 MiB |

### Commits of the round

- `8966a62` test(kernel): cover the download limit and the refused logins (`Tests-For: verify`, with the edits of the spec and the plan)
- `4d50106` fix(kernel): limit what git downloads for a commit
- `1d7385c` docs(kernel): describe the download limit and who checks a record

### Checks of the round

- Red check: four tests were red, all for F21. The other new tests are guards, and the test writer showed each one red under a break in a scratch copy.
- Break check of the code writer: four breaks for three tests, each red.
- Test lock against `8966a62`: no test file changed.
- The whole suite passed after the fix, without cached results, and again after the docs commit.
- By hand, with the built program: a commit with 120 MiB of files is refused at 100 MiB and leaves no file behind. The same commit is added when the server can leave the files out.

### Questions to the owner

Eight, in one round on 2026-12-22. Each got the recommended answer. `decisions.md` holds them.

One detail went into the spec with no question, and the owner was told: a media type loses its parameters. The code did it before.

### Answers

- Answer: past | fc36be88ce8641ca8ac941f3917295e12268ac44 | keep | the title has the type docs and not the words that the repo gives for a build report | 2026-12-22T14:47Z
- Answer: past | 830465f2db9284358d95b05584ced52928845513 | keep | the title has the type docs for a change of the usage text in Go code | 2026-12-22T14:47Z

### Rules

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: `sh scripts/check.sh`, exit 0 before the fix commit, before the docs commit and after it.

The leads of pass 1 stand in the debt log as D90 to D110.

## Fix round 2

Round 2, after pass 2 of verify (full, `26fbe9c..6a88456`), which had 8 open findings of 4 different points. Every one is closed. No finding of pass 1 came back.

| Finding | What it said | Route | Outcome |
| --- | --- | --- | --- |
| F45, F46, F56 | A hostile git server can make git fill the memory, with a long list of names or with a commit that unpacks to much (CWE-770) | Owner, then Test first | Fixed: on Linux, Loom stops git at 1 GiB of memory |
| F40, F41 | Loom skips the warnings of git and shows its messages in English, and the plan did not say so | Owner, then Test first | Answered: keep it, and the spec says so |
| F39 | An at sign in the address of a redirect hid the real cause of a failure | Test first | Fixed: the cause is named, and only an address that cannot be read is not repeated |
| F44, F57 | `docs/test-strategy.md` put the tests of a web page and of a registry at the integration level | Docs | Fixed in the strategy: they are unit tests |

### Commits of round 2

- `df8a58f` test(kernel): cover the memory of git and the cause of a failure (`Tests-For: verify`, with the edits of the spec and the plan)
- `54ad842` fix(kernel): stop a git that uses too much memory
- `69a6b0b` fix(kernel): name the cause when a redirect holds an at sign
- `425e59b` docs(kernel): describe the memory limit and the level of the tests

### Checks of round 2

- Red check: four tests were red, three for the memory and one for the redirect. The other new tests are guards, and the test writer showed the breaks that make them fail in a scratch copy. One new case of the redirect test, an address with no scheme, was not shown to fail on its own.
- Break check of the code writer: three breaks, each red.
- Test lock against `df8a58f`: no test file changed.
- The whole suite passed after the fix, without cached results, and again after the docs commit. The git and web tests passed three times with the race detector.
- By hand, with the built program: a server that sends a list of names of 600 MiB is stopped at 1 GiB after 0.9 seconds. A repository of 504 KB with a commit of 400 MiB stays under the limit, and is refused for its record of more than 4 MiB.

### Questions to the owner in round 2

Two, on 2026-12-22. Each got the recommended answer. `decisions.md` holds them.

### Bugs left

- `GOOS=darwin go build ./...` fails at `internal/kernel/dagger.go:258` (`Pdeathsig`). The line is on `main` too, so the change did not bring it.

### Rules of round 2

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: `sh scripts/check.sh`, exit 0 before the fix commits and before the docs commit.

The leads of pass 2 stand in the debt log as D120 to D130.

## Fix round 3

Round 3, after pass 3 of verify (full, `26fbe9c..5106ac9`), which had 6 open findings. Every one is closed. No finding of an earlier pass came back.

| Finding | What it said | Route | Outcome |
| --- | --- | --- | --- |
| F64 | The list of names of a git server was cut at 4 MiB, and the spec limits it by the memory only | Test first | Fixed: Loom reads the list line by line |
| F66 | The docs did not say that git follows a redirect to plain http | Docs | Fixed in `docs/reference.md` |
| F67 | Warnings of ssh hid the cause of a failure | Test first | Fixed: the message holds the line in which git or ssh says why. The spec names ssh now |
| F68 | A broken login file was not named when a registry refuses with 403, or with 401 and no way to log in | Test first | Fixed: the files are read before the message is written |
| F74, F75 | The messages of two past commits do not say why | Past commit | Answered: keep both |

The lead F65, a wrong word in a sentence of the delta spec, is corrected too.

### Commits of round 3

- `6e3848b` test(kernel): cover the cause that ssh and a registry give (`Tests-For: verify`, with the edits of the spec and the plan)
- `a157bc8` fix(kernel): say why git failed and read a long list of names
- `9e99dd9` fix(kernel): name a broken login file at every refusal of a registry
- `f67c1d6` docs(kernel): say that git follows a redirect to plain http

### Checks of round 3

- Red check: five tests were red. One of them covers the text of a web server, which hid the cause in the same way as F67. The other new tests are guards, and the test writer showed each one red under a break in a scratch copy.
- Break check of the code writer: three breaks, each red.
- Test lock against `6e3848b`: no test file changed.
- The whole suite passed after the fix, without cached results, and again after the docs commit. The git, web and registry tests passed twice with the race detector.
- By hand, with the built program and the real ssh: a server that cannot be reached gives "Connection refused". The refused key and the changed host key are tested with a stand-in that prints the texts of ssh.

### Questions to the owner in round 3

Two, on 2026-12-22, on the two commits. The owner also answered that Loom is for Linux for now, so the macOS build under Bugs left of round 2 needs no work.

### Answers

- Answer: past | 1d7385c53e72c7be48301296d71b43da33ca4e8f | keep | the message has no body that says why the decision record changed | 2026-12-22T15:20Z
- Answer: past | 54ad8426a1fb956944d0ec47d5e69453d9188e7c | keep | the message has no body that says why the memory has a limit | 2026-12-22T15:20Z

### Rules of round 3

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: `sh scripts/check.sh`, exit 0 before the fix commits and before the docs commit.

The leads of pass 3 stand in the debt log as D143 to D149.

## Fix round 4

Round 4, after pass 4 of verify (full, `26fbe9c..2972ddf`), which had 6 open findings. The three rounds that verify runs by itself were used up, so each finding went to the owner first. Every one is closed.

| Finding | What it said | Route | Outcome |
| --- | --- | --- | --- |
| F102 | Podman can hold several logins for one registry, and Loom took one of them at random | Test first | Fixed: Loom chooses as podman does. The spec has a new requirement |
| F103 | When ssh warned and gave no reason, the last line of the warning stood in its place | Test first | Fixed: Loom shows the line of git |
| F83, F84, F85 | Three past commits make a breaking change and have no `BREAKING CHANGE:` footer | Past commit | Answered: keep all three. The pull request carries the note |
| F86 | The message of a past commit does not say why a rule of the test strategy changed | Past commit | Answered: keep it |

The lead F104 (D162) is the same point as F103, so it is fixed too.

### Commits of round 4

- `c2d258e` test(kernel): cover the podman logins for a path of a registry (`Tests-For: verify`, with the edits of the spec and the plan)
- `2707991` test(kernel): cover the ssh warning on the key of an IP address (`Tests-For: verify`)
- `9170df8` fix(kernel): choose the podman login that fits the repository
- `ca041b6` fix(kernel): show no warning of ssh when no reason follows
- `5016b4a` docs(kernel): describe which login of a registry Loom uses
- `0b39247` chore(openspec): name the helper and the known reasons in the spec

### Checks of round 4

- Red check: eight tests were red, for the reasons of the two findings. Six guards passed, and the test writer showed each one red under a break in a scratch copy.
- The code writer named one more ssh warning, on the key of an IP address, which broke the same rule. It got a red test row of its own before the fix.
- Break check of the code writer: seven breaks, each red.
- Test lock against `2707991`: no test file changed.
- The whole suite passed after the fixes, without cached results. The git, web and registry tests passed twice with the race detector.
- By hand: podman 6.2.0 chose the same login as the spec says for four made-up addresses of one login file.

### Known limit

After a warning of ssh in a frame, Loom shows only a reason that it knows, such as "Permission denied". Another reason gives the line of git, which says less but nothing wrong. The spec says so.

### Questions to the owner in round 4

Six, on 2026-12-22: the two points in the code and the four commits.

### Answers

- Answer: past | 999acf4823ac08a89e9b92b79b6692f93a6930c2 | keep | breaking change of the add command with no BREAKING CHANGE footer | 2026-12-22T15:41Z
- Answer: past | a6597269f4d532b5c51ef091ff70c97f11b0c214 | keep | breaking change of the add command with no BREAKING CHANGE footer | 2026-12-22T15:41Z
- Answer: past | bff4da1a66f4388a086ff7ef1170c66224c7df50 | keep | breaking change of the add command with no BREAKING CHANGE footer | 2026-12-22T15:41Z
- Answer: past | 425e59b0cfbe064b259f2fbb2a30281aecef2c0f | keep | the message has no body that says why the rule of the test strategy changed | 2026-12-22T15:41Z

### Rules of round 4

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: `sh scripts/check.sh`, exit 0 before the fix commits, the docs commit and the commit of the spec.

The leads of pass 4 stand in the debt log as D151 to D162.

## Fix round 5

Round 5, after pass 5 of verify (full, `26fbe9c..cca70b4`), which had 6 open findings on 2 points. Both went to the owner first. Every finding is closed.

| Finding | What it said | Route | Outcome |
| --- | --- | --- | --- |
| F113, F124, F136, F137 | For Docker Hub, which has several names in a login file, and beside a credential helper, Loom took another login than podman | Test first | Fixed: one entry decides, as in podman |
| F125, F138 | A line of ssh that is no reason was shown as the reason | Test first | Fixed: the line of git comes first, and the unknown last line of ssh after it |

The lead F126 (D165), a missing test of a helper beside a login for a path, is closed by a test of this round. The lead F127, a long function, is smaller now: the choice of the entry stands in a function of its own.

### Commits of round 5

- `1262a0b` test(kernel): cover the rare entries of a login file and of ssh (`Tests-For: verify`, with the edits of the spec and the plan)
- `62372c7` test(kernel): cover the older names of Docker Hub in one file (`Tests-For: verify`)
- `bbb03de` fix(kernel): let one entry of a login file decide
- `b8dc0e4` fix(kernel): show an unknown last line of ssh after the line of git
- `f1bb157` docs(kernel): describe which entry of a login file decides
- `b7c13f6` chore(openspec): name the helper for every registry in the spec

### Checks of round 5

- The expected values of the login tests are what podman 6.2.0 did for 19 made-up login files, tried before the tests were written.
- Red check: 20 tests were red, for the reasons of the findings. Nine guards passed, and the test writer showed each one red under a break in a scratch copy.
- Break check of the code writer: nine breaks, each red. They ran before the last small edit of `choose`, which three red tests of their own cover.
- Test lock against `62372c7`: no test file changed.
- The whole suite passed after the fixes, without cached results. The git, web and registry tests passed twice with the race detector.

### Where Loom does not do what podman does

Loom reads the files of docker too. So it asks a helper that docker names for every registry (`credsStore`), which podman ignores, and a helper that is named only for `https://index.docker.io/v1/`. The order of several older names in one file is a choice of this round. The spec names all three.

### Questions to the owner in round 5

Two, on 2026-12-22: the last differences to podman, and the last line of ssh. No answer on a past commit was needed.

### Rules of round 5

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: `sh scripts/check.sh`, exit 0 before the fix commits, the docs commit and the commit of the spec.

The leads of pass 5 stand in the debt log as D163 to D174.

## Fix round 6

Round 6, after pass 6 of verify (full, `26fbe9c..32c92f5`), which had 6 open findings. The owner decided to fix all six, and the control characters of the lead F155 with them.

| Finding | What it said | Route | Outcome |
| --- | --- | --- | --- |
| F174 | When a connection over ssh breaks, the reason of ssh was lost | Test first | Fixed: a reason of ssh stands in place of any later line of git |
| F148 | A last line of ssh with no letter was skipped, and the spec did not say so | Test first | Fixed: a line with a letter or a digit counts, and the spec says so |
| F149 | A git that only warns had its warning shown as the cause | Test first | Fixed: the message gives the exit status |
| F150 | With two helpers in one login file, the wrong one was asked first | Test first | Fixed in the code, so the sentence of the docs is true |
| F175 | A login under `https://docker.io` was not found | Test first | Fixed |
| F147 | The plan said that an error has one line | Docs | Fixed in `design.md` |

The lead F155 (control characters of a server in a message) is fixed too.

### Commits of round 6

- `a1137b4` test(kernel): cover a broken connection and the codes of a server (`Tests-For: verify`, with the edits of the spec and the plan)
- `e4b0f78` fix(kernel): keep the reason of ssh when a connection breaks
- `7eb43ac` fix(kernel): find Docker Hub under its name with a scheme
- `f6ef161` docs(kernel): describe the message of a connection that breaks

### Checks of round 6

- Red check: nine tests were red, for the reasons of the findings. The guards passed, and the test writer showed each one red under a break in a scratch copy.
- The test writer tried the real git with both versions of its protocol. That showed two more last lines of git than the finding named, and the rule covers them.
- Break check of the code writer: five breaks, each red.
- Test lock against `a1137b4`: no test file changed.
- The whole suite passed after the fixes, without cached results. The git, web and registry tests passed twice with the race detector.

### Bugs left

Both are rare, so they go to the debt log, as the owner decided for such points.

- A server can send characters that change the direction of the text, such as U+202E. They are no control characters, so they stay in a message.
- Before `fatal: early EOF`, git can print a line of its own with no `fatal:`. It can then stand behind "The last line before it".

### One more difference to podman

For a key with a scheme and a path, such as `https://example.com/charts`, podman uses the login for the whole registry. Loom ignores the key, because a login for another path is never sent. The owner was told on 2026-12-22.

### Questions to the owner in round 6

Two, on 2026-12-22. All six points are fixed. And from the next pass on, a rare point goes to the debt log with the outcome `kept`, and the owner sees it in the final review. A point still goes to the owner as a question when it loses data, shows a login, breaks a normal read or breaks a decision of the owner.

### Rules of round 6

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: `sh scripts/check.sh`, exit 0 before the fix commits and before the docs commit.

The leads of pass 6 stand in the debt log as D175 to D189.

## Fix round 7

Round 7, after pass 7 of verify (full, `26fbe9c..00b52fe`), which had 8 open findings on 2 points. The owner decided to fix them, and the control characters of the leads F196 and F197 with them.

| Finding | What it said | Route | Outcome |
| --- | --- | --- | --- |
| F186, F187, F198, F200, F208, F209, F211 | With a helper for every registry in a login file, Loom did not use a login of the file for the registry, and the spec and the docs said otherwise | Test first | Fixed: the helper is asked first, and then the entry of the file decides |
| F210 | Loom knew only some of the lines with which git ends a broken connection | Test first | Fixed: the rule needs no list any more |

Four leads are fixed too: F196 and F197 (control characters of a web server, in an error and in a media type), F176 (characters for the direction of the text) and F177 (a line of `fetch-pack` as the last line of ssh). F176 and F177 were the bugs left of round 6.

### Commits of round 7

- `a5f82e1` test(kernel): cover the control characters of every kind of server (`Tests-For: verify`, with the edits of the spec and the plan)
- `1973161` fix(kernel): use a stored login when a helper has none
- `938b3e4` fix(kernel): repeat no control character of any server
- `5863538` docs(kernel): give the order of the logins as a list
- `3954f80` chore(openspec): name two rules of the code in the spec

### Checks of round 7

- Red check: twelve tests were red, for the reasons of the findings. The guards passed, and the test writer showed each one red under a break in a scratch copy.
- Break check of the code writer: five breaks, each red.
- Test lock against `a5f82e1`: no test file changed.
- The whole suite passed after the fixes, without cached results. The git, web and registry tests passed twice with the race detector.
- By hand, after pass 7: a private git repository on this computer, with a login from a credential helper of git. The add and the show worked, and the password was in no file of Loom. There is no test for it yet (lead F212, D202).

### Bugs left

None.

### Questions to the owner in round 7

Two, on 2026-12-22: the control characters of a web server and of a registry, and the order of a helper for every registry and a stored login.

### Rules of round 7

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: `sh scripts/check.sh`, exit 0 before the fix commits, the docs commit and the commit of the spec.

The leads of pass 7 stand in the debt log as D190 to D202.

## Kept after pass 8

Pass 8 of verify (full, `26fbe9c..0778d79`) had 4 findings, all on the text of an error in rare cases. The owner decided on 2026-12-22 that a rare point goes to the debt log, and that a point comes as a question only when it loses data, shows a login, breaks a normal read or breaks a decision of the owner. None of the four does, so each has the outcome `kept`. The check of the decisions had no finding in this pass.

| Finding | What it says | Debt entry |
| --- | --- | --- |
| F221 | When a web server refuses a login, a line of git's own login helper can stand as the last line of ssh, or in place of the reason | D210 |
| F236 | An unknown line of ssh before a known warning is not shown, and the spec reads as if it were | D211 |
| F238 | A warning of git itself after the last line of ssh makes Loom leave that line out | D212 |
| F239 | Loom gives the first `fatal:` line of git, and the docs say the last one | D213 |

The leads of pass 8 stand in the debt log as D203 to D209.
