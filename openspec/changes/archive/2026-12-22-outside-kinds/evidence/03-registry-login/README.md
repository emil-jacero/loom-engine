# Does the library use a login that docker stored?

Run on 2026-12-22 with `GOWORK=off go test -v ./...`. The registry runs inside the test, so nothing leaves the computer and no real login file is read. The result is in `result.out`.
