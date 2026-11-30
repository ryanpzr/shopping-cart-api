//go:build integration

package shared_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ryanpzr/shopping-cart-api/internal/order/shared"
	"github.com/ryanpzr/shopping-cart-api/internal/testutil/dbtest"
)

var activeStatuses = []string{"pending", "paid", "shipped"}

// HasOrdersWithStatus is the query behind the product delete guard (BR-PROD-006).
func TestIntegrationOrder_HasOrdersWithStatus(t *testing.T) {
	tx := dbtest.Tx(t)
	repo := shared.NewRepository(tx)
	ctx := context.Background()
	seller := dbtest.User(t, tx, dbtest.Email("seller"), "active", nil)
	buyer := dbtest.User(t, tx, dbtest.Email("buyer"), "active", nil)
	product := func(title string) int {
		return dbtest.Product(t, tx, dbtest.ProductSpec{SellerID: seller, Title: title})
	}

	untouched := product("in no order")
	pending := product("pending")
	paid := product("paid")
	shipped := product("shipped")
	cancelled := product("cancelled")
	delivered := product("delivered")
	dbtest.Order(t, tx, buyer, pending, "pending")
	dbtest.Order(t, tx, buyer, paid, "paid")
	dbtest.Order(t, tx, buyer, shipped, "shipped")
	dbtest.Order(t, tx, buyer, cancelled, "cancelled")
	dbtest.Order(t, tx, buyer, delivered, "delivered")

	tests := map[string]struct {
		productID int
		statuses  []string
		want      bool
	}{
		"in no order":                 {untouched, activeStatuses, false},
		"pending order":               {pending, activeStatuses, true},
		"paid order":                  {paid, activeStatuses, true},
		"shipped order":               {shipped, activeStatuses, true},
		"only a cancelled order":      {cancelled, activeStatuses, false},
		"only a delivered order":      {delivered, activeStatuses, false},
		"delivered counts when asked": {delivered, []string{"delivered"}, true},
		"any status":                  {cancelled, []string{"pending", "paid", "shipped", "delivered", "cancelled"}, true},
		"no statuses means no match":  {paid, nil, false},
		"missing product":             {987654321, activeStatuses, false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := repo.HasOrdersWithStatus(ctx, tt.productID, tt.statuses)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
