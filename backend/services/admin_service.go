package services

import (
	"backend/models"
	"backend/repositories"
	"context"
	"errors"
)

type AdminService interface {
	GetAllUsers(ctx context.Context) ([]models.UserListResponse, error)
	GetUserByID(ctx context.Context, userID string) (*models.User, error)
	UpdateUser(ctx context.Context, userID string, updates *models.UpdateUserRequest) error
	DeleteUser(ctx context.Context, userID string) error
	UpdateUserPlan(ctx context.Context, userID string, plan models.SubscriptionPlan) error
	GetUserStats(ctx context.Context) (map[string]interface{}, error)
	GetPlanFeatures(plan models.SubscriptionPlan) models.PlanFeatures
}

type adminService struct {
	userRepo repositories.UserRepository
}

func NewAdminService(userRepo repositories.UserRepository) AdminService {
	return &adminService{
		userRepo: userRepo,
	}
}

func (s *adminService) GetAllUsers(ctx context.Context) ([]models.UserListResponse, error) {
	users, err := s.userRepo.GetAllUsers(ctx)
	if err != nil {
		return nil, errors.New("failed to fetch users")
	}
	return users, nil
}

func (s *adminService) GetUserByID(ctx context.Context, userID string) (*models.User, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (s *adminService) UpdateUser(ctx context.Context, userID string, updates *models.UpdateUserRequest) error {
	// Validate user exists
	_, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return errors.New("user not found")
	}

	err = s.userRepo.UpdateUserAdmin(ctx, userID, updates)
	if err != nil {
		return errors.New("failed to update user")
	}

	return nil
}

func (s *adminService) DeleteUser(ctx context.Context, userID string) error {
	// Validate user exists
	_, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return errors.New("user not found")
	}

	err = s.userRepo.DeleteUser(ctx, userID)
	if err != nil {
		return errors.New("failed to delete user")
	}

	return nil
}

func (s *adminService) UpdateUserPlan(ctx context.Context, userID string, plan models.SubscriptionPlan) error {
	// Validate user exists
	_, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return errors.New("user not found")
	}

	// Validate plan
	if plan != models.PlanFree && plan != models.PlanStarter &&
	   plan != models.PlanProfessional && plan != models.PlanEnterprise {
		return errors.New("invalid subscription plan")
	}

	err = s.userRepo.UpdateUserPlan(ctx, userID, plan)
	if err != nil {
		return errors.New("failed to update user plan")
	}

	return nil
}

func (s *adminService) GetUserStats(ctx context.Context) (map[string]interface{}, error) {
	stats, err := s.userRepo.GetUserStats(ctx)
	if err != nil {
		return nil, errors.New("failed to fetch user stats")
	}
	return stats, nil
}

func (s *adminService) GetPlanFeatures(plan models.SubscriptionPlan) models.PlanFeatures {
	return models.GetPlanFeatures(plan)
}
