package di

import (
	"backend/controllers"
	"backend/repositories"
	"backend/services"

	"go.mongodb.org/mongo-driver/mongo"
)

// Container holds all dependencies
type Container struct {
	URLController   *controllers.URLController
	AuthController  *controllers.AuthController
	AdminController *controllers.AdminController
	UserRepository  repositories.UserRepository
}

// InitContainer initializes and wires up all dependencies
func InitContainer(db *mongo.Database) *Container {
	// Initialize repositories
	urlRepo := repositories.NewURLRepository(db)
	userRepo := repositories.NewUserRepository(db)

	// Initialize services
	urlService := services.NewURLService(urlRepo)
	authService := services.NewAuthService(userRepo)
	adminService := services.NewAdminService(userRepo)

	// Initialize controllers
	urlController := controllers.NewURLController(urlService)
	authController := controllers.NewAuthController(authService)
	adminController := controllers.NewAdminController(adminService)

	return &Container{
		URLController:   urlController,
		AuthController:  authController,
		AdminController: adminController,
		UserRepository:  userRepo,
	}
}
