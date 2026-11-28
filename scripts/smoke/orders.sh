#!/bin/sh
# Smoke test for the order endpoints and the product delete interactions,
# against the docker-compose stack.
. "$(dirname "$0")/lib.sh"
wait_for_api 90 || { echo "API is not up"; exit 1; }
reset_db

user() { req POST /auth/register "" "{\"name\":\"$1\",\"email\":\"$2\",\"password\":\"$PW\"}"; field token; }
product() { req POST /products "$S" "$1"; field id; }
stock() { sql "SELECT quantity FROM products WHERE id = $1"; }
status_of() { sql "SELECT status FROM orders WHERE id = $1"; }
# order <token> <product_id> <quantity>: add to the cart and check out, prints the order id
order() { req POST /carts/me/items "$1" "{\"product_id\":$2,\"quantity\":$3}" >/dev/null; req POST /carts/me/checkout "$1"; field id; }

S=$(user Seller seller@example.com); B=$(user Buyer buyer@example.com); C=$(user Carol carol@example.com)
user Root root@example.com >/dev/null
sql "UPDATE users SET role='admin' WHERE email='root@example.com'" >/dev/null
req POST /auth/login "" "{\"email\":\"root@example.com\",\"password\":\"$PW\"}"; ADMIN=$(field token)

P1=$(product '{"title":"Keyboard","price":199.90,"discount_percentage":15,"quantity":10}')
P2=$(product '{"title":"Lamp","price":45,"quantity":5}')
P3=$(product '{"title":"Desk","price":100,"quantity":4}')

# O1: keyboard x2 + lamp x1 (buyer B)
req POST /carts/me/items "$B" "{\"product_id\":$P1,\"quantity\":2}" >/dev/null
req POST /carts/me/items "$B" "{\"product_id\":$P2,\"quantity\":1}" >/dev/null
req POST /carts/me/checkout "$B"; O1=$(field id)
O2=$(order "$B" "$P3" 1)      # O2: desk x1 (buyer B)
O3=$(order "$C" "$P2" 2)      # O3: lamp x2 (buyer C)
check "setup: stock after the three checkouts (keyboard, lamp, desk)" "8 2 3" "$(stock $P1) $(stock $P2) $(stock $P3)"

echo "== list my orders"
req GET /orders/me "";                       check "no token" 401 "$CODE"
req GET /orders/me "$B";                     check "list (B)" 200 "$CODE"; check "  total" 2 "$(field total)"
ids=$(printf '%s' "$BODY" | grep -o '"id":[0-9]*' | cut -d: -f2 | tr '\n' ' ')
check "  newest first: ids are O2 then O1" "$O2 $O1 " "$ids"
req GET "/orders/me?limit=1&offset=1" "$B";  check "  limit=1 offset=1 returns the older order O1" "$O1" "$(field id)"
check "  meta.limit" 1 "$(field limit)"; check "  meta.offset" 1 "$(field offset)"
req GET "/orders/me?limit=500" "$B";         check "  limit capped at 100" 100 "$(field limit)"
req GET "/orders/me?limit=ten" "$B";         check "  invalid limit" 400 "$CODE"
req GET /orders/me "$C";                     check "list (C) sees only their own" 1 "$(field total)"
D=$(user Dave dave@example.com); req GET /orders/me "$D"; check "user without orders: empty list" 0 "$(field total)"
check "  data is an empty array, not null" '"data":[]' "$(printf '%s' "$BODY" | grep -o '"data":\[\]')"

echo "== get order"
req GET "/orders/$O1" "$B";                  check "owner reads O1" 200 "$CODE"
check "  status" pending "$(field status)"; check "  total 2 x 169.92 + 45.00" 384.84 "$(field total_price)"
check "  items carry title and prices" 2 "$(printf '%s' "$BODY" | grep -o '"title"' | wc -l | tr -d ' ')"
check "  keyboard sale price" 169.92 "$(printf '%s' "$BODY" | grep -o '"title":"Keyboard"[^}]*' | sed -E 's/.*"sale_price":([0-9.]+).*/\1/')"
req GET "/orders/$O1" "$C";                  check "another client reads O1 (spec: 403)" 403 "$CODE"
req GET "/orders/$O1" "$ADMIN";              check "admin reads O1" 200 "$CODE"
req GET /orders/99999 "$B";                  check "missing order" 404 "$CODE"
req GET /orders/99999 "$C";                  check "missing order is 404 for anyone, not 403" 404 "$CODE"
req GET /orders/abc "$B";                    check "invalid id" 400 "$CODE"
req GET "/orders/$O1" "";                    check "no token" 401 "$CODE"

