#!/bin/sh
# Shared helpers of the smoke tests. Source it; do not run it.
#
# The smokes talk to the real docker-compose stack (API, PostgreSQL and, for the
# activity log, Kafka, Debezium and MongoDB), so they need Docker, curl and (users.sh) openssl, and run from the repository root.
#
#   API   base URL of the API (default http://localhost:8080/api/v1)
#
# Containers are addressed by the names fixed in docker-compose.yml.

API=${API:-http://localhost:8080/api/v1}
J='Content-Type: application/json'
PW='Sm0ke-test-pass!'
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
pass=0
fail=0

# check <name> <expected> <actual>
check() {
  if [ "$2" = "$3" ]; then
    pass=$((pass + 1))
    printf 'PASS  %-72s %s\n' "$1" "$3"
  else
    fail=$((fail + 1))
    printf 'FAIL  %-72s expected [%s] got [%s]\n' "$1" "$2" "$3"
  fi
}

# observe <name> <value>: documents a behavior without asserting it
observe() { printf 'INFO  %-72s %s\n' "$1" "$2"; }
note() { printf '      %s\n' "$*"; }

# req <method> <path> <token> <body>: sets CODE and BODY
req() {
  if [ -n "$4" ]; then
    out=$(curl -s --max-time 30 -w '\n%{http_code}' -X "$1" -H "$J" ${3:+-H "Authorization: Bearer $3"} -d "$4" "$API$2")
  else
    out=$(curl -s --max-time 30 -w '\n%{http_code}' -X "$1" ${3:+-H "Authorization: Bearer $3"} "$API$2")
  fi
  CODE=$(printf '%s' "$out" | tail -n1)
  BODY=$(printf '%s' "$out" | sed '$d')
}

# field <name>: the last value of a JSON field in BODY (flat bodies only)
field() { printf '%s' "$BODY" | sed -E "s/.*\"$1\":(\"[^\"]*\"|[^,}]*).*/\1/" | tr -d '"'; }

sql() { docker exec database_sc psql -tA -U root -d shopping_cart -c "$1"; }
mongo_eval() { docker exec mongo_sc mongosh --quiet activity_log --eval "$1" | tr -d '\r\n '; }

# reset_db empties the business tables so a smoke can run on a stack that was
# already used by another one. The activity log smoke needs a brand new stack
# instead, because it also compares the outbox with MongoDB.
reset_db() {
  sql "TRUNCATE users, products, carts, cart_items, orders, order_items, outbox_events RESTART IDENTITY CASCADE" >/dev/null
}

# wait_until <seconds> <command...>: polls until the command prints "ok"
wait_until() {
  end=$(($(date +%s) + $1))
  shift
  while [ "$(date +%s)" -lt "$end" ]; do
    [ "$("$@")" = "ok" ] && return 0
    sleep 2
  done
  return 1
}

# wait_for_api <seconds>: the API answers its public listing
api_ok() { [ "$(curl -s -o /dev/null -w '%{http_code}' "$API/products")" = "200" ] && echo ok || echo no; }
wait_for_api() { wait_until "${1:-90}" api_ok; }

healthy() { [ "$(docker inspect --format '{{.State.Health.Status}}' "$1" 2>/dev/null)" = "healthy" ] && echo ok || echo no; }

# summary prints the totals and exits non-zero if any check failed
summary() {
  echo
  echo "passed: $pass  failed: $fail"
  [ "$fail" -eq 0 ]
}

# user <name> <email>: registers a client and prints its token
user() { req POST /auth/register "" "{\"name\":\"$1\",\"email\":\"$2\",\"password\":\"$PW\"}"; field token; }
# uid <email>: the user id
uid() { sql "SELECT id FROM users WHERE email = '$1'"; }
# make_admin <email>: admins are not created through the API, so promote in the database
make_admin() { sql "UPDATE users SET role='admin' WHERE email = '$1'" >/dev/null; }
