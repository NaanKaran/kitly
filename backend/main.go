package main

import (
	"backend/config"
	"backend/database"
	"backend/di"
	_ "backend/docs"
	"backend/logger"
	"backend/routes"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title URL Shortener API
// @version 1.0
// @description A RESTful API for URL shortening service - similar to bit.ly
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /
// @schemes http https

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		logger.InitLogger()
		logger.Warn("No .env file found, using system environment variables")
	} else {
		// Initialize logger after loading env
		logger.InitLogger()
		logger.Info("Environment variables loaded successfully")
	}

	// Connect to MongoDB
	config.ConnectDB()

	// Seed default admin user
	if err := database.SeedAdminUser(config.DB); err != nil {
		logger.Warnf("Failed to seed admin user: %v", err)
	} else {
		logger.Info("Admin user seeding completed")
	}

	// Initialize dependency injection container
	container := di.InitContainer(config.DB)
	logger.Info("Dependency injection container initialized")

	// Set Gin mode
	ginMode := os.Getenv("GIN_MODE")
	if ginMode == "" {
		ginMode = "debug"
	}
	gin.SetMode(ginMode)

	// Initialize Gin router
	router := gin.Default()

	// Setup CORS middleware
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Swagger documentation route
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	logger.Info("Swagger documentation available at /swagger/index.html")

	// Setup routes with dependency injection
	routes.URLRoutes(router, container)

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Start server
	logger.Infof("Server starting on port %s", port)
	logger.Infof("Swagger UI: http://localhost:%s/swagger/index.html", port)
	if err := router.Run(":" + port); err != nil {
		logger.Fatalf("Failed to start server: %v", err)
	}
}
