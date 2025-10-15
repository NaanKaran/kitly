package routes

import (
	"backend/di"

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
		// Create short URL
		api.POST("/urls", container.URLController.CreateShortURL)

		// Get all URLs
		api.GET("/urls", container.URLController.GetAllURLs)

		// Get URL statistics
		api.GET("/urls/:shortCode/stats", container.URLController.GetURLStats)

		// Delete URL
		api.DELETE("/urls/:shortCode", container.URLController.DeleteURL)
	}

	// Redirect route (short URL)
	router.GET("/:shortCode", container.URLController.RedirectURL)
}
