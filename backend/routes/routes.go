package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"goshop/backend/handlers"
	"goshop/backend/kafka"
	"goshop/backend/middleware"
)

func SetupRoutes(r *gin.Engine, db *gorm.DB, producer *kafka.Producer, redisClient *redis.Client) {
	authH := handlers.NewAuthHandler(db, producer)
	catH := handlers.NewCategoryHandler(db, redisClient)
	prodH := handlers.NewProductHandler(db, redisClient)
	cartH := handlers.NewCartHandler(db)
	orderH := handlers.NewOrderHandler(db)
	userH := handlers.NewUserHandler(db)
	searchH := handlers.NewSearchHandler(db)
	chatH := handlers.NewChatHandler()
	paymentH := handlers.NewPaymentHandler(db)
	api := r.Group("/api/v1")

	// ── Auth ─────────────────────────────────────────────
	auth := api.Group("/auth")
	{
		auth.POST("/register", authH.Register)
		auth.POST("/login", authH.Login)
		auth.POST("/forgot-password", authH.ForgotPassword)
		auth.POST("/verify-otp", authH.VerifyOTP)
		auth.POST("/reset-password", authH.ResetPassword)
		auth.GET("/me", middleware.AuthRequired(), authH.Me)
		auth.PUT("/me", middleware.AuthRequired(), authH.UpdateProfile)
	}

	// ── Categories (public read, admin write) ─────────────
	api.GET("/categories", catH.List)
	api.GET("/categories/:id", catH.Get)

	// ── Products (public read, admin write) ───────────────
	api.GET("/products/search", searchH.SearchProducts)
	api.GET("/products", prodH.List)
	api.GET("/products/:id", prodH.Get)

	// Chat assistant (Gemini when configured, fixed response fallback)
	api.POST("/chat", chatH.Send)

	// ── Cart (auth required) ──────────────────────────────
	cart := api.Group("/cart", middleware.AuthRequired())
	{
		cart.GET("", cartH.GetCart)
		cart.POST("/items", cartH.AddItem)
		cart.PATCH("/items/:id", cartH.UpdateItem)
		cart.DELETE("/items/:id", cartH.RemoveItem)
		cart.DELETE("", cartH.ClearCart)
	}

	// ── Orders (auth required) ────────────────────────────
	orders := api.Group("/orders", middleware.AuthRequired())
	{
		orders.POST("", orderH.Create)
		orders.GET("", orderH.ListMine)
		orders.GET("/:id", orderH.Get)
		orders.PATCH("/:id/cancel", orderH.Cancel)
	}

	// ── Payment ───────────────────────────────────────────
	payment := api.Group("/payment")
	{
		payment.POST("/vnpay-url", middleware.AuthRequired(), paymentH.CreateVNPayURL)
		payment.GET("/vnpay-return", paymentH.VNPayReturn)
		payment.GET("/vnpay-ipn", paymentH.VNPayIPN)
	}

	// ── Admin ─────────────────────────────────────────────
	admin := api.Group("/admin", middleware.AuthRequired(), middleware.AdminRequired())
	{
		// Products
		admin.POST("/products", prodH.Create)
		admin.PUT("/products/:id", prodH.Update)
		admin.DELETE("/products/:id", prodH.Delete)

		// Categories
		admin.POST("/categories", catH.Create)
		admin.PUT("/categories/:id", catH.Update)
		admin.DELETE("/categories/:id", catH.Delete)

		// Orders
		admin.GET("/orders", orderH.AdminList)
		admin.PATCH("/orders/:id/status", orderH.AdminUpdateStatus)

		// Users
		admin.GET("/users", userH.List)
		admin.GET("/users/:id", userH.Get)
		admin.PATCH("/users/:id/role", userH.UpdateRole)
	}
}
