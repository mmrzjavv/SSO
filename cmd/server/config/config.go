package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds all application configuration loaded from environment variables
type Config struct {
	Database DatabaseConfig // Database connection settings
	JWT      JWTConfig      // JWT token settings
	Server   ServerConfig   // HTTP server settings
}

// DatabaseConfig holds SQL Server database connection settings
type DatabaseConfig struct {
	ConnectionString string // SQL Server connection string
	MaxOpenConns     int    // Maximum number of open connections
	MaxIdleConns     int    // Maximum number of idle connections
	ConnMaxLifetime  int    // Connection max lifetime in hours
}

// JWTConfig holds JWT token configuration
type JWTConfig struct {
	Issuer         string // JWT issuer (who created the token)
	Audience       string // JWT audience (who the token is for)
	PrivateKeyPath string // Path to RSA private key file (for signing tokens)
	PublicKeyPath  string // Path to RSA public key file (for verifying tokens)
	EncryptionKey  string // AES encryption key for JWT claims (base64 encoded, 32 bytes for AES-256)
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Port string // Port number to listen on (e.g., "8080")
}

// Load reads configuration from environment variables
// It loads from .env file if present, then overrides with actual environment variables
// Returns a Config struct with all settings
func Load() *Config {
	_ = godotenv.Load() // Load .env file (ignore errors if file doesn't exist)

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
