# Shopping Cart API

[![CI](https://github.com/ryanpzr/shopping-cart-api/actions/workflows/ci.yml/badge.svg)](https://github.com/ryanpzr/shopping-cart-api/actions/workflows/ci.yml)
[![Smoke](https://github.com/ryanpzr/shopping-cart-api/actions/workflows/smoke.yml/badge.svg)](https://github.com/ryanpzr/shopping-cart-api/actions/workflows/smoke.yml)

REST API for a marketplace-style shopping cart, built with Go and Gin on PostgreSQL. It covers authentication, users, products, cart and checkout, orders, and an admin audit trail built on a transactional outbox with Debezium, Kafka and MongoDB.

## Live demo

```bash
docker compose up --build      # then open http://localhost:3000
```

A guided tour of the backend: ready-made scenarios run **real API calls** step by step, with an HTTP inspector beside them (request, response, status, latency, the decoded JWT) and the business rule each step proves (`BR-...`, linked to the [spec](sdd/specs/business-rules.md)). Every step asserts its result, so each scenario is a live test, and the data is unique per run, so you can repeat them. Admin scenarios log in as the demo admin `demo-admin@example.com` / `Demo-admin-pass1!` (created by a one-shot compose job; local demo only).

| # | Scenario | What it shows |
|---|---|---|
| 1 | Auth and JWT | register, duplicate email (409 from the UNIQUE constraint), login, wrong password, protected route |
| 2 | Happy path | sell, search, cart with price snapshot, atomic checkout, stock and order history |
| 3 | Business guards | own product (403), over stock (409), invalid prices (400), wrong role (403) |
| 4 | Race for the last unit | 5 parallel checkouts for 1 unit: one 201, four 409, stock 0 (`SELECT ... FOR UPDATE`) |
| 5 | Order lifecycle | cancel returns the stock, forward-only status machine, no cancelling a paid order |
| 6 | Banned seller | access lost at once with the old token, products unavailable, restored on unban without a new login |
| 7 | Seller in timeout | same, with a timeout that the admin can lift early |
| 8 | Activity log | outbox, Debezium, Kafka, MongoDB: events arrive eventually (needs `docker compose --profile activity-log up --build`) |

<!-- Recordings: save them in docs/demo/ and uncomment the lines below.
![Race for the last unit](docs/demo/race.gif)
![Banned seller keeps no access](docs/demo/banned-seller.gif)
![Activity log pipeline](docs/demo/activity-log.gif)
Suggested takes (about 15 s each, with the inspector visible):
1. Scenario 4, "Run all": one 201 and four 409 in the inspector, then the stock check.
2. Scenario 6, "Run all": the old token gets 403, the product turns 404, then unban restores both.
3. Scenario 8 (activity-log profile): the arrival time of the events in the last checks.
-->

How it works, the tests and the development setup are in [Web demo](#web-demo).

## Tech Stack

- **Language:** Go 1.24
- **Framework:** Gin
- **Database:** PostgreSQL 16
- **Audit trail:** transactional outbox + Debezium (CDC) + Kafka + MongoDB (optional profile)
- **Auth:** JWT (HS256, 24h expiry)
- **Password hashing:** bcrypt
- **Container:** Docker + Docker Compose

## Project Structure

```
cmd/
  main.go        # The API
  activity-consumer/  # Kafka -> MongoDB consumer (activity-log profile)
config/          # Database connection setup
internal/
  app/           # Wiring (setup + route aggregation)
  auth/          # Auth module (register, login)
  user/
    domain/      # User entity
    shared/      # Repository (shared across features)
    features/
      get_me/              # GET /users/me
      update_me/           # PUT /users/me
      admin_get_user/      # GET /admin/users/:id
      admin_list_users/    # GET /admin/users
      admin_manage_user/   # PATCH /admin/users/:id/ban|timeout|unban
      admin_activity_log/  # GET /admin/users/:id/activity (reads MongoDB)
    routes.go    # Client and admin route mapping
  product/       # Product module (catalog, stock, delete guard)
  cart/
    domain/      # Cart, items, totals, stock rules
    shared/      # Repository + unit of work (cart, product and order repos in one transaction)
    features/
      get_cart/             # GET /carts/me
      add_item_to_cart/     # POST /carts/me/items
      change_item_quantity/ # PATCH /carts/me/items/:itemId
      remove_item/          # DELETE /carts/me/items/:itemId
      checkout/             # POST /carts/me/checkout
  order/
    domain/        # Order, status transitions, stock restore calculation
    shared/        # Repository + unit of work (order and product repos in one transaction)
    cancellation/  # Cancel an order and give the stock back (buyer and admin share it)
    features/
      list_orders/          # GET /orders/me
      get_order/            # GET /orders/:id
      cancel_order/         # PATCH /orders/:id/cancel
      admin_update_status/  # PATCH /admin/orders/:id/status
  activitylog/
    domain/        # Audit entry
    shared/        # MongoDB audit store (idempotent upsert, paged reads, indexes)
    consumer/      # Kafka consumer logic: commit after store, retry with backoff, DLQ
  testutil/dbtest/  # Transaction-per-test helper of the repository integration tests
pkg/
  apperrors/     # Typed error handling
  database/      # DBTX and WithinTx (transaction helper)
  jwt/           # JWT generate/parse
  middleware/    # Auth and role middleware
  outbox/        # Transactional outbox writer for audit events (+ purge of old rows)
  money/         # Money as integer cents (exact sums, NUMERIC and JSON support)
sdd/specs/       # Business rules and module specifications
scripts/smoke/   # End-to-end smoke tests (run against the compose stack)
db/migrations/   # SQL migration files
deploy/debezium/ # Debezium connector config for the outbox table
```

## Architecture

### Vertical slices

Each module groups its code by **feature**, not by technical layer. A feature owns everything one endpoint needs, so a change touches one folder:

```
internal/<module>/features/<feature>/
  handler.go    # HTTP: bind and validate input, call the usecase, write the response
  usecase.go    # Business rules and the choice of the error returned to the client
  ports.go      # Interfaces the usecase depends on (what it needs, not how it is done)
  dtos.go       # Request and response types
  *_test.go     # Unit tests with mocked ports
```

Code shared by the features of a module lives in `internal/<module>/shared/` (repository, unit of work) and in `internal/<module>/domain/` (entities and rules that do not depend on HTTP or SQL). `internal/app/setup` wires repository → usecase → handler for every module.

### Layer responsibilities

| Layer | Does | Does not |
|---|---|---|
| **Handler** | Parses and validates the request, calls the usecase, maps the result to HTTP via `apperrors.HandleError` | Business rules, SQL |
| **Usecase** | Business rules, authorization checks, decides which `apperrors` error the client gets, opens transactions through a unit of work | HTTP types, SQL |
| **Repository** | Talks to the database and returns data or plain errors | Business rules, `apperrors`: it never decides what the client sees |

Multi-step changes (checkout, cancellation, product delete) run in **one transaction** with the rows they touch locked (`SELECT … FOR UPDATE`, products always in id order to avoid deadlocks), so concurrent requests cannot oversell stock. Money is handled as integer cents (`pkg/money`) so sums are exact.

### Activity log: transactional outbox + CDC

Audited actions (login, product changes, checkout, order cancellation) write their event to an `outbox_events` table **in the same transaction** as the change, so the event exists if and only if the action was committed. The request path never talks to Kafka or MongoDB: Debezium reads the Postgres WAL and the rest is asynchronous.

```mermaid
flowchart LR
  API["API (Go)<br/>one Postgres transaction:<br/>business change + outbox row"] -->|WAL| DBZ["Debezium<br/>(Kafka Connect)"]
  DBZ --> K[("Kafka<br/>activity-log.events")]
  K --> C["activity-consumer (Go)<br/>idempotent upsert"]
  C -. malformed .-> DLQ[("activity-log.events.dlq")]
  C --> M[("MongoDB<br/>activity_logs")]
  M --> R["GET /admin/users/:id/activity"]
```

Delivery is at-least-once and the consumer is idempotent (unique `event_id`). Kafka or MongoDB being down never fails a user action; the history catches up when they return. The full decision record is in [06-activity-log.md](sdd/specs/modules/06-activity-log.md).

### Specs first

`sdd/specs/` holds the business rules (`business-rules.md`) and one spec per module, with the decisions and the implementation checklist. The code follows the specs, and [`openapi.yaml`](openapi.yaml) documents every endpoint: paste it into [Swagger Editor](https://editor.swagger.io) or run `npx @redocly/cli@2.84.0 build-docs openapi.yaml`, which writes `redoc-static.html`.

## Getting Started

### Prerequisites

- Docker and Docker Compose

### Environment Variables

Copy the example file and set a secret:

```bash
cp .env.example .env
# then set JWT_SECRET, e.g. with: openssl rand -base64 48
```

`JWT_SECRET` is **required** — the API refuses to start without it, and `docker compose` fails with an explicit message if it is missing.

The database connection is configured in `docker-compose.yml`. For local development, the defaults work out of the box — no changes needed.

### Running

```bash
# First run (creates database schema automatically)
docker compose down -v && docker compose up --build

# Subsequent runs
docker compose up --build
```

> Migrations in `db/migrations/` run automatically, in file order, on the first startup of the database (via `docker-entrypoint-initdb.d`). The backend waits for the database healthcheck before starting. To re-run migrations, reset the volume with `docker compose down -v`.
> **Upgrading an existing database volume:** migration `005_create_outbox_events.sql` only runs on an empty volume. Without it, login, product writes, checkout and cancellation answer `500` (the audit event cannot be written). Reset with `docker compose down -v`, or apply the file by hand: `docker exec -i database_sc psql -U root -d shopping_cart < db/migrations/005_create_outbox_events.sql`.

The API will be available at `http://localhost:8080` and the guided web demo at `http://localhost:3000` (see [Web demo](#web-demo)).

### Web demo

Open `http://localhost:3000` after `docker compose up --build`. It is a guided demo of the backend: a list of scenarios that run **real API calls** step by step, with an HTTP inspector next to them (request, response, status, latency, the decoded JWT) and the business rule each step proves (`BR-...`, linked to [the spec](sdd/specs/business-rules.md)). Every step asserts its result, so each scenario is a live test. Data is unique per run, so scenarios can be repeated freely.

The scenarios are listed in [Live demo](#live-demo) at the top. There is also an API reference page (Redoc over the same `openapi.yaml`).

- **Demo admin:** admins cannot be created through the API, so a one-shot `demo-seed` job inserts `demo-admin@example.com` / `Demo-admin-pass1!` (local demo only). The smoke tests empty the `users` table, which removes it; it comes back on the next `docker compose up`.
- **How it is served:** nginx serves the SPA and proxies `/api` to the backend (same origin, no CORS). The first `up` is slower because it also builds the SPA (Node 20).
- **Development:** `cd web && npm ci && npm run dev` (proxies to `http://localhost:8080`). The response shapes use types generated from `openapi.yaml` (`npm run gen:api`); CI fails if they are out of date.
- **Tests:** `npm test` (unit and structural, including that every rule id exists in the spec), `LIVE_API_URL=http://localhost:8080/api/v1 npm run test:live` (all scenarios against the real API; add `LIVE_ACTIVITY=1` with the activity-log profile), and `npm run test:e2e` (Playwright drives the UI; run `npx playwright install chromium` once). The scenario behavior is covered by the live and e2e tests in CI (`smoke.yml`) rather than by mocked unit tests, so they test the real contract.

### Activity log pipeline

The audit trail (outbox, Debezium, Kafka, MongoDB; see [Architecture](#activity-log-transactional-outbox--cdc)) is an optional compose profile, so the default `docker compose up` stays light (Postgres + API):

```bash
docker compose --profile activity-log up --build
```

It adds Kafka (KRaft), Kafka Connect with Debezium, MongoDB, the topic and connector setup jobs, and the consumer (`cmd/activity-consumer`). Malformed messages go to the `activity-log.events.dlq` topic. Details and the failure modes are in [06-activity-log.md](sdd/specs/modules/06-activity-log.md).

## API Reference

All routes are prefixed with `/api/v1`.

### Authentication

Public routes — no token required.

#### Register

```
POST /api/v1/auth/register
```

**Body:**

```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "minlength8"
}
```

**Validation:**
- All fields required
- `email` must be a valid email address
- `password` minimum 8 characters

**Response `201`:**

```json
{
  "user": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "role": "client",
    "status": "active"
  },
  "token": "<jwt>"
}
```

**Errors:**

| Status | Reason |
|---|---|
| 400 | Missing or invalid fields |
| 409 | Email already registered |

---

#### Login

```
POST /api/v1/auth/login
```

**Body:**

```json
{
  "email": "john@example.com",
  "password": "minlength8"
}
```

**Response `200`:**

```json
{
  "user": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "role": "client",
    "status": "active"
  },
  "token": "<jwt>"
}
```

**Errors:**

| Status | Reason |
|---|---|
| 400 | Missing fields |
| 401 | Invalid email or password |
| 403 | Account restricted |

---

### Protected Routes

All routes below require the `Authorization` header:

```
Authorization: Bearer <token>
```

| Status | Reason |
|---|---|
| 401 | Token missing, malformed, or expired, or the user no longer exists |
| 403 | Token valid but insufficient role, or the user is banned / in timeout |

The user is checked on every request: a ban or a timeout applies at once, even to tokens issued before it, and the same token works again after the unban or when the timeout ends. While a seller is banned or in timeout their products are hidden from the catalog and cannot be bought; they keep the active/inactive status the seller chose and come back on their own.

---

### User — Client

Requires a valid token (any role).

#### Get own profile

```
GET /api/v1/users/me
```

**Response `200`:**

```json
{
  "id": 1,
  "name": "John Doe",
  "email": "john@example.com",
  "role": "client",
  "status": "active",
  "created_at": "2025-01-01T00:00:00Z"
}
```

---

#### Update own profile

```
PUT /api/v1/users/me
```

Partial update — send only the fields you want to change.

**Body:**

```json
{
  "name": "New Name",
  "email": "newemail@example.com"
}
```

**Validation:**
- At least one field (`name` or `email`) must be provided
- `email`, if provided, must be a valid email address
- `role` and `status` cannot be changed through this endpoint

**Response `200`:** updated user profile (same shape as GET /users/me, plus `updated_at`)

**Errors:**

| Status | Reason |
|---|---|
| 400 | Invalid or missing fields |
| 409 | Email already in use |

---

### User — Admin

Requires a valid token with `admin` role.

#### List all users

```
GET /api/v1/admin/users
```

**Query params:**

| Param | Default | Max | Description |
|---|---|---|---|
| `page` | `1` | — | Page number |
| `limit` | `20` | `100` | Items per page |

**Response `200`:**

```json
{
  "data": [
    {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com",
      "role": "client",
      "status": "active",
      "created_at": "2025-01-01T00:00:00Z"
    }
  ],
  "total": 100,
  "page": 1,
  "limit": 20,
  "total_pages": 5
}
```

---

#### Get user by ID

```
GET /api/v1/admin/users/:id
```

**Response `200`:** full user object including `timeout_until` and `updated_at`

**Errors:**

| Status | Reason |
|---|---|
| 400 | Invalid ID |
| 404 | User not found |

---

#### Ban user

```
PATCH /api/v1/admin/users/:id/ban
```

**Errors:**

| Status | Reason |
|---|---|
| 403 | Target user is an admin |
| 404 | User not found |

---

#### Timeout user

```
PATCH /api/v1/admin/users/:id/timeout
```

**Body:**

```json
{
  "duration_hours": 24
}
```

**Validation:**
- `duration_hours` must be a positive integer

**Errors:**

| Status | Reason |
|---|---|
| 400 | Missing or invalid `duration_hours` |
| 403 | Target user is an admin |
| 404 | User not found |

---

#### Remove restriction (unban / undo timeout)

```
PATCH /api/v1/admin/users/:id/unban
```

Sets the user's status back to `active`.

**Errors:**

| Status | Reason |
|---|---|
| 403 | Target user is an admin |
| 404 | User not found |

---

#### Activity log

```
GET /api/v1/admin/users/:id/activity
```

Admin only. Lists the actions the user performed, newest first, read from MongoDB.

**Query params:** `page`, `limit` (same defaults as list users), `event_type` (optional: `login`, `product_created`, `product_updated`, `product_deleted`, `cart_checkout`, `order_placed`, `order_cancelled`; anything else is a `400`)

**Response `200`:**

```json
{
  "data": [
    {
      "id": "0b6f6b0e-6c1d-4f43-9c5e-3a1d2f8c7e11",
      "user_id": 42,
      "event_type": "cart_checkout",
      "metadata": { "order_id": 10, "total_price": 179.8 },
      "occurred_at": "2026-11-28T10:30:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "limit": 20,
  "total_pages": 1
}
```

The history is **eventually consistent** (outbox → Debezium → Kafka → MongoDB), so a very recent action may take a moment to show up. It needs the `activity-log` profile (see [Activity log pipeline](#activity-log-pipeline)); without it, or while MongoDB is down, the endpoint answers `503` and the rest of the API is unaffected.

---

### Products

| Endpoint | Auth | Description |
|---|---|---|
| `GET /api/v1/products` | Public | Active products; filters `category`, `min_price`, `max_price`, `search`; `limit`/`offset` pagination |
| `GET /api/v1/products/:id` | Public | Active product by id |
| `POST /api/v1/products` | Token | Create; the seller is the authenticated user |
| `PUT /api/v1/products/:id` | Owner | Partial update; `null` clears `photo`, `description`, `category` |
| `PATCH /api/v1/products/:id/status` | Owner | Toggle `active` / `inactive` |
| `DELETE /api/v1/products/:id` | Owner or admin | `409` while any order references the product; removes it from carts. Runs in one transaction with the product row locked |

Every product response includes `final_price` (price after the discount, rounded to cents). Prices are handled as integer cents internally and written with two decimals (`199.90`); a price with more than two decimal places is rejected with `400`. Full schemas and
error responses are in [`openapi.yaml`](openapi.yaml).

### Cart

| Endpoint | Description |
|---|---|
| `GET /api/v1/carts/me` | Active cart with items, `subtotal`, `discount_total` and `total` (created on first use) |
| `POST /api/v1/carts/me/items` | Add `{ "product_id", "quantity" }`; the same product again sums the quantity |
| `PATCH /api/v1/carts/me/items/:itemId` | Set `{ "quantity" }` (> 0) |
| `DELETE /api/v1/carts/me/items/:itemId` | Remove the item |
| `POST /api/v1/carts/me/checkout` | Place the order (`201`) |

All cart routes require a token. Each item keeps a `price_snapshot` (sale price when added). **Checkout** runs in
one transaction: it locks the cart and its products, re-validates every item, decrements the stock, creates a
pending order and closes the cart, so concurrent checkouts cannot oversell. If a price changed since an item was
added, checkout refreshes the cart and returns `409` instead of charging a price the buyer did not see.

```json
POST /api/v1/carts/me/checkout  →  201
{
  "id": 55,
  "cart_id": 1,
  "status": "pending",
  "total_price": 384.84,
  "items": [
    { "product_id": 5, "quantity": 2, "unit_price": 199.90, "discount_percentage": 15, "sale_price": 169.92, "subtotal": 339.84 },
    { "product_id": 8, "quantity": 1, "unit_price": 45.00, "discount_percentage": 0, "sale_price": 45.00, "subtotal": 45.00 }
  ],
  "created_at": "2026-11-26T22:40:00Z"
}
```

### Orders

| Endpoint | Auth | Description |
|---|---|---|
| `GET /api/v1/orders/me` | Token | Your orders, newest first, with items; `limit`/`offset` pagination |
| `GET /api/v1/orders/:id` | Owner or admin | One order; someone else's order is `403` |
| `PATCH /api/v1/orders/:id/cancel` | Owner | Cancel a `pending` order; the stock goes back to the products |
| `PATCH /api/v1/admin/orders/:id/status` | Admin | Body `{ "status": "paid" }`; one step at a time |

Status lifecycle: `pending → paid → shipped → delivered`, and `pending → cancelled`. Skipping a step, going
backwards or changing a `cancelled` or `delivered` order is a `409`. Cancelling (by the buyer or the admin) gives
the stock back in the same transaction, with the order row locked, so concurrent cancellations never restore it
twice. Deleting a product that appears in any order is a `409`: deactivate it instead.

```json
PATCH /api/v1/admin/orders/55/status  { "status": "paid" }  →  200
{
  "id": 55,
  "cart_id": 1,
  "status": "paid",
  "total_price": 384.84,
  "items": [
    { "product_id": 5, "title": "Mechanical Keyboard", "quantity": 2, "unit_price": 199.90, "discount_percentage": 15, "sale_price": 169.92, "subtotal": 339.84 }
  ],
  "created_at": "2026-11-26T22:40:00Z",
  "updated_at": "2026-11-26T22:55:00Z"
}
```

---

## User Roles

| Role | Description |
|---|---|
| `client` | Default role assigned on register |
| `admin` | Extended permissions — assigned directly in the database |

---

## Testing

### Unit tests

```bash
go test ./...
```

Unit tests use `testify` with mocked dependencies, so no database is needed. Usecases are tested for every rule and error path, including rollback when a step of a transaction fails.

### Repository integration tests

Unit tests mock the repositories, so a broken query would still pass them. The integration tests run the SQL of the `product`, `user` and `order` repositories (filters, pagination, `ILIKE` escaping, the derived seller block, partial updates, row locks, constraints, the delete guard) against a real PostgreSQL. They sit behind the `integration` build tag, and each test works inside a transaction that is rolled back, so they do not depend on each other. They need a database with the migrations applied. Every fixture is unique and every test is rolled back, so the development database works even with data in it:

```bash
docker compose up -d db
TEST_DATABASE_URL='postgres://root:12345@localhost:5432/shopping_cart?sslmode=disable' \
  go test -tags integration -run Integration ./internal/...
```

Without `TEST_DATABASE_URL` they are skipped. In CI they run in the `Migrations` job, right after the migrations are applied.

### Smoke tests (end to end)

The smoke tests in [`scripts/smoke/`](scripts/smoke) call the real API running in Docker, with real PostgreSQL locks and transactions. They need Docker, `curl` and `openssl`, and run from the repository root (the users smoke reads `JWT_SECRET` from `.env`):

```bash
docker compose up --build -d
sh scripts/smoke/run-all.sh core        # auth, users, products, cart, orders (the default)
```

The activity log smoke covers the whole pipeline (outbox, Debezium, Kafka, MongoDB): every event type, Kafka and MongoDB outages, replay of the topic without duplicates, and the dead-letter topic. It needs a brand new stack with the profile:

```bash
docker compose down -v
docker compose --profile activity-log up --build -d
sh scripts/smoke/run-all.sh activity
```

### Continuous integration

- [**CI**](.github/workflows/ci.yml) (every push and pull request): `gofmt`, `go vet`, build, race-enabled tests, `golangci-lint`, a job that applies all migrations to a real PostgreSQL 16 and runs the repository integration tests on it, and `redocly lint` of `openapi.yaml`.
- [**Smoke**](.github/workflows/smoke.yml): starts the compose stack and runs the smoke tests, with and without the `activity-log` profile.

---

## Modules

| Module | Status | Spec |
|---|---|---|
| Auth | Done | [01-auth.md](sdd/specs/modules/01-auth.md) |
| User | Done | [02-user.md](sdd/specs/modules/02-user.md) |
| Product | Done | [03-product.md](sdd/specs/modules/03-product.md) |
| Cart | Done | [04-cart.md](sdd/specs/modules/04-cart.md) |
| Order | Done | [05-order.md](sdd/specs/modules/05-order.md) |
| Activity Log | Done | [06-activity-log.md](sdd/specs/modules/06-activity-log.md) |
