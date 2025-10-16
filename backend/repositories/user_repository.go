package repositories

import (
	"backend/models"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByID(ctx context.Context, id string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	// Admin methods
	GetAllUsers(ctx context.Context) ([]models.UserListResponse, error)
	UpdateUserAdmin(ctx context.Context, userID string, updates *models.UpdateUserRequest) error
	DeleteUser(ctx context.Context, userID string) error
	UpdateUserPlan(ctx context.Context, userID string, plan models.SubscriptionPlan) error
	GetUserStats(ctx context.Context) (map[string]interface{}, error)
}

type userRepository struct {
	collection    *mongo.Collection
	urlCollection *mongo.Collection
}

func NewUserRepository(db *mongo.Database) UserRepository {
	return &userRepository{
		collection:    db.Collection("users"),
		urlCollection: db.Collection("urls"),
	}
}

func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	user.ID = primitive.NewObjectID()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	_, err := r.collection.InsertOne(ctx, user)
	return err
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := r.collection.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByID(ctx context.Context, id string) (*models.User, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	var user models.User
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Update(ctx context.Context, user *models.User) error {
	user.UpdatedAt = time.Now()

	_, err := r.collection.UpdateOne(
		ctx,
		bson.M{"_id": user.ID},
		bson.M{"$set": user},
	)
	return err
}

// Admin methods

func (r *userRepository) GetAllUsers(ctx context.Context) ([]models.UserListResponse, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []models.User
	if err = cursor.All(ctx, &users); err != nil {
		return nil, err
	}

	var userListResponses []models.UserListResponse
	for _, user := range users {
		urlCount, _ := r.urlCollection.CountDocuments(ctx, bson.M{"user_id": user.ID})

		pipeline := mongo.Pipeline{
			{{Key: "$match", Value: bson.M{"user_id": user.ID}}},
			{{Key: "$group", Value: bson.M{
				"_id": nil,
				"total_clicks": bson.M{"$sum": "$clicks"},
			}}},
		}

		cursor, err := r.urlCollection.Aggregate(ctx, pipeline)
		var totalClicks int64 = 0
		if err == nil {
			var result []struct {
				TotalClicks int64 `bson:"total_clicks"`
			}
			if err := cursor.All(ctx, &result); err == nil && len(result) > 0 {
				totalClicks = result[0].TotalClicks
			}
			cursor.Close(ctx)
		}

		userListResponses = append(userListResponses, models.UserListResponse{
			ID:               user.ID.Hex(),
			Name:             user.Name,
			Email:            user.Email,
			Role:             user.Role,
			SubscriptionPlan: user.SubscriptionPlan,
			IsActive:         user.IsActive,
			URLCount:         urlCount,
			TotalClicks:      totalClicks,
			CreatedAt:        user.CreatedAt,
		})
	}

	return userListResponses, nil
}

func (r *userRepository) UpdateUserAdmin(ctx context.Context, userID string, updates *models.UpdateUserRequest) error {
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return err
	}

	updateDoc := bson.M{
		"$set": bson.M{
			"updated_at": time.Now(),
		},
	}

	if updates.Name != "" {
		updateDoc["$set"].(bson.M)["name"] = updates.Name
	}
	if updates.Email != "" {
		updateDoc["$set"].(bson.M)["email"] = updates.Email
	}
	if updates.SubscriptionPlan != nil {
		plan := *updates.SubscriptionPlan
		features := models.GetPlanFeatures(plan)

		updateDoc["$set"].(bson.M)["subscription_plan"] = plan
		updateDoc["$set"].(bson.M)["url_limit"] = features.URLLimit
		updateDoc["$set"].(bson.M)["clicks_limit"] = features.ClicksLimit
		updateDoc["$set"].(bson.M)["custom_domain"] = features.CustomDomain
		updateDoc["$set"].(bson.M)["analytics_access"] = features.AnalyticsAccess
		updateDoc["$set"].(bson.M)["api_access"] = features.APIAccess
	}
	if updates.IsActive != nil {
		updateDoc["$set"].(bson.M)["is_active"] = *updates.IsActive
	}

	_, err = r.collection.UpdateOne(ctx, bson.M{"_id": objID}, updateDoc)
	return err
}

func (r *userRepository) DeleteUser(ctx context.Context, userID string) error {
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return err
	}

	_, err = r.urlCollection.DeleteMany(ctx, bson.M{"user_id": objID})
	if err != nil {
		return err
	}

	_, err = r.collection.DeleteOne(ctx, bson.M{"_id": objID})
	return err
}

func (r *userRepository) UpdateUserPlan(ctx context.Context, userID string, plan models.SubscriptionPlan) error {
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return err
	}

	features := models.GetPlanFeatures(plan)

	_, err = r.collection.UpdateOne(
		ctx,
		bson.M{"_id": objID},
		bson.M{
			"$set": bson.M{
				"subscription_plan": plan,
				"url_limit":         features.URLLimit,
				"clicks_limit":      features.ClicksLimit,
				"custom_domain":     features.CustomDomain,
				"analytics_access":  features.AnalyticsAccess,
				"api_access":        features.APIAccess,
				"updated_at":        time.Now(),
			},
		},
	)
	return err
}

func (r *userRepository) GetUserStats(ctx context.Context) (map[string]interface{}, error) {
	totalUsers, err := r.collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	activeUsers, err := r.collection.CountDocuments(ctx, bson.M{"is_active": true})
	if err != nil {
		return nil, err
	}

	planPipeline := mongo.Pipeline{
		{{Key: "$group", Value: bson.M{
			"_id": "$subscription_plan",
			"count": bson.M{"$sum": 1},
		}}},
	}

	cursor, err := r.collection.Aggregate(ctx, planPipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	type PlanCount struct {
		Plan  models.SubscriptionPlan `bson:"_id"`
		Count int                     `bson:"count"`
	}

	var planCounts []PlanCount
	if err = cursor.All(ctx, &planCounts); err != nil {
		return nil, err
	}

	planStats := make(map[string]int)
	for _, pc := range planCounts {
		planStats[string(pc.Plan)] = pc.Count
	}

	totalURLs, err := r.urlCollection.CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	stats := map[string]interface{}{
		"total_users":  totalUsers,
		"active_users": activeUsers,
		"plan_stats":   planStats,
		"total_urls":   totalURLs,
	}

	return stats, nil
}
