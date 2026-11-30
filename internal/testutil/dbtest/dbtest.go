//go:build integration

// Package dbtest gives the repository integration tests a real PostgreSQL
// transaction that is rolled back when the test ends, so tests never see each
// other's rows and leave nothing behind.
//
// The tests run only with the integration build tag and a database that has the
// migrations applied (db/migrations):
//
//	TEST_DATABASE_URL='postgres://root:12345@localhost:5432/shopping_cart?sslmode=disable' \
//	  go test -tags integration -run Integration ./internal/...
//
// Without TEST_DATABASE_URL they are skipped. Every fixture is unique and every test is
// rolled back, so any database with the migrations works, including the development one
// that already has data.
package dbtest

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

// Tx opens a transaction on the test database and rolls it back at the end of
// the test. It skips the test when TEST_DATABASE_URL is not set.
func Tx(t *testing.T) *sql.Tx {
	t.Helper()

	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	db, err := sql.Open("postgres", url)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	require.NoError(t, db.PingContext(ctx), "cannot reach TEST_DATABASE_URL")

	tx, err := db.BeginTx(context.Background(), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })
	return tx
}

// Attempt runs fn, which is expected to make PostgreSQL reject a statement
// (a constraint violation, say). A failed statement aborts the whole
// transaction, so Attempt wraps fn in a savepoint and rolls back to it on
// error: the test can keep using the transaction afterwards.
func Attempt(t *testing.T, tx *sql.Tx, fn func() error) error {
	t.Helper()
	_, err := tx.Exec("SAVEPOINT attempt")
	require.NoError(t, err)

	fnErr := fn()
	if fnErr != nil {
		_, err = tx.Exec("ROLLBACK TO SAVEPOINT attempt")
	} else {
		_, err = tx.Exec("RELEASE SAVEPOINT attempt")
	}
	require.NoError(t, err)
	return fnErr
}

// User inserts a user with the given status and returns its id. timeoutUntil
// may be nil.
func User(t *testing.T, tx *sql.Tx, email, status string, timeoutUntil *time.Time) int {
	t.Helper()
	var id int
	err := tx.QueryRow(
		`INSERT INTO users (name, email, password_hash, status, timeout_until)
		 VALUES ($1, $1, 'hash', $2, $3) RETURNING id`,
		email, status, timeoutUntil,
	).Scan(&id)
	require.NoError(t, err)
	return id
}

// ProductSpec describes a product fixture; zero values get sensible defaults.
type ProductSpec struct {
	SellerID int
	Title    string
	Price    string // decimal, e.g. "199.90"
	Discount int
	Quantity int
	Status   string  // default "active"
	Category *string // default none
}

// Product inserts a product and returns its id.
func Product(t *testing.T, tx *sql.Tx, p ProductSpec) int {
	t.Helper()
	if p.Title == "" {
		p.Title = "Product"
	}
	if p.Price == "" {
		p.Price = "10.00"
	}
	if p.Status == "" {
		p.Status = "active"
	}
	var id int
	err := tx.QueryRow(
		`INSERT INTO products (seller_id, title, price, discount_percentage, quantity, status, category)
		 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		p.SellerID, p.Title, p.Price, p.Discount, p.Quantity, p.Status, p.Category,
	).Scan(&id)
	require.NoError(t, err)
	return id
}

// Order inserts a checked-out cart and an order in orderStatus that contains
// the product, and returns the order id.
func Order(t *testing.T, tx *sql.Tx, buyerID, productID int, orderStatus string) int {
	t.Helper()
	var cartID, orderID int
	require.NoError(t, tx.QueryRow(
		`INSERT INTO carts (buyer_id, status) VALUES ($1, 'checked_out') RETURNING id`, buyerID,
	).Scan(&cartID))
	require.NoError(t, tx.QueryRow(
		`INSERT INTO orders (cart_id, buyer_id, total_price, status) VALUES ($1, $2, 10.00, $3) RETURNING id`,
		cartID, buyerID, orderStatus,
	).Scan(&orderID))
	_, err := tx.Exec(
		`INSERT INTO order_items (order_id, product_id, quantity, unit_price_snapshot) VALUES ($1, $2, 1, 10.00)`,
		orderID, productID,
	)
	require.NoError(t, err)
	return orderID
}

// Unique returns prefix plus a random suffix. Fixtures use it for emails and for
// the search token of a test, so a test never collides with rows that already
// exist in the database and its listings count only its own rows.
func Unique(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return prefix + "-" + hex.EncodeToString(b)
}

// Email returns a unique email address for a fixture user.
func Email(label string) string {
	return Unique(label) + "@example.com"
}
