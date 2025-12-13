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

	// Get user from database
	var userID, passwordHash string
	var isActive bool
	query := `SELECT id, password_hash, is_active FROM users WHERE email = @p1`
	err = db.QueryRow(query, email).Scan(&userID, &passwordHash, &isActive)
	if err == sql.ErrNoRows {
		fmt.Printf("❌ User %s not found in database\n", email)
		return
	}
	if err != nil {
		log.Fatalf("Failed to query user: %v", err)
	}

	fmt.Printf("✅ User found in database:\n")
	fmt.Printf("   User ID: %s\n", userID)
	fmt.Printf("   Email: %s\n", email)
	fmt.Printf("   Is Active: %v\n", isActive)
	fmt.Printf("   Password Hash: %s\n", passwordHash)

	// Test password verification
	hasher := security.NewArgon2idHasher()
	valid := hasher.Verify(passwordHash, password)
	fmt.Printf("\n🔐 Password Verification:\n")
	fmt.Printf("   Password: %s\n", password)
	fmt.Printf("   Valid: %v\n", valid)

	if !isActive {
		fmt.Printf("\n⚠️  WARNING: User is INACTIVE!\n")
	}
	if !valid {
		fmt.Printf("\n⚠️  WARNING: Password verification FAILED!\n")
		fmt.Printf("   This means the password hash in database doesn't match the password.\n")
		fmt.Printf("   You may need to update the user's password.\n")
	}
}
