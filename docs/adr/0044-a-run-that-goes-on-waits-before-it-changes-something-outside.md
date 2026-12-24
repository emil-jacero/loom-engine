# A run that goes on waits before it changes something outside

Status: that no outside call is made twice, that such a call is refused in a run that goes on, and that the run waits there until a person allows it was decided with the plan of the Towpath thread `playback`, approved by the owner on 2026-12-24. The rest was decided by the agent, 2026-12-24, in that thread, which builds it.

**Context.** A run that goes on from an earlier one does the later steps again. Some of them pushed a branch, opened a pull request or wrote a comment. Nobody wants that twice without having been asked. The gateway knows what a step may do outside, because its grants say so (ADR 0033).

## Decided

1. **The kernel asks before the launch.** A step whose grants hold an act that changes something is not launched in a run that goes on. The run waits at it.
2. **It is shown as a gate,** with the answers `allow` and `abandon`. So the list of the waiting gates, the news, the viewer and `loom answer` need nothing new. In the journal it is `loom.hold` and `loom.allow`, and no answer of the workflow: no step takes it in, and it counts as no visit.
3. **The yes counts for one step in one run,** also when a loop comes back to it.
4. **Each connector says which of its acts only read:** `GET` of `http` and `read` of `github`. When two connectors know an act of one name, both must say it. An act that no connector knows changes something.
5. **A workflow step is asked about as one,** with the acts of all steps inside it.

## Considered

- **Refuse the call in the gateway, in the middle of the launch.** Rejected: the model would have worked for nothing, and the step would have to run twice.
- **Ask only when the earlier run made that very call.** Rejected: a model does not write the same call twice, so a second pull request would look like a new one.
- **Give back the answer of the earlier call.** Rejected: the step may send something else now, and the answer would be a lie.

## Consequences

- Good: nothing can go out before the yes, because the gateway lets a step do only what its grants say.
- Bad: a person is also asked about a step that the earlier run never came to.
- Bad: a grant to read from a host counts as a read. The gateway sees only the host of such a call, because the rest is encrypted. It has no key, and still a page can change something when it is called.
- Bad: with `LOOM_ENGINE=open` a step can reach everything without a grant, and nothing holds it.
- Confirmation: `internal/kernel/hold_test.go`, and `internal/kernel/hold_integration_test.go` with a real push.

## Review when

A connector gets an act that sometimes changes something and sometimes not.