echo "== cancel (buyer)"
req PATCH "/orders/$O1/cancel" "$C";         check "another user cancels O1" 403 "$CODE"
check "  O1 still pending, stock untouched" "pending 8 2" "$(status_of $O1) $(stock $P1) $(stock $P2)"
req PATCH "/orders/$O2/cancel" "$B";         check "owner cancels O2" 200 "$CODE"; check "  status" cancelled "$(field status)"
check "  desk stock back 3 -> 4" 4 "$(stock $P3)"
req PATCH "/orders/$O2/cancel" "$B";         check "cancel it again" 409 "$CODE"
check "  stock not given back twice" 4 "$(stock $P3)"
req PATCH /orders/99999/cancel "$B";         check "cancel a missing order" 404 "$CODE"
req PATCH /orders/abc/cancel "$B";           check "invalid id" 400 "$CODE"
req PATCH "/orders/$O1/cancel" "";           check "no token" 401 "$CODE"

echo "== admin status"
req PATCH "/admin/orders/$O1/status" "$B"  '{"status":"paid"}'; check "client on the admin route" 403 "$CODE"
req PATCH "/admin/orders/$O1/status" ""    '{"status":"paid"}'; check "no token" 401 "$CODE"
req PATCH "/admin/orders/$O1/status" "$ADMIN" '{"status":"shipped"}'; check "pending -> shipped (skips a step)" 409 "$CODE"
req PATCH "/admin/orders/$O1/status" "$ADMIN" '{"status":"paid"}';    check "pending -> paid" 200 "$CODE"; check "  status" paid "$(field status)"
req PATCH "/admin/orders/$O1/status" "$ADMIN" '{"status":"pending"}'; check "paid -> pending (backwards)" 409 "$CODE"
req PATCH "/admin/orders/$O1/status" "$ADMIN" '{"status":"paid"}';    check "paid -> paid (same status)" 409 "$CODE"
req PATCH "/orders/$O1/cancel" "$B";                                  check "buyer cancels a paid order" 409 "$CODE"
req PATCH "/admin/orders/$O1/status" "$ADMIN" '{"status":"cancelled"}'; check "admin cancels a paid order" 409 "$CODE"
check "  stock untouched by the refused cancellations" "8 2" "$(stock $P1) $(stock $P2)"
req PATCH "/admin/orders/$O1/status" "$ADMIN" '{"status":"shipped"}'; check "paid -> shipped" 200 "$CODE"
req PATCH "/admin/orders/$O1/status" "$ADMIN" '{"status":"delivered"}'; check "shipped -> delivered" 200 "$CODE"; check "  status" delivered "$(field status)"
req PATCH "/admin/orders/$O1/status" "$ADMIN" '{"status":"paid"}';    check "delivered -> paid" 409 "$CODE"
req PATCH "/admin/orders/$O1/status" "$ADMIN" '{"status":"cancelled"}'; check "delivered -> cancelled" 409 "$CODE"
req PATCH "/admin/orders/$O2/status" "$ADMIN" '{"status":"paid"}';    check "cancelled -> paid" 409 "$CODE"
req PATCH "/admin/orders/$O1/status" "$ADMIN" '{"status":"refunded"}'; check "unknown status" 400 "$CODE"
req PATCH "/admin/orders/$O1/status" "$ADMIN" '{"status":"PAID"}';    check "status in the wrong case" 400 "$CODE"
req PATCH "/admin/orders/$O1/status" "$ADMIN" '{}';                   check "missing status" 400 "$CODE"
req PATCH "/admin/orders/$O1/status" "$ADMIN" '{"status":5}';         check "status of the wrong type" 400 "$CODE"
req PATCH /admin/orders/99999/status "$ADMIN" '{"status":"paid"}';    check "missing order" 404 "$CODE"
req PATCH /admin/orders/abc/status "$ADMIN" '{"status":"paid"}';      check "invalid id" 400 "$CODE"
req PATCH "/admin/orders/$O3/status" "$ADMIN" '{"status":"cancelled"}'; check "admin cancels pending O3" 200 "$CODE"; check "  status" cancelled "$(field status)"
check "  lamp stock back 2 -> 4" 4 "$(stock $P2)"

