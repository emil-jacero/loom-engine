# Loom reads an OCI registry with the library oras-go

Status: decided by the owner, 2026-12-22, in the Idea phase of the change `outside-kinds`, the second change of milestone 4 in `docs/roadmap.md`. The change `outside-kinds` builds it.

**Context.** An OCI artifact is a pointer: Loom keeps the registry, the repository and the digest, and reads the manifest from the registry. A person can add an artifact from a private registry with the login that docker or podman stored. Reading a manifest is a small HTTP call. The login is the hard part: it stands in several files or in a helper program, and a registry sends the caller to another address for a token. Principle 10 prefers the Go standard library and asks for a record for each new library. The decision binds the kernel and its build. The drivers, in order, are: a login is handled by code that others use and check, the library has stable versions, and little is added to the build.

## Decided

1. **The kernel uses `oras.land/oras-go/v2`, from v2.7.1, for the login and the token of a registry.**
2. **Loom asks for the manifest itself, through the login client of the library.** The call of the library for a manifest fails when a registry leaves out the length of its reply.
3. **Loom names the login files of podman to the library,** because the library looks only for the file of docker.

## Considered

- **`cuelabs.dev/go/oci/ociregistry`,** which Loom already gets through CUE and which reads the default login file of podman. Rejected: it has no stable version and no security policy of its own. The owner chose something more established.
- **`github.com/google/go-containerregistry`.** Rejected: it brings five new modules into the build of Loom, and it has no stable version.
- **Code of our own on the standard library.** Rejected: the login helpers and the token exchange would be ours to get right and to keep safe.

## Consequences

- Good: the login helpers and the token exchange are the work of a project with stable versions and an active security team.
- Good: only the storage kind OCI imports the library, so another library can replace it in one place.
- Bad: `go.mod` gets one new module that Loom uses, and with it `go-digest`, `image-spec` and `golang.org/x/sync` as indirect ones.
- Bad: the library had 16 security advisories between June and December 2026, several on logins. A new version must be taken soon after an advisory.
- Bad: a registry names the address that gives the token, and the login goes there. The token exchange of registries works this way.
- Confirmation: the tests of the storage kind OCI read a registry inside the test with a login file of docker and with one of podman.

## Review when

The library leaves an advisory open, its version 3 replaces version 2, or the gateway of milestone 5 takes over the calls to the outside.
