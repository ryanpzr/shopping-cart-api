//go:build integration

package shared_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ryanpzr/shopping-cart-api/internal/product/domain"
	"github.com/ryanpzr/shopping-cart-api/internal/product/shared"
	"github.com/ryanpzr/shopping-cart-api/internal/testutil/dbtest"
	"github.com/ryanpzr/shopping-cart-api/pkg/money"
)

var ctx = context.Background()

func ptr[T any](v T) *T { return &v }

// setup opens the test transaction and returns it, a repository on it and the id of an
// active seller. Everything is rolled back at the end of the test and every fixture is
// unique, so the tests work on a database that already has data. Listings are scoped
// with a search token that only this test's titles contain.
func setup(t *testing.T) (*sql.Tx, shared.Repository, int) {
	t.Helper()
	tx := dbtest.Tx(t)
	return tx, shared.NewRepository(tx), dbtest.User(t, tx, dbtest.Email("seller"), "active", nil)
}

func ids(products []domain.Product) []int {
	out := make([]int, len(products))
	for i, p := range products {
		out[i] = p.ID
	}
	return out
}

func TestIntegrationProduct_CreateAndFindByID(t *testing.T) {
	_, repo, seller := setup(t)

	created, err := repo.Create(ctx, domain.Product{
		SellerID: seller, Title: "Keyboard", Description: ptr("Mechanical"),
		Price: money.FromCents(19990), DiscountPercentage: 15, Quantity: 5,
		Status: domain.StatusActive, Category: ptr("Electronics"),
	})
	require.NoError(t, err)
	assert.NotZero(t, created.ID)
	assert.Equal(t, money.FromCents(19990), created.Price, "NUMERIC(10,2) round trip is exact")
	assert.False(t, created.SellerBlocked)
	assert.False(t, created.CreatedAt.IsZero())

	found, err := repo.FindByID(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, seller, found.SellerID)
	assert.Equal(t, "Keyboard", found.Title)
	assert.Equal(t, ptr("Mechanical"), found.Description)
	assert.Equal(t, ptr("Electronics"), found.Category)
	assert.Nil(t, found.Photo)
	assert.Equal(t, 15, found.DiscountPercentage)
	assert.Equal(t, 5, found.Quantity)
	assert.Equal(t, domain.StatusActive, found.Status)
	assert.Equal(t, money.FromCents(16992), found.SalePrice(), "199.90 - 15%, rounded half up")
}

func TestIntegrationProduct_FindByIDNotFound(t *testing.T) {
	_, repo, _ := setup(t)

	_, err := repo.FindByID(ctx, 987654321)

	assert.ErrorIs(t, err, domain.ErrProductNotFound)
}

func TestIntegrationProduct_FindAllFiltersAndPagination(t *testing.T) {
	tx, repo, seller := setup(t)
	tok := dbtest.Unique("tok") // every title of this test starts with it
	books, electronics := ptr("Books"), ptr("Electronics")
	cheap := dbtest.Product(t, tx, dbtest.ProductSpec{SellerID: seller, Title: tok + " cheap book", Price: "10.00", Category: books})
	mid := dbtest.Product(t, tx, dbtest.ProductSpec{SellerID: seller, Title: tok + " mid book", Price: "50.00", Category: books})
	dear := dbtest.Product(t, tx, dbtest.ProductSpec{SellerID: seller, Title: tok + " dear gadget", Price: "500.00", Category: electronics})
	hidden := dbtest.Product(t, tx, dbtest.ProductSpec{SellerID: seller, Title: tok + " hidden book", Price: "20.00", Category: books, Status: "inactive"})
	mine := func(f shared.ProductFilters) shared.ProductFilters {
		f.Search = ptr(tok)
		return f
	}

	t.Run("status", func(t *testing.T) {
		got, total, err := repo.FindAll(ctx, mine(shared.ProductFilters{Status: ptr(domain.StatusInactive)}), 20, 0)
		require.NoError(t, err)
		assert.Equal(t, 1, total)
		assert.Equal(t, []int{hidden}, ids(got))
	})
	t.Run("category", func(t *testing.T) {
		got, total, err := repo.FindAll(ctx, mine(shared.ProductFilters{Category: books, Status: ptr(domain.StatusActive)}), 20, 0)
		require.NoError(t, err)
		assert.Equal(t, 2, total)
		assert.ElementsMatch(t, []int{cheap, mid}, ids(got))
	})
	t.Run("price range is inclusive", func(t *testing.T) {
		min, max := money.FromCents(1000), money.FromCents(5000)
		got, total, err := repo.FindAll(ctx, mine(shared.ProductFilters{MinPrice: &min, MaxPrice: &max, Status: ptr(domain.StatusActive)}), 20, 0)
		require.NoError(t, err)
		assert.Equal(t, 2, total)
		assert.ElementsMatch(t, []int{cheap, mid}, ids(got))
	})
	t.Run("search is case-insensitive", func(t *testing.T) {
		got, _, err := repo.FindAll(ctx, shared.ProductFilters{Search: ptr(tok + " DEAR")}, 20, 0)
		require.NoError(t, err)
		assert.Equal(t, []int{dear}, ids(got))
	})
	t.Run("newest first, and total counts every match, not the page", func(t *testing.T) {
		all := mine(shared.ProductFilters{Status: ptr(domain.StatusActive)})
		page1, total, err := repo.FindAll(ctx, all, 2, 0)
		require.NoError(t, err)
		page2, total2, err := repo.FindAll(ctx, all, 2, 2)
		require.NoError(t, err)

		assert.Equal(t, 3, total)
		assert.Equal(t, 3, total2)
		// created_at is the transaction time for all of them, so id breaks the tie.
		assert.Equal(t, []int{dear, mid}, ids(page1))
		assert.Equal(t, []int{cheap}, ids(page2))
	})
	t.Run("no match is an empty list, not nil", func(t *testing.T) {
		got, total, err := repo.FindAll(ctx, shared.ProductFilters{Search: ptr(tok + " nothing like this")}, 20, 0)
		require.NoError(t, err)
		assert.Equal(t, 0, total)
		assert.NotNil(t, got)
		assert.Empty(t, got)
	})
}

