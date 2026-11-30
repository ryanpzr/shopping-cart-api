package shared

// sellerBlockedExpr is true when the seller of the product is banned or in a
// timeout that has not ended. It mirrors domain.User.IsBlocked in the user
// module (BR-ADMIN-003/004) and works wherever the products table is in scope.
const sellerBlockedExpr = `COALESCE((
		SELECT u.status = 'banned' OR (u.status = 'timeout' AND u.timeout_until > NOW())
		FROM users u WHERE u.id = products.seller_id), FALSE)`

const productColumns = `id, seller_id, photo, title, description, price, discount_percentage,
       quantity, status, category, created_at, updated_at,
       ` + sellerBlockedExpr + ` AS seller_blocked`

const (
	queryFindByID = `
		SELECT ` + productColumns + `
		FROM products
		WHERE id = $1
	`

	queryCreate = `
		INSERT INTO products (seller_id, photo, title, description, price, discount_percentage, quantity, status, category)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING ` + productColumns

	// Writes every editable column. seller_id never changes and status has its
	// own operation (queryUpdateStatus).
	queryUpdate = `
		UPDATE products
		SET photo               = $1,
		    title               = $2,
		    description         = $3,
		    price               = $4,
		    discount_percentage = $5,
		    quantity            = $6,
		    category            = $7,
		    updated_at          = NOW()
		WHERE id = $8
		RETURNING ` + productColumns

	queryUpdateStatus = `
		UPDATE products
		SET status = $1, updated_at = NOW()
		WHERE id = $2
	`

	queryDelete = `DELETE FROM products WHERE id = $1`

	// Locks rows in id order, so concurrent checkouts always lock products in
	// the same order and cannot deadlock each other.
	queryLockByIDs = `
		SELECT ` + productColumns + `
		FROM products
		WHERE id = ANY($1)
		ORDER BY id
		FOR UPDATE
	`

	// Locks one product. Delete locks it first; checkout and cancellation lock it
	// after their cart or order, always in id order, so they run one after the other.
	queryLockByID = queryFindByID + ` FOR UPDATE`

	queryUpdateStock = `
		UPDATE products
		SET quantity = $1, updated_at = NOW()
		WHERE id = $2
	`
)
