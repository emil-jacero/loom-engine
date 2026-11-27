# Fact check: hitl-engines.md

Checked on 2026-11-26 against the cited sources, and Prefect's source code on GitHub. The claims were picked for the question: can a durable workflow, whose waits hold no process, run services and present them to a platform, and how? Lifetimes, what holds a process, how a caller is reached and authenticated, and security limits come first.

## Claims

### 1. "No surveyed engine lets a run host an arbitrary service of its own and expose it to the platform UI" (Q1 takeaway, and the closing section)

- Verdict: overstated.
- Correct fact: the second half holds for the surveyed engines. The first half does not hold in general. Argo Workflows runs daemon containers in the background while the workflow goes on, for example a database or a test fixture. GitHub Actions runs service containers for a job. Neither exposes the service to the engine's UI. Each ties the service to a scope of the run (a template, a job), not to a durable wait. The note lists Argo daemons only as a gap.
- Sources: https://argo-workflows.readthedocs.io/en/latest/walk-through/daemon-containers/ , https://docs.github.com/en/enterprise-server@3.8/actions/using-containerized-services/about-service-containers

### 2. Prefect suspend "exits the flow and tears down infrastructure"

- Verdict: confirmed, with conditions the note leaves out.
- Correct fact: the docs page has the phrase. The `suspend_flow_run` docstring adds: the flow keeps running until the next task is orchestrated, then exits. Tasks that already started run to completion. On resume, the flow run is rescheduled. Suspend needs a deployment and results configured with `persist_result`. The default timeout is none.
- Sources: https://www.prefect.io/docs/v3/develop/pause-resume , https://github.com/PrefectHQ/prefect/blob/main/src/prefect/flow_runs.py

### 3. Prefect pause: "process behavior not stated", and "no timeout or limit for pause_flow_run"

- Verdict: wrong. The docs page is silent, but the source states both.
- Correct fact: `pause_flow_run` "Pauses the current flow run by blocking execution until resumed." It polls for resume every 10 seconds (`poll_interval`). Its `timeout` defaults to 3600 seconds and fails the flow run when no resume comes. So a pause holds the process and its infrastructure; only suspend releases them. The Q2 takeaway ("Prefect pause asks the step to keep running") is right in substance but had no source.
- Source: https://github.com/PrefectHQ/prefect/blob/main/src/prefect/flow_runs.py

### 4. Prefect `wait_for_input` "is described as experimental" (snippet)

- Verdict: unsupported.
- Correct fact: the fetched docs page does not say it is experimental. Drop the claim or find a current source.
- Source: https://www.prefect.io/docs/v3/develop/pause-resume

### 5. Airflow 3.3+ waiting HITL task "holds neither a worker slot nor the triggerer"

- Verdict: confirmed.
- Correct fact: from 3.3 a HITL task waits in a scheduler-managed `awaiting_input` state. It holds no worker slot, no triggerer and no pool slot, so the triggerer can scale to zero. 3.1 and 3.2 use trigger-based deferral. The scheduler's response-timeout sweep enforces `response_timeout`; it does not run under `airflow dags test`, so a parked task there waits indefinitely.
- Source: https://airflow.apache.org/docs/apache-airflow/3.4.0/tutorial/hitl.html

### 6. Inngest resumes "without keeping your function process running while it waits"

- Verdict: confirmed.
- Correct fact: as quoted. No maximum wait is stated; the page points to platform limits, and the running-step limit is separate from a durable wait. Only events sent after the wait starts count.
- Source: https://www.inngest.com/docs/features/inngest-functions/steps-workflows/wait-for-event

### 7. Restate awakeables survive restarts; the awakeable ID is the capability; "the 24-hour default applies to workflow promises"

- Verdict: first two confirmed; the 24-hour part is wrong as worded.
- Correct fact: once an invocation has nothing to do, "Restate can suspend it and resume it when the next result arrives." Signals, awakeables and workflow promises "survive retries and process restarts." The awakeable is "similar to a task token." The 24-hour default is how long the other handlers of a workflow stay callable after its run handler completes. It is configurable, and it is not a lifetime of a promise or an awakeable.
- Source: https://docs.restate.dev/develop/ts/awakeables

### 8. Windmill: "holding the URL is the authorization"; login and group options are not enforced on secret URLs

- Verdict: confirmed, with one nuance.
- Correct fact: approval happens "by and solely by the recipients of the secret URLs." The options Require logged in, Require group and Disable self-approval apply to signed-in users on the approval page, not to secret URLs. Slack and Teams buttons resume through the secret URL, so "anyone who can see the message in the channel can approve or reject the step." Custom permissions and the approval form are Cloud and Enterprise Self-Hosted only. A flow timeout abandons the approval even with "continue on disapproval/timeout" set. The page does not say whether URLs are single-use or expire.
- Source: https://www.windmill.dev/docs/flows/flow_approval

### 9. Q2 takeaway: Windmill suspend and Kestra "do not hold the worker during a wait"; Retool pending tasks "are server-side"

- Verdict: unsupported.
- Correct fact: the Windmill approval page says the flow "remains suspended" and does not say whether a worker is held. A Windmill blog post says a suspended workflow-as-code run releases its worker, but that is a different feature and was not checked on an official page. No cited Kestra source states the process model. Retool says only that "no further blocks along the control flow run until the task is actioned"; it does not say what compute is held.
- Sources: https://www.windmill.dev/docs/flows/flow_approval , https://docs.retool.com/workflows/guides/user-tasks

