package routes

import (
	"backend/di"
	"backend/middleware"

	"github.com/gin-gonic/gin"
)

func URLRoutes(router *gin.Engine, container *di.Container) {
	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "OK", "message": "Server is running"})
	})

	// API routes
	api := router.Group("/api")
	{
		// Auth routes (public)
		auth := api.Group("/auth")
		{
			auth.POST("/register", container.AuthController.Register)
			auth.POST("/login", container.AuthController.Login)
			auth.GET("/profile", middleware.AuthMiddleware(), container.AuthController.GetProfile)
		}

		// URL routes (optional auth - creates anonymous URLs if not authenticated)
		urls := api.Group("/urls")
		urls.Use(middleware.OptionalAuth())
		{
			urls.POST("", container.URLController.CreateShortURL)
			urls.GET("", container.URLController.GetAllURLs)
			urls.GET("/:shortCode/stats", container.URLController.GetURLStats)
			urls.DELETE("/:shortCode", container.URLController.DeleteURL)
		}
	}

	// Redirect route (short URL) - public
	router.GET("/:shortCode", container.URLController.RedirectURL)
}
