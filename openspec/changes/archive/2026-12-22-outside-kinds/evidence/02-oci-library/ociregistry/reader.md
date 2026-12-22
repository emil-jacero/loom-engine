# Reader finding: cuelabs.dev/go/oci/ociregistry v0.0.0-20260601085548-328ff8e2c943

Read on 2026-12-22. `$C` = `<module cache>/cuelabs.dev/go/oci/ociregistry@v0.0.0-20260601085548-328ff8e2c943`.

## 1. Look-alike names

- No look-alike Go library found that is more popular. One project with the same short name has more stars: `aceeric/ociregistry`, 52 against 41. It describes itself as a pull-only, pull-through caching registry server, not a client library. (https://api.github.com/repos/aceeric/ociregistry, https://api.github.com/repos/cue-labs/oci)
- The import path is the real one: `cuelabs.dev/go/oci` points to https://github.com/cue-labs/oci (https://cuelabs.dev/go/oci/ociregistry?go-get=1). The sheet names https://cue.gerrithub.io/cue-labs/oci as source; that fits a Gerrit review host with GitHub as the public copy, but I did not open it.
- Much more popular projects for the same job have other names: `oras-project/oras` (2538 stars, the CLI), `regclient/regclient` (1998). (GitHub repository search "oci registry client", language Go.)
- Importer counts on pkg.go.dev: unknown (not read).

## 2. Security reports

- `cue-labs/oci` has no `SECURITY.md` at the root (https://raw.githubusercontent.com/cue-labs/oci/main/SECURITY.md gives 404). Private vulnerability reporting is off: `{"enabled": false}` (https://api.github.com/repos/cue-labs/oci/private-vulnerability-reporting). No `cue-labs/.github` repository was found. So the project states no channel of its own. I did not list the repo's `.github/` folder.
- CUE's policy: "Sensitive security-related issues should be reported to security@cuelang.org" (https://github.com/cue-lang/cue/blob/master/SECURITY.md). It does not say that it covers `cue-labs`.
- Who runs it: yes, the CUE people. https://cuelabs.dev/ shows "CUE Labs ... From the team behind CUE ... We build CUE". The GitHub organisation `cue-labs` is named "CUE Labs" with blog https://cue.dev (not GitHub-verified). The source header reads "Copyright 2023 CUE Labs AG" ($C/ociclient/client.go:1).

## 3. Stability of the Go interface

- v0 only, pseudo-versions, no tags (the version list of proxy.golang.org is empty). README: "the API is fairly stable, it's still in v0 currently, so incompatible changes can't be ruled out" ($C/README.md).
- `apidiff` from v0.0.0-20251212221603 to v0.0.0-20261026160121 (latest): root package and `ociclient` show no change; `ociauth` has one formal incompatibility, `Scope.Iter` now returns `iter.Seq[ResourceScope]` (same underlying shape).
- Behaviour change in `ociauth`: commit 328ff8e (2026-06-01), `$DOCKER_CONFIG` now replaces `~/.docker` instead of adding to it (https://github.com/cue-labs/oci/commits/main).
- The latest version needs Go 1.26 (commit 3665ebc, 2026-10-08); the pinned one needs 1.24.
- **The pinned version has read bugs that were fixed later.** It fails with "unknown content length" when a response has no Content-Length ($C/ociclient/client.go, `descriptorFromResponse`). Fixes on 2026-10-26: d03528f (GET), 545c045 (HEAD), f5f7cbd (identity encoding). Also a73a603 (2026-10-08): credential helper stderr is no longer mixed into stdout ($C/ociauth/authfile.go:373-374 has the old code). These arrive only by raising the version above what cuelang.org/go v0.17.1 selects.

## 4. What a direct import adds

Test in a temporary module, GOWORK=off, Go 1.27.5. The base program imports `cuelang.org/go/cue/load` and `mod/modconfig` at v0.17.1; then each library is added and `go mod tidy` run.

| Library | Modules new to the build | Other go.mod effects |
| --- | --- | --- |
| ociregistry (`ociclient`, `ociauth`) | 0 | the `ociregistry` line moves from indirect to direct |
| oras-go v2.7.1 (`registry/remote`, `auth`, `credentials`) | 1: `oras.land/oras-go/v2` | `golang.org/x/sync` 0.21.0 to 0.25.0; `go 1.26` to `1.26.0` |
| go-containerregistry v0.22.1 (`v1/remote`, `authn`, `name`) | 6: go-containerregistry, `docker/cli`, `docker/docker-credential-helpers`, `klauspost/compress`, `sirupsen/logrus`, `golang.org/x/sys` | also an indirect `gotest.tools/v3` line; `x/sync` to 0.22.0 |

For the repo itself (read of `loom-engine/go.mod` only): it has `cuelang.org/go v0.17.1` and `golang.org/x/sys`, but no line for `cuelabs.dev/go/oci/ociregistry` or any `opencontainers` module. So the candidate would add new go.mod lines there (`ociregistry`, and by inference `go-digest` and `image-spec`), though the version of `ociregistry` is already fixed by CUE in the module graph. For go-containerregistry, `x/sys` is already there, so 5 of the 6 are new. I did not run tidy on a copy of the repo.

## 5. Redirects and logins

**Candidate.** It follows redirects with Go's default policy (up to 10): the client sets no `CheckRedirect`.

    httpClient: &http.Client{
        Transport: opts.Transport,
    },                                      // $C/ociclient/client.go, New
    resp, err := c.httpClient.Do(req)       // $C/ociclient/client.go, do

The login is added by the transport, not the client, and is chosen by the host of each hop:

    req = req.Clone(req.Context())          // $C/ociauth/auth.go:123
    r := a.registries[req.URL.Host]         // auth.go:135
    info, err := r.config.EntryForRegistry(r.host)   // auth.go:293

Because the header is set on a clone, Go never carries it to the next hop; a redirect target gets only a login stored for that exact host:port. Tested with two local servers (Basic auth, 307 to another port and to `localhost`): the target received `Authorization=""`.

Limits:
- This holds only if the `Transport` is `ociauth.NewStdTransport`. The default is `http.DefaultTransport`, which sends no login.
- The token `realm` named by the registry is used without a host or scheme check, and the login goes to it: `req.SetBasicAuth(...)` at auth.go:439, the refresh token at auth.go:397-402. A registry (or someone on an `Insecure` connection) can send the stored login to any URL. The token request also follows redirects with Go's default client (auth.go:474); a 307 would resend a refresh-token POST body.
- The host key has no scheme. By my reading, an https to http redirect on the same host:port would send the login in clear text. Not tested.

**Login lookup** (matters for "what docker or podman stored"):
- Read: `$DOCKER_AUTH_CONFIG`, `$DOCKER_CONFIG` or `~/.docker/config.json`, `$XDG_RUNTIME_DIR/containers/auth.json`, and credential helpers (authfile.go:157-185, 252-267).
- Not read: `$REGISTRY_AUTH_FILE`, `~/.config/containers/auth.json`.
- Exact host match (authfile.go:253, 269). From reading, a podman key with a path such as `quay.io/org` is not matched, and Docker Hub's `index.docker.io` key does not match a client made for `registry-1.docker.io` unless the program maps it. Not tested.

## Alternatives, in less depth

**oras-go v2**
- Security: `SECURITY.md` points to https://oras.land/docs/community/reporting_security_concerns; private reporting is on. 16 published advisories since 2026-06, several on credential forwarding and redirects (GHSA-vh4v-2xq2-g5cg, GHSA-jxpm-75mh-9fp7, GHSA-xc97-9f2f-9hrx, GHSA-7gjm-w475-vvhx) (https://github.com/oras-project/oras-go/security/advisories). The sheet's OSV query reports none for v2.7.1. This shows active handling and also a history of such defects.
- Stability: semantic versioning; v2 is stable, v3 is in development on `main` (README). I did not diff the v2 API.
- Redirects: drops `Authorization` when a redirect leaves the origin (`registry/remote/auth/client.go:183-188`), and checks the realm (`client.go:432-433`).
- Login: podman's files are not named in `registry/remote/credentials` (grep for `containers`, `auth.json` found nothing), so the program would have to open podman's file itself.

**go-containerregistry**
- Security: http://g.co/vulnz, answer within 5 working days (https://github.com/google/go-containerregistry/blob/main/SECURITY.md); private reporting on; the advisory list is empty.
- Stability: v0; README has no API stability promise in the lines I searched. No API diff done.
- Redirects: sets the header only when the hop matches the registry (`pkg/v1/remote/transport/basic.go:46`, `bearer.go:203`), plus an SSRF redirect check (`pkg/v1/remote/fetcher.go:78-98`). On a cross-host bearer challenge it runs a token exchange for the new host (`bearer.go:280-321`); I did not check which credential that uses.
- Login: reads docker config, podman `auth.json` under XDG_RUNTIME_DIR or XDG_CONFIG_HOME, and `$REGISTRY_AUTH_FILE` (`pkg/authn/keychain.go:105-127`). This is the widest of the three on podman.
