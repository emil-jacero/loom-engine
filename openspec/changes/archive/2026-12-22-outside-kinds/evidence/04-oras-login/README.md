# The same login check with oras-go

Run on 2026-12-22 with `GOWORK=off go test -v ./...`, against a registry inside the test. The result is in `result.out`. oras-go uses the login that docker stored. Like the older ociregistry, it fails on a reply with no Content-Length. Like ociregistry, it sends the login to the token address that the registry names, also on another host and port.
