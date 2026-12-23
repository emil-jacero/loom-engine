# The viewer's token stays in the tab of the run page

Status: decided by the owner, 2026-12-23, in verify of the change `gate-link` (the answers to F233 and F234, and to F270). The change `gate-link` builds it. It supersedes point 2 of ADR 0023 for how the token is carried and which requests need it.

**Context.** ADR 0023 has the viewer on a non-loopback address print a URL with a random token and refuse every request without it. The first build kept the token in a cookie. A cookie is not scoped by port, so the review page that the viewer opens on another port of the same host got the token (CWE-200, found in verify pass 1), and a plain form post from another site could start pages (CWE-352). This decision binds the server of `loom view` and the run page. The drivers, in order, are: no page on another port gets the token, a request from another site gets nothing done, and the token stays out of the address bar, the later history entries and the logs, while the person opens one printed URL. The first visit to that URL stays in the browser's history, an accepted risk (see Consequences).

## Decided

1. **On an address that is not loopback, the token is checked only for routes under `/api/`.** A request carries it in the header `Authorization: Bearer <token>` or in `?token=`, and the viewer answers 401 without it.
2. **The page files hold no run data and need no token.**
3. **The viewer sets no cookie and reads none.**
4. **The run page keeps the token in the session storage of its tab, and takes `?token=` off the address bar.** The token then is in the address bar and in no later history entry. It sends the token in the header, and in the query only for the stream of a run, which a browser opens with no header. On a 401 it shows a message that says to open the URL that `loom view` printed.

## Considered

- **A cookie with the token, as the first build did.** Rejected: a cookie is not scoped by port, so a review page on another port gets the token, and a form post from another site carries it. This fails the first two drivers.
- **The token in the query of every request.** Rejected: it stays in the address bar, the later history entries and the logs of each request, while the header keeps it out of the URL of a route. This fails the third driver.

## Consequences

- Good: a page on another port of the host sees no token, and a request from another site carries none.
- Good: the run page needs no login step, as the URL that `loom view` printed is all it needs.
- Bad: the token is in the printed URL and in the query of a stream, so whoever sees the URL has full access, as in ADR 0023.
- Bad: the first visit to the printed URL stays in the browser's history, and in its synced history where the browser syncs it. Taking `?token=` off the address bar cannot undo that. The risk is accepted while that `loom view` runs, as the token lives only as long as the viewer.
- Bad: a second tab of the viewer needs the full URL again, as session storage is not shared between tabs.
- Confirmation: `TestACookieIsNoToken`, `TestThePageFilesNeedNoToken` and `TestTheTokenInTheHeaderGetsTheAPIAndSetsNoCookie` in `internal/view/guard_test.go`, and step 10 of `openspec/changes/gate-link/verify-checklist.md`.

## Review when

A second person uses Loom, the viewer gets a login, or it is served behind a proxy that does the checks.
