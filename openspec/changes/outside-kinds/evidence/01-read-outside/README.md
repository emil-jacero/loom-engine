# Reading a git commit and an OCI artifact from outside

Run on 2026-12-22, against public hosts only, with no login.

- `git.sh`, `git.out`: `git fetch --depth 1 <url> <full commit id>` works on GitHub and GitLab in under a second, for a commit that is no branch head, with about 100 kB on disk. A short id is refused, and so is a commit that does not exist.
- `oci/std`, `oci/std.out`: 90 lines of Go with only the standard library read the manifest of a Helm chart, a CUE module and three images from ghcr.io, Docker Hub, quay.io and registry.cue.works. The digest of the bytes read equals the content id, and a second read by the digest gives the same bytes. No login was tried.
- `dagger-git.out`: Dagger reads the files of a git commit in 1.3 seconds. It needs a running engine.
- `dagger-oci.out`: Dagger refuses an OCI artifact that is no container image ("mismatched image rootfs and manifest layers"), here a Helm chart.
