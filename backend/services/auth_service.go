package services

import (
	"backend/models"
	"backend/repositories"
	"backend/utils"
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/mongo"
)

type AuthService interface {
	Register(ctx context.Context, req *models.RegisterRequest) (*models.AuthResponse, error)
	Login(ctx context.Context, req *models.LoginRequest) (*models.AuthResponse, error)
	GetUserByID(ctx context.Context, userID string) (*models.User, error)
}

type authService struct {
	userRepo repositories.UserRepository
}

func NewAuthService(userRepo repositories.UserRepository) AuthService {
	return &authService{
		userRepo: userRepo,
	}
}

func (s *authService) Register(ctx context.Context, req *models.RegisterRequest) (*models.AuthResponse, error) {
	// Check if user already exists
	existingUser, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err == nil && existingUser != nil {
		return nil, errors.New("user with this email already exists")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Create user with default free plan
	defaultPlan := models.PlanFree
	planFeatures := models.GetPlanFeatures(defaultPlan)

	user := &models.User{
		Name:             req.Name,
		Email:            req.Email,
		Password:         hashedPassword,
		Role:             models.RoleUser,
		SubscriptionPlan: defaultPlan,
		URLLimit:         planFeatures.URLLimit,
		ClicksLimit:      planFeatures.ClicksLimit,
		CustomDomain:     planFeatures.CustomDomain,
		AnalyticsAccess:  planFeatures.AnalyticsAccess,
		APIAccess:        planFeatures.APIAccess,
		IsActive:         true,
	}

	err = s.userRepo.Create(ctx, user)
	if err != nil {
		return nil, errors.New("failed to create user")
	}

	// Generate token
	token, err := utils.GenerateToken(user.ID.Hex())
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &models.AuthResponse{
		Token: token,
		User: models.UserProfile{
			ID:               user.ID.Hex(),
			Name:             user.Name,
			Email:            user.Email,
			Role:             user.Role,
			SubscriptionPlan: user.SubscriptionPlan,
			URLLimit:         user.URLLimit,
			ClicksLimit:      user.ClicksLimit,
			CustomDomain:     user.CustomDomain,
			AnalyticsAccess:  user.AnalyticsAccess,
			APIAccess:        user.APIAccess,
			IsActive:         user.IsActive,
		},
	}, nil
}

func (s *authService) Login(ctx context.Context, req *models.LoginRequest) (*models.AuthResponse, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("invalid email or password")
		}
		return nil, errors.New("failed to find user")
	}

	// Check if account is active
	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	// Check password
	if !utils.CheckPassword(req.Password, user.Password) {
		return nil, errors.New("invalid email or password")
	}

	// Generate token
	token, err := utils.GenerateToken(user.ID.Hex())
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &models.AuthResponse{
		Token: token,
		User: models.UserProfile{
			ID:               user.ID.Hex(),
			Name:             user.Name,
			Email:            user.Email,
			Role:             user.Role,
			SubscriptionPlan: user.SubscriptionPlan,
			URLLimit:         user.URLLimit,
			ClicksLimit:      user.ClicksLimit,
			CustomDomain:     user.CustomDomain,
			AnalyticsAccess:  user.AnalyticsAccess,
			APIAccess:        user.APIAccess,
			IsActive:         user.IsActive,
		},
	}, nil
}

func (s *authService) GetUserByID(ctx context.Context, userID string) (*models.User, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return user, nil
}
