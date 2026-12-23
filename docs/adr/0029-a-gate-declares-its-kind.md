# A gate declares its kind, and each method serves the kinds it can

Status: decided by the owner, 2026-12-22, in the Idea phase of the change `gate-link`. The change `gate-link` builds it. It supersedes points 2, 3 and 4 of ADR 0009 for gates.

**Context.** ADR 0009 lets a workflow list the methods of a gate by name, `command` and `annotate`, and refuses an answer through a method that the gate does not list. The viewer is to answer gates, and the Pane is to answer them later, and the owner wants the gate system to be modular. With methods listed by name, every new method means an edit of every workflow, and a form gate needs a method of its own too. The reason ADR 0009 gave for its list was that an author must be able to require that a person sees the artifact before a review is approved. This decision binds the gate form of `workflow.json`, its schema, the answer path of the kernel and every method. The drivers, in order, are: a new method edits no workflow; the command line stays a way out of every gate; one check of every answer in the kernel; and the gate itself says what it is about, so that the viewer and `loom status` can show it, and a later kind such as a grant declares what it needs.

## Decided

1. **A gate declares its kind:** `choice`, `review` or `form`. A choice takes one of the gate's answers and a comment. A review also shows artifacts, and may take comments on their passages. A form also takes typed fields, which the step after the gate reads with the answer.
2. **A gate declares what it shows,** the artifacts that a person sees before an answer, and a review gate names the page module that serves comments on passages.
3. **Each method serves the kinds it can, and the gate lists no methods.** The command line and the viewer serve every kind. The page of a module serves a review. The kernel checks every answer against the kind, whatever the method, and the journal names the method.
4. **The name `grant` is kept for a later kind,** which the gateway of milestone 5 will check.

## Considered

- **List methods by name, as ADR 0009 does, with a method `viewer`.** Rejected: each new method edits every workflow, and the list grows with each method and each kind. This fails the first driver.
- **The kernel infers the kind from what a gate carries:** artifacts mean a review, fields mean a form, nothing means a choice. Rejected: the gate then does not say what it is about, and a later kind such as a grant has no mark to infer from and cannot be told from a choice. This fails the fourth driver.
- **Each method checks the answers that it takes.** Rejected: the rules of a gate are then written once for each method, and a new method can skip them. This fails the third driver.

## Consequences

- Good: the viewer, and later the Pane, answers every gate with no edit of a workflow.
- Good: the viewer and `loom status` know what a gate is about from the gate itself.
- Bad: a breaking change of the gate form of `workflow.json`. The three workflows and the schema change, and `loom check` refuses the old `methods` list in a workflow.
- Bad: the kernel still reads the old `methods` list in the topology that a run in flight keeps.
- Bad: an author can no longer require that a person sees the artifact of a review, because the command line answers every kind.
- Confirmation: tests of the manifest refuse an unknown kind and the old `methods` list, and read a gate with no kind as a choice. Tests of the store refuse an answer whose fields do not fit a form, and name the method in the journal. `TestServesGivesTheMethodsOfEachGateKind` in `internal/kernel/answer_gate_test.go` proves which methods serve each kind, and `TestAnswerGateThroughAPageAtAChoiceIsRefused` in the same file proves that the kernel refuses an answer through a method that does not serve the gate's kind (point 3).

## Review when

A method that cannot serve every kind is added, a gate goes to a project role on a team platform, or the grant kind is built.
