# The kernel filters the tools of every model call

Status: decided by the owner, 2026-11-22. MVP step 3 in `docs/mvp.md`.

**Context.** A role runs on Dagger's agent loop, and Dagger adds 13 tools of its own to every model call. `DangEval` runs code against the Dagger API. Six tools read traces and logs, and the others list skills, artifacts and services. Their definitions are 20 KB, about 5,000 tokens in each call. Dagger has no option that leaves them out, on beta.28 or on its main branch. The owner's view of them (2026-11-22):

- **The log and trace tools** (`ReadLogs`, `ReadTrace`, `FindSpans`) are useful to most agents. A role reads why one of its tool calls failed.
- **The artifact and call-history tools** (`FindArtifacts`, `InspectCall`, `FindCalls`, `LoadTrace`) are very useful.
- **The session tools** (`ListServices`, `Timeout`) help a development role that runs a service in the background.
- **The Dang tools** (`DangCheck`, `DangEval`) help a role that develops tools and steps.
- **The skill tools** (`ListSkills`, `ReadSkill`) are not wanted. A later version of Loom gets a system of its own for guidance.

So some of them will be on by default, and Loom must be able to turn any of them off. The facts below were checked on beta.28 against a local stand-in for the Anthropic API.

## Decided

1. **The kernel runs a proxy for the model API.** Dagger sends its model calls to the address in `ANTHROPIC_BASE_URL`. The Dagger runner sets it to the proxy for each launch, and the proxy passes each call on to the real API.
2. **A step's topology names the tools of Dagger's own that its model gets.** An agent step has `builtin_tools`, a list of names such as `["ReadLogs"]`. An empty list gives none. The proxy takes every other tool of Dagger's out of the request. The tools that the role binds itself always pass.
3. **A step without the list gets the default list.** The Dagger runner holds the default. It is applied when a run starts and is stored with the run's topology, so a run keeps its tools when the default changes. The MVP's default is empty, for two reasons. The research roles' tools are plain functions, so the logs hold nothing that a tool result cannot say. And every tool that is on is part of what the scored round measures. The default is set again when the first development workflow is built, or sooner if a run on a tuning question shows a gain.
4. **Dagger's tools are known by their first letter.** Dagger lowers the first letter of a module function's name, and all 13 of its own tools start with an upper-case letter. So the filter needs no list of names, and a tool that a later Dagger version adds is removed too.
5. **A call to a tool that was not sent fails the launch.** Hiding a tool does not disable it: Dagger ran a hidden tool when the stand-in called it by name. So the proxy does not pass on a reply that calls a tool outside the step's list. Dagger then fails the function, and the kernel counts a failed launch (principle 2) with the tool's name as the reason.
6. **Each launch has its own address.** The address ends in a random token (`…/launch/<token>`). The token tells the proxy which step a call belongs to, and a call without a known token is refused.

## Considered

- **Leave the tools in and tell the role not to use them.** Rejected: it costs 5,000 tokens in every call, and nothing stops a call to `DangEval`.
- **A function with a built-in's name.** It does not replace the built-in. `DangEval` becomes `dangEval`, and both are sent.
- **The role runs its own loop with the `anthropic` package.** The tool list is then exact. Rejected: the model key enters the role's container, it is a new dependency (principle 10), none of Dagger's tools could be turned on, and it leaves the path to stepped turns (milestone 3).
- **One list of all tools in the topology, the role's own too.** Rejected for now: every tool would be named twice, in the role's code and in the topology, and a missing name would remove a tool without an error.
- **A change in Dagger.** An option in Dagger is the better fix, and asking for it is worth doing. The MVP cannot wait for it.

## Consequences

- **About 380 lines of Go** in `internal/kernel/proxy.go`, with the standard library only.
- **The engine must reach the kernel.** Locally the proxy listens on the Docker bridge address, in plain HTTP. `LOOM_PROXY_ADDR` sets another address. An engine on another machine needs a different answer.
- **The model key passes through the kernel.** It is already in the kernel's environment. The proxy adds no key to a call, so a call from elsewhere gains nothing from it.
- **Only the Anthropic API is filtered.** The runner passes no other provider's settings to Dagger. It also runs `dagger` in an empty directory, because Dagger reads model settings from a `.env` file where it runs, and those would go past the proxy. So the model key comes from the kernel's environment only. A provider that is set up in Dagger's own config file is not covered.
- **Without the proxy a launch gets no model key,** so a step cannot call a model unfiltered.
- **The trace tools see one launch.** By their descriptions they read "this session", and each launch has its own Dagger session (ADR 0001). So they show the step that is running. An earlier step or run reaches them only through `LoadTrace`, which needs Dagger Cloud. Loom's own record of earlier steps is the journal.
- **Each tool that is on costs tokens in every call of its step.** The log and trace tools are 8.7 KB, about 2,200 tokens. The artifact and call-history tools are 6.8 KB, about 1,700.
- **A refused call ends the launch after one model call.** The proxy ends the reply with an error, and Dagger does not try again.
- **The tests need a model endpoint.** A stand-in written in Go serves as the real API, so the tests of the filter need no key. The integration test runs the real engine through the proxy.
- **Open, for step 4:** the proxy sees every model call as the model saw it, and Dagger's own `tools()` still lists all 13. So the tool list in the journal has to come from the proxy or from the step's list (principle 5).
- **Checked in step 4 with a real model:** the `scope` step's streamed reply, with thinking, came through the proxy. The proxy's upstream was a local proxy of the owner's in front of the API. The `research` step's calls with tools came through it too, on the three tuning questions. Not checked yet: a refused call.

## Review when

Dagger gets an option to choose its own tools, a second model provider is needed, or the engine runs where it cannot reach the kernel.
