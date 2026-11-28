#!/bin/sh
# Smoke test for the product endpoints against the docker-compose stack.
. "$(dirname "$0")/lib.sh"
wait_for_api 90 || { echo "API is not up"; exit 1; }
reset_db

token() { req POST /auth/register "" "{\"name\":\"$1\",\"email\":\"$2\",\"password\":\"Sm0ke-test-pass!\"}"; field token; }

A=$(token "Seller A" a@example.com)
B=$(token "Seller B" b@example.com)
# Admins are not created through the API: register, promote in the database, then log in again.
token Admin admin@example.com >/dev/null
docker exec database_sc psql -q -U root -d shopping_cart -c "UPDATE users SET role='admin' WHERE email='admin@example.com'" >/dev/null
req POST /auth/login "" '{"email":"admin@example.com","password":"Sm0ke-test-pass!"}'; ADMIN=$(field token)

echo "== create"
req POST /products "" '{"title":"Lamp","price":30,"quantity":2}';                         check "create without token" 401 "$CODE"
req POST /products "$A" '{"title":"Mechanical keyboard 75%","price":199.90,"quantity":5,"discount_percentage":15,"category":"Electronics"}'
check "create (A)" 201 "$CODE"; P1=$(field id)
check "  final_price 199.90 -15% = 169.92 (rounded)" 169.92 "$(field final_price)"
check "  status defaults to active" active "$(field status)"
req POST /products "$A" '{"title":"Desk lamp","price":45,"quantity":0,"category":"Home & Garden","seller_id":999}'
check "create with quantity 0 and seller_id in body" 201 "$CODE"; P2=$(field id)
check "  seller_id comes from token, not body" "$(echo "$A" | cut -d. -f2 | base64 -d 2>/dev/null | sed -E 's/.*"user_id":([0-9]+).*/\1/')" "$(field seller_id)"
req POST /products "$B" '{"title":"Go book","price":80,"quantity":10,"category":"Books"}'; check "create (B)" 201 "$CODE"; P3=$(field id)
req POST /products "$A" '{"price":10,"quantity":1}';                                       check "create without title" 400 "$CODE"
req POST /products "$A" '{"title":"X","price":0,"quantity":1}';                           check "create with price 0" 400 "$CODE"
req POST /products "$A" '{"title":"X","price":10}';                                       check "create without quantity" 400 "$CODE"
req POST /products "$A" '{"title":"X","price":10,"quantity":1,"discount_percentage":81}'; check "create with discount 81" 400 "$CODE"
req POST /products "$A" '{"title":"X","price":10,"quantity":1,"category":"books"}';      check "create with unknown category (case matters)" 400 "$CODE"
req POST /products "$A" '{"title":"X","price":1000000.01,"quantity":1}';                  check "create with price above 1,000,000" 400 "$CODE"

echo "== list / get (public)"
req GET /products;                           check "list" 200 "$CODE"; check "  total" 3 "$(field total)"
req GET "/products?category=Books";          check "  filter category=Books -> total" 1 "$(field total)"
req GET "/products?category=Home+%26+Garden"; check "  filter category=Home & Garden -> total" 1 "$(field total)"
req GET "/products?category=Weapons";        check "list with unknown category" 400 "$CODE"
req GET "/products?min_price=40&max_price=90"; check "  filter price 40..90 -> total" 2 "$(field total)"
req GET "/products?search=KEYBOARD";         check "  search is case-insensitive -> total" 1 "$(field total)"
req GET "/products?search=75%25";            check "  search '75%' matches literally -> total" 1 "$(field total)"
req GET "/products?search=%25";              check "  search '%' is not a wildcard -> total" 1 "$(field total)"
req GET "/products?limit=1";                 check "  limit=1 -> meta.limit" 1 "$(field limit)"
req GET "/products?limit=1000";              check "  limit=1000 capped -> meta.limit" 100 "$(field limit)"
req GET "/products?min_price=50&max_price=10"; check "list with min_price > max_price" 400 "$CODE"
req GET "/products?min_price=abc";           check "list with min_price=abc" 400 "$CODE"
req GET "/products/$P1";                     check "get by id" 200 "$CODE"
req GET /products/99999;                     check "get missing id" 404 "$CODE"
req GET /products/abc;                       check "get invalid id" 400 "$CODE"

