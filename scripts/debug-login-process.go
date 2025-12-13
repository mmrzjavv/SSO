package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	_ "github.com/microsoft/go-mssqldb"

	"sso/internal/domain/entity"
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

	fmt.Println("🔍 Debugging Login Process...")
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

	// Step 2: Check user exists in database directly
	email := "admin@admin.com"
	password := "12345"

	fmt.Printf("Step 2: Checking user in database (email: %s)...\n", email)
	db := dbConn.GetDB()
	var userID uuid.UUID
	var passwordHash string
	var isActive bool
	query := `SELECT id, password_hash, is_active FROM users WHERE email = @p1`
	err = db.QueryRow(query, email).Scan(&userID, &passwordHash, &isActive)
	if err == sql.ErrNoRows {
		log.Fatalf("❌ User not found in database!")
	}
	if err != nil {
		log.Fatalf("❌ Failed to query user: %v", err)
	}
	fmt.Printf("✅ User found:\n")
	fmt.Printf("   User ID: %s\n", userID.String())
	fmt.Printf("   Email: %s\n", email)
	fmt.Printf("   Is Active: %v\n", isActive)
	fmt.Printf("   Password Hash: %s\n", passwordHash)
	fmt.Println()

	// Step 3: Test password hash verification directly
	fmt.Println("Step 3: Testing password hash verification...")
	hasher := security.NewArgon2idHasher()
	valid := hasher.Verify(passwordHash, password)
	fmt.Printf("   Password: %s\n", password)
	fmt.Printf("   Valid: %v\n", valid)
	if !valid {
		log.Fatalf("❌ Password verification FAILED!")
	}
	fmt.Println("✅ Password hash verification passed")
	fmt.Println()

	// Step 4: Test repository GetByEmail
	fmt.Println("Step 4: Testing repository GetByEmail...")
	userRepo := sqlserver.NewUserRepository(dbConn)
	user, err := userRepo.GetByEmail(email)
	if err != nil {
		log.Fatalf("❌ Repository GetByEmail failed: %v", err)
	}
	fmt.Printf("✅ Repository GetByEmail succeeded:\n")
	fmt.Printf("   User ID: %s\n", user.ID.String())
	fmt.Printf("   Email: %s\n", user.Email)
	fmt.Printf("   Is Active: %v\n", user.IsActive)
	fmt.Printf("   Password Hash: %s\n", user.PasswordHash)

	// Compare hashes
	if user.PasswordHash != passwordHash {
		fmt.Printf("⚠️  WARNING: Password hash mismatch!\n")
		fmt.Printf("   Direct query hash: %s\n", passwordHash)
		fmt.Printf("   Repository hash: %s\n", user.PasswordHash)
	} else {
		fmt.Println("✅ Password hash matches")
	}
	fmt.Println()

	// Step 5: Test password verification with repository user
	fmt.Println("Step 5: Testing password verification with repository user...")
	valid2 := hasher.Verify(user.PasswordHash, password)
	fmt.Printf("   Valid: %v\n", valid2)
	if !valid2 {
		log.Fatalf("❌ Password verification with repository user FAILED!")
	}
	fmt.Println("✅ Password verification with repository user passed")
	fmt.Println()

	// Step 6: Test UserService GetByEmail
	fmt.Println("Step 6: Testing UserService GetByEmail...")
	userService := service.NewUserService(userRepo, hasher)
	ctx := context.Background()
	serviceUser, err := userService.GetByEmail(ctx, email)
	if err != nil {
		log.Fatalf("❌ UserService GetByEmail failed: %v", err)
	}
	fmt.Printf("✅ UserService GetByEmail succeeded:\n")
	fmt.Printf("   User ID: %s\n", serviceUser.ID.String())
	fmt.Printf("   Email: %s\n", serviceUser.Email)
	fmt.Printf("   Is Active: %v\n", serviceUser.IsActive)
	fmt.Printf("   Password Hash: %s\n", serviceUser.PasswordHash)
	fmt.Println()

	// Step 7: Test UserService VerifyPassword
	fmt.Println("Step 7: Testing UserService VerifyPassword...")
	valid3, err := userService.VerifyPassword(ctx, serviceUser, password)
	if err != nil {
		log.Fatalf("❌ UserService VerifyPassword failed: %v", err)
	}
	fmt.Printf("   Valid: %v\n", valid3)
	if !valid3 {
		log.Fatalf("❌ UserService VerifyPassword returned false!")
	}
	fmt.Println("✅ UserService VerifyPassword passed")
	fmt.Println()

	// Step 8: Test full AuthService Login
	fmt.Println("Step 8: Testing full AuthService Login...")
	// We need to create all services
	clockService := &mockClock{}
	tokenService := &mockTokenService{}
	sessionService := &mockSessionService{}
	authService := service.NewAuthService(userService, tokenService, sessionService, clockService)

	loginReq := struct {
		Email    string
		Password string
	}{
		Email:    email,
		Password: password,
	}

	// This will fail because we don't have real token/session services, but we can see if password verification works
	fmt.Println("   (Skipping full login test - requires token/session services)")
	fmt.Println()

	fmt.Println("✅ All password verification tests passed!")
	fmt.Println()
	fmt.Println("📝 Summary:")
	fmt.Println("   - User exists in database: ✅")
	fmt.Println("   - Password hash is valid: ✅")
	fmt.Println("   - Repository works: ✅")
	fmt.Println("   - UserService works: ✅")
	fmt.Println("   - Password verification works: ✅")
	fmt.Println()
	fmt.Println("💡 If login still fails, the issue might be:")
	fmt.Println("   1. Server needs to be restarted")
	fmt.Println("   2. Different hasher instance being used")
	fmt.Println("   3. Password hash being modified during storage/retrieval")
}

type mockClock struct{}

func (m *mockClock) Now() time.Time {
	return time.Now()
}

type mockTokenService struct{}

func (m *mockTokenService) GenerateAccessToken(ctx context.Context, userID uuid.UUID, isActive bool) (string, error) {
	return "mock-access-token", nil
}

func (m *mockTokenService) GenerateRefreshToken(ctx context.Context, userID uuid.UUID) (string, error) {
	return "mock-refresh-token", nil
}

func (m *mockTokenService) ValidateRefreshToken(ctx context.Context, token string) (*struct {
	Subject string
}, error) {
	return nil, fmt.Errorf("not implemented")
}

type mockSessionService struct{}

func (m *mockSessionService) CreateSession(ctx context.Context, userID uuid.UUID, refreshToken string, expiresAt time.Time, ipAddress, userAgent string) (*entity.Session, error) {
	return &entity.Session{}, nil
}

func (m *mockSessionService) GetSessionByRefreshToken(ctx context.Context, refreshToken string) (*struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	ExpiresAt time.Time
	RevokedAt *time.Time
}, error) {
	return nil, fmt.Errorf("not implemented")
}

func (m *mockSessionService) RevokeSession(ctx context.Context, sessionID uuid.UUID) error {
	return nil
}
