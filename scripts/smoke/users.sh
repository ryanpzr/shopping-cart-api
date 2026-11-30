#!/bin/sh
# Smoke test for auth, users and admin endpoints against the docker-compose stack.
. "$(dirname "$0")/lib.sh"
wait_for_api 90 || { echo "API is not up"; exit 1; }
reset_db

echo "== auth: register"
req POST /auth/register "" "{\"name\":\"Alice\",\"email\":\"alice@example.com\",\"password\":\"$PW\"}"
check "register" 201 "$CODE"; check "  role defaults to client" client "$(field role)"; ALICE=$(field token); ALICE_ID=$(field id)
check "  password hash not returned" "" "$(printf '%s' "$BODY" | grep -o password)"
req POST /auth/register "" "{\"name\":\"Alice 2\",\"email\":\"alice@example.com\",\"password\":\"$PW\"}"; check "register duplicate email" 409 "$CODE"
# The unique constraint decides: the same email registered 6 times at once yields one 201 and five 409.
for i in 1 2 3 4 5 6; do
  curl -s --max-time 30 -o /dev/null -w '%{http_code}\n' -X POST -H "$J" \
    -d "{\"name\":\"Racer\",\"email\":\"racer@example.com\",\"password\":\"$PW\"}" "$API/auth/register" > "$TMP/race$i" &
done
wait
check "concurrent registration of one email: one 201" 1 "$(cat "$TMP"/race[1-6] | grep -c '^201$')"
check "  and the others 409" 5 "$(cat "$TMP"/race[1-6] | grep -c '^409$')"
check "  one user row" 1 "$(sql "SELECT count(*) FROM users WHERE email = 'racer@example.com'")"
req POST /auth/register "" "{\"name\":\"X\",\"email\":\"not-an-email\",\"password\":\"$PW\"}";        check "register invalid email" 400 "$CODE"
req POST /auth/register "" '{"name":"X","email":"x@example.com","password":"1"}';                      check "register short password" 400 "$CODE"
req POST /auth/register "" '{"email":"y@example.com","password":"Sm0ke-test-pass!"}';                  check "register without name" 400 "$CODE"
req POST /auth/register "" '{"name":"X","email":"x@example.com","password":"Sm0ke-test-pass!","role":"admin"}'
check "register ignores role in body" client "$(field role)"; X_ID=$(field id)
req POST /auth/register "" "{\"name\":\"Bob\",\"email\":\"bob@example.com\",\"password\":\"$PW\"}"; BOB_ID=$(field id)
req POST /auth/register "" "{\"name\":\"Root\",\"email\":\"root@example.com\",\"password\":\"$PW\"}"; ADMIN_ID=$(field id)
make_admin root@example.com
stored=$(sql "SELECT password_hash FROM users WHERE id=$ALICE_ID" | cut -c1-4)
check "  password stored as bcrypt hash" '$2a$' "$stored"

echo "== auth: login"
req POST /auth/login "" "{\"email\":\"alice@example.com\",\"password\":\"$PW\"}";      check "login" 200 "$CODE"
req POST /auth/login "" '{"email":"alice@example.com","password":"wrong"}';            check "login wrong password" 401 "$CODE"; WRONG_PW=$(field error)
req POST /auth/login "" "{\"email\":\"nobody@example.com\",\"password\":\"$PW\"}";     check "login unknown email" 401 "$CODE"
check "  same message for unknown email and wrong password" "$WRONG_PW" "$(field error)"
req POST /auth/login "" "{\"email\":\"root@example.com\",\"password\":\"$PW\"}";        ADMIN=$(field token); check "  admin token has role admin" admin "$(field role)"
req POST /auth/login "" "{\"email\":\"bob@example.com\",\"password\":\"$PW\"}";         BOB=$(field token)

echo "== tokens"
req GET /users/me "";                       check "no token" 401 "$CODE"
req GET /users/me "garbage";                check "malformed token" 401 "$CODE"
b64(){ printf '%s' "$1" | base64 | tr -d '\n=' | tr '+/' '-_'; }
H=$(b64 '{"alg":"HS256","typ":"JWT"}')
P=$(b64 "{\"user_id\":$ADMIN_ID,\"role\":\"admin\",\"exp\":$(( $(date +%s)+3600 ))}")
S=$(printf '%s' "$H.$P" | openssl dgst -sha256 -hmac "" -binary | base64 | tr -d '\n=' | tr '+/' '-_')
req GET /admin/users "$H.$P.$S";            check "admin token forged with empty key" 401 "$CODE"
SECRET=$(grep '^JWT_SECRET=' "$(dirname "$0")/../../.env" | cut -d= -f2- | tr -d '"')
[ -n "$SECRET" ] || { echo "JWT_SECRET not found in .env"; exit 1; }
P=$(b64 "{\"user_id\":$ALICE_ID,\"role\":\"client\",\"exp\":$(( $(date +%s)-60 ))}")
S=$(printf '%s' "$H.$P" | openssl dgst -sha256 -hmac "$SECRET" -binary | base64 | tr -d '\n=' | tr '+/' '-_')
req GET /users/me "$H.$P.$S";               check "expired token (valid signature)" 401 "$CODE"
NONE=$(b64 '{"alg":"none","typ":"JWT"}')
P=$(b64 "{\"user_id\":$ADMIN_ID,\"role\":\"admin\",\"exp\":$(( $(date +%s)+3600 ))}")
req GET /admin/users "$NONE.$P.";           check "alg=none token" 401 "$CODE"

