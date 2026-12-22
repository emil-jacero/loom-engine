#!/bin/sh
# Can git read one commit by its full id, with no branch and with no clone?
set -u
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null GIT_TERMINAL_PROMPT=0
W=$(mktemp -d "${1:-.}/git-XXXX"); cd "$W" || exit 1
try() { # name url
  git init -q --bare "$1"; 
  id=$(git ls-remote "$2" HEAD | cut -f1); old=$3
  for c in $id $old; do
    s=$(date +%s%N); git -C "$1" fetch -q --depth 1 --filter=blob:none "$2" "$c" 2>err; r=$?; e=$(( ($(date +%s%N)-s)/1000000 ))
    echo "$1 fetch $c exit=$r ${e}ms type=$(git -C "$1" cat-file -t "$c" 2>&1) size=$(du -sk "$1" | cut -f1)k $(head -c 200 err)"
  done
}
try github https://github.com/octocat/Hello-World.git 553c2077f0edc3d5dc5d17262f6aa498e69d6f8e
try gitlab https://gitlab.com/gitlab-org/gitlab-test.git 6f6d7e7ed97bb5f0054f2b1df789b39ca89b6ff9
echo "short id:"; git -C github fetch -q --depth 1 https://github.com/octocat/Hello-World.git 553c207; echo "exit=$?"
echo "commit that does not exist:"; git -C github fetch -q --depth 1 https://github.com/octocat/Hello-World.git 0000000000000000000000000000000000000001; echo "exit=$?"
echo "file path:"; git -C github fetch -q --depth 1 https://github.com/octocat/Hello-World.git 553c2077f0edc3d5dc5d17262f6aa498e69d6f8e; git -C github show 553c2077f0edc3d5dc5d17262f6aa498e69d6f8e:README | head -3
