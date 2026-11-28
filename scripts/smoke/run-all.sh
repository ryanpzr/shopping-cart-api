#!/bin/sh
# Runs the smoke tests against a running stack and exits non-zero if any fails.
#
#   docker compose up --build -d                              # core smokes only
#   docker compose --profile activity-log up --build -d       # also the activity log smoke
#
# The activity log smoke needs a brand new stack (docker compose down -v first), because it
# compares the outbox with MongoDB, and the core smokes expect no MongoDB. So they never run together:
#   run-all.sh core       (default) auth, users, products, cart, orders - stack without the profile
#   run-all.sh activity   only the activity log pipeline - brand new stack with the profile
dir=$(dirname "$0")
mode=${1:-core}
status=0

run() {
  echo
  echo "######## $1"
  sh "$dir/$1.sh" || status=1
}

case "$mode" in core|activity) ;; *) echo "usage: run-all.sh [core|activity]" >&2; exit 2 ;; esac

if [ "$mode" = "core" ]; then
  for s in users products cart orders; do run "$s"; done
fi
if [ "$mode" = "activity" ]; then
  run activity
fi

exit $status
