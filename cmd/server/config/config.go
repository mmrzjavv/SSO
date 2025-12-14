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
	ConnMaxLifetime  int
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	Issuer         string
	Audience       string
	PrivateKeyPath string
	PublicKeyPath  string
	EncryptionKey  string // AES encryption key (base64 encoded, 16/24/32 bytes)
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Port string
}

// Load loads configuration from environment variables
func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		Database: DatabaseConfig{
			ConnectionString: getEnv("DB_CONNECTION_STRING", "Server=localhost;Initial Catalog=maskansso;Persist Security Info=True;User ID=sa;Password=Moh8357344;TrustServerCertificate=True"),
			MaxOpenConns:     25,
			MaxIdleConns:     5,
			ConnMaxLifetime:  1,
		},
		JWT: JWTConfig{
			Issuer:         getEnv("JWT_ISSUER", "sso-service"),
			Audience:       getEnv("JWT_AUDIENCE", "sso-clients"),
			PrivateKeyPath: os.Getenv("JWT_PRIVATE_KEY_PATH"),
			PublicKeyPath:  os.Getenv("JWT_PUBLIC_KEY_PATH"),
			EncryptionKey:  os.Getenv("JWT_ENCRYPTION_KEY"),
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
