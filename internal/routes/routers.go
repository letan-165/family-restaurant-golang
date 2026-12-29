package routes

import (
	"family-restaurant-golang/internal/middleware"
	"family-restaurant-golang/internal/modules/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	r *gin.Engine,
	itemHandler *handlers.ItemHandler,
	categoryHandler *handlers.CategoryHandler,
	authHandler *handlers.AuthHandler,
) {
	api := r.Group("/api")

	// Auth
	auth := api.Group("/auth")
	{
		auth.POST("/login",
			middleware.RateLimitMiddleware(5, 5),
			authHandler.Login,
		)

		auth.POST("/refresh",
			middleware.RateLimitMiddleware(10, 10),
			authHandler.Refresh,
		)
	}

	// Public GET
	public := api.Group("")
	public.Use(middleware.RateLimitMiddleware(60, 60))
	{
		public.GET("/items", itemHandler.GetAll)
		public.GET("/items/:id", itemHandler.GetByID)

		public.GET("/categories", categoryHandler.GetAll)
		public.GET("/categories/:id", categoryHandler.GetByID)
	}

	// Admin CRUD
	admin := api.Group("")
	admin.Use(middleware.AuthMiddleware())
	admin.Use(middleware.RateLimitMiddleware(30, 30))
	{
		admin.POST("/items", itemHandler.Create)
		admin.PUT("/items/:id", itemHandler.Update)
		admin.DELETE("/items/:id", itemHandler.Delete)

		admin.POST("/categories", categoryHandler.Create)
		admin.PUT("/categories/:id", categoryHandler.Update)
		admin.DELETE("/categories/:id", categoryHandler.Delete)
	}
}
