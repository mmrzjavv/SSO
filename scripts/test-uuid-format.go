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

	fmt.Println("🔍 Testing UUID Format in SQL Server...")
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

	// Get user ID
	var userID uuid.UUID
	query := `SELECT id FROM users WHERE email = @p1`
	err = db.QueryRow(query, email).Scan(&userID)
	if err != nil {
		log.Fatalf("❌ Failed to query user: %v", err)
	}

	fmt.Printf("✅ User ID: %s\n", userID.String())
	fmt.Println()

	// Test 1: Insert with UUID directly
	fmt.Println("Test 1: Inserting session with UUID directly...")
	sessionID1 := uuid.New()
	query1 := `
		INSERT INTO sessions (id, user_id, refresh_token_hash, expires_at, revoked_at, ip_address, user_agent, created_at, updated_at)
		VALUES (@p1, @p2, @p3, @p4, @p5, @p6, @p7, @p8, @p9)
	`
	_, err = db.Exec(query1,
		sessionID1,
		userID,
		"test-hash-1",
		"2025-12-21T00:00:00Z",
		nil,
		"",
		"",
		"2025-12-14T00:00:00Z",
		"2025-12-14T00:00:00Z",
	)
	if err != nil {
		fmt.Printf("   ❌ Failed: %v\n", err)
	} else {
		fmt.Println("   ✅ Success!")
		// Clean up
		db.Exec(`DELETE FROM sessions WHERE id = @p1`, sessionID1)
	}
	fmt.Println()

	// Test 2: Insert with UUID as string
	fmt.Println("Test 2: Inserting session with UUID as string...")
	sessionID2 := uuid.New()
	query2 := `
		INSERT INTO sessions (id, user_id, refresh_token_hash, expires_at, revoked_at, ip_address, user_agent, created_at, updated_at)
		VALUES (CAST(@p1 AS UNIQUEIDENTIFIER), CAST(@p2 AS UNIQUEIDENTIFIER), @p3, @p4, @p5, @p6, @p7, @p8, @p9)
	`
	_, err = db.Exec(query2,
		sessionID2.String(),
		userID.String(),
		"test-hash-2",
		"2025-12-21T00:00:00Z",
		nil,
		"",
		"",
		"2025-12-14T00:00:00Z",
		"2025-12-14T00:00:00Z",
	)
	if err != nil {
		fmt.Printf("   ❌ Failed: %v\n", err)
	} else {
		fmt.Println("   ✅ Success!")
		// Clean up
		db.Exec(`DELETE FROM sessions WHERE id = @p1`, sessionID2.String())
	}
}