func TestIntegrationProduct_SearchTreatsWildcardsLiterally(t *testing.T) {
	tx, repo, seller := setup(t)
	tok := dbtest.Unique("tok")
	title := func(s string) dbtest.ProductSpec { return dbtest.ProductSpec{SellerID: seller, Title: tok + " " + s} }
	percent := dbtest.Product(t, tx, title("50% off sale"))
	_ = dbtest.Product(t, tx, title("5000 items"))
	underscore := dbtest.Product(t, tx, title("a_b cable"))
	_ = dbtest.Product(t, tx, title("aXb cable"))
	backslash := dbtest.Product(t, tx, title(`path\to file`))

	for search, want := range map[string]int{"50%": percent, "a_b": underscore, `path\to`: backslash} {
		got, total, err := repo.FindAll(ctx, shared.ProductFilters{Search: ptr(tok + " " + search)}, 20, 0)
		require.NoError(t, err, search)
		assert.Equal(t, 1, total, search)
		assert.Equal(t, []int{want}, ids(got), search)
	}
}

func TestIntegrationProduct_SellerBlockedIsDerivedFromTheSeller(t *testing.T) {
	tx, repo, _ := setup(t)
	tok := dbtest.Unique("tok")
	future, past := time.Now().Add(time.Hour), time.Now().Add(-time.Hour)

	product := func(label, status string, until *time.Time) int {
		seller := dbtest.User(t, tx, dbtest.Email(label), status, until)
		return dbtest.Product(t, tx, dbtest.ProductSpec{SellerID: seller, Title: tok + " " + label})
	}
	active := product("active", "active", nil)
	banned := product("banned", "banned", nil)
	running := product("running", "timeout", &future)
	over := product("over", "timeout", &past)
	noEnd := product("noend", "timeout", nil)

	for id, want := range map[int]bool{active: false, banned: true, running: true, over: false, noEnd: false} {
		p, err := repo.FindByID(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, want, p.SellerBlocked, p.Title)
	}

	t.Run("ExcludeBlockedSellers hides them from the listing and the count", func(t *testing.T) {
		got, total, err := repo.FindAll(ctx, shared.ProductFilters{Search: ptr(tok), ExcludeBlockedSellers: true}, 20, 0)
		require.NoError(t, err)
		assert.Equal(t, 3, total)
		assert.ElementsMatch(t, []int{active, over, noEnd}, ids(got))
	})
	t.Run("without the filter every product is listed", func(t *testing.T) {
		_, total, err := repo.FindAll(ctx, shared.ProductFilters{Search: ptr(tok)}, 20, 0)
		require.NoError(t, err)
		assert.Equal(t, 5, total)
	})
	t.Run("the flag also comes with the locking reads and updates", func(t *testing.T) {
		locked, err := repo.LockByID(ctx, banned)
		require.NoError(t, err)
		assert.True(t, locked.SellerBlocked)

		many, err := repo.LockByIDs(ctx, []int{banned, active})
		require.NoError(t, err)
		require.Len(t, many, 2)
		assert.Equal(t, []int{active, banned}, ids(many), "in id order")
		assert.False(t, many[0].SellerBlocked)
		assert.True(t, many[1].SellerBlocked)

		updated, err := repo.Update(ctx, domain.Product{ID: banned, Title: "kept", Price: money.FromCents(100), Quantity: 1})
		require.NoError(t, err)
		assert.True(t, updated.SellerBlocked, "RETURNING carries the derived column")
	})
}

