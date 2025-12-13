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

	// Old user email to delete
	oldEmail := "test@example.com"

	// New user details
	newEmail := "admin@admin.com"
	newPassword := "12345"

	fmt.Printf("🗑️  Deleting old user: %s\n", oldEmail)

	// Delete old user
	deleteQuery := `DELETE FROM users WHERE email = @p1`
	result, err := db.Exec(deleteQuery, oldEmail)
	if err != nil {
		log.Fatalf("Failed to delete old user: %v", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected > 0 {
		fmt.Printf("✅ Old user deleted successfully (%d row(s) affected)\n", rowsAffected)
	} else {
		fmt.Printf("ℹ️  Old user not found (may have been already deleted)\n")
	}

	fmt.Println()

	// Check if new user already exists
	var count int
	checkQuery := `SELECT COUNT(*) FROM users WHERE email = @p1`
	err = db.QueryRow(checkQuery, newEmail).Scan(&count)
	if err != nil {
		log.Fatalf("Failed to check user existence: %v", err)
	}

	if count > 0 {
		fmt.Printf("⚠️  User %s already exists. Deleting...\n", newEmail)
		deleteQuery := `DELETE FROM users WHERE email = @p1`
		_, err = db.Exec(deleteQuery, newEmail)
		if err != nil {
			log.Fatalf("Failed to delete existing user: %v", err)
		}
		fmt.Printf("✅ Existing user deleted\n")
	}

	fmt.Println()

	// Initialize hasher
	hasher := security.NewArgon2idHasher()

	// Hash password
	fmt.Printf("🔐 Hashing password...\n")
	passwordHash, err := hasher.Hash(newPassword)
	if err != nil {
		log.Fatalf("Failed to hash password: %v", err)
	}

	// Verify the hash works
	valid := hasher.Verify(passwordHash, newPassword)
	if !valid {
		log.Fatal("❌ Password hash verification failed! This shouldn't happen.")
	}
	fmt.Printf("✅ Password hash created and verified\n")
	fmt.Printf("   Hash: %s\n", passwordHash)
	fmt.Println()

	// Create user entity
	userID := uuid.New()
	user := entity.NewUser(userID, newEmail, passwordHash)
	now := time.Now()

	// Insert new user
	fmt.Printf("👤 Creating new user...\n")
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

	fmt.Printf("✅ New user created successfully!\n")
	fmt.Println()
	fmt.Printf("📝 User Credentials:\n")
	fmt.Printf("   Email: %s\n", newEmail)
	fmt.Printf("   Password: %s\n", newPassword)
	fmt.Printf("   User ID: %s\n", userID.String())
	fmt.Printf("   Is Active: %v\n", user.IsActive)
	fmt.Println()
	fmt.Printf("🔐 Password Hash Verification:\n")

	// Double check by reading from database and verifying
	var storedHash string
	var isActive bool
	verifyQuery := `SELECT password_hash, is_active FROM users WHERE email = @p1`
	err = db.QueryRow(verifyQuery, newEmail).Scan(&storedHash, &isActive)
	if err != nil {
		log.Fatalf("Failed to verify user: %v", err)
	}

	verifyValid := hasher.Verify(storedHash, newPassword)
	fmt.Printf("   Stored Hash: %s\n", storedHash)
	fmt.Printf("   Verification: %v\n", verifyValid)

	if verifyValid {
		fmt.Println()
		fmt.Println("✅ Everything is ready! You can now login with:")
		fmt.Printf("   Email: %s\n", newEmail)
		fmt.Printf("   Password: %s\n", newPassword)
	} else {
		fmt.Println()
		fmt.Println("❌ WARNING: Password verification failed after storing!")
	}
}