### 10. n8n: waits under 65 seconds do not offload to the database; webhook resume auth is Basic, Header, JWT or None

- Verdict: confirmed, and it bears on process lifetime.
- Correct fact: under 65 seconds the execution keeps running in the n8n process and resumes after the interval; longer waits offload execution data to the database. `$execution.resumeUrl` is unique to each execution. Auth options apply to On Webhook Call. The On Form Submitted mode lists no auth setting.
- Source: https://docs.n8n.io/integrations/builtin/core-nodes/n8n-nodes-base.wait/

### 11. Temporal Cloud limits

- Verdict: confirmed, except one item.
- Correct fact: page last updated 2026-11-19. Event History is limited to 51,200 events or 50 MB. Up to 10,000 Signals per execution. 10 in-flight Updates and 2,000 total Updates in history. 2,000 incomplete Activities, Signals or Child Workflows. Timer maximum 100 years in Temporal Cloud. The "sustained Signal rate about 5 per second" was not seen in the fetched text; treat it as not verified.
- Source: https://docs.temporal.io/cloud/limits

### 12. Temporal approval needs "a separate approval interface"; the page "does not state the process model"

- Verdict: confirmed.
- Correct fact: "The pattern requires an external system to send approval Signals, which means you need a separate approval interface." "Without a timeout, the Workflow waits indefinitely." Signals may be duplicated, so use idempotency keys. The page says nothing about workers during the wait. See Missing for where Temporal states the process model.
- Source: https://docs.temporal.io/design-patterns/approval

### 13. GitHub environments: up to 6 reviewers; secrets only after rules pass; wait timer "1 to 43,200 minutes" on the fetched page

- Verdict: first two confirmed; the wait timer range is unsupported by the cited page.
- Correct fact: "Enter up to 6 people or teams." One approval suffices. Environment secrets are available "only after any configured rules (for example, required reviewers) pass." The fetched page gives no wait timer range and no approval timeout; the note cites it for the range.
- Source: https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments

### 14. Retool: "If unset, any user in the organization can view and action the user task"

- Verdict: confirmed.
- Correct fact: as quoted. Unset expiry means no expiry. The Tasks Console cannot action tasks. API task management is on the Enterprise plan.
- Source: https://docs.retool.com/workflows/guides/user-tasks

## Missing

- **Argo daemon containers are the nearest prior art, and their lifetime is the template scope.** "The daemons will be automatically destroyed when the workflow exits the template scope" where they were started. They can persist across several steps or the whole workflow. Other steps reach a daemon by `{{steps.<name>.ip}}` (`tasks` in a DAG). If a daemon dies, the template and the workflow fail. A daemon with a `retryStrategy` that never becomes ready can keep the workflow `Running` until `activeDeadlineSeconds`. So a daemon holds a pod for as long as its scope runs: it cannot outlive its template, and it does not fit a wait that holds no process. Source: https://argo-workflows.readthedocs.io/en/latest/walk-through/daemon-containers/
- **GitHub Actions service containers live for one job.** GitHub creates a fresh container per service and destroys it when the job completes. Only steps in the same job reach it, by Docker bridge network or `localhost:<port>`. Hosted runners must be Ubuntu; self-hosted runners need Linux and Docker. Source: https://docs.github.com/en/enterprise-server@3.8/actions/using-containerized-services/about-service-containers
- **Dagger services are reference-counted, which matters because Loom v1 runs on Dagger.** "Services start when first needed." Clients that request the same service share one instance. "Services stop when nothing references them anymore." Module services are reached from the host by tunnelling their ports to the local machine (`dagger start web`, then `localhost`). The page (1.0-beta) does not say whether a service outlives the session or call that started it. So a Dagger service is bound to a live Dagger session, not to a durable wait. Source: https://docs.dagger.io/next/using-dagger/services
- **Restate's ingress has no built-in caller authentication.** The ingress port, which also serves `/restate/awakeables/<id>/resolve`, "Should sit behind a reverse proxy that handles authentication" (bearer tokens, API keys or mTLS). Headers that reach Restate are stored in the journal and forwarded to the service, so the proxy must strip auth headers. The admin port must be limited to trusted operators by network controls. Built-in auth exists only on Restate Cloud. Restate signs its own requests to services with an ED25519 key, which the SDK verifies. So the awakeable ID is a bearer credential with no second check unless the platform adds one. Sources: https://docs.restate.dev/server/security , https://docs.restate.dev/operate/security
- **Every Restate service is public by default.** "Every service is by default reachable via HTTP requests to the ingress," unless it is marked private in its service configuration. Source: https://docs.restate.dev/operate/security
- **Temporal does not hold a workflow in a fixed process.** Sticky execution routes Workflow Tasks to the worker that last ran the execution, as a cache. If the worker does not pick a sticky task up within about 5 seconds by default, the task goes back to the normal queue. An evicted or lost execution is rebuilt by replaying its history on any worker. So a waiting workflow can lose its process at any time, and any in-process service would die with the cache entry. Source: https://docs.temporal.io/sticky-execution (search summary; not fetched in full)

## Bearing on the question

Two groups of engines exist. Durable engines release the process during a wait (Airflow 3.3+, Inngest, Restate, Prefect suspend, Temporal by replay). Service-hosting engines tie a service to a running scope (Argo daemons, GitHub service containers, Dagger services). No source shows one engine doing both. A service that must stay reachable during a durable wait therefore needs its own lifetime, outside the step process, with a platform-side proxy and an auth check in front of any resume token.
