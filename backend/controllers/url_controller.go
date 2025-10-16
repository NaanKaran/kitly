package controllers

import (
	"backend/models"
	"backend/services"
	"backend/utils"
	"context"
	"fmt"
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

	// Extract click metadata and record analytics (async, don't wait for result)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// Get IP address
		ip := utils.GetClientIP(c.Request)

		// Get device, OS, and browser from user agent
		userAgent := c.Request.UserAgent()
		device := utils.GetDeviceType(userAgent)
		os := utils.GetOS(userAgent)
		browser := utils.GetBrowser(userAgent)

		// Get referrer
		referrer := c.Request.Referer()
		referrerSource := utils.ParseReferrerSource(referrer)

		// Get geolocation from IP
		geoData, _ := utils.GetLocationFromIP(ip)

		// Create click history record
		clickData := &models.ClickHistory{
			IP:             ip,
			Country:        geoData.Country,
			City:           geoData.City,
			Region:         geoData.Region,
			Latitude:       geoData.Latitude,
			Longitude:      geoData.Longitude,
			Device:         device,
			OS:             os,
			Browser:        browser,
			UserAgent:      userAgent,
			Referrer:       referrer,
			ReferrerSource: referrerSource,
		}

		ctrl.service.IncrementClicks(ctx, shortCode, clickData)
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

// GetClickTrends godoc
// @Summary Get click trends
// @Description Get aggregated click trends over the last N days
// @Tags Analytics
// @Produce json
// @Param days query int false "Number of days (default: 7)"
// @Success 200 {array} models.ClickTrendData
// @Failure 500 {object} map[string]string
// @Router /api/analytics/trends [get]
func (ctrl *URLController) GetClickTrends(c *gin.Context) {
	days := 7 // Default to 7 days
	if daysParam := c.Query("days"); daysParam != "" {
		var parsedDays int
		if _, err := fmt.Sscanf(daysParam, "%d", &parsedDays); err == nil && parsedDays > 0 {
			days = parsedDays
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	trends, err := ctrl.service.GetClickTrends(ctx, days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, trends)
}

// GetAnalyticsSummary godoc
// @Summary Get analytics summary
// @Description Get comprehensive analytics summary including location, device, and engagement statistics
// @Tags Analytics
// @Produce json
// @Param shortCode query string false "Short code to filter analytics (optional, leave empty for global analytics)"
// @Success 200 {object} models.AnalyticsSummary
// @Failure 500 {object} map[string]string
// @Router /api/analytics/summary [get]
func (ctrl *URLController) GetAnalyticsSummary(c *gin.Context) {
	shortCode := c.Query("shortCode")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	summary, err := ctrl.service.GetAnalyticsSummary(ctx, shortCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, summary)
}

// GetLocationStats godoc
// @Summary Get location statistics
// @Description Get engagement statistics grouped by country
// @Tags Analytics
// @Produce json
// @Param shortCode query string false "Short code to filter analytics (optional)"
// @Success 200 {array} models.LocationStats
// @Failure 500 {object} map[string]string
// @Router /api/analytics/locations [get]
func (ctrl *URLController) GetLocationStats(c *gin.Context) {
	shortCode := c.Query("shortCode")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stats, err := ctrl.service.GetLocationStats(ctx, shortCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetDeviceStats godoc
// @Summary Get device statistics
// @Description Get engagement statistics grouped by device type
// @Tags Analytics
// @Produce json
// @Param shortCode query string false "Short code to filter analytics (optional)"
// @Success 200 {array} models.DeviceStats
// @Failure 500 {object} map[string]string
// @Router /api/analytics/devices [get]
func (ctrl *URLController) GetDeviceStats(c *gin.Context) {
	shortCode := c.Query("shortCode")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stats, err := ctrl.service.GetDeviceStats(ctx, shortCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetReferrerStats godoc
// @Summary Get referrer statistics
// @Description Get engagement statistics grouped by referrer source (LinkedIn, Facebook, Google, etc.)
// @Tags Analytics
// @Produce json
// @Param shortCode query string false "Short code to filter analytics (optional)"
// @Success 200 {array} models.ReferrerStats
// @Failure 500 {object} map[string]string
// @Router /api/analytics/referrers [get]
func (ctrl *URLController) GetReferrerStats(c *gin.Context) {
	shortCode := c.Query("shortCode")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stats, err := ctrl.service.GetReferrerStats(ctx, shortCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}
