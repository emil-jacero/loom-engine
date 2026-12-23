# The viewer starts the review page of a gate

Status: decided by the owner, 2026-12-22, in the Idea phase of the change `gate-link`. The change `gate-link` builds it. It amends point 2 of ADR 0020.

**Context.** ADR 0020 says that the viewer may queue a run and runs nothing itself. The owner wants to open the review page of a waiting gate from the viewer, in a new tab. The page is a Dagger service from its module (ADR 0010), with a listener of the process that started it, and it ends with that process. Two processes could start it: the viewer, which the person is in, or `loom serve`, on a request of the viewer. This decision binds the viewer, the page code of the kernel and `loom serve`. The drivers, in order, are: one click from the run to the page, few moving parts for one person, and no stored state for a page.

## Decided

1. **The viewer starts the review page** of a waiting gate on a person's request, through the same kernel function as `loom open`, and gives the page's address to the new tab.
2. **The viewer saves the page's result and stops the page,** as `loom open` does. A page ends when its result is saved, when the viewer stops, and when its run no longer waits at the page's gate (answered another way, abandoned or gone), which the viewer sees within about a second.

## Considered

- **`loom serve` starts the page on a request of the viewer.** Rejected: a page request and its address must be stored and cleaned up, serve must be running, and the tab waits for serve's next poll.

## Consequences

- Good: the review works from the viewer with no other process.
- Bad: the viewer now runs a Dagger process and holds the page's listener, so it is no longer a reader that only queues.
- Bad: the page's port is open on every interface, as ADR 0010 says, and a page opened from another device makes that matter more. The owner accepts it on a trusted network.
- Confirmation: tests of the viewer's API start a stand-in page, save its result and stop it. One integration test starts the stub page module from the viewer.

## Review when

A second person uses Loom, the Pane takes the place of local pages, or Dagger can limit a forwarded port to the loopback address.
