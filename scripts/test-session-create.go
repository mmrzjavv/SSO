package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	_ "github.com/microsoft/go-mssqldb"

	"sso/internal/domain/entity"
	"sso/internal/infrastructure/persistence/sqlserver"
)

func main() {
	// Get connection string from environment or use default
	dbConnStr := os.Getenv("DB_CONNECTION_STRING")
	if dbConnStr == "" {
		dbConnStr = "Server=localhost;Initial Catalog=maskansso;Persist Security Info=True;User ID=sa;Password=Moh8357344;TrustServerCertificate=True"
	}

	fmt.Println("🔍 Testing Session Creation with Repository...")
	fmt.Println()

	// Connect to database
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

	email := "admin@admin.com"

	// Get user using repository
	fmt.Println("Step 1: Getting user using repository...")
	userRepo := sqlserver.NewUserRepository(dbConn)
	user, err := userRepo.GetByEmail(email)
	if err != nil {
		log.Fatalf("❌ Repository GetByEmail failed: %v", err)
	}
	fmt.Printf("✅ User ID from repository: %s\n", user.ID.String())
	fmt.Println()

	// Check if this user ID exists in database
	fmt.Println("Step 2: Checking if user ID exists in database...")
	db := dbConn.GetDB()
	var count int
	checkQuery := `SELECT COUNT(*) FROM users WHERE CAST(id AS VARCHAR(36)) = @p1`
	err = db.QueryRow(checkQuery, user.ID.String()).Scan(&count)
	if err != nil {
		log.Fatalf("❌ Failed to check user: %v", err)
	}
	fmt.Printf("✅ User ID exists: %v (count: %d)\n", count > 0, count)
	if count == 0 {
		log.Fatalf("❌ User ID from repository doesn't exist in database!")
	}
	fmt.Println()

	// Create session using repository
	fmt.Println("Step 3: Creating session using repository...")
	sessionRepo := sqlserver.NewSessionRepository(dbConn)

	sessionID := uuid.New()
	session := &entity.Session{
		BaseEntity: entity.BaseEntity{
			ID:        sessionID,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		UserID:           user.ID,
		RefreshTokenHash: "test-hash-repo",
		ExpiresAt:        time.Now().Add(7 * 24 * time.Hour),
		IPAddress:        "",
		UserAgent:        "",
	}

	err = sessionRepo.Create(session)
	if err != nil {
		fmt.Printf("❌ Failed to create session: %v\n", err)
		fmt.Println()
		fmt.Println("Step 4: Trying direct insert with user ID from repository...")

		// Try direct insert
		insertQuery := `
			INSERT INTO sessions (id, user_id, refresh_token_hash, expires_at, revoked_at, ip_address, user_agent, created_at, updated_at)
			VALUES (CAST(@p1 AS UNIQUEIDENTIFIER), CAST(@p2 AS UNIQUEIDENTIFIER), @p3, @p4, @p5, @p6, @p7, @p8, @p9)
		`
		_, err2 := db.Exec(insertQuery,
			sessionID.String(),
			user.ID.String(),
			"test-hash-direct",
			time.Now().Add(7*24*time.Hour),
			nil,
			"",
			"",
			time.Now(),
			time.Now(),
		)
		if err2 != nil {
			fmt.Printf("   ❌ Direct insert also failed: %v\n", err2)
		} else {
			fmt.Println("   ✅ Direct insert succeeded!")
			db.Exec(`DELETE FROM sessions WHERE id = CAST(@p1 AS UNIQUEIDENTIFIER)`, sessionID.String())
		}
	} else {
		fmt.Println("✅ Session created successfully!")
		// Clean up
		sessionRepo.Delete(sessionID)
	}
}
