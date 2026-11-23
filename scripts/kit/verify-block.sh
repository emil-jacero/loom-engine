#!/bin/sh
# Writes or checks the verify block in OpenSpec's generated verify skill.
#
# The verify block is a marked block right after the frontmatter of the
# generated skill openspec-verify-change. It tells the agent what this repo
# adds to verify once a change is selected: run the repo's check scripts,
# where the repo has them, then follow openspec/verify.md. It is the only
# change to a generated skill, and only this script makes it. Every plain
# `openspec update` wipes the block, so run scripts/kit/openspec-update.sh,
# which updates, writes the block again and checks it.
#
# Usage:
#   sh scripts/kit/verify-block.sh write   write the block (idempotent)
#   sh scripts/kit/verify-block.sh check   exit 1 when the block is missing or differs
#
# The skill path is .claude/skills/openspec-verify-change/SKILL.md, the path
# Claude Code loads. Today it is a link to the real file under .agents/skills/.
# Both modes refuse the path when it does not resolve, or when its real path
# lies outside the repo root. Write changes the real file, never the link.
#
# Tool grants: the generated skill has `allowed-tools: Bash(openspec:*)`, which
# covers only OpenSpec's own commands. The block needs no other grant. The
# agent reads openspec/verify.md with its Read tool, not through Bash. The
# check scripts, where the repo has them, are run by the session as its own
# commands, under the session's own permission rules; the block says so. The
# block never asks the skill itself to run a repo script.
set -eu

die() {
  echo "verify-block: $*" >&2
  exit 1
}

usage() {
  echo "Usage: sh scripts/kit/verify-block.sh write|check" >&2
  exit 2
}

[ $# -eq 1 ] || usage
mode=$1
case $mode in
  write | check) ;;
  *) usage ;;
esac

# The repo root is two folders above this script, with every link resolved.
here=$(dirname "$0")
root=$(cd -P "$here/../.." && pwd -P)

# Prints the real path of a file: follows links on the file itself, then
# resolves the folder with cd -P. Fails when the path does not resolve.
resolve() {
  p=$1
  n=0
  while [ -L "$p" ]; do
    n=$((n + 1))
    [ "$n" -le 40 ] || return 1
    link=$(readlink "$p") || return 1
    case $link in
      /*) p=$link ;;
      *) p=$(dirname "$p")/$link ;;
    esac
  done
  [ -f "$p" ] || return 1
  dir=$(cd -P "$(dirname "$p")" 2>/dev/null && pwd -P) || return 1
  printf '%s/%s\n' "$dir" "$(basename "$p")"
}

skill_rel=.claude/skills/openspec-verify-change/SKILL.md
skill=$(resolve "$root/$skill_rel") ||
  die "$skill_rel does not resolve to a file. Run: sh scripts/kit/openspec-update.sh. If the skill is still missing, this machine's OpenSpec workflow list lacks verify (see: openspec config list)."
case $skill in
  "$root"/*) ;;
  *) die "$skill_rel resolves to $skill, which is outside the repo root $root. Refusing it." ;;
esac

begin_prefix='<!-- verify-block:begin'
end_prefix='<!-- verify-block:end'
begin_line="$begin_prefix. scripts/kit/verify-block.sh writes this block; never edit it by hand. -->"
end_line="$end_prefix -->"

tmp=$(mktemp "${TMPDIR:-/tmp}/verify-block.XXXXXX")
trap 'rm -f "$tmp" "$tmp.block" "$tmp.bare"' EXIT INT TERM

# The block text. The check scripts named in the flow are listed only when
# the repo has them, so the block never names a script that does not exist.
scripts=""
for s in check-slices.sh check-tests.sh; do
  if [ -f "$root/scripts/kit/$s" ]; then
    scripts="$scripts \`sh scripts/kit/$s\`"
  fi
done

{
  echo "$begin_line"
  echo "**This repo's verify steps.** After the change is selected, and before the steps below, do these two things in order:"
  echo
  if [ -n "$scripts" ]; then
    echo "1. Run the repo's check scripts as the session's own commands, from the repo root:$scripts. This skill's tool grant covers only \`openspec\`, so the session's own permission rules apply. Put each failure in the report as a CRITICAL issue."
  else
    echo "1. Run the repo's check scripts. This repo has none, so skip this step."
  fi
  echo "2. Read \`openspec/verify.md\` with the Read tool, and follow it for the selected change. Its checks are part of this verify, and their findings go in the same report."
  echo "$end_line"
} >"$tmp.block"

# Count the markers. Anything other than no block, or one block whose begin
# comes before its end, is a broken file that write must not guess about.
counts=$(awk -v b="$begin_prefix" -v e="$end_prefix" '
  index($0, b) == 1 { nb++; if (!fb) fb = NR }
  index($0, e) == 1 { ne++; if (!fe) fe = NR }
  END { printf "%d %d %d %d\n", nb, ne, fb, fe }
' "$skill")
read -r nbegin nend fbegin fend <<EOF
$counts
EOF
if ! { [ "$nbegin" -eq 0 ] && [ "$nend" -eq 0 ]; } &&
  ! { [ "$nbegin" -eq 1 ] && [ "$nend" -eq 1 ] && [ "$fbegin" -lt "$fend" ]; }; then
  # openspec update rewrites a generated skill whose text differs, so the
  # repo's update command repairs this case.
  die "the verify block in $skill_rel is broken ($nbegin begin and $nend end markers). Refusing to guess. Run: sh scripts/kit/openspec-update.sh"
fi

# The file without any block: drop the block and one blank line after it.
awk -v b="$begin_prefix" -v e="$end_prefix" '
  index($0, b) == 1 { inblock = 1; next }
  inblock && index($0, e) == 1 { inblock = 0; skipblank = 1; next }
  inblock { next }
  skipblank && $0 == "" { skipblank = 0; next }
  { skipblank = 0; print }
' "$skill" >"$tmp.bare"

# The expected file: the block and one blank line right after the closing
# line of the frontmatter.
awk -v blockfile="$tmp.block" '
  NR == 1 && $0 != "---" { bad = 1 }
  { print }
  NR > 1 && !done && !bad && $0 == "---" {
    while ((getline line < blockfile) > 0) print line
    print ""
    done = 1
  }
  END { if (!done) exit 3 }
' "$tmp.bare" >"$tmp" || die "$skill_rel has no frontmatter (a first line '---' and a closing '---'). Run: sh scripts/kit/openspec-update.sh"

case $mode in
  check)
    if [ "$nbegin" -eq 0 ]; then
      die "the verify block is missing from $skill_rel. Run: sh scripts/kit/openspec-update.sh"
    fi
    if ! cmp -s "$tmp" "$skill"; then
      diff -u "$skill" "$tmp" >&2 || true
      die "the verify block in $skill_rel differs from the text this script writes. Run: sh scripts/kit/openspec-update.sh"
    fi
    echo "Verify block present and current in $skill_rel."
    ;;
  write)
    if cmp -s "$tmp" "$skill"; then
      echo "Verify block already current in $skill_rel."
    else
      # Write in place, so the file keeps its mode and every link to it.
      cat "$tmp" >"$skill"
      echo "Verify block written to $skill_rel (real file: ${skill#"$root"/})."
    fi
    ;;
esac
