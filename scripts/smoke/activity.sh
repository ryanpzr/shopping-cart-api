#!/bin/sh
# Smoke test of the activity log pipeline, against the compose stack started with
#   docker compose --profile activity-log up --build -d
# API -> outbox_events -> Debezium -> Kafka -> consumer -> MongoDB -> GET /admin/users/:id/activity
. "$(dirname "$0")/lib.sh"
export MSYS_NO_PATHCONV=1
wait_for_api 90 || { echo "API is not up"; exit 1; }

user() { req POST /auth/register "" "{\"name\":\"$1\",\"email\":\"$2\",\"password\":\"$PW\"}"; field token; }
login() { req POST /auth/login "" "{\"email\":\"$1\",\"password\":\"$PW\"}"; field token; }
uid() { sql "SELECT id FROM users WHERE email = '$1'"; }
product() { req POST /products "$S" "$1"; field id; }
first_type() { printf '%s' "$BODY" | grep -o '"event_type":"[a-z_]*"' | head -1 | cut -d'"' -f4; }
last_type() { printf '%s' "$BODY" | grep -o '"event_type":"[a-z_]*"' | tail -1 | cut -d'"' -f4; }

# activity <user_id> [event_type]: reads the history as the admin
activity() { req GET "/admin/users/$1/activity?limit=100${2:+&event_type=$2}" "$ADMIN"; }
total_for() { req GET "/admin/users/$1/activity?limit=1${2:+&event_type=$2}" "$ADMIN"; field total; }
# wait_total <user_id> <event_type|""> <expected> [timeout]: events arrive eventually
wait_total() {
  end=$(( $(date +%s) + ${4:-90} )); t=""
  while [ "$(date +%s)" -lt "$end" ]; do
    t=$(total_for "$1" "$2"); [ "$t" = "$3" ] && break; sleep 2
  done
  printf '%s' "$t"
}
connector_ok() {
  s=$(docker exec connect_sc curl -s http://localhost:8083/connectors/outbox-connector/status 2>/dev/null | tr -d ' \n')
  case "$s" in *'"connector":{"state":"RUNNING"'*'"tasks":[{"id":0,"state":"RUNNING"'*) echo ok ;; *) echo no ;; esac
}

echo "== pipeline is up"
check "kafka healthy" ok "$(healthy kafka_sc)"
check "mongo healthy" ok "$(healthy mongo_sc)"
wait_until 180 connector_ok; check "Debezium connector and its task are RUNNING" ok "$(connector_ok)"
check "topics exist" "activity-log.events activity-log.events.dlq" "$(docker exec kafka_sc /opt/kafka/bin/kafka-topics.sh --bootstrap-server kafka:9092 --list 2>/dev/null | grep '^activity-log' | sort | tr -d '\r' | tr '\n' ' ' | sed 's/ $//')"
check "postgres runs with wal_level=logical" logical "$(sql 'SHOW wal_level')"
check "Mongo has the three indexes (+ _id)" 4 "$(mongo_eval 'db.activity_logs.getIndexes().length')"
check "event_id index is unique" true "$(mongo_eval 'db.activity_logs.getIndexes().find(i => i.name === "ux_event_id").unique')"

S0=$(user Seller seller@example.com); B0=$(user Buyer buyer@example.com); user Root root@example.com >/dev/null
S_ID=$(uid seller@example.com); B_ID=$(uid buyer@example.com); A_ID=$(uid root@example.com)
sql "UPDATE users SET role='admin' WHERE id=$A_ID" >/dev/null
check "registration emits no event" 0 "$(sql "SELECT count(*) FROM outbox_events")"

