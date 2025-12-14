package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

// Config holds all application configuration loaded from environment variables
type Config struct {
	Database DatabaseConfig // Database connection settings
	JWT      JWTConfig      // JWT token settings
	Server   ServerConfig   // HTTP server settings
	Redis    RedisConfig    // Redis connection settings
	SMS      SMSConfig      // SMS service settings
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

// RedisConfig holds Redis connection configuration
type RedisConfig struct {
	Address  string // Redis server address (e.g., "localhost:6379" or "redis:6379")
	Password string // Redis password (empty if no password)
	DB       int    // Redis database number (default: 0)
}

// SMSConfig holds SMS service configuration
type SMSConfig struct {
	APIKey      string // SMS.ir API key
	Username    string // SMS.ir username (usually same as API key)
	LineNumber  string // SMS line number (for simple send, optional for verify)
	TemplateID  int    // SMS template ID for verify endpoint
	APIBaseURL  string // SMS.ir API base URL
}

// findProjectRoot finds the project root by looking for go.mod file
func findProjectRoot() string {
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "" // Return empty if not found, will use current directory
}

// Load reads configuration from environment variables
// It loads from .env file if present, then overrides with actual environment variables
// Returns a Config struct with all settings
func Load() *Config {
	// Try to load .env from project root first, then fall back to current directory
	projectRoot := findProjectRoot()
	if projectRoot != "" {
		envPath := filepath.Join(projectRoot, ".env")
		_ = godotenv.Load(envPath) // Load .env from project root
	} else {
		_ = godotenv.Load() // Fallback to current directory
	}

	// Resolve JWT key paths relative to project root if they are relative paths
	privateKeyPath := os.Getenv("JWT_PRIVATE_KEY_PATH")
	publicKeyPath := os.Getenv("JWT_PUBLIC_KEY_PATH")
	if projectRoot != "" && privateKeyPath != "" && !filepath.IsAbs(privateKeyPath) {
		privateKeyPath = filepath.Join(projectRoot, privateKeyPath)
	}
	if projectRoot != "" && publicKeyPath != "" && !filepath.IsAbs(publicKeyPath) {
		publicKeyPath = filepath.Join(projectRoot, publicKeyPath)
	}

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
			PrivateKeyPath: privateKeyPath,
			PublicKeyPath:  publicKeyPath,
			EncryptionKey:  os.Getenv("JWT_ENCRYPTION_KEY"),
		},
		Server: ServerConfig{
			Port: getEnv("PORT", "8080"),
		},
		Redis: RedisConfig{
			Address:  getEnv("REDIS_ADDRESS", "127.0.0.1:16379"),
			Password: os.Getenv("REDIS_PASSWORD"),
			DB:       getEnvInt("REDIS_DB", 0),
		},
		SMS: SMSConfig{
			APIKey:     getEnv("SMS_API_KEY", "0V5N68fLPZvtOtIxN35XRU5a8MVnTL8gaJrUG7eMmslbadGB"),
			Username:   getEnv("SMS_USERNAME", "0V5N68fLPZvtOtIxN35XRU5a8MVnTL8gaJrUG7eMmslbadGB"),
			LineNumber: getEnv("SMS_LINE_NUMBER", ""),
			TemplateID: getEnvInt("SMS_TEMPLATE_ID", 460318),
			APIBaseURL: getEnv("SMS_API_BASE_URL", "https://api.sms.ir/v1"),
		},
	}
}

// getEnvInt gets environment variable as integer or returns default value
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var result int
		if _, err := fmt.Sscanf(value, "%d", &result); err == nil {
			return result
		}
	}
	return defaultValue
}

// getEnv gets environment variable or returns default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
