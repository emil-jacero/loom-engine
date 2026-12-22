# How the git program behaves with the settings of Loom

Run on 2026-12-22 with git 2.56.1: `bash check.sh`, on repositories in a temporary folder. The result is in `check.out`.

- With a list of allowed transports, git refuses an `ext::` address and runs no program.
- `git ls-remote` gives the commit behind an annotated tag. For a name that does not exist it exits 0 and prints nothing, so Loom must check for an empty answer.
- A fetch by the full id works for a commit that is no head, and the id equals the hash that the check computes from the record. This holds for SHA-1 and for SHA-256 repositories. The temporary repository needs the hash form of the source: a fetch of a SHA-256 commit into a SHA-1 repository fails.
- A key with a passphrase and no terminal fails at once and does not wait. The check used `ssh-keygen`, not a call of ssh to a host.
