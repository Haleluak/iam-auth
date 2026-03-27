package config

import (
	"os"
)

// Config holds the application configuration.
type Config struct {
	Port              string
	GinMode           string
	DatabaseDSN       string
	
	// Auth Engine (Keycloak Specific but injectable)
	AuthURL           string
	AuthAdminUser     string
	AuthAdminPass     string
	AuthAdminRealm    string
	AuthPublicURL     string
	
	// Brokering Config
	HubRealm          string
	BrokerEnabled     bool

	// Auth Strategy Config
	OAuthClientSecret string // Secret cho OAuth client (non-public clients)
}

// LoadConfig loads configuration from environment variables.
func LoadConfig() *Config {
	return &Config{
		Port:              getEnv("PORT", "8080"),
		GinMode:           getEnv("GIN_MODE", "release"),
		DatabaseDSN:       getEnv("DATABASE_DSN", "host=localhost user=postgres password=mysecretpassword dbname=iam-auth port=5432 sslmode=disable TimeZone=Asia/Ho_Chi_Minh"),
		
		AuthURL:           getEnv("AUTH_URL", "http://localhost:8080"),
		AuthAdminUser:     getEnv("AUTH_ADMIN_USER", "admin"),
		AuthAdminPass:     getEnv("AUTH_ADMIN_PASSWORD", "admin"),
		AuthAdminRealm:    getEnv("AUTH_ADMIN_REALM", "master"),
		AuthPublicURL:     getEnv("AUTH_PUBLIC_URL", "http://localhost:8080"),
		
		HubRealm:          getEnv("AUTH_HUB_REALM", "auth-hub"),
		BrokerEnabled:     getEnv("AUTH_BROKER_ENABLED", "true") == "true",
		OAuthClientSecret: getEnv("OAUTH_CLIENT_SECRET", ""),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