echo "== product delete after orders (policy: kept 409)"
O4=$(order "$B" "$P2" 1)
req DELETE "/products/$P2" "$S";         check "delete product in a pending order" 409 "$CODE"
req DELETE "/products/$P1" "$S";         check "delete product only in a delivered order" 409 "$CODE"
req DELETE "/products/$P3" "$S";         check "delete product only in a cancelled order" 409 "$CODE"
req DELETE "/products/$P3" "$ADMIN";     check "  also for the admin" 409 "$CODE"
check "  the three products are still there" 3 "$(sql "SELECT COUNT(*) FROM products WHERE id IN ($P1,$P2,$P3)")"
P5=$(product '{"title":"Never ordered","price":5,"quantity":1}')
req DELETE "/products/$P5" "$S";         check "delete a product with no orders" 200 "$CODE"

echo "== concurrency: cancel races"
P6=$(product '{"title":"Race","price":10,"quantity":3}')
O5=$(order "$B" "$P6" 2)
check "  setup: stock 3 -> 1 after the order" 1 "$(stock $P6)"
for n in 1 2 3; do
  curl -s -o /dev/null -w '%{http_code}\n' -X PATCH -H "Authorization: Bearer $B" "$API/orders/$O5/cancel" > "$TMP/buyer$n" &
  curl -s -o /dev/null -w '%{http_code}\n' -X PATCH -H "$J" -H "Authorization: Bearer $ADMIN" -d '{"status":"cancelled"}' "$API/admin/orders/$O5/status" > "$TMP/admin$n" &
done; wait
check "  exactly one of 6 concurrent cancellations succeeds" 1 "$(cat "$TMP"/buyer* "$TMP"/admin* | grep -c 200)"
check "  the other 5 get 409" 5 "$(cat "$TMP"/buyer* "$TMP"/admin* | grep -c 409)"
check "  stock given back once: 1 -> 3, not 5 or 7" 3 "$(stock $P6)"
check "  order ends cancelled" cancelled "$(status_of $O5)"

echo "== concurrency: status change races"
P8=$(product '{"title":"Steps","price":10,"quantity":5}')
O6=$(order "$B" "$P8" 1)
for n in 1 2 3 4; do
  curl -s -o /dev/null -w '%{http_code}\n' -X PATCH -H "$J" -H "Authorization: Bearer $ADMIN" -d '{"status":"paid"}' "$API/admin/orders/$O6/status" > "$TMP/step$n" &
done; wait
check "  four admins set paid at once: one 200, three 409" "1 3" "$(grep -c 200 "$TMP"/step* | awk -F: '{s+=$2} END{print s}') $(grep -c 409 "$TMP"/step* | awk -F: '{s+=$2} END{print s}')"
check "  order is paid" paid "$(status_of $O6)"

echo "== concurrency: checkout x delete of the same product"
rm -f "$TMP"/race-*
for i in 1 2 3 4 5 6 7 8; do
  PR=$(product '{"title":"Contested","price":10,"quantity":3}')
  req POST /carts/me/items "$D" "{\"product_id\":$PR,\"quantity\":1}" >/dev/null
  curl -s -o /dev/null -w '%{http_code}\n' -X POST -H "Authorization: Bearer $D" "$API/carts/me/checkout" > "$TMP/race-checkout-$i" &
  curl -s -o /dev/null -w '%{http_code}\n' -X DELETE -H "Authorization: Bearer $S" "$API/products/$PR" > "$TMP/race-delete-$i" &
  wait
  echo "$PR" > "$TMP/race-product-$i"
done
five_hundreds=$(cat "$TMP"/race-checkout-* "$TMP"/race-delete-* | grep -c '^5')
check "  no 5xx in 8 rounds" 0 "$five_hundreds"
bad=0; ordered_and_deleted=0
for i in 1 2 3 4 5 6 7 8; do
  c=$(cat "$TMP/race-checkout-$i"); d=$(cat "$TMP/race-delete-$i"); p=$(cat "$TMP/race-product-$i")
  case "$c-$d" in 201-409|409-200) ;; *) bad=$((bad+1)); echo "      round $i: checkout=$c delete=$d" ;; esac
  # an order never points to a product that no longer exists
  n=$(sql "SELECT COUNT(*) FROM order_items oi LEFT JOIN products p ON p.id = oi.product_id WHERE oi.product_id = $p AND p.id IS NULL")
  [ "$n" = "0" ] || ordered_and_deleted=$((ordered_and_deleted+1))
done
check "  every round ends as (checkout 201, delete 409) or (checkout 409, delete 200)" 0 "$bad"
check "  no order item points to a deleted product" 0 "$ordered_and_deleted"

echo
summary
