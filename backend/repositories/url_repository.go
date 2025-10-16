package repositories

import (
	"backend/models"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type URLRepository interface {
	Create(ctx context.Context, url *models.URL) error
	FindByOriginalURL(ctx context.Context, originalURL string) (*models.URL, error)
	FindByShortCode(ctx context.Context, shortCode string) (*models.URL, error)
	FindByCustomAlias(ctx context.Context, customAlias string) (*models.URL, error)
	FindAll(ctx context.Context) ([]models.URL, error)
	IncrementClicks(ctx context.Context, shortCode string) error
	Delete(ctx context.Context, shortCode string) (int64, error)
	GetClickTrends(ctx context.Context, days int) ([]models.ClickTrendData, error)
	RecordClickHistory(ctx context.Context, clickData *models.ClickHistory) error
	GetAnalyticsSummary(ctx context.Context, shortCode string) (*models.AnalyticsSummary, error)
	GetLocationStats(ctx context.Context, shortCode string) ([]models.LocationStats, error)
	GetDeviceStats(ctx context.Context, shortCode string) ([]models.DeviceStats, error)
	GetReferrerStats(ctx context.Context, shortCode string) ([]models.ReferrerStats, error)
}

type urlRepository struct {
	collection        *mongo.Collection
	historyCollection *mongo.Collection
}

func NewURLRepository(db *mongo.Database) URLRepository {
	return &urlRepository{
		collection:        db.Collection("urls"),
		historyCollection: db.Collection("click_history"),
	}
}

func (r *urlRepository) Create(ctx context.Context, url *models.URL) error {
	url.ID = primitive.NewObjectID()
	url.CreatedAt = time.Now()
	url.UpdatedAt = time.Now()

	_, err := r.collection.InsertOne(ctx, url)
	return err
}

func (r *urlRepository) FindByOriginalURL(ctx context.Context, originalURL string) (*models.URL, error) {
	var url models.URL
	err := r.collection.FindOne(ctx, bson.M{"original_url": originalURL}).Decode(&url)
	if err != nil {
		return nil, err
	}
	return &url, nil
}

func (r *urlRepository) FindByShortCode(ctx context.Context, shortCode string) (*models.URL, error) {
	var url models.URL
	err := r.collection.FindOne(ctx, bson.M{"short_code": shortCode}).Decode(&url)
	if err != nil {
		return nil, err
	}
	return &url, nil
}

func (r *urlRepository) FindByCustomAlias(ctx context.Context, customAlias string) (*models.URL, error) {
	var url models.URL
	err := r.collection.FindOne(ctx, bson.M{"custom_alias": customAlias}).Decode(&url)
	if err != nil {
		return nil, err
	}
	return &url, nil
}

func (r *urlRepository) FindAll(ctx context.Context) ([]models.URL, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var urls []models.URL
	if err = cursor.All(ctx, &urls); err != nil {
		return nil, err
	}

	return urls, nil
}

func (r *urlRepository) IncrementClicks(ctx context.Context, shortCode string) error {
	_, err := r.collection.UpdateOne(
		ctx,
		bson.M{"short_code": shortCode},
		bson.M{
			"$inc": bson.M{"clicks": 1},
			"$set": bson.M{"updated_at": time.Now()},
		},
	)
	return err
}

func (r *urlRepository) Delete(ctx context.Context, shortCode string) (int64, error) {
	result, err := r.collection.DeleteOne(ctx, bson.M{"short_code": shortCode})
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}

func (r *urlRepository) RecordClickHistory(ctx context.Context, clickData *models.ClickHistory) error {
	clickData.ID = primitive.NewObjectID()
	clickData.Timestamp = time.Now()

	_, err := r.historyCollection.InsertOne(ctx, clickData)
	return err
}

func (r *urlRepository) GetClickTrends(ctx context.Context, days int) ([]models.ClickTrendData, error) {
	// Calculate start date based on requested days
	now := time.Now()
	startDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -days+1)

	// Aggregate clicks by date for the last N days
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"timestamp": bson.M{"$gte": startDate},
		}}},
		{{Key: "$group", Value: bson.M{
			"_id": bson.M{
				"$dateToString": bson.M{
					"format": "%Y-%m-%d",
					"date":   "$timestamp",
				},
			},
			"clicks": bson.M{"$sum": 1},
		}}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}

	cursor, err := r.historyCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	// Create a map to hold aggregated data
	clickMap := make(map[string]int64)

	type AggResult struct {
		Date   string `bson:"_id"`
		Clicks int64  `bson:"clicks"`
	}

	var results []AggResult
	if err = cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	// Fill the map with aggregated data
	for _, result := range results {
		clickMap[result.Date] = result.Clicks
	}

	// Generate complete data for all days (fill missing days with 0)
	var trendData []models.ClickTrendData
	for i := 0; i < days; i++ {
		date := startDate.AddDate(0, 0, i)
		dateStr := date.Format("2006-01-02")
		displayDate := date.Format("Mon") // e.g., "Mon", "Tue", etc.

		clicks := int64(0)
		if val, exists := clickMap[dateStr]; exists {
			clicks = val
		}

		trendData = append(trendData, models.ClickTrendData{
			Date:   displayDate,
			Clicks: clicks,
		})
	}

	return trendData, nil
}

