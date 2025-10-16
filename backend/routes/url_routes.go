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
			auth.GET("/profile", middleware.AuthMiddleware(container.UserRepository), container.AuthController.GetProfile)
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

		// Analytics routes
		analytics := api.Group("/analytics")
		analytics.Use(middleware.OptionalAuth())
		{
			analytics.GET("/trends", container.URLController.GetClickTrends)
			analytics.GET("/summary", container.URLController.GetAnalyticsSummary)
			analytics.GET("/locations", container.URLController.GetLocationStats)
			analytics.GET("/devices", container.URLController.GetDeviceStats)
			analytics.GET("/referrers", container.URLController.GetReferrerStats)
		}

		// Admin routes (protected)
		admin := api.Group("/admin")
		admin.Use(middleware.AuthMiddleware(container.UserRepository))
		admin.Use(middleware.AdminMiddleware())
		{
			// User management
			admin.GET("/users", container.AdminController.GetAllUsers)
			admin.GET("/users/:id", container.AdminController.GetUserByID)
			admin.PUT("/users/:id", container.AdminController.UpdateUser)
			admin.DELETE("/users/:id", container.AdminController.DeleteUser)
			admin.PUT("/users/:id/plan", container.AdminController.UpdateUserPlan)

			// Statistics
			admin.GET("/stats", container.AdminController.GetUserStats)

			// Plan information
			admin.GET("/plans", container.AdminController.GetPlanFeatures)
		}
	}

	// Redirect route (short URL) - public
	router.GET("/:shortCode", container.URLController.RedirectURL)
}
