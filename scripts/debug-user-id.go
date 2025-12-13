package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	_ "github.com/microsoft/go-mssqldb"

	"sso/internal/infrastructure/persistence/sqlserver"
)

func main() {
	// Get connection string from environment or use default
	dbConnStr := os.Getenv("DB_CONNECTION_STRING")
	if dbConnStr == "" {
		dbConnStr = "Server=localhost;Initial Catalog=maskansso;Persist Security Info=True;User ID=sa;Password=Moh8357344;TrustServerCertificate=True"
	}

	fmt.Println("🔍 Debugging User ID Issue...")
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

	// Get user ID directly from database
	fmt.Println("Step 1: Getting user ID directly from database...")
	db := dbConn.GetDB()
	var userID uuid.UUID
	query := `SELECT id FROM users WHERE email = @p1`
	err = db.QueryRow(query, email).Scan(&userID)
	if err != nil {
		log.Fatalf("❌ Failed to query user: %v", err)
	}

	fmt.Printf("✅ User ID from database (UUID): %s\n", userID.String())
	fmt.Println()

	// Get user using repository
	fmt.Println("Step 2: Getting user using repository...")
	userRepo := sqlserver.NewUserRepository(dbConn)
	user, err := userRepo.GetByEmail(email)
	if err != nil {
		log.Fatalf("❌ Repository GetByEmail failed: %v", err)
	}
	fmt.Printf("✅ User ID from repository: %s\n", user.ID.String())
	fmt.Printf("✅ User ID match: %v\n", user.ID == userID)
	fmt.Println()

	// Try to create a test session
	fmt.Println("Step 3: Testing session creation...")

	// Create a test session entity
	sessionID := uuid.New()
	testSession := &struct {
		ID               uuid.UUID
		UserID           uuid.UUID
		RefreshTokenHash string
		ExpiresAt        time.Time
		CreatedAt        time.Time
		UpdatedAt        time.Time
	}{
		ID:               sessionID,
		UserID:           user.ID, // Use the user ID from repository
		RefreshTokenHash: "test-hash",
		ExpiresAt:        time.Now().Add(7 * 24 * time.Hour),
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	// Try direct insert
	insertQuery := `
		INSERT INTO sessions (id, user_id, refresh_token_hash, expires_at, revoked_at, ip_address, user_agent, created_at, updated_at)
		VALUES (@p1, @p2, @p3, @p4, @p5, @p6, @p7, @p8, @p9)
	`

	_, err = db.Exec(insertQuery,
		testSession.ID,
		testSession.UserID,
		testSession.RefreshTokenHash,
		testSession.ExpiresAt,
		nil, // revoked_at
		"",  // ip_address
		"",  // user_agent
		testSession.CreatedAt,
		testSession.UpdatedAt,
	)
	if err != nil {
		fmt.Printf("❌ Failed to create session: %v\n", err)
		fmt.Println()
		fmt.Println("Step 4: Checking user ID format...")

		// Check if user ID exists in users table
		var exists bool
		checkQuery := `SELECT COUNT(*) FROM users WHERE id = @p1`
		var count int
		err2 := db.QueryRow(checkQuery, testSession.UserID).Scan(&count)
		if err2 != nil {
			fmt.Printf("   ❌ Failed to check user existence: %v\n", err2)
		} else {
			exists = count > 0
			fmt.Printf("   User ID exists in users table: %v (count: %d)\n", exists, count)
		}

		// Try with user ID from direct query
		fmt.Println()
		fmt.Println("Step 5: Trying with user ID from direct query...")
		_, err3 := db.Exec(insertQuery,
			uuid.New(),
			userID, // Use user ID from direct query
			testSession.RefreshTokenHash,
			testSession.ExpiresAt,
			nil,
			"",
			"",
			testSession.CreatedAt,
			testSession.UpdatedAt,
		)
		if err3 != nil {
			fmt.Printf("   ❌ Still failed: %v\n", err3)
		} else {
			fmt.Println("   ✅ Success with direct query user ID!")
		}
	} else {
		fmt.Println("✅ Session created successfully!")
		// Clean up
		deleteQuery := `DELETE FROM sessions WHERE id = @p1`
		db.Exec(deleteQuery, testSession.ID)
	}
}
