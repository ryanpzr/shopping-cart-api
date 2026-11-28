#!/bin/sh
# Runs every smoke test against a running stack and exits non-zero if any fails.
#
#   docker compose up --build -d                              # core smokes only
#   docker compose --profile activity-log up --build -d       # also the activity log smoke
#
# The activity log smoke needs a brand new stack (docker compose down -v first), because it
# compares the outbox with MongoDB. Pass "core" to skip it, or "activity" to run only it.
dir=$(dirname "$0")
mode=${1:-all}
status=0

run() {
  echo
  echo "######## $1"
  sh "$dir/$1.sh" || status=1
}

if [ "$mode" != "activity" ]; then
  for s in users products cart orders; do run "$s"; done
fi
if [ "$mode" != "core" ]; then
  run activity
fi

exit $status
