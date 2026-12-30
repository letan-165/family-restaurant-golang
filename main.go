package main

import (
	"family-restaurant-golang/internal/config"
	"family-restaurant-golang/internal/middleware"
	"family-restaurant-golang/internal/modules/handlers"
	"family-restaurant-golang/internal/modules/repositories"
	"family-restaurant-golang/internal/routes"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using system environment")
	}

	// Connect MongoDB
	config.ConnectDatabase()

	// Initialize repositories
	itemRepo := repositories.NewItemRepository(config.DB)
	categoryRepo := repositories.NewCategoryRepository(config.DB)

	// Initialize handlers
	itemHandler := handlers.NewItemHandler(itemRepo, categoryRepo)
	categoryHandler := handlers.NewCategoryHandler(categoryRepo)
	authHandler := handlers.NewAuthHandler(config.DB)

	// Initialize Gin
	r := gin.Default()

	// Middleware
	r.Use(middleware.CORSMiddleware())

	// Routes
	routes.SetupRoutes(r, itemHandler, categoryHandler, authHandler)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Server running on port " + port)

	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
