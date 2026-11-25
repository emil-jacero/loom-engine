#!/bin/sh
# Checks that this machine's OpenSpec profile writes every generated skill
# that the repo commits: the profile is custom, and the workflow list holds
# the twelve workflows of the flow's README. It changes nothing.
#
# Usage: sh scripts/kit/check-profile.sh            check the profile
#        sh scripts/kit/check-profile.sh --skills   print the twelve skill folders
set -eu

workflows="propose explore new continue apply update verify archive sync ff bulk-archive onboard"
skills="openspec-propose openspec-explore openspec-new-change openspec-continue-change openspec-apply-change openspec-update-change openspec-verify-change openspec-archive-change openspec-sync-specs openspec-ff-change openspec-bulk-archive-change openspec-onboard"

if [ "${1:-}" = --skills ]; then
  echo "$skills"
  exit 0
fi

fix='Ask the owner to run, once on this machine:
  openspec config set profile custom
  openspec config set workflows '"'"'["propose","explore","new","continue","apply","update","verify","archive","sync","ff","bulk-archive","onboard"]'"'"''

profile=$(openspec config get profile)
if [ "$profile" != custom ]; then
  echo "check-profile: this machine's OpenSpec profile is '$profile', not custom." >&2
  echo "$fix" >&2
  exit 1
fi
list=$(openspec config get workflows)
for w in $workflows; do
  case $list in
    *\"$w\"*) ;;
    *)
      echo "check-profile: this machine's OpenSpec workflow list lacks '$w': $list" >&2
      echo "$fix" >&2
      exit 1
      ;;
  esac
done