func TestIntegrationProduct_Update(t *testing.T) {
	tx, repo, seller := setup(t)
	id := dbtest.Product(t, tx, dbtest.ProductSpec{SellerID: seller, Title: "Old", Price: "10.00", Quantity: 1, Category: ptr("Books")})

	updated, err := repo.Update(ctx, domain.Product{
		ID: id, Title: "New", Description: ptr("desc"), Price: money.FromCents(1234),
		DiscountPercentage: 20, Quantity: 7, Category: nil,
	})
	require.NoError(t, err)

	assert.Equal(t, "New", updated.Title)
	assert.Equal(t, money.FromCents(1234), updated.Price)
	assert.Equal(t, 7, updated.Quantity)
	assert.Nil(t, updated.Category, "a nil category clears it")
	assert.Equal(t, seller, updated.SellerID, "the seller never changes")
	assert.Equal(t, domain.StatusActive, updated.Status, "status has its own operation")

	_, err = repo.Update(ctx, domain.Product{ID: 987654321, Title: "x", Price: money.FromCents(100)})
	assert.ErrorIs(t, err, domain.ErrProductNotFound)
}

func TestIntegrationProduct_UpdateStatusAndStock(t *testing.T) {
	tx, repo, seller := setup(t)
	id := dbtest.Product(t, tx, dbtest.ProductSpec{SellerID: seller, Quantity: 3})

	require.NoError(t, repo.UpdateStatus(ctx, id, domain.StatusInactive))
	require.NoError(t, repo.UpdateStock(ctx, id, 9))

	p, err := repo.FindByID(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusInactive, p.Status)
	assert.Equal(t, 9, p.Quantity)

	assert.ErrorIs(t, repo.UpdateStatus(ctx, 987654321, domain.StatusActive), domain.ErrProductNotFound)
	assert.ErrorIs(t, repo.UpdateStock(ctx, 987654321, 1), domain.ErrProductNotFound)
}

func TestIntegrationProduct_Delete(t *testing.T) {
	tx, repo, seller := setup(t)
	free := dbtest.Product(t, tx, dbtest.ProductSpec{SellerID: seller, Title: "free"})
	ordered := dbtest.Product(t, tx, dbtest.ProductSpec{SellerID: seller, Title: "ordered"})
	buyer := dbtest.User(t, tx, dbtest.Email("buyer"), "active", nil)
	dbtest.Order(t, tx, buyer, ordered, "delivered")

	require.NoError(t, repo.Delete(ctx, free))
	_, err := repo.FindByID(ctx, free)
	assert.ErrorIs(t, err, domain.ErrProductNotFound)

	assert.ErrorIs(t, repo.Delete(ctx, 987654321), domain.ErrProductNotFound)

	// A product in any order is protected by the foreign key from order_items.
	err = dbtest.Attempt(t, tx, func() error { return repo.Delete(ctx, ordered) })
	assert.ErrorIs(t, err, domain.ErrProductInUse)
	_, err = repo.FindByID(ctx, ordered)
	assert.NoError(t, err, "the product is still there")
}

func TestIntegrationProduct_LockByIDs(t *testing.T) {
	tx, repo, seller := setup(t)
	first := dbtest.Product(t, tx, dbtest.ProductSpec{SellerID: seller, Title: "first"})
	second := dbtest.Product(t, tx, dbtest.ProductSpec{SellerID: seller, Title: "second"})

	got, err := repo.LockByIDs(ctx, []int{second, 987654321, first})
	require.NoError(t, err)
	assert.Equal(t, []int{first, second}, ids(got), "always in id order; missing ids are absent")

	one, err := repo.LockByID(ctx, second)
	require.NoError(t, err)
	assert.Equal(t, second, one.ID)

	_, err = repo.LockByID(ctx, 987654321)
	assert.ErrorIs(t, err, domain.ErrProductNotFound)
}
