package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	OidcIssuerURL    string
	OidcClientID     string
	OidcClientSecret string
	OidcRedirectURI  string
	OidcScopes       []string
	ServerPort       string
	FrontendURL      string
	CookieSecret     string
	CookieDomain     string
}

// LoadConfig reads the .env file and returns a populated Config struct.
func LoadConfig() (*Config, error) {
	// load .env from parent directory (shared between backend and frontend)
	err := godotenv.Load("../.env")
	if err != nil {
		return nil, err
	}

	scopes := strings.Split(getEnv("OIDC_SCOPES", "openid,profile,email"), ",")

	cfg := &Config{
		OidcIssuerURL:    getEnv("OIDC_ISSUER_URL", ""),
		OidcClientID:     getEnv("OIDC_CLIENT_ID", ""),
		OidcClientSecret: getEnv("OIDC_CLIENT_SECRET", ""),
		OidcRedirectURI:  getEnv("OIDC_REDIRECT_URI", "http://localhost:8081/api/auth/callback"),
		OidcScopes:       scopes,
		ServerPort:       getEnv("SERVER_PORT", "8081"),
		FrontendURL:      getEnv("FRONTEND_URL", "http://localhost:5173"),
		CookieSecret:     getEnv("COOKIE_SECRET", ""),
		CookieDomain:     getEnv("COOKIE_DOMAIN", "localhost"),
	}

	return cfg, nil
}

// getEnv reads an environment variable or returns a fallback value.
func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