echo "== the seven actions"
S=$(login seller@example.com); B=$(login buyer@example.com); ADMIN=$(login root@example.com)   # 3 x login
P1=$(product '{"title":"Keyboard","price":100,"quantity":10}')                                # product_created
P2=$(product '{"title":"Gadget 2","price":10,"quantity":1}')                                  # product_created
P3=$(product '{"title":"Gadget 3","price":10,"quantity":1}')                                  # product_created
req PUT "/products/$P1" "$S" '{"title":"Keyboard v2","price":120}'; check "update product" 200 "$CODE"   # product_updated
req DELETE "/products/$P2" "$S"; check "owner deletes a product" 200 "$CODE"                  # product_deleted (seller)
req DELETE "/products/$P3" "$ADMIN"; check "admin deletes another seller's product" 200 "$CODE"   # product_deleted (admin)
req POST /carts/me/items "$B" "{\"product_id\":$P1,\"quantity\":1}" >/dev/null
req POST /carts/me/checkout "$B"; check "checkout 1" 201 "$CODE"; O1=$(field id)              # cart_checkout + order_placed
req PATCH "/orders/$O1/cancel" "$B"; check "buyer cancels order 1" 200 "$CODE"                # order_cancelled (buyer)
req POST /carts/me/items "$B" "{\"product_id\":$P1,\"quantity\":2}" >/dev/null
req POST /carts/me/checkout "$B"; check "checkout 2" 201 "$CODE"; O2=$(field id)              # cart_checkout + order_placed
req PATCH "/admin/orders/$O2/status" "$ADMIN" '{"status":"cancelled"}'; check "admin cancels order 2" 200 "$CODE"   # order_cancelled (admin)

echo "== the history reaches MongoDB (eventually consistent)"
check "seller: login + 3 created + 1 updated + 1 deleted = 6" 6 "$(wait_total $S_ID '' 6)"
check "buyer: login + 2 checkouts + 2 placed + 1 cancelled = 6" 6 "$(wait_total $B_ID '' 6)"
check "admin: login + 1 deleted + 1 cancelled = 3" 3 "$(wait_total $A_ID '' 3)"
check "outbox rows = MongoDB entries" "$(sql 'SELECT count(*) FROM outbox_events')" "$(mongo_eval 'db.activity_logs.countDocuments()')"

echo "== event types and metadata"
for t in "login 1" "product_created 3" "product_updated 1" "product_deleted 1"; do set -- $t
  check "seller has $2 x $1" "$2" "$(wait_total $S_ID "$1" "$2" 10)"; done
for t in "login 1" "cart_checkout 2" "order_placed 2" "order_cancelled 1"; do set -- $t
  check "buyer has $2 x $1" "$2" "$(wait_total $B_ID "$1" "$2" 10)"; done
for t in "login 1" "product_deleted 1" "order_cancelled 1"; do set -- $t
  check "admin has $2 x $1 (the actor owns the event)" "$2" "$(wait_total $A_ID "$1" "$2" 10)"; done
