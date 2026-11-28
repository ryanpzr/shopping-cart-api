#!/bin/sh
# Smoke test for the cart and checkout endpoints against the docker-compose stack.
. "$(dirname "$0")/lib.sh"
wait_for_api 90 || { echo "API is not up"; exit 1; }
reset_db

user() { req POST /auth/register "" "{\"name\":\"$1\",\"email\":\"$2\",\"password\":\"$PW\"}"; field token; }
item_id() { sql "SELECT ci.id FROM cart_items ci JOIN carts c ON c.id = ci.cart_id WHERE c.buyer_id = $1 AND c.status = 'active' AND ci.product_id = $2"; }
uid() { sql "SELECT id FROM users WHERE email = '$1'"; }
product() { req POST /products "$S" "$1"; field id; }

S=$(user Seller seller@example.com); B=$(user Buyer buyer@example.com); C=$(user Carol carol@example.com)
B_ID=$(uid buyer@example.com); C_ID=$(uid carol@example.com)
P1=$(product '{"title":"Keyboard","price":199.90,"discount_percentage":15,"quantity":5,"category":"Electronics"}')
P2=$(product '{"title":"Lamp","price":45,"quantity":1,"category":"Home & Garden"}')
P3=$(product '{"title":"Hidden","price":10,"quantity":5}'); req PATCH "/products/$P3/status" "$S"

echo "== get cart"
req GET /carts/me "";                    check "no token" 401 "$CODE"
req GET /carts/me "$B";                  check "first GET creates the cart" 200 "$CODE"; CART1=$(field id)
check "  empty cart total" 0.00 "$(field total)"; check "  status" active "$(field status)"
req GET /carts/me "$B";                  check "second GET returns the same cart" "$CART1" "$(field id)"
for i in 1 2 3 4 5 6 7 8 9 10; do curl -s -o /dev/null -H "Authorization: Bearer $C" "$API/carts/me" & done; wait
check "10 concurrent first GETs create one active cart" 1 "$(sql "SELECT COUNT(*) FROM carts WHERE buyer_id = $C_ID AND status = 'active'")"

echo "== add item"
req POST /carts/me/items "$B" "{\"product_id\":$P1,\"quantity\":2}"; check "add keyboard x2" 200 "$CODE"
check "  price_snapshot is the sale price (199.90 -15%)" 169.92 "$(field price_snapshot)"
check "  total" 339.84 "$(field total)"
req POST /carts/me/items "$B" "{\"product_id\":$P1,\"quantity\":1}"; check "add the same product again" 200 "$CODE"
check "  quantities are summed" 3 "$(field quantity)"
check "  still one line for the product" 1 "$(sql "SELECT COUNT(*) FROM cart_items WHERE cart_id = $CART1 AND product_id = $P1")"
req POST /carts/me/items "$B" "{\"product_id\":$P1,\"quantity\":3}"; check "combined quantity above stock (6 > 5)" 409 "$CODE"
req POST /carts/me/items "$B" "{\"product_id\":$P2,\"quantity\":1}"; check "add lamp" 200 "$CODE"
check "  total 3 x 169.92 + 45.00" 554.76 "$(field total)"; check "  subtotal = total" 554.76 "$(field subtotal)"
check "  discount_total" 0.00 "$(field discount_total)"
req POST /carts/me/items "$B" '{"product_id":99999,"quantity":1}'; check "missing product" 404 "$CODE"
req POST /carts/me/items "$B" "{\"product_id\":$P3,\"quantity\":1}"; check "inactive product" 404 "$CODE"
req POST /carts/me/items "$S" "{\"product_id\":$P1,\"quantity\":1}"; check "seller adds own product" 403 "$CODE"
req POST /carts/me/items "$B" "{\"product_id\":$P1,\"quantity\":0}"; check "quantity 0" 400 "$CODE"
req POST /carts/me/items "$B" '{"quantity":1}';                     check "missing product_id" 400 "$CODE"
req POST /carts/me/items "$B" '{"product_id":"x","quantity":1}';    check "product_id of the wrong type" 400 "$CODE"

echo "== change quantity / remove"
I1=$(item_id "$B_ID" "$P1"); I2=$(item_id "$B_ID" "$P2")
req PATCH "/carts/me/items/$I1" "$B" '{"quantity":2}';  check "set keyboard quantity to 2" 200 "$CODE"
check "  total 2 x 169.92 + 45.00" 384.84 "$(field total)"
req PATCH "/carts/me/items/$I1" "$B" '{"quantity":0}';  check "quantity 0" 400 "$CODE"
req PATCH "/carts/me/items/$I1" "$B" '{"quantity":9}';  check "quantity above stock" 409 "$CODE"
req PATCH /carts/me/items/99999 "$B" '{"quantity":1}';  check "unknown item" 404 "$CODE"
req PATCH "/carts/me/items/$I1" "$C" '{"quantity":1}';  check "another user's item (PATCH)" 404 "$CODE"
req DELETE "/carts/me/items/$I1" "$C";                  check "another user's item (DELETE)" 404 "$CODE"
req POST /carts/me/items "$C" "{\"product_id\":$P2,\"quantity\":1}"; IC=$(item_id "$C_ID" "$P2")
req DELETE "/carts/me/items/$IC" "$C";                  check "remove own item" 200 "$CODE"; check "  cart is empty again" 0.00 "$(field total)"
req DELETE "/carts/me/items/$IC" "$C";                  check "remove it twice" 404 "$CODE"

