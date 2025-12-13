package main

import (
	"fmt"
	"log"
	"os"

	"github.com/google/uuid"

	"sso/internal/domain/entity"
	"sso/internal/infrastructure/persistence/sqlserver"
	"sso/internal/infrastructure/security"
)

func main() {
	// Get connection string from environment
	dbConnStr := os.Getenv("DB_CONNECTION_STRING")
	if dbConnStr == "" {
		log.Fatal("DB_CONNECTION_STRING environment variable is required")
	}

	// Connect to database
	dbConfig := sqlserver.Config{
		ConnectionString: dbConnStr,
		MaxOpenConns:     10,
		MaxIdleConns:    5,
	}

	dbConn, err := sqlserver.NewConnection(dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	// Initialize hasher
	hasher := security.NewArgon2idHasher()

	// Create test user
	email := "test@example.com"
	password := "Test1234!"

	// Hash password
	passwordHash, err := hasher.Hash(password)
	if err != nil {
		log.Fatalf("Failed to hash password: %v", err)
	}

	// Create user entity
	userID := uuid.New()
	user := entity.NewUser(userID, email, passwordHash)

	// Create repository
	userRepo := sqlserver.NewUserRepository(dbConn)

	// Check if user exists
	exists, err := userRepo.ExistsByEmail(email)
	if err != nil {
		log.Fatalf("Failed to check user existence: %v", err)
	}

	if exists {
		fmt.Printf("User %s already exists\n", email)
		return
	}

	// Create user
	err = userRepo.Create(user)
	if err != nil {
		log.Fatalf("Failed to create user: %v", err)
	}

	fmt.Printf("Test user created successfully!\n")
	fmt.Printf("Email: %s\n", email)
	fmt.Printf("Password: %s\n", password)
	fmt.Printf("User ID: %s\n", userID.String())
}

