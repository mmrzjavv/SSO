package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/microsoft/go-mssqldb"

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

	email := "test@example.com"
	password := "Test1234!"

	// Check if user exists
	var userID string
	checkQuery := `SELECT id FROM users WHERE email = @p1`
	err = db.QueryRow(checkQuery, email).Scan(&userID)
	if err == sql.ErrNoRows {
		fmt.Printf("❌ User %s not found in database\n", email)
		return
	}
	if err != nil {
		log.Fatalf("Failed to query user: %v", err)
	}

	fmt.Printf("✅ User found: %s\n", userID)

	// Initialize hasher
	hasher := security.NewArgon2idHasher()

	// Hash password with new hasher
	passwordHash, err := hasher.Hash(password)
	if err != nil {
		log.Fatalf("Failed to hash password: %v", err)
	}

	fmt.Printf("🔐 New password hash: %s\n", passwordHash)

	// Verify the hash works
	valid := hasher.Verify(passwordHash, password)
	fmt.Printf("✅ Password verification test: %v\n", valid)

	if !valid {
		log.Fatal("❌ Password hash verification failed! This shouldn't happen.")
	}

	// Update user password
	updateQuery := `UPDATE users SET password_hash = @p1 WHERE email = @p2`
	result, err := db.Exec(updateQuery, passwordHash, email)
	if err != nil {
		log.Fatalf("Failed to update password: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Fatalf("Failed to get rows affected: %v", err)
	}

	if rowsAffected == 0 {
		fmt.Printf("⚠️  No rows updated. User might not exist.\n")
	} else {
		fmt.Printf("✅ Password updated successfully! (%d row(s) affected)\n", rowsAffected)
		fmt.Printf("\n📝 User credentials:\n")
		fmt.Printf("   Email: %s\n", email)
		fmt.Printf("   Password: %s\n", password)
	}
}
