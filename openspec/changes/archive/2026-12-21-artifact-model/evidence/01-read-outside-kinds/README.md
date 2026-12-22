# Reading web files, git commits and OCI artifacts from the Loom kernel

## Answer

For a web address, the Go standard library is enough. It gives the bytes and the Content-Type header, but no immutable id, so the kernel must pin the bytes itself by hashing them. For a git commit, the realistic path is a `git` subprocess, because git already resolves refs and fetches a commit by id. The Dagger CLI can do the same work, but it is marked deprecated on this machine. For an OCI artifact, the kernel can reuse the OCI client that `cuelang.org/go` already pulls into the module graph (`cuelabs.dev/go/oci/ociregistry`), so it needs no new module. The Go standard library alone would require hand-written token handling. Only the digest is a true content address in all three cases, and in none of them does the server promise that the content stays available. The kernel should store the bytes it pinned.

## 1. A web address (http or https)

| Way | What it needs | Dependencies added | What it cannot do |
| --- | --- | --- | --- |
| (a) Go standard library, `net/http` | Nothing outside Go. Read the body and the `Content-Type` header. | None. | No immutable id from the server. The kernel must hash the bytes it got (for example sha256) and keep them. |
| (b) `curl` subprocess | `curl` on the host. | None in Go. | Same limit as (a). Adds a binary dependency. |
| (c) Dagger, `dagger core http --url <u> --checksum sha256:<hex>` | Dagger engine running. Dagger CLI already used by the kernel (ADR 0001). | None in Go. | The help text does not list a response header output, so `Content-Type` is not settled. The `--checksum` flag does verify the bytes against a digest you give. Export with `file export --path`. |
| (d) New library | Not needed for this kind. | Not needed. | Not applicable. |

Dagger help, quoted from `dagger core http --help` on this machine:

> `--url string   HTTP url to get the content from (e.g., "https://docs.dagger.io"). [required]`
> `--checksum string   Expected digest of the downloaded content (e.g., "sha256:...").`

The same help lists no `Content-Type` output, so way (c) cannot return the content type unless another call does. Not settled.

## 2. A git commit (repository address plus a ref)

| Way | What it needs | Dependencies added | What it cannot do |
| --- | --- | --- | --- |
| (a) Go standard library only | Nothing outside Go. Someone must write the git smart HTTP protocol (pkt-lines, `want` and `have` lines, pack parsing). | None in `go.mod`, but a large amount of hand-written protocol code (my estimate, not measured). | Practical only for read-only fetches. Pack handling and SSH access would be a lot of work. |
| (b) `git` subprocess | `git` on the host (git 2.56.1 here). Network access for remote URLs. | None in Go. Matches the repo rule to prefer subprocesses. | Fetching by commit id depends on the server (see below). `git ls-remote` shows refs but does not check the commit exists. |
| (c) Dagger, `dagger core git --url <u>` then `git ref --name <r>`, `git ref commit`, `git ref tree`, `file export` | Dagger engine and CLI. | None in Go. | Deprecated wrapper on this machine (see note). Works through the engine, not a plain `git` call. |
| (d) `github.com/go-git/go-git/v5` | Go module. | About 24 direct and 12 indirect requirement lines in its `go.mod`. Rough count of about 25 modules not in the current graph, by reading the list (not measured). Licence Apache-2.0 (`LICENSE` in module cache). | Pure Go. Handles SSH through more dependencies. Did not check whether it fetches a bare commit id from a server (not settled). |

Way (b) commands that the kernel would use:

- `git ls-remote <repo> <ref>` resolves a branch or tag to a commit id. Run here on the local repo as a read-only check, output was:
  `9307e00d37c93f22ad3e339d059c781882df4ce9	HEAD`
  `b210ea92dd3c9feecb6e0a91154879ee35575f89	refs/heads/add-choice-workflow`
- `git fetch --depth 1 <repo> <commit-id>` fetches one commit by id. The git-fetch manual says the refspec "can also be a fully spelled hex object name" (git-fetch manual, the `<refspec>` section, around line 382 of `man git-fetch`).
- `git archive --remote=<repo> <commit> <path>` is not checked here. Not settled for smart HTTP servers.

Which server settings allow a bare commit id (`git help config`, the `uploadpack` entries):

> `uploadpack.allowReachableSHA1InWant`: "Allow upload-pack to accept a fetch request that asks for an object that is reachable from any ref tip." Defaults to false.
> `uploadpack.allowAnySHA1InWant`: "Allow upload-pack to accept a fetch request that asks for any object at all. It implies uploadpack.allowTipSHA1InWant and uploadpack.allowReachableSHA1InWant."

