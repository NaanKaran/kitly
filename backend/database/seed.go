package database

import (
	"backend/config"
	"backend/models"
	"backend/utils"
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// SeedAdminUser creates a default admin user if one doesn't exist
func SeedAdminUser(db *mongo.Database) error {
	adminConfig := config.GetDefaultAdminConfig()

	collection := db.Collection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Check if admin user already exists
	var existingUser models.User
	err := collection.FindOne(ctx, bson.M{"email": adminConfig.Email}).Decode(&existingUser)

	if err == nil {
		// Admin user already exists
		log.Printf("Admin user already exists: %s", adminConfig.Email)

		// Update to ensure they have admin role
		if existingUser.Role != models.RoleAdmin {
			_, err = collection.UpdateOne(
				ctx,
				bson.M{"email": adminConfig.Email},
				bson.M{"$set": bson.M{"role": models.RoleAdmin}},
			)
			if err != nil {
				return fmt.Errorf("failed to update admin role: %w", err)
			}
			log.Printf("Updated user role to admin: %s", adminConfig.Email)
		}
		return nil
	}

	if err != mongo.ErrNoDocuments {
		return fmt.Errorf("error checking for admin user: %w", err)
	}

	// Create new admin user
	hashedPassword, err := utils.HashPassword(adminConfig.Password)
	if err != nil {
		return fmt.Errorf("failed to hash admin password: %w", err)
	}

	// Get Enterprise plan features for admin
	enterpriseFeatures := models.GetPlanFeatures(models.PlanEnterprise)

	adminUser := models.User{
		ID:               primitive.NewObjectID(),
		Name:             adminConfig.Name,
		Email:            adminConfig.Email,
		Password:         hashedPassword,
		Role:             models.RoleAdmin,
		SubscriptionPlan: models.PlanEnterprise,
		URLLimit:         enterpriseFeatures.URLLimit,
		ClicksLimit:      enterpriseFeatures.ClicksLimit,
		CustomDomain:     enterpriseFeatures.CustomDomain,
		AnalyticsAccess:  enterpriseFeatures.AnalyticsAccess,
		APIAccess:        enterpriseFeatures.APIAccess,
		IsActive:         true,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	_, err = collection.InsertOne(ctx, adminUser)
	if err != nil {
		return fmt.Errorf("failed to create admin user: %w", err)
	}

	log.Printf("✅ Default admin user created successfully!")
	log.Printf("   Email: %s", adminConfig.Email)
	log.Printf("   Password: %s", adminConfig.Password)
	log.Printf("   ⚠️  IMPORTANT: Please change the admin password after first login!")

	return nil
}
