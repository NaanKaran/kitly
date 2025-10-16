package services

import (
	"backend/models"
	"backend/repositories"
	"backend/utils"
	"context"
	"errors"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
)

type URLService interface {
	CreateShortURL(ctx context.Context, req *models.CreateURLRequest) (*models.URLResponse, error)
	GetURLByShortCode(ctx context.Context, shortCode string) (*models.URL, error)
	GetAllURLs(ctx context.Context) ([]models.URLResponse, error)
	GetURLStats(ctx context.Context, shortCode string) (*models.URLStats, error)
	DeleteURL(ctx context.Context, shortCode string) error
	IncrementClicks(ctx context.Context, shortCode string, clickData *models.ClickHistory) error
	GetClickTrends(ctx context.Context, days int) ([]models.ClickTrendData, error)
	GetAnalyticsSummary(ctx context.Context, shortCode string) (*models.AnalyticsSummary, error)
	GetLocationStats(ctx context.Context, shortCode string) ([]models.LocationStats, error)
	GetDeviceStats(ctx context.Context, shortCode string) ([]models.DeviceStats, error)
	GetReferrerStats(ctx context.Context, shortCode string) ([]models.ReferrerStats, error)
}

type urlService struct {
	repo repositories.URLRepository
}

func NewURLService(repo repositories.URLRepository) URLService {
	return &urlService{
		repo: repo,
	}
}

func (s *urlService) CreateShortURL(ctx context.Context, req *models.CreateURLRequest) (*models.URLResponse, error) {
	// Check if URL already exists
	existingURL, err := s.repo.FindByOriginalURL(ctx, req.OriginalURL)
	if err == nil {
		// URL already exists, return existing short code
		return s.buildURLResponse(existingURL), nil
	}

	// Create new URL
	newURL := &models.URL{
		OriginalURL: req.OriginalURL,
		Clicks:      0,
	}

	// Handle custom alias
	if req.CustomAlias != "" {
		if !utils.IsValidCustomAlias(req.CustomAlias) {
			return nil, errors.New("invalid custom alias. Must be 3-20 characters, alphanumeric, hyphens, or underscores only")
		}

		// Check if custom alias already exists
		_, err := s.repo.FindByCustomAlias(ctx, req.CustomAlias)
		if err == nil {
			return nil, errors.New("custom alias already taken")
		}

		newURL.CustomAlias = req.CustomAlias
		newURL.ShortCode = req.CustomAlias
	} else {
		// Generate random short code
		shortCode, err := s.generateUniqueShortCode(ctx)
		if err != nil {
			return nil, errors.New("failed to generate short code")
		}
		newURL.ShortCode = shortCode
	}

	// Handle expiration
	if req.ExpiresIn > 0 {
		expiresAt := time.Now().Add(time.Duration(req.ExpiresIn) * time.Hour)
		newURL.ExpiresAt = &expiresAt
	}

	// Insert into database
	err = s.repo.Create(ctx, newURL)
	if err != nil {
		return nil, errors.New("failed to create short URL")
	}

	return s.buildURLResponse(newURL), nil
}

func (s *urlService) GetURLByShortCode(ctx context.Context, shortCode string) (*models.URL, error) {
	url, err := s.repo.FindByShortCode(ctx, shortCode)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("short URL not found")
		}
		return nil, err
	}

	// Check if URL has expired
	if url.ExpiresAt != nil && time.Now().After(*url.ExpiresAt) {
		return nil, errors.New("short URL has expired")
	}

	return url, nil
}

func (s *urlService) GetAllURLs(ctx context.Context) ([]models.URLResponse, error) {
	urls, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, errors.New("failed to fetch URLs")
	}

	responses := make([]models.URLResponse, 0, len(urls))
	for _, url := range urls {
		responses = append(responses, *s.buildURLResponse(&url))
	}

	return responses, nil
}

func (s *urlService) GetURLStats(ctx context.Context, shortCode string) (*models.URLStats, error) {
	url, err := s.repo.FindByShortCode(ctx, shortCode)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("short URL not found")
		}
		return nil, err
	}

	return &models.URLStats{
		ShortCode:   url.ShortCode,
		OriginalURL: url.OriginalURL,
		Clicks:      url.Clicks,
		CreatedAt:   url.CreatedAt,
	}, nil
}

func (s *urlService) DeleteURL(ctx context.Context, shortCode string) error {
	deletedCount, err := s.repo.Delete(ctx, shortCode)
	if err != nil {
		return errors.New("failed to delete URL")
	}

	if deletedCount == 0 {
		return errors.New("short URL not found")
	}

	return nil
}

func (s *urlService) IncrementClicks(ctx context.Context, shortCode string, clickData *models.ClickHistory) error {
	// Set the short code
	clickData.ShortCode = shortCode

	// Record click in history for analytics
	if err := s.repo.RecordClickHistory(ctx, clickData); err != nil {
		// Log error but don't fail the request
		// In production, you might want to use a proper logger
	}
	return s.repo.IncrementClicks(ctx, shortCode)
}

func (s *urlService) GetClickTrends(ctx context.Context, days int) ([]models.ClickTrendData, error) {
	if days <= 0 {
		days = 7 // Default to 7 days
	}
	return s.repo.GetClickTrends(ctx, days)
}

func (s *urlService) GetAnalyticsSummary(ctx context.Context, shortCode string) (*models.AnalyticsSummary, error) {
	return s.repo.GetAnalyticsSummary(ctx, shortCode)
}

func (s *urlService) GetLocationStats(ctx context.Context, shortCode string) ([]models.LocationStats, error) {
	return s.repo.GetLocationStats(ctx, shortCode)
}

func (s *urlService) GetDeviceStats(ctx context.Context, shortCode string) ([]models.DeviceStats, error) {
	return s.repo.GetDeviceStats(ctx, shortCode)
}

func (s *urlService) GetReferrerStats(ctx context.Context, shortCode string) ([]models.ReferrerStats, error) {
	return s.repo.GetReferrerStats(ctx, shortCode)
}

// Helper functions

func (s *urlService) generateUniqueShortCode(ctx context.Context) (string, error) {
	maxAttempts := 10
	for i := 0; i < maxAttempts; i++ {
		shortCode, err := utils.GenerateShortCode()
		if err != nil {
			return "", err
		}

		// Check if short code already exists
		_, err = s.repo.FindByShortCode(ctx, shortCode)
		if err == mongo.ErrNoDocuments {
			return shortCode, nil
		}
	}

	return "", errors.New("failed to generate unique short code")
}

func (s *urlService) buildURLResponse(url *models.URL) *models.URLResponse {
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	return &models.URLResponse{
		ID:          url.ID.Hex(),
		OriginalURL: url.OriginalURL,
		ShortCode:   url.ShortCode,
		ShortURL:    baseURL + "/" + url.ShortCode,
		CustomAlias: url.CustomAlias,
		Clicks:      url.Clicks,
		CreatedAt:   url.CreatedAt,
		ExpiresAt:   url.ExpiresAt,
	}
}
