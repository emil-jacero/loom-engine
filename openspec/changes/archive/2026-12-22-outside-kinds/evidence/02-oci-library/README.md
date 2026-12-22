# The library that reads an OCI registry

The sheets of three libraries, and `ociregistry/reader.md`, the finding of the reader. Checked after the reader, on 2026-12-22:

- The reader says that oras-go checks the token address. The run in `../04-oras-login` shows that it still sends the login to another host and port. Real registries use a token address on another host, so neither library can refuse it.
- oras-go has the failure on a missing Content-Length too. The newest ociregistry, v0.0.0-20261026160121-545c0455168d, lists a fix (the reader names the commits). Its sheet is in `ociregistry-newest/`.
- ociregistry reads podman's default file, `$XDG_RUNTIME_DIR/containers/auth.json`. It does not read `$REGISTRY_AUTH_FILE` or `~/.config/containers/auth.json`.
- A scratch copy of loom-engine at 0a8f95f with the newest ociregistry builds, and the tests of `internal/kernel` pass. `go.mod` gets three lines: ociregistry, and go-digest and image-spec as indirect ones.
