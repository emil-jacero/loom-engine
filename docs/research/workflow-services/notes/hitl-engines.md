# Human-in-the-loop UIs in workflow engines

Research date: 2026-11-26. Sources were fetched from primary docs on that date unless marked "snippet" (search-result text only, not fetched) or "community" (forum/vendor-unofficial). Vendor claims are vendor claims. Several doc pages show no version; those are marked "no version shown".

## Key question 1: How does a run pause for a person, and who renders the UI?

### Takeaway
Engines fall into three UI models: (a) the engine renders a form from a declared schema (Prefect, Kestra, Airflow, n8n, Windmill's approval page), (b) the engine hands the human to a separate app or a link the workflow generates (Retool, Windmill secret URLs, n8n resume URLs), or (c) the engine provides no UI at all and the team builds one that sends a signal, update, event or HTTP call back (Temporal, Inngest, Restate). No surveyed engine lets a run host an arbitrary service of its own and expose it to the platform UI.

### Cited Findings

**Prefect (v3, docs.prefect.io/v3/develop/pause-resume; fetched via www.prefect.io redirect; no date or version shown)**
- `pause_flow_run` and `suspend_flow_run` take `wait_for_input`, which accepts a built-in type, a `pydantic.BaseModel`, or a `prefect.input.RunInput` subclass - [Prefect pause/resume](https://www.prefect.io/docs/v3/develop/pause-resume)
- Built-in types get an auto-generated model with one field named `value`, which has no help text in the UI. `description` accepts Markdown above the fields; type annotations become a JSON schema used for client-side validation in the UI - [Prefect pause/resume](https://www.prefect.io/docs/v3/develop/pause-resume)
- Resume happens by a user clicking Resume in the UI, or programmatically with `resume_flow_run(flow_run_id, run_input=...)` - [Prefect pause/resume](https://www.prefect.io/docs/v3/develop/pause-resume)
- Custom validators run only after the flow resumes; a failure raises `ValidationError` and fails the run unless caught and re-paused - [Prefect pause/resume](https://www.prefect.io/docs/v3/develop/pause-resume)
- Snippet: `wait_for_input` is described as experimental and may change without notice - [Prefect pause/resume](https://docs.prefect.io/v3/develop/pause-resume) (snippet)
- The pause/suspend page has no timeout or limit for `pause_flow_run`/`suspend_flow_run`. An example passes `suspend_flow_run(timeout=10000)` without explaining it - [Prefect pause/resume](https://www.prefect.io/docs/v3/develop/pause-resume)
- Prefect's docs state that suspension "exits the flow and tears down infrastructure" - [Prefect pause/resume](https://www.prefect.io/docs/v3/develop/pause-resume)

**Windmill (docs at windmill.dev/docs/flows/flow_approval, fetched via www.windmill.dev redirect; no version shown)**
- A script step with "Suspend until approval/resume" enabled pauses the flow until it receives resume or cancel events through secret URLs - [Windmill approval docs](https://www.windmill.dev/docs/flows/flow_approval)
- `wmill.getResumeUrls()` (TS) / `wmill.get_resume_urls()` (Python) generates one URL per required approval; `flowLevel`/`flow_level=True` creates flow-level pre-approvals consumable by later suspend steps - [Windmill approval docs](https://www.windmill.dev/docs/flows/flow_approval)
- Approval page skins: Detailed (default) or Minimal. An arbitrary schema form can be shown on the approval page, but only on Cloud and Enterprise Self-Hosted - [Windmill approval docs](https://www.windmill.dev/docs/flows/flow_approval)
- A step returning resume URLs becomes a self-approvable prompt - [Windmill approval docs](https://www.windmill.dev/docs/flows/flow_approval)
- Windmill's Hub hosts community scripts that email or Slack the resume URL to approvers (snippet, community) - [Windmill Hub](https://hub.windmill.dev/approvals)

**Temporal (docs.temporal.io/design-patterns/approval, page "Last updated 2026-07-29")**
- The approval pattern is a blocking wait with timeout (`condition()` in TS, `workflow.wait_condition()` in Python, `workflow.AwaitWithTimeout()` in Go). The approver's answer arrives via a Signal (e.g. `submitApproval`) carrying a structured payload; a Query (e.g. `getStatus`) reads progress - [Temporal approval pattern](https://docs.temporal.io/design-patterns/approval)
- The page says the pattern "requires an external system to send approval Signals" and that you "need a separate approval interface." Temporal provides no UI - [Temporal approval pattern](https://docs.temporal.io/design-patterns/approval)
- Temporal's AI HITL tutorial models UI button clicks as signals sent by a Temporal Client (snippet, learn.temporal.io) - [Temporal HITL tutorial](https://learn.temporal.io/tutorials/ai/building-durable-ai-applications/human-in-the-loop/)

**Argo Workflows (intermediate parameters; argo-workflows.readthedocs.io/en/latest/intermediate-inputs/; no version shown on fetched page; search snippet says v3.4+)**
- A `suspend` node pauses the workflow, and "user will be able to update parameters using fields type text or dropdown." Dropdown from a static `enum` or from a prior step's JSON output with an `enum` key; any string output is rendered as a text field - [Argo intermediate inputs](https://argo-workflows.readthedocs.io/en/latest/intermediate-inputs/)
- The suspended node must declare the same parameters in `inputs.parameters` and `outputs.parameters`, with `valueFrom.supplied: {}`; downstream steps read `<SUSPENDED_NODE>.outputs.parameters.<NAME>` - [Argo intermediate inputs](https://argo-workflows.readthedocs.io/en/latest/intermediate-inputs/)
- Resume via CLI `argo resume`, the API, or the UI (snippet only; the fetched page does not cover resume) - [Argo suspending walkthrough](https://argo-workflows.readthedocs.io/en/release-3.5/walk-through/suspending/) (snippet)

**Apache Airflow HITL (added in 3.1; docs for 3.1.1 and 3.4.0; airflow.apache.org)**
- Operators: `HITLEntryOperator` (free-form `params`), `HITLOperator` (choose `options`, `multiple=True` allowed), `ApprovalOperator` (approve/reject only), `HITLBranchOperator` (choose downstream task) - [Airflow HITL 3.1.1](https://airflow.apache.org/docs/apache-airflow/3.1.1/tutorial/hitl.html)
- Responses are given in the Airflow UI, in the task's "Required Actions" tab in the details panel - [Airflow HITL 3.1.1](https://airflow.apache.org/docs/apache-airflow/3.1.1/tutorial/hitl.html)
- Downstream tasks read responses via XCom (e.g. `ti.xcom_pull(task_ids=...)["chosen_options"]`, `["params_input"]`) - [Airflow HITL 3.4.0](https://airflow.apache.org/docs/apache-airflow/3.4.0/tutorial/hitl.html)
- Notifiers are a `notifiers` list; each gets `notify(self, context)`. `HITLOperator.generate_link_to_ui_from_context` builds a direct link to the response page - [Airflow HITL 3.1.1](https://airflow.apache.org/docs/apache-airflow/3.1.1/tutorial/hitl.html)

**Kestra (Pause task, io.kestra.plugin.core.flow.Pause; docs at kestra.io/docs/how-to-guides/pause-resume; no version shown)**
- The Pause task holds downstream tasks until resumed: "the Log task will run only once the workflow has been resumed" - [Kestra pause how-to](https://kestra.io/docs/how-to-guides/pause-resume)
- `onResume` declares input fields (example: `BOOL approved` default `true`, `STRING reason`, each with `description`). Clicking Resume prompts the user for these values; downstream tasks read `outputs.<task>.onResume.<field>` - [Kestra pause how-to](https://kestra.io/docs/how-to-guides/pause-resume)
- Resume via the Overview tab Resume button, bulk Resume on the Executions page, or the API (snippet names `POST /api/v1/executions/{id}/resume`; the fetched page does not document the endpoint) - [Kestra pause plugin](https://kestra.io/plugins/core/flow/io.kestra.plugin.core.flow.Pause) (snippet)
- EE `HumanTask` restricts who can resume by username or RBAC group (snippet; EE page not fetched) - [Kestra HumanTask EE](https://kestra.io/plugins/core/flow-ee/io.kestra.plugin.ee.flow.humantask) (snippet)

**Inngest (step.waitForEvent; inngest.com/docs/features/inngest-functions/steps-workflows/wait-for-event; no version shown; docs mix TS SDK v3 and v4)**
- A function waits for an event matching `match` (e.g. `"data.invoiceId"`) or `if` (CEL-style expression), up to a timeout. Inngest has no UI; the matching event is sent by the app - [Inngest waitForEvent](https://www.inngest.com/docs/features/inngest-functions/steps-workflows/wait-for-event)
- Returns the event, or `null` (TS/Python) or `step.ErrEventNotReceived` (Go) on timeout - [Inngest waitForEvent](https://www.inngest.com/docs/features/inngest-functions/steps-workflows/wait-for-event)
- Only events sent after the wait starts count; an earlier matching event does not resume it - [Inngest waitForEvent](https://www.inngest.com/docs/features/inngest-functions/steps-workflows/wait-for-event)
- A losing `waitForEvent` inside `group.parallel()` race is not cancelled and keeps the run Running until its timeout (snippet, TS v4 reference) - [Inngest step.waitForEvent reference](https://www.inngest.com/docs/reference/functions/step-wait-for-event) (snippet)
- `step.waitForSignal()` exists for 1:1 resumption and is marked experimental (snippet) - [Inngest waitForSignal](https://www.inngest.com/docs/reference/typescript/v4/functions/step-wait-for-signal) (snippet)

**Restate (awakeables; docs.restate.dev/develop/ts/awakeables; no version shown)**
- `ctx.awakeable()` returns `{ id, promise }`. The ID is passed to an external system, which resolves it by HTTP (`POST /restate/awakeables/<id>/resolve`) or by `ctx.resolveAwakeable(id, value)`. Rejection via `/reject` or `ctx.rejectAwakeable` throws a terminal error in the waiting handler - [Restate awakeables](https://docs.restate.dev/develop/ts/awakeables)
- Restate provides no UI. The awakeable is a callback/task-token: the team builds the UI that sends the HTTP call (Restate "Signals and external events" page; the awakeable is described as "similar to a task token") - [Restate awakeables](https://docs.restate.dev/develop/ts/awakeables)

**GitHub Actions environment approvals (docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments; current docs)**
- "Enter up to 6 people or teams." "Only one of the required reviewers needs to approve the job for it to proceed." Optional "Prevent self-review" checkbox - [GitHub manage environments](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments)
- Environment secrets are available "after any configured rules (for example, required reviewers) pass" - [GitHub manage environments](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments)
- The approval UI is GitHub's built-in approve/reject; no custom form (fetched page describes configuration controls only) - [GitHub manage environments](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments)
- Plans: Free users "can only configure environments for public repositories"; Team and Pro can use private repositories - [GitHub manage environments](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments)

**n8n (Wait node; docs.n8n.io/integrations/builtin/core-nodes/n8n-nodes-base.wait/; no version shown)**
- Four resume modes: After Time Interval, At Specified Time, On Webhook Call, On Form Submitted - [n8n Wait node](https://docs.n8n.io/integrations/builtin/core-nodes/n8n-nodes-base.wait/)
- `$execution.resumeUrl` is "unique to each execution." Webhook resume auth options: Basic, Header, JWT, or None - [n8n Wait node](https://docs.n8n.io/integrations/builtin/core-nodes/n8n-nodes-base.wait/)
- Optional "Limit Wait Time" auto-resumes after an interval for webhook and form modes. Waits under 65 seconds do not offload execution data to the database - [n8n Wait node](https://docs.n8n.io/integrations/builtin/core-nodes/n8n-nodes-base.wait/)
- Partial executions change `$resumeWebhookUrl`; the node that sends the URL must run in the same execution as the Wait node - [n8n Wait node](https://docs.n8n.io/integrations/builtin/core-nodes/n8n-nodes-base.wait/)
- Community reports: a form resume inside a sub-workflow may not show its form link (community) - [n8n community thread](https://community.n8n.io/t/wait-node-with-form-trigger-is-not-when-we-have-the-node-in-sub-workflows-or-in-webhook-workflows-which-gets-triggered-from-main-workflow/285482) (community)

**Retool Workflows (User Task block; docs.retool.com/workflows/guides/user-tasks; current docs, © 2026)**
- The User Task block "pauses a workflow and creates a user task." The run resumes only after a user submits the task in a Retool app; tasks go `pending` to `submitted` - [Retool user tasks](https://docs.retool.com/workflows/guides/user-tasks)
- Task Context is passed to the app and read as `context.result.data`. "Complete User Task" with a Task Output returns `output` to the workflow, which can branch on it - [Retool user tasks](https://docs.retool.com/workflows/guides/user-tasks)
- Each task has a `taskURL` deep link with the task ID as a URL parameter, usable in notifications - [Retool user tasks](https://docs.retool.com/workflows/guides/user-tasks)
- The Tasks Console cannot action tasks; the app is required - [Retool user tasks](https://docs.retool.com/workflows/guides/user-tasks)
- Early-access community posts described the feature as private beta (community, older) - [Retool community](https://community.retool.com/t/early-access-add-user-driven-steps-tasks-and-approvals-to-automations-in-retool/44541) (community)

### Inferences
- The engines split on who owns the UI. Engine-rendered forms (Prefect, Kestra, Airflow, Windmill approval page, n8n forms) are cheap for the team but limited to the engine's field types and layout. Engine-agnostic callbacks (Temporal signals, Inngest events, Restate awakeables) give full control of the UI but leave it entirely to the team.
- Retool's model (pause, hand off to an app with a deep link, return structured output) is the closest to "present a service through the workflow," but the service is Retool's own app, not a run-hosted one.

### Gaps
- Argo daemon containers, sidecars, and "suspend with a running service" were not searched. Those are the closest to running a service inside a workflow and need a separate search.
- Whether Prefect's `pause_flow_run` keeps infrastructure allocated: the fetched page says suspend tears down infrastructure but says nothing about pause.
- Whether Windmill resume URLs are one-shot: the doc does not say.

## Key question 2: Does a process run during the wait?

### Takeaway
Durable engines (Temporal, Restate, Inngest, Airflow 3.3+, Windmill suspend, Kestra) do not hold the worker during a wait, so waits can outlive processes. Airflow 3.1-3.2 uses trigger-based deferral. Some engines ask the step to keep running (Prefect pause, Retool "pending" tasks are server-side).

### Cited Findings
- Airflow 3.1-3.2: HITL tasks use the older trigger-based deferral. Airflow 3.3+: a waiting HITL task uses a scheduler-managed `awaiting_input` state; it "holds neither a worker slot nor the triggerer" - [Airflow HITL 3.4.0](https://airflow.apache.org/docs/apache-airflow/3.4.0/tutorial/hitl.html)
- Inngest resumes "without keeping your function process running while it waits" - [Inngest waitForEvent](https://www.inngest.com/docs/features/inngest-functions/steps-workflows/wait-for-event)
- Restate: a suspended handler can be suspended and resumed when the next result arrives, but "can" is not "always"; the page does not say whether a handler is ever held in memory. Awakeables "survive retries and process restarts" - [Restate awakeables](https://docs.restate.dev/develop/ts/awakeables)
- Prefect suspend: "exits the flow and tears down infrastructure." Prefect pause: process behavior not stated - [Prefect pause/resume](https://www.prefect.io/docs/v3/develop/pause-resume)
- Temporal: the workflow blocks on a condition with timeout (durable, state in Event History). The page does not state the process model explicitly - [Temporal approval pattern](https://docs.temporal.io/design-patterns/approval)
- n8n: waits under 65 seconds keep execution data in memory and do not offload it to the database; longer waits offload it - [n8n Wait node](https://docs.n8n.io/integrations/builtin/core-nodes/n8n-nodes-base.wait/)

### Inferences
- A wait that survives a kernel restart needs the engine to persist the wait state (Temporal history, Restate journal, Inngest step state, Airflow scheduler state). Engines that describe waits as "suspend" or "awaiting_input" imply this; the docs for Prefect pause and Argo do not state it clearly.

### Gaps
- Argo suspend persistence across controller restart: not verified.
- Maximum wait duration per engine: Temporal Event History and timer limits found (see Q5); Inngest's maximum timeout not stated; Restate and Windmill not stated.

## Key question 3: How is the person authenticated?

### Takeaway
Most engines authenticate the human through the engine's own login or the platform's identity. Capability-URL engines (Windmill secret URLs, Restate awakeable IDs, Inngest event keys, n8n resume URLs) authenticate by possession of the URL or key, and the docs say so.

### Cited Findings
- Windmill: "Anyone holding a secret URL can resume or cancel the step"; "holding the URL is the authorization." Options to require login, disable self-approval, and group checks are "not enforced on secret URLs" and are Cloud/Enterprise features. The docs warn that Slack and Teams buttons resume through the secret URL - [Windmill approval docs](https://www.windmill.dev/docs/flows/flow_approval)
- Airflow: `assigned_users` lists user IDs and names; "ONLY the users within this list will be allowed to respond." Authorization beyond this list is not described - [Airflow HITL 3.1.1](https://airflow.apache.org/docs/apache-airflow/3.1.1/tutorial/hitl.html)
- Kestra: the Pause task records `resumed.by` (username or service account name) from the UI, API, or an App. RBAC restriction exists only in EE HumanTask (snippet) - [Kestra pause how-to](https://kestra.io/docs/how-to-guides/pause-resume)
- Retool: "If unset, any user in the organization can view and action the user task." Assignments can be users or permission groups, and assigned groups need use access to the app - [Retool user tasks](https://docs.retool.com/workflows/guides/user-tasks)
- GitHub: reviewers must be people or teams with at least read access (snippet, older docs) - [GitHub manage environments](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments) (snippet)
- Restate: the awakeable ID is the capability; external systems "resolve or reject it through Restate, similar to a task token" - [Restate awakeables](https://docs.restate.dev/develop/ts/awakeables)
- Prefect: the docs do not cover auth for resume beyond the Prefect UI and API - [Prefect pause/resume](https://www.prefect.io/docs/v3/develop/pause-resume)
- Argo: resume RBAC not covered in the fetched page - [Argo intermediate inputs](https://argo-workflows.readthedocs.io/en/latest/intermediate-inputs/)
- n8n: webhook resume supports Basic, Header, JWT, or None. Form hosting and form authentication are not documented - [n8n Wait node](https://docs.n8n.io/integrations/builtin/core-nodes/n8n-nodes-base.wait/)

### Inferences
- A custom UI that uses capability URLs or task tokens inherits the security of the URL: whoever holds it can act. Any generic design must treat the callback token as a bearer credential, scoped to one wait and one run.

### Gaps
- Kestra resume API authentication and RBAC beyond EE HumanTask.
- Argo resume authorization.
- n8n form-link access control.
- Windmill: whether the secret URL is single-use (not documented).

## Key question 4: What does a custom UI need to return?

### Takeaway
Every engine needs the UI to send back an identifier (run ID, awakeable ID, execution ID, resume URL, or event match key) and a payload the workflow reads. Engines with schema-based forms validate the payload on the client side (Prefect JSON schema) or the server side (Argo, Kestra declared fields).

### Cited Findings
- Restate: the external system calls `POST /restate/awakeables/<id>/resolve` with a JSON body, or `/reject` with `text/plain`. A rejection throws a terminal error in the waiter - [Restate awakeables](https://docs.restate.dev/develop/ts/awakeables)
- Temporal: the UI sends a Signal with a structured object (approver, decision, comments, timestamp) to the workflow ID. The page warns that signals may be duplicated, so use idempotency keys; a signal arriving after timeout must be handled in the timeout path - [Temporal approval pattern](https://docs.temporal.io/design-patterns/approval)
- Inngest: the UI sends an event with the name and match key (e.g. `data.invoiceId`) after the wait starts. Only events sent after the wait starts count - [Inngest waitForEvent](https://www.inngest.com/docs/features/inngest-functions/steps-workflows/wait-for-event)
- Windmill: the resume payload is available as `resume`, `resumes`, `approvers`; a deny reason is read as `resume.error.reason` - [Windmill approval docs](https://www.windmill.dev/docs/flows/flow_approval)
- Prefect: a resume with a built-in type must be a dict keyed by `value`, e.g. `{"value": "Alice"}`; validators fail after resume - [Prefect pause/resume](https://www.prefect.io/docs/v3/develop/pause-resume)
- Airflow: the response is stored and read via XCom; `HITLBranchOperator` uses the response to pick a downstream path - [Airflow HITL 3.4.0](https://airflow.apache.org/docs/apache-airflow/3.4.0/tutorial/hitl.html)
- Retool: "Complete User Task" with Task Output is saved to `output` and returned to the workflow - [Retool user tasks](https://docs.retool.com/workflows/guides/user-tasks)
- n8n: the resume request body is read via Raw Body or the form's fields - [n8n Wait node](https://docs.n8n.io/integrations/builtin/core-nodes/n8n-nodes-base.wait/)

### Inferences
- A generic "service-backed UI" would need a standard contract: a resume/callback token scoped to one wait, a declared payload schema, and an idempotency key. Restate's awakeable and Windmill's resume URL are closest to that shape.

### Gaps
- Kestra's exact resume API payload format.
- Argo's resume payload format.

## Key question 5: Limits, lifetimes, costs and security

### Takeaway
Exact limits were found for Temporal and Inngest in part, Windmill and Retool in part, and GitHub for reviewers. Most engines do not state a maximum wait duration. A 30-day approval timeout was found only in a search snippet and was not confirmed on the fetched GitHub page.

### Cited Findings
- Temporal Cloud limits (last updated 2026-11-19): Event History max 51,200 events or 50 MB per execution; in-flight Updates 10 per execution; total Updates in history 2,000; total Signals 10,000 per execution, after which no more are processed; sustained Signal rate about 5 per second or fewer; 2,000 incomplete activities, signals, child workflows, or cancellation requests per execution; timer duration max 100 years - [Temporal Cloud limits](https://docs.temporal.io/cloud/limits)
- Temporal self-hosted limits: not stated on the cloud limits page. The Updates page confirms that concurrency limits exist for Cloud and Self-Hosted without numbers - [Temporal message passing](https://docs.temporal.io/encyclopedia/application-message-passing)
- Temporal approval pattern: "Set reasonable timeouts"; without one, the workflow "waits indefinitely." History grows with large payloads - [Temporal approval pattern](https://docs.temporal.io/design-patterns/approval)
- Inngest: no numeric maximum for `waitForEvent` on the feature page; "Check the current platform limits when choosing a timeout." The step runtime limit is "a separate setting from a durable wait." No pricing on the page - [Inngest waitForEvent](https://www.inngest.com/docs/features/inngest-functions/steps-workflows/wait-for-event)
- Airflow 3.3+: the response-timeout sweep is run by the scheduler. Timeouts use `execution_timeout` and `defaults` - [Airflow HITL 3.4.0](https://airflow.apache.org/docs/apache-airflow/3.4.0/tutorial/hitl.html), [Airflow HITL 3.1.1](https://airflow.apache.org/docs/apache-airflow/3.1.1/tutorial/hitl.html)
- Kestra: without a delay or timeout, the execution waits indefinitely (search snippet, not in fetched page) - [Kestra Pause plugin](https://kestra.io/plugins/core/flow/io.kestra.plugin.core.flow.Pause) (snippet)
- Retool: Expiry Time in days, decimals allowed (e.g. `1.5`); unset means no expiry; expired tasks get status `expired`. API task management is "on the Enterprise plan." Self-hosted task data is stored in the deployment's Postgres - [Retool user tasks](https://docs.retool.com/workflows/guides/user-tasks)
- GitHub: up to 6 reviewers; wait timer is 1 to 43,200 minutes (30 days) for the wait timer, a separate feature. The fetched page does not state an approval timeout. The "fails after 30 days without approval" claim is from a search snippet only and is unconfirmed - [GitHub manage environments](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments) (fetched); [GitHub deployments reference](https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments) (snippet)
- Restate: awakeable has no built-in timeout; combine with a durable timer. Awakeable retention is not stated; the 24-hour default applies to workflow promises - [Restate awakeables](https://docs.restate.dev/develop/ts/awakeables)
- Windmill: without a timeout, the flow "stays suspended indefinitely"; a timeout can fail the flow or, with "Continue on disapproval/timeout," continue with `SuspendedTimedOut` - [Windmill approval docs](https://www.windmill.dev/docs/flows/flow_approval)
- Prefect: no timeout limit stated for pause/suspend; `receive_input` raises `TimeoutError` at its timeout (runtime input, not the pause) - [Prefect pause/resume](https://www.prefect.io/docs/v3/develop/pause-resume)
- Inngest does not state pricing or plan limits on the feature page - [Inngest waitForEvent](https://www.inngest.com/docs/features/inngest-functions/steps-workflows/wait-for-event)

### Inferences
- The durable-wait promise (days-long waits surviving restarts) is plausible for Temporal, Restate, Inngest, Airflow 3.3+ and Windmill, but only Temporal publishes hard history limits. Those limits bound how many signals, updates, and events a single long wait can accept.
- Capability URLs (Windmill, Restate, n8n) have no caller identity, so any security property (single-use, expiry) must be designed by the platform, not assumed from the engine.

### Gaps
- Restate and Inngest maximum wait durations.
- Windmill resume URL expiry and single-use.
- Argo and Kestra limits.
- Costs for all engines except Retool's plan notes.

## Relevance to the question: can a workflow run a service and present it through the platform?

### Takeaway
None of the surveyed engines runs a workflow-owned service (an annotation tool, an app preview, a dashboard) and exposes it through a platform UI. Every engine decouples the wait from the UI: the engine owns the wait state, and the UI is either engine-rendered, a linked app, or an external callback. The gap that matters for the user's idea is the service-hosting part, which none of these engines covers.

### Inferences
- The durable part (wait, resume, timeout) is well covered by Temporal, Restate, Inngest, Windmill, and Airflow 3.3+. Hosting a service for the wait is the piece that needs a different mechanism.
- A generic design would likely separate (1) a durable wait primitive with a bearer-style resume token, (2) a service handle that the platform proxies, and (3) a schema for the response. Windmill's approval page and Restate's awakeable are the nearest prior art.
- Argo's daemon containers and sidecars (not searched) are the most likely prior art for running a service alongside a workflow step, and should be researched next.

### Gaps
- Argo daemon containers and sidecars.
- Any engine that proxies a service in a run to a platform UI.
