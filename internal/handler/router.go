package handler

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/iqbalans/coffee-pos/config"
	"github.com/iqbalans/coffee-pos/internal/entity"
	"github.com/iqbalans/coffee-pos/internal/middleware"
	"github.com/iqbalans/coffee-pos/internal/repository"
	"github.com/iqbalans/coffee-pos/internal/service"
	"github.com/iqbalans/coffee-pos/pkg/midtrans"
	"github.com/iqbalans/coffee-pos/pkg/response"
	"github.com/iqbalans/coffee-pos/pkg/txmanager"
	"github.com/iqbalans/coffee-pos/pkg/validator"
)

func NewRouter(db *sql.DB, cfg *config.Config, v *validator.Validator) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	router := gin.New()

	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	midtransClient := midtrans.New(cfg.MidtransServerKey, cfg.MidtransEnv)
	_ = midtransClient

	// 1. Inisialisasi repository
	userRepo := repository.NewUserRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	productRepo := repository.NewProductRepository(db)
	stockRepo := repository.NewStockRepository(db)
	shiftRepo := repository.NewShiftRepository(db)
	tableRepo := repository.NewTableRepository(db)
	promoRepo := repository.NewPromoRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	txMgr := txmanager.New(db)

	// 2. Inisialisasi service
	authService := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpireHours)
	categoryService := service.NewCategoryService(categoryRepo)
	productService := service.NewProductService(productRepo, categoryRepo)
	stockService := service.NewStockService(stockRepo, productRepo, txMgr)
	shiftService := service.NewShiftService(shiftRepo, orderRepo)
	orderService := service.NewOrderService(orderRepo, shiftRepo, tableRepo, productRepo, promoRepo, paymentRepo, txMgr)
	tableService := service.NewTableService(tableRepo)
	userService := service.NewUserService(userRepo, authService)
	promoService := service.NewPromoService(promoRepo)

	// 3. Inisialisasi handler
	authHandler := NewAuthHandler(authService, v)
	categoryHandler := NewCategoryHandler(categoryService, v)
	productHandler := NewProductHandler(productService, v)
	stockHandler := NewStockHandler(stockService, v)
	shiftHandler := NewShiftHandler(shiftService, v)
	orderHandler := NewOrderHandler(orderService, v)
	tableHandler := NewTableHandler(tableService, v)
	userHandler := NewUserHandler(userService, v)
	promoHandler := NewPromoHandler(promoService, v)

	// 4. Daftarkan route group /api/v1
	v1 := router.Group("/api/v1")
	{
		v1.GET("/health", func(c *gin.Context) {
			response.OK(c, "server is running", nil)
		})

		// 5. Route group /api/v1/auth
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Route group untuk owner — semua endpoint di sini butuh login + role owner
		ownerGroup := v1.Group("/owner")
		ownerGroup.Use(middleware.AuthMiddleware(cfg.JWTSecret))
		ownerGroup.Use(middleware.RoleMiddleware(entity.RoleOwner))
		{
			ownerGroup.GET("/categories", categoryHandler.FindAll)
			ownerGroup.GET("/categories/:id", categoryHandler.FindByID)
			ownerGroup.POST("/categories", categoryHandler.Create)
			ownerGroup.PUT("/categories/:id", categoryHandler.Update)
			ownerGroup.DELETE("/categories/:id", categoryHandler.Delete)
			ownerGroup.GET("/products", productHandler.FindAll)
			ownerGroup.GET("/products/:id", productHandler.FindByID)
			ownerGroup.POST("/products", productHandler.Create)
			ownerGroup.PUT("/products/:id", productHandler.Update)
			ownerGroup.DELETE("/products/:id", productHandler.Delete)
			ownerGroup.GET("/products/:id/stock", stockHandler.GetStock)
			ownerGroup.POST("/products/:id/stock/adjustment", stockHandler.Adjust)
			ownerGroup.GET("/products/:id/stock/movements", stockHandler.GetMovements)
			ownerGroup.GET("/tables", tableHandler.FindAll)
			ownerGroup.POST("/tables", tableHandler.Create)
			ownerGroup.PUT("/tables/:id", tableHandler.Update)
			ownerGroup.DELETE("/tables/:id", tableHandler.Delete)
			ownerGroup.GET("/cashiers", userHandler.FindAll)
			ownerGroup.POST("/cashiers", userHandler.Create)
			ownerGroup.PUT("/cashiers/:id", userHandler.Update)
			ownerGroup.PATCH("/cashiers/:id/toggle-status", userHandler.ToggleStatus)
			ownerGroup.GET("/promos", promoHandler.FindAll)
			ownerGroup.POST("/promos", promoHandler.Create)
			ownerGroup.PUT("/promos/:id", promoHandler.Update)
			ownerGroup.DELETE("/promos/:id", promoHandler.Delete)
		}

		// Route group untuk cashier — semua endpoint di sini butuh login + role cashier
		cashierGroup := v1.Group("/cashier")
		cashierGroup.Use(middleware.AuthMiddleware(cfg.JWTSecret))
		cashierGroup.Use(middleware.RoleMiddleware(entity.RoleCashier))
		{
			cashierGroup.POST("/shifts/open", shiftHandler.Open)
			cashierGroup.GET("/shifts/current", shiftHandler.GetCurrent)
			cashierGroup.POST("/shifts/close", shiftHandler.Close)
			cashierGroup.POST("/orders", orderHandler.Create)
			cashierGroup.GET("/orders/history", orderHandler.FindOrders)
			cashierGroup.GET("/orders/:id", orderHandler.FindByID)
			cashierGroup.PUT("/orders/:id/items/:item_id", orderHandler.UpdateItem)
			cashierGroup.DELETE("/orders/:id/items/:item_id", orderHandler.RemoveItem)
			cashierGroup.POST("/orders/:id/promo", orderHandler.ApplyPromo)
			cashierGroup.DELETE("/orders/:id/promo", orderHandler.RemovePromo)
			cashierGroup.POST("/orders/:id/checkout", orderHandler.Checkout)
		}
	}

	return router
}
