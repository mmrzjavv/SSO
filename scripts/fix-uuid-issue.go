package main

import (
	"fmt"
	"log"
	"os"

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

	fmt.Println("🔍 Fixing UUID Issue...")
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

	db := dbConn.GetDB()
	email := "admin@admin.com"

	// Get user ID directly from database as string (uppercase format)
	fmt.Println("Step 1: Getting user ID from database...")
	var userIDStr string
	query := `SELECT CAST(id AS VARCHAR(36)) FROM users WHERE email = @p1`
	err = db.QueryRow(query, email).Scan(&userIDStr)
	if err != nil {
		log.Fatalf("❌ Failed to query user: %v", err)
	}
	fmt.Printf("✅ User ID (String from DB): %s\n", userIDStr)

	// Parse it
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Fatalf("❌ Failed to parse UUID: %v", err)
	}
	fmt.Printf("✅ User ID (Parsed UUID): %s\n", userID.String())
	fmt.Println()

	// Get user using repository
	fmt.Println("Step 2: Getting user using repository...")
	userRepo := sqlserver.NewUserRepository(dbConn)
	user, err := userRepo.GetByEmail(email)
	if err != nil {
		log.Fatalf("❌ Repository GetByEmail failed: %v", err)
	}
	fmt.Printf("✅ User ID from repository: %s\n", user.ID.String())
	fmt.Printf("✅ UUIDs match: %v\n", user.ID.String() == userID.String())
	fmt.Println()

	// The issue: UUID format from repository is lowercase, but SQL Server stores it as uppercase
	// We need to use the uppercase format for foreign key
	fmt.Println("Step 3: Testing session creation with uppercase UUID...")
	sessionID := uuid.New()
	insertQuery := `
		INSERT INTO sessions (id, user_id, refresh_token_hash, expires_at, revoked_at, ip_address, user_agent, created_at, updated_at)
		VALUES (CAST(@p1 AS UNIQUEIDENTIFIER), CAST(@p2 AS UNIQUEIDENTIFIER), @p3, @p4, @p5, @p6, @p7, @p8, @p9)
	`

	// Use uppercase format
	_, err = db.Exec(insertQuery,
		sessionID.String(),
		userIDStr, // Use the uppercase format from database
		"test-hash-fixed",
		"2025-12-21T00:00:00Z",
		nil,
		"",
		"",
		"2025-12-14T00:00:00Z",
		"2025-12-14T00:00:00Z",
	)
	if err != nil {
		fmt.Printf("❌ Failed: %v\n", err)
	} else {
		fmt.Println("✅ Success! Session created with uppercase UUID format")
		// Clean up
		db.Exec(`DELETE FROM sessions WHERE id = CAST(@p1 AS UNIQUEIDENTIFIER)`, sessionID.String())
	}
}