echo "== users"
req GET /users/me "$ALICE";                 check "get me" 200 "$CODE"; check "  email" alice@example.com "$(field email)"
req PUT /users/me "$ALICE" '{"name":"Alice Smith"}'; check "update name only" 200 "$CODE"; check "  name" "Alice Smith" "$(field name)"; check "  email kept" alice@example.com "$(field email)"
req PUT /users/me "$ALICE" '{"email":"bob@example.com"}'; check "update to an email in use" 409 "$CODE"
req PUT /users/me "$ALICE" '{"email":"bad"}';  check "update with invalid email" 400 "$CODE"
req PUT /users/me "$ALICE" '{"role":"admin"}'; observe "update with only role in body" "$CODE role=$(field role)"
check "  role unchanged in database" client "$(sql "SELECT role FROM users WHERE id=$ALICE_ID")"

echo "== admin"
req GET /admin/users "$ALICE";              check "client calls admin route" 403 "$CODE"
req GET "/admin/users?page=1&limit=2" "$ADMIN"; check "list users" 200 "$CODE"; check "  total" 5 "$(field total)"; check "  limit" 2 "$(field limit)"; check "  total_pages" 3 "$(field total_pages)"
check "  no password hash in list" "" "$(printf '%s' "$BODY" | grep -o password)"
req GET "/admin/users?limit=1000" "$ADMIN"; check "  limit capped" 100 "$(field limit)"
req GET "/admin/users/$BOB_ID" "$ADMIN";    check "get user" 200 "$CODE"
req GET /admin/users/99999 "$ADMIN";        check "get missing user" 404 "$CODE"
req GET /admin/users/abc "$ADMIN";          check "get invalid id" 400 "$CODE"
req GET "/admin/users/$BOB_ID/activity" "$ADMIN"; check "activity log without the activity-log profile (see activity.sh)" 503 "$CODE"

echo "== admin: ban / timeout / unban"
req PATCH "/admin/users/$BOB_ID/ban" "$ADMIN";  check "ban" 200 "$CODE"; check "  status" banned "$(field status)"
req POST /auth/login "" "{\"email\":\"bob@example.com\",\"password\":\"$PW\"}"; check "banned user cannot log in" 403 "$CODE"
req GET /users/me "$BOB";                   check "banned user's existing token is refused on /users/me" 403 "$CODE"
req POST /products "$BOB" '{"title":"Banned item","price":10,"quantity":1}'; check "banned user's existing token cannot create a product" 403 "$CODE"
req PATCH "/admin/users/$BOB_ID/ban" "$ADMIN";  observe "ban an already banned user" "$CODE"
req PATCH "/admin/users/$BOB_ID/unban" "$ADMIN"; check "unban" 200 "$CODE"; check "  status" active "$(field status)"
req POST /auth/login "" "{\"email\":\"bob@example.com\",\"password\":\"$PW\"}"; check "unbanned user can log in" 200 "$CODE"
req GET /users/me "$BOB";                   check "unbanned user's old token works again, without logging in" 200 "$CODE"
req PATCH "/admin/users/$BOB_ID/timeout" "$ADMIN" '{"duration_hours":2}'; check "timeout 2h" 200 "$CODE"; check "  status" timeout "$(field status)"
req POST /auth/login "" "{\"email\":\"bob@example.com\",\"password\":\"$PW\"}"; check "user in timeout cannot log in" 403 "$CODE"
req GET /users/me "$BOB";                   check "user in timeout: the existing token is refused" 403 "$CODE"
req PATCH "/admin/users/$BOB_ID/timeout" "$ADMIN" '{"duration_hours":0}'; check "timeout with 0 hours" 400 "$CODE"
req PATCH "/admin/users/$BOB_ID/timeout" "$ADMIN" '{}';                  check "timeout without duration" 400 "$CODE"
sql "UPDATE users SET timeout_until = NOW() - INTERVAL '1 minute' WHERE id=$BOB_ID" >/dev/null
req POST /auth/login "" "{\"email\":\"bob@example.com\",\"password\":\"$PW\"}"; check "login after timeout expired" 200 "$CODE"
req GET /users/me "$BOB";                   check "  and the existing token works again, without logging in" 200 "$CODE"
req PATCH /admin/users/99999/ban "$ADMIN";  check "ban missing user" 404 "$CODE"
req PATCH "/admin/users/$ADMIN_ID/ban" "$ADMIN"; observe "admin bans themself" "$CODE"
sql "UPDATE users SET status='active', timeout_until=NULL WHERE id=$ADMIN_ID" >/dev/null

