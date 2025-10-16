package config

import "os"

type AdminConfig struct {
	Email    string
	Password string
	Name     string
}

// GetDefaultAdminConfig returns the default admin user configuration
func GetDefaultAdminConfig() AdminConfig {
	// Check environment variables first, otherwise use defaults
	email := os.Getenv("ADMIN_EMAIL")
	if email == "" {
		email = "admin@kitly.com"
	}

	password := os.Getenv("ADMIN_PASSWORD")
	if password == "" {
		password = "admin123" // Default password - CHANGE THIS IN PRODUCTION!
	}

	name := os.Getenv("ADMIN_NAME")
	if name == "" {
		name = "Admin User"
	}

	return AdminConfig{
		Email:    email,
		Password: password,
		Name:     name,
	}
}
