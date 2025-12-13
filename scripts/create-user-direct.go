package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	_ "github.com/microsoft/go-mssqldb"

	"sso/internal/domain/entity"
	"sso/internal/infrastructure/security"
)

func main() {
	// Get connection string from environment or use default
	dbConnStr := os.Getenv("DB_CONNECTION_STRING")
	if dbConnStr == "" {
		dbConnStr = "Server=localhost;Initial Catalog=maskansso;Persist Security Info=True;User ID=sa;Password=Moh8357344;TrustServerCertificate=True"
	}

	// Connect to database
	db, err := sql.Open("sqlserver", dbConnStr)
	if err != nil {
		log.Fatalf("Failed to open database connection: %v", err)
	}
	defer db.Close()

	// Test connection
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	// Initialize hasher
	hasher := security.NewArgon2idHasher()

	// Create test user
	email := "test@example.com"
	password := "Test1234!"

	// Check if user exists
	var count int
	checkQuery := `SELECT COUNT(*) FROM users WHERE email = @p1`
	err = db.QueryRow(checkQuery, email).Scan(&count)
	if err != nil {
		log.Fatalf("Failed to check user existence: %v", err)
	}

	if count > 0 {
		fmt.Printf("User %s already exists\n", email)
		return
	}

	// Hash password
	passwordHash, err := hasher.Hash(password)
	if err != nil {
		log.Fatalf("Failed to hash password: %v", err)
	}

	// Create user entity
	userID := uuid.New()
	user := entity.NewUser(userID, email, passwordHash)
	now := time.Now()

	// Insert user directly using SQL Server syntax
	insertQuery := `
		INSERT INTO users (id, email, password_hash, is_active, last_login_at, created_at, updated_at)
		VALUES (@p1, @p2, @p3, @p4, @p5, @p6, @p7)
	`

	var lastLoginAt interface{}
	if user.LastLoginAt != nil {
		lastLoginAt = user.LastLoginAt
	} else {
		lastLoginAt = nil
	}

	_, err = db.Exec(insertQuery,
		user.ID,
		user.Email,
		user.PasswordHash,
		user.IsActive,
		lastLoginAt,
		now,
		now,
	)
	if err != nil {
		log.Fatalf("Failed to create user: %v", err)
	}

	fmt.Printf("✅ Test user created successfully!\n")
	fmt.Printf("   Email: %s\n", email)
	fmt.Printf("   Password: %s\n", password)
	fmt.Printf("   User ID: %s\n", userID.String())
	fmt.Printf("   Password Hash: %s\n", passwordHash)
}
