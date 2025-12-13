package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds all application configuration
type Config struct {
	Database DatabaseConfig
	JWT      JWTConfig
	Server   ServerConfig
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	ConnectionString string
	MaxOpenConns     int
	MaxIdleConns     int
	ConnMaxLifetime  int // in hours
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	Issuer         string
	Audience       string
	PrivateKeyPath string
	PublicKeyPath  string
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Port string
}

// Load loads configuration from environment variables
func Load() *Config {
	// Load .env file (ignore error if file doesn't exist)
	_ = godotenv.Load()

	return &Config{
		Database: DatabaseConfig{
			ConnectionString: getEnv("DB_CONNECTION_STRING", "Server=localhost;Initial Catalog=maskansso;Persist Security Info=True;User ID=sa;Password=Moh8357344;TrustServerCertificate=True"),
			MaxOpenConns:     25,
			MaxIdleConns:     5,
			ConnMaxLifetime:  1, // 1 hour
		},
		JWT: JWTConfig{
			Issuer:         getEnv("JWT_ISSUER", "sso-service"),
			Audience:       getEnv("JWT_AUDIENCE", "sso-clients"),
			PrivateKeyPath: os.Getenv("JWT_PRIVATE_KEY_PATH"),
			PublicKeyPath:  os.Getenv("JWT_PUBLIC_KEY_PATH"),
		},
		Server: ServerConfig{
			Port: getEnv("PORT", "8080"),
		},
	}
}

// getEnv gets environment variable or returns default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
