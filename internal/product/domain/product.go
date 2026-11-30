package domain

import (
	"time"

	"github.com/ryanpzr/shopping-cart-api/pkg/money"
)

const (
	StatusActive   = "active"
	StatusInactive = "inactive"
)

type Product struct {
	ID                 int
	SellerID           int
	Photo              *string
	Title              string
	Description        *string
	Price              money.Money
	DiscountPercentage int
	Quantity           int
	Status             string
	Category           *string
	// SellerBlocked is derived by the repository: the seller is banned or in a
	// timeout that has not ended (the SQL mirrors userdomain.User.IsBlocked).
	SellerBlocked bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// SalePrice is the price after the discount, rounded half up to cents. It is
// the single source of the price a buyer pays (cart snapshots, orders).
func (p Product) SalePrice() money.Money {
	return p.Price.ApplyDiscount(p.DiscountPercentage)
}

func (p Product) IsActive() bool {
	return p.Status == StatusActive
}

// IsSellable reports whether the product can be listed and bought: it is
// active and its seller is not banned or in timeout. The product keeps the
// status its seller chose; when the ban or the timeout ends it is sellable
// again with no other change.
func (p Product) IsSellable() bool {
	return p.IsActive() && !p.SellerBlocked
}