echo "== cross-module: product owned by a user who is later banned"
req POST /auth/login "" "{\"email\":\"alice@example.com\",\"password\":\"$PW\"}"; ALICE=$(field token)
req POST /products "$ALICE" '{"title":"Alice lamp","price":20,"quantity":1,"category":"Home & Garden"}'; check "create product" 201 "$CODE"; PID=$(field id)
check "  seller_id is the user" "$ALICE_ID" "$(field seller_id)"
req GET /carts/me "$BOB" >/dev/null
req POST /carts/me/items "$BOB" "{\"product_id\":$PID,\"quantity\":1}"; check "buyer adds the seller's product to the cart" 200 "$CODE"
req PATCH "/admin/users/$ALICE_ID/ban" "$ADMIN"; check "ban the seller" 200 "$CODE"
req GET "/products/$PID";                   check "banned seller's product is hidden (detail)" 404 "$CODE"
req GET "/products?search=Alice%20lamp"; check "  and hidden from the listing (200)" 200 "$CODE"; check "    no match" 0 "$(printf '%s' "$BODY" | grep -o '"total":[0-9]*' | cut -d: -f2)"
req POST /carts/me/items "$BOB" "{\"product_id\":$PID,\"quantity\":1}"; check "  and cannot be added to a cart" 404 "$CODE"
req POST /carts/me/checkout "$BOB";         check "  and a cart that already has it cannot check out" 409 "$CODE"
req GET /users/me "$ALICE";                 check "banned seller's old token is refused" 403 "$CODE"
req PATCH "/admin/users/$ALICE_ID/unban" "$ADMIN"; check "unban the seller" 200 "$CODE"
req GET "/products/$PID";                   check "product is public again, with no change to it" 200 "$CODE"
req GET "/products?search=Alice%20lamp"; check "  and listed again" 1 "$(printf '%s' "$BODY" | grep -o '"total":[0-9]*' | cut -d: -f2)"
req GET /users/me "$ALICE";                 check "seller's old token works again, without logging in" 200 "$CODE"
req PATCH "/admin/users/$ALICE_ID/timeout" "$ADMIN" '{"duration_hours":2}'; check "timeout the seller" 200 "$CODE"
req GET "/products/$PID";                   check "product of a seller in timeout is hidden" 404 "$CODE"
sql "UPDATE users SET timeout_until = NOW() - INTERVAL '1 minute' WHERE id=$ALICE_ID" >/dev/null
req GET "/products/$PID";                   check "when the timeout ends the product is back on its own" 200 "$CODE"
req GET /users/me "$ALICE";                 check "  and so is the seller's access" 200 "$CODE"
req POST /carts/me/checkout "$BOB";         check "  and the buyer can check out" 201 "$CODE"
sql "UPDATE users SET status='active', timeout_until=NULL WHERE id=$ALICE_ID" >/dev/null
req PATCH "/products/$PID/status" "$ALICE"; check "seller deactivates the product herself" 200 "$CODE"
req PATCH "/admin/users/$ALICE_ID/ban" "$ADMIN" >/dev/null
req PATCH "/admin/users/$ALICE_ID/unban" "$ADMIN" >/dev/null
req GET "/products/$PID";                   check "unban keeps what the seller chose: still inactive" 404 "$CODE"
req POST /products "$ALICE" '{"title":"Alice desk","price":90,"quantity":1}'; PID2=$(field id)
fk=$(sql "DELETE FROM users WHERE id=$ALICE_ID" 2>&1 | grep -o 'products_seller_id_fkey' | head -1)
check "deleting a seller with products is blocked by the FK" products_seller_id_fkey "$fk"
req DELETE "/products/$PID" "$ADMIN";       check "a product that already has an order cannot be deleted" 409 "$CODE"
req DELETE "/products/$PID2" "$ADMIN";      check "admin deletes the other product" 200 "$CODE"

echo
summary
