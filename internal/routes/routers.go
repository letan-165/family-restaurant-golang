package routes

import (
	"family-restaurant-golang/internal/modules/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	r *gin.Engine,
	itemHandler *handlers.ItemHandler,
	categoryHandler *handlers.CategoryHandler,
) {
	api := r.Group("/api")

	// Item routes
	items := api.Group("/items")
	{
		items.POST("", itemHandler.Create)
		items.GET("", itemHandler.GetAll)
		items.GET("/:id", itemHandler.GetByID)
		items.PUT("/:id", itemHandler.Update)
		items.DELETE("/:id", itemHandler.Delete)
	}

	// Category routes
	categories := api.Group("/categories")
	{
		categories.POST("", categoryHandler.Create)
		categories.GET("", categoryHandler.GetAll)
		categories.GET("/:id", categoryHandler.GetByID)
		categories.PUT("/:id", categoryHandler.Update)
		categories.DELETE("/:id", categoryHandler.Delete)
	}
}
