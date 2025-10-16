package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SubscriptionPlan string

const (
	PlanFree        SubscriptionPlan = "free"
	PlanStarter     SubscriptionPlan = "starter"
	PlanProfessional SubscriptionPlan = "professional"
	PlanEnterprise  SubscriptionPlan = "enterprise"
)

type UserRole string

const (
	RoleUser  UserRole = "user"
	RoleAdmin UserRole = "admin"
)

type User struct {
	ID               primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Name             string             `json:"name" bson:"name" binding:"required"`
	Email            string             `json:"email" bson:"email" binding:"required,email"`
	Password         string             `json:"-" bson:"password" binding:"required"`
	Role             UserRole           `json:"role" bson:"role"`
	SubscriptionPlan SubscriptionPlan   `json:"subscription_plan" bson:"subscription_plan"`
	URLLimit         int                `json:"url_limit" bson:"url_limit"`           // Max URLs allowed
	ClicksLimit      int                `json:"clicks_limit" bson:"clicks_limit"`     // Max clicks per month
	CustomDomain     bool               `json:"custom_domain" bson:"custom_domain"`   // Custom domain feature
	AnalyticsAccess  bool               `json:"analytics_access" bson:"analytics_access"` // Advanced analytics
	APIAccess        bool               `json:"api_access" bson:"api_access"`         // API access
	IsActive         bool               `json:"is_active" bson:"is_active"`           // Account active status
	SubscriptionEnds *time.Time         `json:"subscription_ends,omitempty" bson:"subscription_ends,omitempty"`
	CreatedAt        time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at" bson:"updated_at"`
}

type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	Token string      `json:"token"`
	User  UserProfile `json:"user"`
}

type UserProfile struct {
	ID               string           `json:"id"`
	Name             string           `json:"name"`
	Email            string           `json:"email"`
	Role             UserRole         `json:"role"`
	SubscriptionPlan SubscriptionPlan `json:"subscription_plan"`
	URLLimit         int              `json:"url_limit"`
	ClicksLimit      int              `json:"clicks_limit"`
	CustomDomain     bool             `json:"custom_domain"`
	AnalyticsAccess  bool             `json:"analytics_access"`
	APIAccess        bool             `json:"api_access"`
	IsActive         bool             `json:"is_active"`
}

type UpdateUserRequest struct {
	Name             string            `json:"name,omitempty"`
	Email            string            `json:"email,omitempty"`
	SubscriptionPlan *SubscriptionPlan `json:"subscription_plan,omitempty"`
	IsActive         *bool             `json:"is_active,omitempty"`
}

type UserListResponse struct {
	ID               string           `json:"id"`
	Name             string           `json:"name"`
	Email            string           `json:"email"`
	Role             UserRole         `json:"role"`
	SubscriptionPlan SubscriptionPlan `json:"subscription_plan"`
	IsActive         bool             `json:"is_active"`
	URLCount         int64            `json:"url_count"`
	TotalClicks      int64            `json:"total_clicks"`
	CreatedAt        time.Time        `json:"created_at"`
}

type PlanFeatures struct {
	URLLimit        int  `json:"url_limit"`
	ClicksLimit     int  `json:"clicks_limit"`
	CustomDomain    bool `json:"custom_domain"`
	AnalyticsAccess bool `json:"analytics_access"`
	APIAccess       bool `json:"api_access"`
}

// GetPlanFeatures returns the features for a given subscription plan
func GetPlanFeatures(plan SubscriptionPlan) PlanFeatures {
	switch plan {
	case PlanFree:
		return PlanFeatures{
			URLLimit:        10,
			ClicksLimit:     1000,
			CustomDomain:    false,
			AnalyticsAccess: false,
			APIAccess:       false,
		}
	case PlanStarter:
		return PlanFeatures{
			URLLimit:        100,
			ClicksLimit:     10000,
			CustomDomain:    false,
			AnalyticsAccess: true,
			APIAccess:       false,
		}
	case PlanProfessional:
		return PlanFeatures{
			URLLimit:        1000,
			ClicksLimit:     100000,
			CustomDomain:    true,
			AnalyticsAccess: true,
			APIAccess:       true,
		}
	case PlanEnterprise:
		return PlanFeatures{
			URLLimit:        -1, // Unlimited
			ClicksLimit:     -1, // Unlimited
			CustomDomain:    true,
			AnalyticsAccess: true,
			APIAccess:       true,
		}
	default:
		return GetPlanFeatures(PlanFree)
	}
}
