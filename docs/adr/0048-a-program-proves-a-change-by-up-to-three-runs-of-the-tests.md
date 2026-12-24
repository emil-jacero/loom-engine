# A program proves a change, by up to three runs of the tests

Status: decided by the agent, 2026-12-24, in the Towpath thread `repo-work`, which builds it.

**Context.** A model that says "the tests pass" may be wrong, and it may have made them pass by changing a test. The decision binds every workflow that hands a change to a person or puts it into a repo. The drivers, in order: a person can trust the word "passed", a weakened test is named, and it works for a project in any language.

## Decided

1. **A step of its own proves the change,** `modules/code-check`. It calls no model, and takes the commit and the change, never what the building step said.
2. **It runs the tests on clean copies:** without the change, and with it. When the change passes and touches a file of the tests, it runs them once more with these files as they are at the commit.
3. **`weakened` is a verdict of its own.** It holds when the tests pass only with the change's own version of their files, when fewer tests run than before, or when more are left out.
4. **The numbers come from the output** of the common test runners. When the output names none, the report says that nobody counted.
5. **The step ends as `done` only when the change passed.** Else it ends as `invalid` with the reason, and keeps what it found.

## Considered

- **Ask a second model whether a test was weakened.** Rejected for this step: it can be wrong in the same way. A review by a model may come after it.
- **Refuse every change that touches a test.** Rejected: a good fix brings a test.
- **Count the tests with a plugin for each runner.** Rejected: Loom would have to install something in the project.

## Consequences

- Good: a person needs to read the tests only when the verdict or a note says so.
- Bad: a feature that changes what an old test asks for is `weakened` too, because a program cannot know that it was wanted. A person has to decide it.
- Bad: up to three runs of the tests, two of them at the same time.
- Bad: code that acts in another way when it is tested is not found. Neither is a new test that would pass without the change.
- Bad: with a runner that names no number, such as `go test` without `-v`, a test that a setting leaves out is not found.
- Confirmation: `modules/code/tests/test_proof.py` and `cmd/loom/code_integration_test.go`.