The protocol v2 doc says `want <oid>` means "Wants can be anything and are not limited to advertised objects." So a v2 server may accept a bare id, but the server still decides. Whether GitHub or another host enables these settings is not settled in this run.

Dagger way (c), quoted from `dagger core git --help`, `dagger core git ref --help` and `dagger core git commit --help`:

> `git ref --name ~N`: "Ref's name (can be a commit identifier, a tag name, a branch name, or a fully-qualified ref). Commit identifiers may be abbreviated: an unambiguous hex prefix (4-40 characters) of a commit SHA resolves like git rev-parse ... to the full SHA."
> `git ref commit`: "The resolved commit id at this ref."
> `git ref commit-sha`: "The resolved commit SHA at this ref."
> `git ref tree`: "The filesystem tree at this ref."
> `git commit --id`: "Identifier of the commit ... May be abbreviated ..."
> `file export --path`: "Writes the file to a file path on the host."

So Dagger can resolve a ref to a commit id and export a file to the host. Tag objects versus commit ids are not checked in this run.

Note on the Dagger CLI on this machine. Running `dagger core --help` printed:

> `Command "core" is deprecated, use 'dagger -m core api call' instead`

The help for each `dagger core` sub-command still works. The kernel already uses `dagger api call` (`internal/kernel/dagger.go` lines 206 and 212), so the supported path is the `api call` form. Its help was not checked in this run.

Also note: `dagger core --help` and sub-command help connected to the engine (trace output says "connect" and "loading type definitions"). No pipeline was run and no image was pulled.

## 3. An OCI artifact (reference with a tag, resolved to a sha256 digest)

| Way | What it needs | Dependencies added | What it cannot do |
| --- | --- | --- | --- |
| (a) Go standard library, `net/http` against the Distribution API | Nothing outside Go. Hand-write: `GET /v2/<name>/manifests/<tag>` with `Accept` headers; on `401`, parse `WWW-Authenticate: Bearer realm=...,service=...,scope=...`; request a token from the realm; send `Authorization: Bearer`. Also read `Docker-Content-Digest` (not checked in this run). Credentials: read `~/.docker/config.json` by hand, or use Basic auth. | None. | The spec puts auth out of scope (see Sources). Token flow, credential helpers and redirects all become the kernel's code. |
| (b) Subprocess | A registry CLI such as `oras`, `crane`, or the `cue` CLI (`cue mod` subcommands exist in `cmd/cue/cmd/modresolve.go` and `modpublish.go` of cuelang v0.17.1). | None in Go. | Adds a binary dependency. Not checked whether each CLI prints the digest in a stable form. |
| (c) Dagger, `dagger core container from --address <ref>`, `container image-ref`, `container manifest`, `container layer --id sha256:<d>`, `file export` | Dagger engine. Pulling an image through the engine downloads it, so check size first. | None in Go. | `image-ref` help says "The unique image reference which can only be retrieved immediately after the 'Container.From' call." It is not settled that this returns a `sha256:` digest. `container manifest` returns a File, but its digest is of the manifest file the engine built, not necessarily the registry digest (not settled). |
| (d) New or existing libraries | See below. | See below. | See below. |

Option (d), with the module facts (all read from module caches on this machine):

- **`cuelabs.dev/go/oci/ociregistry`** (version `v0.0.0-20260601085548-328ff8e2c943`). Already in the graph: `cuelang.org/go v0.17.1` requires it (`/home/emil/go/pkg/mod/cuelang.org/go@v0.17.1/go.mod` line 6), and the repo `go.sum` has it (lines 1 and 2). Licence Apache-2.0 (`LICENSE` in the module). Its own `go.mod` requires `github.com/go-quicktest/qt`, `opencontainers/go-digest`, `opencontainers/image-spec`, `rogpeppe/go-internal`. Packages `ociclient` (HTTP client, `New(host string, opts *Options)` at `ociclient/client.go` line 84) and `ociauth` (token and credential handling). Adding a direct import would add no new module. `Deleter` interface has `DeleteManifest` (`interface.go` line 203), which is relevant to the digest question below.
- **`oras.land/oras-go/v2`** (v2.7.0). Apache-2.0. `go.mod` has 3 requirements (`go-digest`, `image-spec`, `x/sync`), so it is very small. Module needs Go 1.26.0. Not in the current graph, so it would add one module.
- **`github.com/google/go-containerregistry`** (v0.22.1). Apache-2.0. `go.mod` has 12 direct and about 25 indirect requirements (docker/cli, moby client and api, OpenTelemetry). Largest of the options.