echo "== checkout: price changed"
req PUT "/products/$P1" "$S" '{"discount_percentage":10}'
req POST /carts/me/checkout "$B";        check "checkout after a price change" 409 "$CODE"
check "  no order placed" 0 "$(sql "SELECT COUNT(*) FROM orders WHERE buyer_id = $B_ID")"
check "  snapshot refreshed to 179.91 (199.90 -10%)" 179.91 "$(sql "SELECT price_snapshot FROM cart_items WHERE id = $I1")"
req GET /carts/me "$B";                  check "  cart total with the new price" 404.82 "$(field total)"
check "  stock untouched" 5 "$(sql "SELECT quantity FROM products WHERE id = $P1")"

echo "== checkout"
req POST /carts/me/checkout "$B";        check "checkout" 201 "$CODE"; ORDER=$(field id)
check "  status" pending "$(field status)"; check "  total 2 x 179.91 + 45.00" 404.82 "$(field total_price)"
check "  order stored with that total" 404.82 "$(sql "SELECT total_price FROM orders WHERE id = $ORDER")"
check "  order items stored" 2 "$(sql "SELECT COUNT(*) FROM order_items WHERE order_id = $ORDER")"
check "  item keeps unit price and discount" "199.90|10" "$(sql "SELECT unit_price_snapshot || '|' || discount_snapshot FROM order_items WHERE order_id = $ORDER AND product_id = $P1")"
check "  keyboard stock 5 -> 3" 3 "$(sql "SELECT quantity FROM products WHERE id = $P1")"
check "  lamp stock 1 -> 0" 0 "$(sql "SELECT quantity FROM products WHERE id = $P2")"
check "  old cart checked out" checked_out "$(sql "SELECT status FROM carts WHERE id = $CART1")"
req GET /carts/me "$B";                  check "  next GET opens a new empty cart" 0.00 "$(field total)"
[ "$(field id)" != "$CART1" ] && check "  new cart id differs" yes yes || check "  new cart id differs" yes no
req POST /carts/me/checkout "$B";        check "checkout an empty cart" 409 "$CODE"
req POST /carts/me/items "$B" "{\"product_id\":$P2,\"quantity\":1}"; check "sold-out product cannot be added" 409 "$CODE"

echo "== product delete guard and carts"
req DELETE "/products/$P1" "$S";         check "delete product in a pending order" 409 "$CODE"
sql "UPDATE orders SET status = 'delivered' WHERE id = $ORDER" >/dev/null
req DELETE "/products/$P2" "$S";         check "delete product only in a delivered order (was 500)" 409 "$CODE"
check "  product kept" 1 "$(sql "SELECT COUNT(*) FROM products WHERE id = $P2")"
check "  one order per cart enforced by the schema" orders_cart_id_key "$(sql "SELECT conname FROM pg_constraint WHERE conname = 'orders_cart_id_key'")"
dup=$(sql "INSERT INTO orders (cart_id, buyer_id, total_price) SELECT cart_id, buyer_id, 1 FROM orders WHERE id = $ORDER" 2>&1 | grep -o 'orders_cart_id_key' | head -1)
check "  second order for the same cart rejected by the database" orders_cart_id_key "$dup"
P5=$(product '{"title":"Mug","price":12.5,"quantity":3}')
req POST /carts/me/items "$C" "{\"product_id\":$P5,\"quantity\":2}"; check "carol adds the mug" 200 "$CODE"
req DELETE "/products/$P5" "$S";         check "delete product that is only in a cart" 200 "$CODE"
req GET /carts/me "$C";                  check "  it leaves carol's cart" 0.00 "$(field total)"

echo "== concurrency: 5 buyers, 2 units"
P6=$(product '{"title":"Last units","price":100,"quantity":2}')
for n in 1 2 3 4 5; do
  t=$(user "Racer $n" "racer$n@example.com"); echo "$t" > "$TMP/token$n"
  req POST /carts/me/items "$t" "{\"product_id\":$P6,\"quantity\":1}"
done
for n in 1 2 3 4 5; do
  curl -s -o /dev/null -w '%{http_code}\n' -X POST -H "Authorization: Bearer $(cat "$TMP/token$n")" "$API/carts/me/checkout" > "$TMP/code$n" &
done; wait
ok=$(cat "$TMP"/code* | grep -c 201); conflict=$(cat "$TMP"/code* | grep -c 409)
check "  exactly 2 checkouts succeed" 2 "$ok"; check "  the other 3 get 409" 3 "$conflict"
check "  stock ends at 0, never negative" 0 "$(sql "SELECT quantity FROM products WHERE id = $P6")"
check "  2 order items for the product" 2 "$(sql "SELECT COALESCE(SUM(quantity),0) FROM order_items WHERE product_id = $P6")"

echo "== concurrency: same buyer checks out twice at once"
D=$(user Dave dave@example.com)
P7=$(product '{"title":"Plenty","price":10,"quantity":50}')
req POST /carts/me/items "$D" "{\"product_id\":$P7,\"quantity\":3}"
for n in 1 2; do curl -s -o /dev/null -w '%{http_code}\n' -X POST -H "Authorization: Bearer $D" "$API/carts/me/checkout" > "$TMP/dup$n" & done; wait
check "  one 201" 1 "$(cat "$TMP"/dup* | grep -c 201)"; check "  one 409" 1 "$(cat "$TMP"/dup* | grep -c 409)"
check "  stock decremented once (50 -> 47)" 47 "$(sql "SELECT quantity FROM products WHERE id = $P7")"
check "  one order" 1 "$(sql "SELECT COUNT(*) FROM orders o JOIN users u ON u.id = o.buyer_id WHERE u.email = 'dave@example.com'")"

echo
summary