echo "== update"
req PUT "/products/$P1" "$A" '{"price":100,"discount_percentage":50}'; check "partial update by owner" 200 "$CODE"
check "  final_price recalculated" 50 "$(field final_price)"
check "  title untouched" "Mechanical keyboard 75%" "$(field title)"
req PUT "/products/$P1" "$B" '{"price":1}';    check "update by non-owner" 403 "$CODE"
req PUT "/products/$P1" "$A" '{}';             check "update with empty body" 400 "$CODE"
req PUT "/products/$P1" "$A" '{"quantity":-1}'; check "update with negative quantity" 400 "$CODE"
req PUT /products/99999 "$A" '{"price":1}';    check "update missing id" 404 "$CODE"
req PUT "/products/$P2" "$A" '{"description":"Warm light","photo":"https://cdn.example.com/l.jpg"}'
check "set description and photo" 200 "$CODE"; check "  description set" "Warm light" "$(field description)"
req PUT "/products/$P2" "$A" '{"category":null,"description":null,"photo":null}'
check "clear category, description and photo with null" 200 "$CODE"
check "  category cleared" null "$(field category)"; check "  description cleared" null "$(field description)"
check "  photo cleared" null "$(field photo)"; check "  title kept" "Desk lamp" "$(field title)"
req PUT "/products/$P2" "$A" '{"title":null}';  check "null title rejected" 400 "$CODE"
req PUT "/products/$P2" "$A" '{"price":null}';  check "null price rejected" 400 "$CODE"
req PUT "/products/$P2" "$A" '{"category":"Toys"}'; check "set category back" 200 "$CODE"; check "  category" Toys "$(field category)"

echo "== toggle"
req PATCH "/products/$P1/status" "$B";         check "toggle by non-owner" 403 "$CODE"
req PATCH "/products/$P1/status" "$A";         check "toggle by owner" 200 "$CODE"; check "  -> inactive" inactive "$(field status)"
req GET "/products/$P1";                       check "inactive product hidden from get" 404 "$CODE"
req GET /products;                             check "inactive product hidden from list -> total" 2 "$(field total)"
req PATCH "/products/$P1/status" "$A";         check "toggle back" 200 "$CODE"; check "  -> active" active "$(field status)"

echo "== delete"
req DELETE "/products/$P1" "$B";               check "delete by non-owner client" 403 "$CODE"
req DELETE "/products/$P1" "$A";               check "delete by owner (no order tables yet)" 200 "$CODE"
req GET "/products/$P1";                       check "deleted product is gone" 404 "$CODE"
req DELETE /products/99999 "$A";               check "delete missing id" 404 "$CODE"
req POST /products "$B" '{"title":"Temp","price":5,"quantity":1}'; P4=$(field id)
req DELETE "/products/$P4" "$ADMIN";           check "admin deletes another user's product" 200 "$CODE"

echo "== order guard query (run directly; the API uses the NoOrders stub until Phase 3)"
q="SELECT EXISTS (SELECT 1 FROM order_items oi JOIN orders o ON o.id = oi.order_id WHERE oi.product_id = \$1 AND o.status = ANY(\$2))"
out=$(docker exec -i database_sc psql -tA -U root -d shopping_cart <<SQL
CREATE TEMP TABLE orders (id SERIAL PRIMARY KEY, status VARCHAR(15) NOT NULL);
CREATE TEMP TABLE order_items (id SERIAL PRIMARY KEY, order_id INT, product_id INT NOT NULL);
INSERT INTO orders (status) VALUES ('paid'), ('cancelled');
INSERT INTO order_items (order_id, product_id) VALUES (1, 10), (2, 20);
PREPARE has_orders(int, text[]) AS $q;
EXECUTE has_orders(10, '{pending,paid,shipped}');
EXECUTE has_orders(20, '{pending,paid,shipped}');
SQL
)
check "  product in a paid order -> true" t "$(echo "$out" | grep -E "^[tf]$" | sed -n 1p)"
check "  product only in a cancelled order -> false" f "$(echo "$out" | grep -E "^[tf]$" | sed -n 2p)"
req DELETE "/products/$P3" "$B";               check "delete works while orders do not exist (NoOrders)" 200 "$CODE"

echo "== schema keeps only the structural discount check"
c=$(docker exec database_sc psql -tA -U root -d shopping_cart -c "SELECT pg_get_constraintdef(oid) FROM pg_constraint WHERE conname='products_discount_percentage_check'")
check "  CHECK is 0..100" "CHECK (((discount_percentage >= 0) AND (discount_percentage <= 100)))" "$c"

echo "== errors do not leak internals"
docker exec database_sc psql -q -U root -d shopping_cart -c "ALTER TABLE products RENAME TO products_tmp" >/dev/null
req GET /products;                             check "list while table is missing" 500 "$CODE"
check "  body is generic" '{"error":"internal server error"}' "$BODY"
docker exec database_sc psql -q -U root -d shopping_cart -c "ALTER TABLE products_tmp RENAME TO products" >/dev/null

echo
summary