Current repo: `go.mod` requires only `cuelang.org/go` and `modernc.org/sqlite`. The `ociregistry` module is already an indirect dependency through CUE.

## 4. Facts

### 4.1 Is a git commit id an immutable content address?

Yes, by design. A commit id is the hash of the object's content, and the same content always has the same id. Git uses SHA-1 names by default. A SHA-256 object format exists as an opt-in repository extension. The local repo reports:

> `git rev-parse --show-object-format` returned `sha1`.

The git design doc says: "At its core, the Git version control system is a content addressable filesystem. It uses the SHA-1 hash function to name content." It also says SHA-1 is "still weak", although git uses a hardened SHA-1 implementation. SHA-256 repositories use 64 hex digits, and the design doc says that "both the names of objects and all references to other objects within an object are switched to the new hash function."

Can a fetched commit become unreachable? Yes. A force-push moves the branch, and the old commit then has no ref. The object stays in the server until the server garbage collects it. `git gc` removes unreachable objects, and `gc.pruneExpire` controls the age (git gc manual: "removing unreachable objects" and "able by the config variable gc.pruneExpire"). The default age is not settled from the text I read (the manual says "2 weeks ago" for `--prune` in one place). Whether a hosting service keeps unreachable objects is not settled. The kernel's own clone keeps the object until its own `git gc`, so the kernel should store what it fetched, not just the id.

### 4.2 Is an OCI digest an immutable content address?

The digest is a content address. The spec defines: "**Digest**: a unique identifier created from a cryptographic hash of a Blob's content." Sha256 digests name the same bytes every time.

But the registry may delete the content that a digest names. The spec says: "Registries MAY implement deletion or they MAY disable it." For a manifest deletion by digest, the spec says that "Once deleted, a `GET` to `/v2/<name>/manifests/<digest>` and any tag pointing to that digest will return a 404." So a digest is a stable name, but the bytes may disappear from the registry. Tags are not content addresses. Whether a tag can move to a different digest is not settled from the spec text I read (the spec describes tag deletion, not tag moves). Common practice says tags move, but I did not trace that to a primary source here.

Consequence for the kernel: resolve tag to digest, then fetch by digest, then store the bytes locally and verify the digest of what was stored.

### 4.3 Does HTTP give an immutable identifier for a response?

No reliable one.

- **ETag.** RFC 9110 section 8.8.3: "An entity tag is an opaque validator for differentiating between multiple representations of the same resource." Section 8.8.1 says: "Validators come in two flavors: strong or weak." A strong validator "changes value whenever a change occurs to the representation data." A weak validator "might not change for every change to the representation data." So an ETag is not safe to pin unless it is strong, and even then the server decides. Section 8.8.1 also says a server "SHOULD change a weak entity tag whenever it considers prior representations to be unacceptable" (that is the only SHOULD in that part).
- **Content-Digest.** RFC 9530 section 2: "can be used in requests and responses to communicate digests that are calculated using a hashing algorithm" and is "applied to the actual message content". RFC 9530 says "A recipient MAY ignore any or all digests" and puts no MUST on the server to send one. So a server may not send it at all.

Result: HTTP gives no immutable id a kernel can rely on. The kernel must hash the bytes it fetched and pin that hash, as `dagger core http --checksum` does.

## Sources

Web pages (fetched with WebFetch during this run; quotes are from the fetched text):

- OCI Distribution Spec, `https://github.com/opencontainers/distribution-spec/blob/main/spec.md`: digest definition, "Registries MAY implement deletion or they MAY disable it.", delete-manifest text, "Once deleted, a `GET` ... will return a 404." The spec does not cover the token auth flow (auth is out of scope in that page).
- Git hash function transition, `https://git-scm.com/docs/hash-function-transition`: SHA-1 content-addressable quote, SHA-256 extension, object name rules.
- RFC 9530 (Digest Fields), `https://www.rfc-editor.org/rfc/rfc9530.html`, sections 2, 3, 4 and B.
- RFC 9110 (HTTP Semantics), `https://www.rfc-editor.org/rfc/rfc9110.html`, sections 8.8.1, 8.8.3, 8.8.3.1 (fetched in three parts; quotes are from the text fetched).
- Git protocol v2, `https://git-scm.com/docs/gitprotocol-v2`: "`want <oid>` ... Wants can be anything and are not limited to advertised objects."

Local files and commands:

- `/var/home/emil/dev/ai-platform/loom-engine/go.mod`: direct requires `cuelang.org/go v0.17.1` and `modernc.org/sqlite v1.62.0`.
- `cd /var/home/emil/dev/ai-platform/loom-engine && go list -m all`: lists `cuelabs.dev/go/oci/ociregistry v0.0.0-20260601085548-328ff8e2c943`, `github.com/opencontainers/go-digest v1.0.0`, `github.com/opencontainers/image-spec v1.1.1`. No go-git, oras or go-containerregistry in the list.
- `/var/home/emil/dev/ai-platform/loom-engine/go.sum` lines 1-2: ociregistry hash lines.
- `/home/emil/go/pkg/mod/cuelang.org/go@v0.17.1/go.mod` line 6: requires ociregistry. Its `mod/modregistry/client.go` imports `cuelabs.dev/go/oci/ociregistry`. `mod/modconfig/modconfig.go` imports `cuelabs.dev/go/oci/ociregistry/ociauth`.
- `/home/emil/go/pkg/mod/cuelabs.dev/go/oci/ociregistry@v0.0.0-20260601085548-328ff8e2c943/go.mod`: requires go-quicktest/qt, go-digest, image-spec, go-internal (direct).
- Same module, `ociclient/client.go` line 84 (`func New(host string, opts0 *Options) (ociregistry.Interface, error)`), `interface.go` line 203 (`DeleteManifest`), `ociauth/auth.go` lines 25-30 and 54 (token flow comment, "https://distribution.github.io/distribution/spec/auth/token/"), `LICENSE` (Apache-2.0).
- `/home/emil/go/pkg/mod/github.com/go-git/go-git/v5@v5.19.2/go.mod` (24 direct, 12 indirect requirement lines) and `LICENSE` (Apache-2.0).
- `/home/emil/go/pkg/mod/oras.land/oras-go/v2@v2.7.0/go.mod` (3 requirements) and `LICENSE` (Apache-2.0).
- `/home/emil/go/pkg/mod/github.com/google/go-containerregistry@v0.22.1/go.mod` (12 direct, about 25 indirect) and `LICENSE` (Apache-2.0).
- `/var/home/emil/dev/ai-platform/loom-engine/docs/adr/0001-the-kernel-calls-dagger-as-a-subprocess.md`: decision for one `dagger api call` subprocess per launch.
- `/var/home/emil/dev/ai-platform/loom-engine/internal/kernel/dagger.go` lines 206 and 212: `argv := []string{"api", "call", "--silent"}` and `exec.CommandContext`.
- `dagger version` output: `version: v1.0.0-beta.28`, `commit: 856a3dac`.
- `dagger --help` and `dagger core --help` output (quoted above). `dagger core git --help`, `dagger core git ref --help`, `dagger core git commit --help`, `dagger core http --help`, `dagger core address --help`, `dagger core container --help`, `dagger core container from --help`, `dagger core container layer --help`, `dagger core file export --help`: help text quoted above.
- `git --version`: `git version 2.56.1`.
- `git help config` (man page `git-config`), entries `uploadpack.allowReachableSHA1InWant`, `uploadpack.allowAnySHA1InWant` (quoted above).
- `git help gc`: "removing unreachable objects", "able by the config variable gc.pruneExpire", "default is 2 weeks ago" for the prune date.
- `git rev-parse --show-object-format` in the loom-engine repo: `sha1`.
- `git ls-remote .` in the loom-engine repo (read-only): output lines quoted above.
- `man git-fetch`: refspec text "can also be a fully spelled hex object name."

Not settled (claims I could not trace to a primary source in this run):

- Whether `git archive --remote` works over smart HTTP.
- Whether GitHub, GitLab or other hosts enable `uploadpack.allowReachableSHA1InWant` or `allowAnySHA1InWant`.
- Server-side pruning policy for unreachable objects on hosting services.
- The default value of `gc.pruneExpire` (the manual text read did not state it in one place).
- Whether a registry returns `Docker-Content-Digest` on manifest GET (the spec text read did not cover it).
- Whether `dagger core container image-ref` or `container manifest` gives the registry digest.
- Whether `dagger core http` exposes the response `Content-Type`.
- Whether tags can move to a different digest in the OCI spec (the spec text read only covers tag deletion).
- The exact count of modules that go-git and go-containerregistry add. The counts above are from the `go.mod` requirement lines, not from a measured module graph.
- The ETag generation rules in RFC 9110 section 8.8.3.1 beyond the quoted sentences.
- Whether go-git fetches a bare commit id from a server.
