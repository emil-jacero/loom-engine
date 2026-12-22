# What oras-go needs from Loom

Run on 2026-12-22 with `GOWORK=off go test -v ./...`, against a registry inside the test. The result is in `result.out`.

- The login client of oras-go (`registry/remote/auth`) with a store on the file of podman (`credentials.NewStore`) reads a manifest with a basic login and with a token. A second file is a fallback of the first, and a missing file is no error.
- It reads a reply with no Content-Length. `Repository.FetchReference` of the same library does not (`../04-oras-login`), so Loom asks for the manifest itself through the login client.
- A login that podman keeps for a path of a registry is used for the whole host. It is sent to no other registry.
- Docker keeps the login of Docker Hub under `https://index.docker.io/v1/`. Podman's documentation uses the key `docker.io`, and the library does not try it for Docker Hub, so Loom must.
- A scratch copy of loom-engine at 0a8f95f with oras-go v2.7.1 builds, and the tests of `internal/kernel` pass. `go.mod` gets oras-go, go-digest and image-spec, and `golang.org/x/sync` v0.25.0 as an indirect line.
