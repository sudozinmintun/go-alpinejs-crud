package main

import (
	"log"

	"gobackend/internal/handlers"
	"gobackend/internal/repositories"
	"gobackend/internal/services"
	"gobackend/pkg/config"
	"gobackend/pkg/database"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// Connect to database
	db, err := database.ConnectDB(cfg)
	if err != nil {
		log.Fatal("Cannot connect to database:", err)
	}

	// Initialize repositories
	categoryRepo := repositories.NewCategoryRepository(db)

	// Initialize services
	categoryService := services.NewCategoryService(categoryRepo)

	// Initialize handlers
	categoryHandler := handlers.NewCategoryHandler(categoryService)

	// Setup router
	router := gin.Default()

	// Category routes
	categories := router.Group("/api/categories")
	{
		categories.GET("", categoryHandler.GetAllCategories)
		categories.GET("/:id", categoryHandler.GetCategoryByID)
		categories.GET("/slug/:slug", categoryHandler.GetCategoryBySlug)
		categories.POST("", categoryHandler.CreateCategory)
		categories.PUT("/:id", categoryHandler.UpdateCategory)
		categories.DELETE("/:id", categoryHandler.DeleteCategory)
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Start server
	serverPort := cfg.ServerPort
	if serverPort == "" {
		serverPort = "8080"
	}

	log.Printf("Server starting on port %s", serverPort)
	if err := router.Run(":" + serverPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