func (r *urlRepository) GetAnalyticsSummary(ctx context.Context, shortCode string) (*models.AnalyticsSummary, error) {
	filter := bson.M{}
	if shortCode != "" {
		filter["short_code"] = shortCode
	}

	// Get total engagements
	totalEngagements, err := r.historyCollection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, err
	}

	// Get location stats
	locationStats, err := r.GetLocationStats(ctx, shortCode)
	if err != nil {
		return nil, err
	}

	// Get device stats
	deviceStats, err := r.GetDeviceStats(ctx, shortCode)
	if err != nil {
		return nil, err
	}

	// Get referrer stats
	referrerStats, err := r.GetReferrerStats(ctx, shortCode)
	if err != nil {
		return nil, err
	}

	// Get city stats (top 10 cities)
	cityPipeline := mongo.Pipeline{
		{{Key: "$match", Value: filter}},
		{{Key: "$group", Value: bson.M{
			"_id":         "$city",
			"engagements": bson.M{"$sum": 1},
		}}},
		{{Key: "$match", Value: bson.M{"_id": bson.M{"$ne": ""}}}},
		{{Key: "$sort", Value: bson.M{"engagements": -1}}},
		{{Key: "$limit", Value: 10}},
	}

	cursor, err := r.historyCollection.Aggregate(ctx, cityPipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var cityStats []models.CityStats
	type CityResult struct {
		City        string `bson:"_id"`
		Engagements int64  `bson:"engagements"`
	}
	var cityResults []CityResult
	if err = cursor.All(ctx, &cityResults); err != nil {
		return nil, err
	}

	for _, result := range cityResults {
		cityStats = append(cityStats, models.CityStats{
			City:        result.City,
			Engagements: result.Engagements,
		})
	}

	return &models.AnalyticsSummary{
		TotalEngagements: totalEngagements,
		LocationStats:    locationStats,
		CityStats:        cityStats,
		DeviceStats:      deviceStats,
		ReferrerStats:    referrerStats,
	}, nil
}

func (r *urlRepository) GetLocationStats(ctx context.Context, shortCode string) ([]models.LocationStats, error) {
	filter := bson.M{}
	if shortCode != "" {
		filter["short_code"] = shortCode
	}

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: filter}},
		{{Key: "$group", Value: bson.M{
			"_id":         "$country",
			"engagements": bson.M{"$sum": 1},
		}}},
		{{Key: "$sort", Value: bson.M{"engagements": -1}}},
	}

	cursor, err := r.historyCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	type LocationResult struct {
		Country     string `bson:"_id"`
		Engagements int64  `bson:"engagements"`
	}

	var results []LocationResult
	if err = cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	// Calculate total for percentages
	var total int64
	for _, result := range results {
		total += result.Engagements
	}

	var locationStats []models.LocationStats
	for _, result := range results {
		percentage := float64(0)
		if total > 0 {
			percentage = (float64(result.Engagements) / float64(total)) * 100
		}

		locationStats = append(locationStats, models.LocationStats{
			Country:     result.Country,
			Engagements: result.Engagements,
			Percentage:  percentage,
		})
	}

	return locationStats, nil
}

func (r *urlRepository) GetDeviceStats(ctx context.Context, shortCode string) ([]models.DeviceStats, error) {
	filter := bson.M{}
	if shortCode != "" {
		filter["short_code"] = shortCode
	}

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: filter}},
		{{Key: "$group", Value: bson.M{
			"_id":         "$device",
			"engagements": bson.M{"$sum": 1},
		}}},
		{{Key: "$sort", Value: bson.M{"engagements": -1}}},
	}

	cursor, err := r.historyCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	type DeviceResult struct {
		Device      string `bson:"_id"`
		Engagements int64  `bson:"engagements"`
	}

	var results []DeviceResult
	if err = cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	var deviceStats []models.DeviceStats
	for _, result := range results {
		deviceStats = append(deviceStats, models.DeviceStats{
			Device:      result.Device,
			Engagements: result.Engagements,
		})
	}

	return deviceStats, nil
}

func (r *urlRepository) GetReferrerStats(ctx context.Context, shortCode string) ([]models.ReferrerStats, error) {
	filter := bson.M{}
	if shortCode != "" {
		filter["short_code"] = shortCode
	}

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: filter}},
		{{Key: "$group", Value: bson.M{
			"_id": "$referrer_source",
			"engagements": bson.M{"$sum": 1},
		}}},
		{{Key: "$sort", Value: bson.M{"engagements": -1}}},
	}

	cursor, err := r.historyCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	type ReferrerResult struct {
		Referrer    string `bson:"_id"`
		Engagements int64  `bson:"engagements"`
	}

	var results []ReferrerResult
	if err = cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	var referrerStats []models.ReferrerStats
	for _, result := range results {
		referrerStats = append(referrerStats, models.ReferrerStats{
			Referrer:    result.Referrer,
			Engagements: result.Engagements,
		})
	}

	return referrerStats, nil
}
