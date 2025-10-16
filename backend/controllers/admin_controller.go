package controllers

import (
	"backend/models"
	"backend/services"
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type AdminController struct {
	adminService services.AdminService
}

func NewAdminController(adminService services.AdminService) *AdminController {
	return &AdminController{
		adminService: adminService,
	}
}

// GetAllUsers godoc
// @Summary Get all users (Admin only)
// @Description Retrieve list of all users with statistics
// @Tags Admin
// @Produce json
// @Success 200 {array} models.UserListResponse
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/admin/users [get]
func (ctrl *AdminController) GetAllUsers(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	users, err := ctrl.adminService.GetAllUsers(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, users)
}

// GetUserByID godoc
// @Summary Get user by ID (Admin only)
// @Description Retrieve detailed information about a specific user
// @Tags Admin
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} models.User
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/admin/users/{id} [get]
func (ctrl *AdminController) GetUserByID(c *gin.Context) {
	userID := c.Param("id")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	user, err := ctrl.adminService.GetUserByID(ctx, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

// UpdateUser godoc
// @Summary Update user (Admin only)
// @Description Update user information including plan and active status
// @Tags Admin
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param request body models.UpdateUserRequest true "Update user request"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/admin/users/{id} [put]
func (ctrl *AdminController) UpdateUser(c *gin.Context) {
	userID := c.Param("id")

	var req models.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := ctrl.adminService.UpdateUser(ctx, userID, &req)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "user not found" {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User updated successfully"})
}

// DeleteUser godoc
// @Summary Delete user (Admin only)
// @Description Delete a user and all associated data
// @Tags Admin
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/admin/users/{id} [delete]
func (ctrl *AdminController) DeleteUser(c *gin.Context) {
	userID := c.Param("id")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := ctrl.adminService.DeleteUser(ctx, userID)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "user not found" {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
}

// UpdateUserPlan godoc
// @Summary Update user subscription plan (Admin only)
// @Description Change a user's subscription plan
// @Tags Admin
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param request body object{plan=string} true "Plan update request"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/admin/users/{id}/plan [put]
func (ctrl *AdminController) UpdateUserPlan(c *gin.Context) {
	userID := c.Param("id")

	var req struct {
		Plan models.SubscriptionPlan `json:"plan" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := ctrl.adminService.UpdateUserPlan(ctx, userID, req.Plan)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "user not found" {
			status = http.StatusNotFound
		} else if err.Error() == "invalid subscription plan" {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User plan updated successfully"})
}

// GetUserStats godoc
// @Summary Get user statistics (Admin only)
// @Description Get overview statistics about users and plans
// @Tags Admin
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/admin/stats [get]
func (ctrl *AdminController) GetUserStats(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stats, err := ctrl.adminService.GetUserStats(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetPlanFeatures godoc
// @Summary Get subscription plan features
// @Description Get feature details for all subscription plans
// @Tags Admin
// @Produce json
// @Success 200 {object} map[string]models.PlanFeatures
// @Router /api/admin/plans [get]
func (ctrl *AdminController) GetPlanFeatures(c *gin.Context) {
	plans := map[string]models.PlanFeatures{
		"free":         ctrl.adminService.GetPlanFeatures(models.PlanFree),
		"starter":      ctrl.adminService.GetPlanFeatures(models.PlanStarter),
		"professional": ctrl.adminService.GetPlanFeatures(models.PlanProfessional),
		"enterprise":   ctrl.adminService.GetPlanFeatures(models.PlanEnterprise),
	}

	c.JSON(http.StatusOK, plans)
}
