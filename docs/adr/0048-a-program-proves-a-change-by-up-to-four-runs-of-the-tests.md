# A program proves a change, by up to four runs of the tests

Status: decided by the agent, 2026-12-24, in the Towpath thread `repo-work`, which builds it.

**Context.** A model that says "the tests pass" may be wrong, and it may have made them pass by changing a test. The decision binds every workflow that hands a change to a person or puts it into a repo. The drivers, in order: a person can trust the word "passed", a weakened test is named, and it works for a project in any language.

## Decided

1. **A step of its own proves the change,** `modules/code-check`. It calls no model, and takes the commit and the change, never what the building step said.
2. **It runs the tests on clean copies:** without the change, and with it. When the change passes and touches a file of the tests, it runs them again with these files as they are at the commit. When the change touches a file that can say which tests run, such as a `Makefile`, there is a run with that one as it was too.
3. **`weakened` is a verdict of its own.** It holds when the tests pass only with the change's own version of these files, when fewer tests run than before, or when more are left out. The run with the change is compared with the one before it, and with the ones with the old files. These run the same code, so they also show what the change did to the tests when the code did not load before.
4. **The numbers come from the output** of the common test runners. When the output names none, the report says that nobody counted. When a command starts two runners, each is compared with itself. A subtest, an error after a test and a file that was not loaded are no tests that ran.
5. **A file of the tests is known by its name, or by what is in it.** The names differ by language and framework, so a line such as `import unittest` or `@Test` counts too. In Rust the tests often stand in the file of the code, so only what is under `cfg(test)` or an attribute such as `#[test]` is put back, wherever it stands in it. A Rust file that is a test by its name goes back whole, unless it holds a module of tests beside its code. A person can add a pattern, or say that a path is no test.
6. **An old setting that cannot run the new code proves nothing.** A `package.json` names packages as well as tests. When the tests get less far with the old file than they did before the change, the verdict rests on the other runs, and `check.md` says that no program can tell. When the tests could not run before the change, the run with only the old test files decides: a test in them that fails beside others that pass was weakened.
7. **The step ends as `done` only when the change passed.** Else it ends as `invalid` with the reason, and keeps what it found.

## Considered

- **Ask a second model whether a test was weakened.** Rejected for this step: it can be wrong in the same way. A review by a model may come after it.
- **Refuse every change that touches a test.** Rejected: a good fix brings a test.
- **Count the tests with a plugin for each runner.** Rejected: Loom would have to install something in the project.

## Consequences

- Good: a person needs to read the tests only when the verdict or a note says so.
- Bad: a feature that changes what an old test asks for is `weakened` too, because a program cannot know that it was wanted. A person has to decide it.
- Bad: up to four runs of the tests, two at a time.
- Bad: a repair in a file that holds both the code and its tests, in another language than Rust, is `weakened`, because putting back the tests takes the repair away. The reason names the file.
- Bad: a file of the code that the test command names, such as `cc shop.c`, counts as a test until the person writes `"!shop.c"` in `test_files`, because a program cannot tell it from a script.
- Bad: a change of the data that a test expects, such as `fixtures/total.json`, or of an example in the code that runs as a test, is no `weakened`: `check.md` names the file and asks the person to read it. It knows the data only by the usual names.
- Bad: a test of pytest in a file with an unknown name that imports neither `pytest` nor `unittest` is not known as a test, because the product may have a function `test_connection` too.
- Bad: in a Rust file with code, an item that the product may have too, such as one under `cfg(any(test, feature = "mock"))`, is not put back, and neither is a helper with no attribute beside `#[test]` functions.
- Bad: when the code did not load before the change, or a runner stopped at the first failure, nobody knows which tests were left out then. When the old files do not show it either, the verdict is `passed`, and `check.md` says how many more are left out and asks the person to look.
- Bad: when the old settings end with a missing package or module, a program cannot tell whether the new ones also leave out a test. The verdict rests on the other runs, and `check.md` says so.
- Bad: with `pytest -rN` the summary does not name the subtests that failed, so they count as tests, and an honest repair is `weakened`.
- Bad: when the tests could not run before the change, and fail with the old `Cargo.toml` or another such file, a program cannot tell a missing package from a test that is left out. `check.md` says so.
- Bad: code that acts in another way when it is tested is not found. Neither is a new test that would pass without the change, nor a test that the change takes out of the suite and that would pass, when another one takes its place in the count. For a file that says which tests run, `check.md` asks the person to read it.
- Bad: with a runner that names no number, such as `go test` without `-v`, or an output of more than 10 MB, nobody counts, and `check.md` says so.
- Confirmation: `modules/code/tests/test_proof.py` and `cmd/loom/code_integration_test.go`.
