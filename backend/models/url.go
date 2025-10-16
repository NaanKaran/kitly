package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type URL struct {
	ID          primitive.ObjectID  `json:"id" bson:"_id,omitempty"`
	UserID      *primitive.ObjectID `json:"user_id,omitempty" bson:"user_id,omitempty"`
	OriginalURL string              `json:"original_url" bson:"original_url" binding:"required"`
	ShortCode   string              `json:"short_code" bson:"short_code"`
	CustomAlias string              `json:"custom_alias,omitempty" bson:"custom_alias,omitempty"`
	Clicks      int64               `json:"clicks" bson:"clicks"`
	CreatedAt   time.Time           `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at" bson:"updated_at"`
	ExpiresAt   *time.Time          `json:"expires_at,omitempty" bson:"expires_at,omitempty"`
}

type CreateURLRequest struct {
	OriginalURL string `json:"original_url" binding:"required,url"`
	CustomAlias string `json:"custom_alias,omitempty"`
	ExpiresIn   int64  `json:"expires_in,omitempty"` // in hours
}

type URLResponse struct {
	ID          string     `json:"id"`
	OriginalURL string     `json:"original_url"`
	ShortCode   string     `json:"short_code"`
	ShortURL    string     `json:"short_url"`
	CustomAlias string     `json:"custom_alias,omitempty"`
	Clicks      int64      `json:"clicks"`
	CreatedAt   time.Time  `json:"created_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

type URLStats struct {
	ShortCode   string    `json:"short_code"`
	OriginalURL string    `json:"original_url"`
	Clicks      int64     `json:"clicks"`
	CreatedAt   time.Time `json:"created_at"`
}

type ClickHistory struct {
	ID             primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	ShortCode      string             `json:"short_code" bson:"short_code"`
	Timestamp      time.Time          `json:"timestamp" bson:"timestamp"`
	IP             string             `json:"ip" bson:"ip"`
	Country        string             `json:"country" bson:"country"`
	City           string             `json:"city,omitempty" bson:"city,omitempty"`
	Region         string             `json:"region,omitempty" bson:"region,omitempty"`
	Latitude       float64            `json:"latitude,omitempty" bson:"latitude,omitempty"`
	Longitude      float64            `json:"longitude,omitempty" bson:"longitude,omitempty"`
	Device         string             `json:"device" bson:"device"`           // Desktop, Mobile, Tablet, E-Reader, Unknown
	OS             string             `json:"os,omitempty" bson:"os,omitempty"`
	Browser        string             `json:"browser,omitempty" bson:"browser,omitempty"`
	UserAgent      string             `json:"user_agent,omitempty" bson:"user_agent,omitempty"`
	Referrer       string             `json:"referrer,omitempty" bson:"referrer,omitempty"`
	ReferrerSource string             `json:"referrer_source" bson:"referrer_source"` // LinkedIn, Facebook, Google, Twitter, Direct, etc.
}

type ClickTrendData struct {
	Date   string `json:"date"`
	Clicks int64  `json:"clicks"`
}

type LocationStats struct {
	Country     string `json:"country"`
	Engagements int64  `json:"engagements"`
	Percentage  float64 `json:"percentage"`
}

type CityStats struct {
	City        string `json:"city"`
	Engagements int64  `json:"engagements"`
}

type DeviceStats struct {
	Device      string `json:"device"`
	Engagements int64  `json:"engagements"`
}

type ReferrerStats struct {
	Referrer    string `json:"referrer"`
	Engagements int64  `json:"engagements"`
}

type AnalyticsSummary struct {
	TotalEngagements   int64           `json:"total_engagements"`
	LocationStats      []LocationStats `json:"location_stats"`
	CityStats          []CityStats     `json:"city_stats,omitempty"`
	DeviceStats        []DeviceStats   `json:"device_stats"`
	ReferrerStats      []ReferrerStats `json:"referrer_stats,omitempty"`
}
