package controllers

import (
	"backend/models"
	"backend/services"
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type URLController struct {
	service services.URLService
}

func NewURLController(service services.URLService) *URLController {
	return &URLController{
		service: service,
	}
}

// CreateShortURL godoc
// @Summary Create a short URL
// @Description Create a shortened URL from a long URL with optional custom alias and expiration
// @Tags URLs
// @Accept json
// @Produce json
// @Param request body models.CreateURLRequest true "URL creation request"
// @Success 201 {object} models.URLResponse
// @Failure 400 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/urls [post]
func (ctrl *URLController) CreateShortURL(c *gin.Context) {
	var req models.CreateURLRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	response, err := ctrl.service.CreateShortURL(ctx, &req)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "custom alias already taken" {
			status = http.StatusConflict
		} else if err.Error() == "invalid custom alias. Must be 3-20 characters, alphanumeric, hyphens, or underscores only" {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, response)
}

// RedirectURL godoc
// @Summary Redirect to original URL
// @Description Redirect to the original URL using the short code and increment click count
// @Tags URLs
// @Produce json
// @Param shortCode path string true "Short code"
// @Success 301 "Redirects to original URL"
// @Failure 404 {object} map[string]string
// @Failure 410 {object} map[string]string "URL has expired"
// @Router /{shortCode} [get]
func (ctrl *URLController) RedirectURL(c *gin.Context) {
	shortCode := c.Param("shortCode")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	url, err := ctrl.service.GetURLByShortCode(ctx, shortCode)
	if err != nil {
		status := http.StatusNotFound
		if err.Error() == "short URL has expired" {
			status = http.StatusGone
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	// Increment click count (async, don't wait for result)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		ctrl.service.IncrementClicks(ctx, shortCode)
	}()

	// Redirect to original URL
	c.Redirect(http.StatusMovedPermanently, url.OriginalURL)
}

// GetURLStats godoc
// @Summary Get URL statistics
// @Description Get click statistics and information for a specific short URL
// @Tags URLs
// @Produce json
// @Param shortCode path string true "Short code"
// @Success 200 {object} models.URLStats
// @Failure 404 {object} map[string]string
// @Router /api/urls/{shortCode}/stats [get]
func (ctrl *URLController) GetURLStats(c *gin.Context) {
	shortCode := c.Param("shortCode")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stats, err := ctrl.service.GetURLStats(ctx, shortCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetAllURLs godoc
// @Summary Get all URLs
// @Description Retrieve a list of all shortened URLs
// @Tags URLs
// @Produce json
// @Success 200 {array} models.URLResponse
// @Failure 500 {object} map[string]string
// @Router /api/urls [get]
func (ctrl *URLController) GetAllURLs(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	urls, err := ctrl.service.GetAllURLs(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, urls)
}

// DeleteURL godoc
// @Summary Delete a URL
// @Description Delete a shortened URL by its short code
// @Tags URLs
// @Produce json
// @Param shortCode path string true "Short code"
// @Success 200 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/urls/{shortCode} [delete]
func (ctrl *URLController) DeleteURL(c *gin.Context) {
	shortCode := c.Param("shortCode")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := ctrl.service.DeleteURL(ctx, shortCode)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "short URL not found" {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "URL deleted successfully"})
}