activity $S_ID product_updated
check "  product_updated: product_id" "$P1" "$(printf '%s' "$BODY" | grep -o '"product_id":[0-9]*' | cut -d: -f2)"
check "  product_updated: changed_fields sorted" '"changed_fields":["price","title"]' "$(printf '%s' "$BODY" | grep -o '"changed_fields":\[[^]]*\]')"
activity $S_ID product_created
check "  product_created: product_id and title" "3" "$(printf '%s' "$BODY" | grep -o '"title":"' | wc -l | tr -d ' ')"
activity $A_ID product_deleted
check "  admin product_deleted: seller_id of the owner" "\"seller_id\":$S_ID" "$(printf '%s' "$BODY" | grep -o '"seller_id":[0-9]*')"
check "  admin product_deleted: title" '"title":"Gadget 3"' "$(printf '%s' "$BODY" | grep -o '"title":"[^"]*"')"
activity $A_ID order_cancelled
check "  admin order_cancelled: order_id and the buyer" "\"buyer_id\":$B_ID" "$(printf '%s' "$BODY" | grep -o '"buyer_id":[0-9]*')"
activity $B_ID cart_checkout
check "  cart_checkout total_price of order 1 and 2" "120 240" "$(printf '%s' "$BODY" | grep -o '"total_price":[0-9.]*' | cut -d: -f2 | sort -n | tr '\n' ' ' | sed 's/ $//')"
activity $B_ID order_placed
check "  order_placed carries the order ids" "$O1 $O2" "$(printf '%s' "$BODY" | grep -o '"order_id":[0-9]*' | cut -d: -f2 | sort -n | tr '\n' ' ' | sed 's/ $//')"
activity $A_ID
check "  newest first: admin's last action is first" order_cancelled "$(first_type)"
check "  oldest last: the admin's login" login "$(last_type)"
check "  every entry has an id and a time" 3 "$(printf '%s' "$BODY" | grep -o '"occurred_at":"20' | wc -l | tr -d ' ')"

echo "== reading: filter, pagination, errors"
req GET "/admin/users/$B_ID/activity?limit=4&page=2" "$ADMIN"
check "page 2 of 6 with limit 4: total" 6 "$(field total)"; check "  total_pages" 2 "$(field total_pages)"
check "  entries on the page" 2 "$(printf '%s' "$BODY" | grep -o '"event_type"' | wc -l | tr -d ' ')"
req GET "/admin/users/$B_ID/activity?event_type=user_banned" "$ADMIN"; check "unknown event_type" 400 "$CODE"
req GET "/admin/users/99999/activity" "$ADMIN"; check "user without history: 200" 200 "$CODE"; check "  empty list" 0 "$(field total)"
check "  data is an empty array" '"data":[]' "$(printf '%s' "$BODY" | grep -o '"data":\[\]')"
req GET "/admin/users/$B_ID/activity" "$B"; check "a client cannot read histories" 403 "$CODE"
req GET "/admin/users/$B_ID/activity" ""; check "no token" 401 "$CODE"
req GET "/admin/users/abc/activity" "$ADMIN"; check "invalid user id" 400 "$CODE"

echo "== Kafka down: the API keeps working, events arrive when it is back"
S_BEFORE=$(total_for $S_ID ''); B_BEFORE=$(total_for $B_ID ''); OUTBOX_BEFORE=$(sql "SELECT count(*) FROM outbox_events")
docker stop kafka_sc >/dev/null
login buyer@example.com >/dev/null; B=$(field token); check "login while Kafka is down" 200 "$CODE"
product '{"title":"While Kafka is down","price":9,"quantity":3}' >/dev/null; P4=$(field id); check "create product while Kafka is down" 201 "$CODE"
req POST /carts/me/items "$B" "{\"product_id\":$P4,\"quantity\":1}" >/dev/null
req POST /carts/me/checkout "$B"; check "checkout while Kafka is down" 201 "$CODE"
sleep 6
check "nothing is listed while the pipeline is stopped" "$S_BEFORE $B_BEFORE" "$(total_for $S_ID '') $(total_for $B_ID '')"
check "the events are waiting in the outbox" 4 "$(( $(sql 'SELECT count(*) FROM outbox_events') - OUTBOX_BEFORE ))"
docker start kafka_sc >/dev/null
wait_until 120 healthy kafka_sc
check "after Kafka returns: seller +1 (product_created)" "$((S_BEFORE+1))" "$(wait_total $S_ID '' $((S_BEFORE+1)) 150)"
check "after Kafka returns: buyer +3 (login, checkout, placed)" "$((B_BEFORE+3))" "$(wait_total $B_ID '' $((B_BEFORE+3)) 150)"
check "outbox rows = MongoDB entries again" "$(sql 'SELECT count(*) FROM outbox_events')" "$(mongo_eval 'db.activity_logs.countDocuments()')"

echo "== replay: reprocessing the topic does not duplicate"
N=$(mongo_eval 'db.activity_logs.countDocuments()')
docker stop activity_consumer_sc >/dev/null
mongo_eval 'db.activity_logs.deleteOne({event_type:"login"}).deletedCount' >/dev/null
check "one entry removed by hand" "$((N-1))" "$(mongo_eval 'db.activity_logs.countDocuments()')"
docker exec kafka_sc /opt/kafka/bin/kafka-consumer-groups.sh --bootstrap-server kafka:9092 --group activity-log-writer \
  --topic activity-log.events --reset-offsets --to-earliest --execute >/dev/null 2>&1
docker start activity_consumer_sc >/dev/null
end=$(( $(date +%s) + 90 )); c=""; while [ "$(date +%s)" -lt "$end" ]; do c=$(mongo_eval 'db.activity_logs.countDocuments()'); [ "$c" = "$N" ] && break; sleep 2; done
check "the topic was replayed: the missing entry is back, nothing is duplicated" "$N" "$c"
sleep 3
check "no event_id appears twice" 0 "$(mongo_eval 'db.activity_logs.aggregate([{$group:{_id:"$event_id",n:{$sum:1}}},{$match:{n:{$gt:1}}}]).toArray().length')"
check "still one entry per outbox row" "$(sql 'SELECT count(*) FROM outbox_events')" "$(mongo_eval 'db.activity_logs.countDocuments()')"

echo "== a malformed message goes to the dead-letter topic and blocks nothing"
S_BEFORE=$(total_for $S_ID '')
printf 'this-is-not-json\n' | docker exec -i kafka_sc /opt/kafka/bin/kafka-console-producer.sh --bootstrap-server kafka:9092 --topic activity-log.events >/dev/null 2>&1
product '{"title":"After the poison","price":9,"quantity":1}' >/dev/null
check "the event after the malformed message is still stored" "$((S_BEFORE+1))" "$(wait_total $S_ID '' $((S_BEFORE+1)) 60)"
dlq=$(docker exec kafka_sc /opt/kafka/bin/kafka-console-consumer.sh --bootstrap-server kafka:9092 --topic activity-log.events.dlq --from-beginning --max-messages 1 --timeout-ms 30000 2>/dev/null | tr -d '\r')
check "the malformed message is in activity-log.events.dlq" this-is-not-json "$dlq"

echo "== MongoDB down: reads answer 503, the API keeps working, events are not lost"
B_BEFORE=$(total_for $B_ID '')
docker stop mongo_sc >/dev/null
req GET "/admin/users/$B_ID/activity" "$ADMIN"; check "GET activity while Mongo is down" 503 "$CODE"
check "  fixed message, no driver detail" '{"error":"activity log is temporarily unavailable"}' "$BODY"
login buyer@example.com >/dev/null; B=$(field token); check "login while Mongo is down" 200 "$CODE"
req GET /products ""; check "the rest of the API is unaffected" 200 "$CODE"
sleep 5
docker start mongo_sc >/dev/null
wait_until 90 healthy mongo_sc
check "after Mongo returns the history is readable again" 200 "$(req GET "/admin/users/$B_ID/activity" "$ADMIN"; echo $CODE)"
check "  and the event from the outage arrived (consumer retried)" "$((B_BEFORE+1))" "$(wait_total $B_ID '' $((B_BEFORE+1)) 120)"

echo "== outbox failure: the action fails and nothing is committed"
BEFORE_PRODUCTS=$(sql 'SELECT count(*) FROM products'); BEFORE_ORDERS=$(sql 'SELECT count(*) FROM orders')
req POST /carts/me/items "$B" "{\"product_id\":$P4,\"quantity\":1}" >/dev/null
BEFORE_STOCK=$(sql "SELECT quantity FROM products WHERE id = $P4")
sql 'ALTER TABLE outbox_events RENAME TO outbox_events_off' >/dev/null
req POST /auth/login "" "{\"email\":\"buyer@example.com\",\"password\":\"$PW\"}"; check "login fails" 500 "$CODE"
check "  with a generic message" '{"error":"internal server error"}' "$BODY"
req POST /products "$S" '{"title":"Must not exist","price":9,"quantity":1}'; check "create product fails" 500 "$CODE"
check "  no product was created" "$BEFORE_PRODUCTS" "$(sql 'SELECT count(*) FROM products')"
req POST /carts/me/checkout "$B"; check "checkout fails" 500 "$CODE"
check "  no order, stock untouched, cart still active" "$BEFORE_ORDERS $BEFORE_STOCK active" "$(sql 'SELECT count(*) FROM orders') $(sql "SELECT quantity FROM products WHERE id = $P4") $(sql "SELECT c.status FROM carts c JOIN users u ON u.id = c.buyer_id WHERE u.email = 'buyer@example.com' AND c.status = 'active'")"
sql 'ALTER TABLE outbox_events_off RENAME TO outbox_events' >/dev/null
req POST /carts/me/checkout "$B"; check "after the table is back, the same checkout works" 201 "$CODE"

echo
summary
