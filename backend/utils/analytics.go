package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mileusna/useragent"
)

type GeoLocation struct {
	Country   string  `json:"country"`
	CountryCode string `json:"countryCode"`
	City      string  `json:"city"`
	Region    string  `json:"regionName"`
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"lon"`
	Status    string  `json:"status"`
}

// GetDeviceType determines the device type from user agent
func GetDeviceType(userAgent string) string {
	ua := useragent.Parse(userAgent)

	if ua.Mobile {
		return "Mobile"
	}
	if ua.Tablet {
		return "Tablet"
	}
	if ua.Desktop {
		return "Desktop"
	}

	// Additional check for e-readers
	userAgentLower := strings.ToLower(userAgent)
	if strings.Contains(userAgentLower, "kindle") || strings.Contains(userAgentLower, "nook") {
		return "E-Reader"
	}

	return "Unknown"
}

// GetOS extracts OS information from user agent
func GetOS(userAgent string) string {
	ua := useragent.Parse(userAgent)
	if ua.OS != "" {
		return ua.OS
	}
	return "Unknown"
}

// GetBrowser extracts browser information from user agent
func GetBrowser(userAgent string) string {
	ua := useragent.Parse(userAgent)
	if ua.Name != "" {
		return ua.Name
	}
	return "Unknown"
}

// GetLocationFromIP fetches geolocation data from IP address
func GetLocationFromIP(ip string) (*GeoLocation, error) {
	// Skip local/private IPs
	if isPrivateIP(ip) {
		return &GeoLocation{
			Country:   "Unknown",
			City:      "Unknown",
			Region:    "Unknown",
			Status:    "private",
		}, nil
	}

	// Using ip-api.com free API (limit: 45 requests per minute)
	url := fmt.Sprintf("http://ip-api.com/json/%s", ip)

	client := &http.Client{
		Timeout: 3 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return &GeoLocation{
			Country: "Unknown",
			City:    "Unknown",
			Region:  "Unknown",
			Status:  "fail",
		}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &GeoLocation{
			Country: "Unknown",
			City:    "Unknown",
			Region:  "Unknown",
			Status:  "fail",
		}, err
	}

	var geoData GeoLocation
	if err := json.Unmarshal(body, &geoData); err != nil {
		return &GeoLocation{
			Country: "Unknown",
			City:    "Unknown",
			Region:  "Unknown",
			Status:  "fail",
		}, err
	}

	return &geoData, nil
}

// GetClientIP extracts the real client IP from request headers
func GetClientIP(r *http.Request) string {
	// Check X-Forwarded-For header
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		// X-Forwarded-For can contain multiple IPs, take the first one
		ips := strings.Split(xff, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	// Check X-Real-IP header
	xri := r.Header.Get("X-Real-IP")
	if xri != "" {
		return strings.TrimSpace(xri)
	}

	// Fall back to RemoteAddr
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

// isPrivateIP checks if an IP is private/local
func isPrivateIP(ipStr string) bool {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return false
	}

	// Check for loopback
	if ip.IsLoopback() {
		return true
	}

	// Check for private IP ranges
	privateRanges := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
		"127.0.0.0/8",
		"169.254.0.0/16",
		"::1/128",
		"fc00::/7",
		"fe80::/10",
	}

	for _, cidr := range privateRanges {
		_, subnet, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		if subnet.Contains(ip) {
			return true
		}
	}

	return false
}

// ParseReferrerSource extracts the source platform from a referrer URL
func ParseReferrerSource(referrerURL string) string {
	if referrerURL == "" {
		return "Direct"
	}

	// Parse the URL
	parsedURL, err := url.Parse(referrerURL)
	if err != nil || parsedURL.Host == "" {
		return "Direct"
	}

	host := strings.ToLower(parsedURL.Host)

	// Remove www. prefix
	host = strings.TrimPrefix(host, "www.")

	// Check for common referrer sources
	referrerMap := map[string]string{
		"linkedin.com":     "LinkedIn",
		"lnkd.in":          "LinkedIn",
		"facebook.com":     "Facebook",
		"fb.com":           "Facebook",
		"m.facebook.com":   "Facebook",
		"google.com":       "Google",
		"google.":          "Google", // Matches google.co.uk, google.ca, etc.
		"twitter.com":      "Twitter",
		"x.com":            "Twitter",
		"t.co":             "Twitter",
		"instagram.com":    "Instagram",
		"reddit.com":       "Reddit",
		"youtube.com":      "YouTube",
		"youtu.be":         "YouTube",
		"tiktok.com":       "TikTok",
		"pinterest.com":    "Pinterest",
		"whatsapp.com":     "WhatsApp",
		"telegram.org":     "Telegram",
		"t.me":             "Telegram",
		"slack.com":        "Slack",
		"discord.com":      "Discord",
		"github.com":       "GitHub",
		"stackoverflow.com": "StackOverflow",
		"medium.com":       "Medium",
		"bing.com":         "Bing",
		"yahoo.com":        "Yahoo",
		"duckduckgo.com":   "DuckDuckGo",
		"baidu.com":        "Baidu",
		"yandex.":          "Yandex",
	}

	// Check for exact matches first
	for domain, source := range referrerMap {
		if strings.Contains(host, domain) {
			return source
		}
	}

	// Check if it's a search engine
	if strings.Contains(host, "search") || strings.Contains(host, "bing") {
		return "Search Engine"
	}

	// Check if it's an email client
	if strings.Contains(host, "mail") || strings.Contains(host, "outlook") || strings.Contains(host, "gmail") {
		return "Email"
	}

	// Return Other for unrecognized sources
	return "Other"
}
