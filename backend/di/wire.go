package di

import (
	"backend/controllers"
	"backend/repositories"
	"backend/services"

	"go.mongodb.org/mongo-driver/mongo"
)

// Container holds all dependencies
type Container struct {
	URLController *controllers.URLController
}

// InitContainer initializes and wires up all dependencies
func InitContainer(db *mongo.Database) *Container {
	// Initialize repository
	urlRepo := repositories.NewURLRepository(db)

	// Initialize service
	urlService := services.NewURLService(urlRepo)

	// Initialize controller
	urlController := controllers.NewURLController(urlService)

	return &Container{
		URLController: urlController,
	}
}
