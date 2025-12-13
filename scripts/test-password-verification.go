package main

import (
	"context"
	"fmt"
	"log"
	"os"

	_ "github.com/microsoft/go-mssqldb"

	"sso/internal/infrastructure/persistence/sqlserver"
	"sso/internal/infrastructure/security"
	"sso/internal/usecase/service"
)

func main() {
	// Get connection string from environment or use default
	dbConnStr := os.Getenv("DB_CONNECTION_STRING")
	if dbConnStr == "" {
		dbConnStr = "Server=localhost;Initial Catalog=maskansso;Persist Security Info=True;User ID=sa;Password=Moh8357344;TrustServerCertificate=True"
	}

	// Connect to database
	dbConfig := sqlserver.Config{
		ConnectionString: dbConnStr,
		MaxOpenConns:     10,
		MaxIdleConns:     5,
	}

	dbConn, err := sqlserver.NewConnection(dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	email := "test@example.com"
	password := "Test1234!"

	// Get user using repository (same way as the app does)
	userRepo := sqlserver.NewUserRepository(dbConn)
	user, err := userRepo.GetByEmail(email)
	if err != nil {
		log.Fatalf("Failed to get user: %v", err)
	}

	fmt.Printf("✅ User retrieved from repository:\n")
	fmt.Printf("   User ID: %s\n", user.ID.String())
	fmt.Printf("   Email: %s\n", user.Email)
	fmt.Printf("   Is Active: %v\n", user.IsActive)
	fmt.Printf("   Password Hash: %s\n", user.PasswordHash)
	fmt.Println()

	// Test password verification using the same hasher as the app
	hasher := security.NewArgon2idHasher()
	valid := hasher.Verify(user.PasswordHash, password)

	fmt.Printf("🔐 Password Verification:\n")
	fmt.Printf("   Password: %s\n", password)
	fmt.Printf("   Valid: %v\n", valid)

	if valid {
		fmt.Println("\n✅ Password verification successful!")
	} else {
		fmt.Println("\n❌ Password verification failed!")
		fmt.Println("   This means there's a mismatch between the hash and password.")
	}

	// Also test using user service (same way as auth service does)
	fmt.Println("\n🔍 Testing with UserService (same as app)...")
	userService := service.NewUserService(userRepo, hasher)
	ctx := context.Background()

	valid2, err := userService.VerifyPassword(ctx, user, password)
	if err != nil {
		log.Fatalf("Failed to verify password with service: %v", err)
	}

	fmt.Printf("   UserService.VerifyPassword result: %v\n", valid2)
	if valid2 {
		fmt.Println("✅ UserService verification successful!")
	} else {
		fmt.Println("❌ UserService verification failed!")
	}
}
