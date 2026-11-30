package domain_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ryanpzr/shopping-cart-api/internal/product/domain"
	"github.com/ryanpzr/shopping-cart-api/pkg/money"
)

func TestSalePrice(t *testing.T) {
	tests := []struct {
		name     string
		price    money.Money
		discount int
		want     money.Money
	}{
		{"no discount", money.FromCents(10000), 0, money.FromCents(10000)},
		{"ten percent", money.FromCents(10000), 10, money.FromCents(9000)},
		{"full discount", money.FromCents(5990), 100, 0},
		{"rounds to cents", money.FromCents(1999), 15, money.FromCents(1699)}, // 16.9915
		{"rounds half up", money.FromCents(1005), 50, money.FromCents(503)},   // 5.025
		{"one third", money.FromCents(1000), 33, money.FromCents(670)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := domain.Product{Price: tt.price, DiscountPercentage: tt.discount}
			assert.Equal(t, tt.want, p.SalePrice())
		})
	}
}

func TestIsActive(t *testing.T) {
	assert.True(t, domain.Product{Status: domain.StatusActive}.IsActive())
	assert.False(t, domain.Product{Status: domain.StatusInactive}.IsActive())
}

func assertInvalid(t *testing.T, err error) {
	t.Helper()
	var invalid *domain.ValidationError
	require.ErrorAs(t, err, &invalid)
	assert.NotEmpty(t, invalid.Field)
}

func TestValidateTitle(t *testing.T) {
	require.NoError(t, domain.ValidateTitle("Mechanical keyboard 75%"))
	require.NoError(t, domain.ValidateTitle(strings.Repeat("a", domain.MaxTitleLength)))
	assertInvalid(t, domain.ValidateTitle(""))
	assertInvalid(t, domain.ValidateTitle("   "))
	assertInvalid(t, domain.ValidateTitle(strings.Repeat("a", domain.MaxTitleLength+1)))
}

func TestValidatePrice(t *testing.T) {
	require.NoError(t, domain.ValidatePrice(money.FromCents(1)))
	require.NoError(t, domain.ValidatePrice(domain.MaxPrice))
	assertInvalid(t, domain.ValidatePrice(0))
	assertInvalid(t, domain.ValidatePrice(money.FromCents(-100)))
	assertInvalid(t, domain.ValidatePrice(domain.MaxPrice+1))
}

func TestValidateDiscount(t *testing.T) {
	require.NoError(t, domain.ValidateDiscount(0))
	require.NoError(t, domain.ValidateDiscount(80))
	assertInvalid(t, domain.ValidateDiscount(-1))
	assertInvalid(t, domain.ValidateDiscount(81))
}

func TestValidateQuantity(t *testing.T) {
	require.NoError(t, domain.ValidateQuantity(0))
	require.NoError(t, domain.ValidateQuantity(10))
	assertInvalid(t, domain.ValidateQuantity(-1))
}

func TestValidateCategory(t *testing.T) {
	require.NoError(t, domain.ValidateCategory(nil))
	for _, c := range domain.Categories {
		require.NoError(t, domain.ValidateCategory(&c), c)
	}
	for _, c := range []string{"books", "BOOKS", " Books", "Weapons", ""} {
		assertInvalid(t, domain.ValidateCategory(&c))
	}
}

func TestValidate(t *testing.T) {
	valid := domain.Product{Title: "Desk", Price: money.FromFloat(100), DiscountPercentage: 10, Quantity: 0}
	require.NoError(t, valid.Validate())

	books := "Books"
	valid.Category = &books
	require.NoError(t, valid.Validate())

	tests := map[string]func(p *domain.Product){
		"title":               func(p *domain.Product) { p.Title = "" },
		"price":               func(p *domain.Product) { p.Price = 0 },
		"discount_percentage": func(p *domain.Product) { p.DiscountPercentage = 90 },
		"quantity":            func(p *domain.Product) { p.Quantity = -1 },
		"category":            func(p *domain.Product) { c := "books"; p.Category = &c },
	}
	for field, breakRule := range tests {
		t.Run(field, func(t *testing.T) {
			p := valid
			breakRule(&p)
			var invalid *domain.ValidationError
			require.ErrorAs(t, p.Validate(), &invalid)
			assert.Equal(t, field, invalid.Field)
		})
	}
}

func TestIsSellable(t *testing.T) {
	tests := map[string]struct {
		product domain.Product
		want    bool
	}{
		"active":                      {domain.Product{Status: domain.StatusActive}, true},
		"inactive":                    {domain.Product{Status: domain.StatusInactive}, false},
		"active, seller blocked":      {domain.Product{Status: domain.StatusActive, SellerBlocked: true}, false},
		"inactive and seller blocked": {domain.Product{Status: domain.StatusInactive, SellerBlocked: true}, false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.product.IsSellable())
		})
	}
}
