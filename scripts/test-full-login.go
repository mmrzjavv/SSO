package main

import (
	"context"
	"crypto/rsa"
	"fmt"
	"log"
	"os"

	"github.com/google/uuid"
	_ "github.com/microsoft/go-mssqldb"

	"sso/internal/delivery/http/dto"
	"sso/internal/infrastructure/persistence/sqlserver"
	"sso/internal/infrastructure/security"
	"sso/internal/shared/clock"
	domainerrors "sso/internal/shared/errors"
	uuidgen "sso/internal/shared/uuid"
	"sso/internal/usecase/auth"
	"sso/internal/usecase/service"
)

func main() {
	// Get connection string from environment or use default
	dbConnStr := os.Getenv("DB_CONNECTION_STRING")
	if dbConnStr == "" {
		dbConnStr = "Server=localhost;Initial Catalog=maskansso;Persist Security Info=True;User ID=sa;Password=Moh8357344;TrustServerCertificate=True"
	}

	fmt.Println("🔍 Testing Full Login Process...")
	fmt.Println()

	// Step 1: Connect to database
	fmt.Println("Step 1: Connecting to database...")
	dbConfig := sqlserver.Config{
		ConnectionString: dbConnStr,
		MaxOpenConns:     10,
		MaxIdleConns:     5,
	}

	dbConn, err := sqlserver.NewConnection(dbConfig)
	if err != nil {
		log.Fatalf("❌ Failed to connect: %v", err)
	}
	defer dbConn.Close()
	fmt.Println("✅ Connected to database")
	fmt.Println()

	// Step 2: Initialize services
	fmt.Println("Step 2: Initializing services...")
	clockService := clock.NewRealClock()
	passwordHasher := security.NewArgon2idHasher()
	tokenHasher := security.NewSHA256TokenHasher()

	// Initialize repositories
	userRepo := sqlserver.NewUserRepository(dbConn)
	sessionRepo := sqlserver.NewSessionRepository(dbConn)
	auditLogger := sqlserver.NewAuditLogger(dbConn)

	// Initialize services
	userService := service.NewUserService(userRepo, passwordHasher)

	// Load JWT keys
	privateKey, publicKey, err := loadJWTKeys()
	if err != nil {
		log.Fatalf("❌ Failed to load JWT keys: %v", err)
	}
	jwtService := security.NewJWTServiceRS256(privateKey, publicKey, "sso-service", "sso-clients")
	tokenService := service.NewTokenService(jwtService, clockService, "sso-service", "sso-clients")
	sessionService := service.NewSessionService(sessionRepo, tokenHasher)

	uuidGen := uuidgen.NewUUIDGenerator()
	auditService := service.NewAuditService(auditLogger, uuidGen, clockService)
	authService := service.NewAuthService(userService, tokenService, sessionService, clockService)

	loginUseCase := auth.NewLoginUseCase(authService, auditService)
	fmt.Println("✅ Services initialized")
	fmt.Println()

	// Step 3: Test login
	email := "admin@admin.com"
	password := "12345"

	fmt.Printf("Step 3: Testing login (email: %s)...\n", email)
	ctx := context.Background()
	loginReq := dto.LoginRequest{
		Email:    email,
		Password: password,
	}

	ipAddress := "127.0.0.1"
	userAgent := "test-agent"

	fmt.Println("   Calling login use case...")
	resp, err := loginUseCase.Execute(ctx, loginReq, ipAddress, userAgent)
	if err != nil {
		fmt.Printf("❌ Login failed with error: %v\n", err)
		fmt.Printf("   Error type: %T\n", err)

		// Try to get more details
		if domainErr, ok := err.(*domainerrors.DomainError); ok {
			fmt.Printf("   Domain Error Code: %s\n", domainErr.Code)
			fmt.Printf("   Domain Error Message: %s\n", domainErr.Message)
			if domainErr.Err != nil {
				fmt.Printf("   Underlying Error: %v\n", domainErr.Err)
			}
		}

		// Check database for any errors
		fmt.Println()
		fmt.Println("Step 4: Checking database state...")
		db := dbConn.GetDB()
		var userID uuid.UUID
		var isActive bool
		query := `SELECT id, is_active FROM users WHERE email = @p1`
		err2 := db.QueryRow(query, email).Scan(&userID, &isActive)
		if err2 != nil {
			fmt.Printf("   ❌ Failed to query user: %v\n", err2)
		} else {
			fmt.Printf("   ✅ User found: %s, Active: %v\n", userID.String(), isActive)
		}

		// Check sessions table
		var sessionCount int
		query2 := `SELECT COUNT(*) FROM sessions WHERE user_id = @p1`
		err3 := db.QueryRow(query2, userID).Scan(&sessionCount)
		if err3 != nil {
			fmt.Printf("   ❌ Failed to query sessions: %v\n", err3)
		} else {
			fmt.Printf("   ✅ Sessions count: %d\n", sessionCount)
		}

		log.Fatalf("❌ Login failed!")
	}

	fmt.Println("✅ Login successful!")
	fmt.Printf("   Access Token: %s...\n", resp.AccessToken[:50])
	fmt.Printf("   Refresh Token: %s...\n", resp.RefreshToken[:50])
	fmt.Printf("   User ID: %s\n", resp.UserID)
	fmt.Printf("   Email: %s\n", resp.Email)
	fmt.Println()
	fmt.Println("✅ All tests passed!")
}

func loadJWTKeys() (*rsa.PrivateKey, *rsa.PublicKey, error) {
	// Generate temporary keys for testing
	return security.GenerateRSAKeyPair(2048)
}
