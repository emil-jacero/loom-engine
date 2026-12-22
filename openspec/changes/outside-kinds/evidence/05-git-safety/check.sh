#!/bin/bash
# How git behaves with the settings that Loom would give it. Local only: no host is called.
W=$(mktemp -d); trap 'rm -rf "$W"' EXIT; cd "$W"
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t.invalid GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t.invalid
git --version
for f in sha1 sha256; do
  git init -q -b main --object-format=$f src-$f
  git -C src-$f commit -q --allow-empty -m first; git -C src-$f tag -a v1 -m tag; git -C src-$f commit -q --allow-empty -m second
done
export GIT_ALLOW_PROTOCOL=https:http:ssh:file GIT_TERMINAL_PROMPT=0 SSH_ASKPASS_REQUIRE=never
for f in sha1 sha256; do
  echo "== $f: names of the tag, with the peeled commit"; git ls-remote "file://$W/src-$f" refs/tags/v1 'refs/tags/v1^{}'
  id=$(git -C src-$f rev-parse 'v1^{commit}'); git init -q --bare --object-format=$f r-$f
  timeout 20 git -C r-$f fetch -q --depth 1 --no-tags -- "file://$W/src-$f" "$id"; echo "fetch of a commit that is no head: exit $?"
  git -C r-$f cat-file commit "$id" > rec-$f
  got=$( (printf 'commit %d\0' "$(stat -c %s rec-$f)"; cat rec-$f) | ${f}sum | cut -d' ' -f1); [ "$got" = "$id" ] && echo "own hash equals the id" || echo "DIFFERS"
done
echo "== sha256 source into a sha1 repository"; git init -q --bare wrong; git -C wrong fetch -q --depth 1 -- "file://$W/src-sha256" "$(git -C src-sha256 rev-parse HEAD)"; echo "exit $?"
echo "== ext transport"; git ls-remote "ext::touch $W/ran" ; echo "exit $?"; [ -e ran ] && echo "PROGRAM RAN" || echo "no program ran"
echo "== a name with a hyphen, as a full ref"; git ls-remote -- "file://$W/src-sha1" "refs/heads/--upload-pack=x"; echo "exit $?"
echo "== a place with nothing there"; git ls-remote -- "file://$W/none" HEAD; echo "exit $?"
echo "== ssh prompt with no terminal"; ssh-keygen -q -t ed25519 -N secret -f key; 
timeout 10 setsid -w ssh-keygen -y -f key </dev/null; echo "exit $? (a key with a passphrase, no terminal)"
