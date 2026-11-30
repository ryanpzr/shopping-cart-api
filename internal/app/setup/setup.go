package setup

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	activitylogshared "github.com/ryanpzr/shopping-cart-api/internal/activitylog/shared"
	"github.com/ryanpzr/shopping-cart-api/internal/app/route"
	"github.com/ryanpzr/shopping-cart-api/internal/auth/features/login"
	"github.com/ryanpzr/shopping-cart-api/internal/auth/features/register"
	"github.com/ryanpzr/shopping-cart-api/internal/cart"
	additemtocart "github.com/ryanpzr/shopping-cart-api/internal/cart/features/add_item_to_cart"
	changeitemquantity "github.com/ryanpzr/shopping-cart-api/internal/cart/features/change_item_quantity"
	"github.com/ryanpzr/shopping-cart-api/internal/cart/features/checkout"
	getcart "github.com/ryanpzr/shopping-cart-api/internal/cart/features/get_cart"
	removeitem "github.com/ryanpzr/shopping-cart-api/internal/cart/features/remove_item"
	cartshared "github.com/ryanpzr/shopping-cart-api/internal/cart/shared"
	"github.com/ryanpzr/shopping-cart-api/internal/order"
	adminupdatestatus "github.com/ryanpzr/shopping-cart-api/internal/order/features/admin_update_status"
	cancelorder "github.com/ryanpzr/shopping-cart-api/internal/order/features/cancel_order"
	getorder "github.com/ryanpzr/shopping-cart-api/internal/order/features/get_order"
	listorders "github.com/ryanpzr/shopping-cart-api/internal/order/features/list_orders"
	ordershared "github.com/ryanpzr/shopping-cart-api/internal/order/shared"
	"github.com/ryanpzr/shopping-cart-api/internal/product"
	createproduct "github.com/ryanpzr/shopping-cart-api/internal/product/features/create_product"
	deleteproduct "github.com/ryanpzr/shopping-cart-api/internal/product/features/delete_product"
	getproduct "github.com/ryanpzr/shopping-cart-api/internal/product/features/get_product"
	listproducts "github.com/ryanpzr/shopping-cart-api/internal/product/features/list_products"
	togglestatus "github.com/ryanpzr/shopping-cart-api/internal/product/features/toggle_status"
	updateproduct "github.com/ryanpzr/shopping-cart-api/internal/product/features/update_product"
	productshared "github.com/ryanpzr/shopping-cart-api/internal/product/shared"
	"github.com/ryanpzr/shopping-cart-api/internal/user/access"
	adminactivitylog "github.com/ryanpzr/shopping-cart-api/internal/user/features/admin_activity_log"
	admingetuser "github.com/ryanpzr/shopping-cart-api/internal/user/features/admin_get_user"
	adminlistusers "github.com/ryanpzr/shopping-cart-api/internal/user/features/admin_list_users"
	adminmanageuser "github.com/ryanpzr/shopping-cart-api/internal/user/features/admin_manage_user"
	getme "github.com/ryanpzr/shopping-cart-api/internal/user/features/get_me"
	updateme "github.com/ryanpzr/shopping-cart-api/internal/user/features/update_me"
	usershared "github.com/ryanpzr/shopping-cart-api/internal/user/shared"
	"github.com/ryanpzr/shopping-cart-api/pkg/middleware"
	"github.com/ryanpzr/shopping-cart-api/pkg/outbox"
)

// Setup wires every module. activityLog is the read side of the audit store: it
// is backed by MongoDB when the API has one, or answers 503 when it has not.
func Setup(api *gin.RouterGroup, conn *sql.DB, activityLog activitylogshared.Repository) {
	// User repository (shared across auth and user features)
	rpUser := usershared.NewRepository(conn)

	// Auth features
	usRegister := register.NewUsecase(rpUser)
	usLogin := login.NewUsecase(rpUser, outbox.NewWriter(conn))
	hdRegister := register.NewHandler(usRegister)
	hdLogin := login.NewHandler(usLogin)

	// Product features
	rpProduct := productshared.NewRepository(conn)
	// Create and update write the product and its audit event in one transaction.
	productUow := productshared.NewUnitOfWork(conn)
	hdProducts := product.ProductHandlers{
		List:   listproducts.NewHandler(listproducts.NewUsecase(rpProduct)),
		Get:    getproduct.NewHandler(getproduct.NewUsecase(rpProduct)),
		Create: createproduct.NewHandler(createproduct.NewUsecase(productUow)),
		Update: updateproduct.NewHandler(updateproduct.NewUsecase(productUow)),
		Toggle: togglestatus.NewHandler(togglestatus.NewUsecase(rpProduct)),
		Delete: deleteproduct.NewHandler(deleteproduct.NewUsecase(deleteproduct.NewUnitOfWork(conn))),
	}

	// Cart features: mutations and checkout run through a unit of work, so
	// cart, product and order repositories share one transaction.
	rpCart := cartshared.NewRepository(conn)
	uow := cartshared.NewUnitOfWork(conn)
	hdCart := cart.CartHandlers{
		Get:            getcart.NewHandler(getcart.NewUsecase(rpCart)),
		AddItem:        additemtocart.NewHandler(additemtocart.NewUsecase(rpCart, uow)),
		ChangeQuantity: changeitemquantity.NewHandler(changeitemquantity.NewUsecase(uow)),
		RemoveItem:     removeitem.NewHandler(removeitem.NewUsecase(uow)),
		Checkout:       checkout.NewHandler(checkout.NewUsecase(uow)),
	}

	// Order features: cancellation and status changes run through a unit of work,
	// so the order and the stock it gives back share one transaction.
	rpOrder := ordershared.NewRepository(conn)
	orderUow := ordershared.NewUnitOfWork(conn)
	hdOrders := order.OrderHandlers{
		List:        listorders.NewHandler(listorders.NewUsecase(rpOrder)),
		Get:         getorder.NewHandler(getorder.NewUsecase(rpOrder)),
		Cancel:      cancelorder.NewHandler(cancelorder.NewUsecase(orderUow)),
		AdminStatus: adminupdatestatus.NewHandler(adminupdatestatus.NewUsecase(orderUow)),
	}

	// User features — client
	hdGetMe := getme.NewHandler(getme.NewUsecase(rpUser))
	hdUpdateMe := updateme.NewHandler(updateme.NewUsecase(rpUser))

	// User features — admin
	hdAdminList := adminlistusers.NewHandler(adminlistusers.NewUsecase(rpUser))
	hdAdminGet := admingetuser.NewHandler(admingetuser.NewUsecase(rpUser))
	hdManage := adminmanageuser.NewHandler(adminmanageuser.NewUsecase(rpUser))
	hdActivity := adminactivitylog.NewHandler(adminactivitylog.NewUsecase(activityLog))

	route.RegisterRoutes(
		api,
		middleware.Auth(access.NewChecker(rpUser)),
		hdRegister, hdLogin,
		hdProducts,
		hdCart,
		hdOrders,
		hdGetMe, hdUpdateMe,
		hdAdminList, hdAdminGet, hdManage, hdActivity,
	)
}
