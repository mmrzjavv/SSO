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

	fmt.Println("🔍 Checking User Existence in Database...")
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

	// Get user ID in different formats
	fmt.Println("Step 1: Getting user ID in different formats...")
	var userID uuid.UUID
	var userIDStr string
	var userIDBytes []byte

	query1 := `SELECT id FROM users WHERE email = @p1`
	err = db.QueryRow(query1, email).Scan(&userID)
	if err != nil {
		log.Fatalf("❌ Failed to query user: %v", err)
	}
	fmt.Printf("✅ User ID (UUID): %s\n", userID.String())

	query2 := `SELECT CAST(id AS VARCHAR(36)) FROM users WHERE email = @p1`
	err = db.QueryRow(query2, email).Scan(&userIDStr)
	if err != nil {
		log.Fatalf("❌ Failed to query user as string: %v", err)
	}
	fmt.Printf("✅ User ID (String): %s\n", userIDStr)

	query3 := `SELECT CAST(id AS VARBINARY(16)) FROM users WHERE email = @p1`
	err = db.QueryRow(query3, email).Scan(&userIDBytes)
	if err != nil {
		log.Fatalf("❌ Failed to query user as bytes: %v", err)
	}
	fmt.Printf("✅ User ID (Bytes): %v\n", userIDBytes)
	fmt.Println()

	// Check if user ID exists using different methods
	fmt.Println("Step 2: Checking if user ID exists using different methods...")

	// Method 1: Direct UUID comparison
	var count1 int
	check1 := `SELECT COUNT(*) FROM users WHERE id = @p1`
	err = db.QueryRow(check1, userID).Scan(&count1)
	if err != nil {
		fmt.Printf("   ❌ Method 1 (UUID) failed: %v\n", err)
	} else {
		fmt.Printf("   ✅ Method 1 (UUID): count = %d\n", count1)
	}

	// Method 2: String comparison
	var count2 int
	check2 := `SELECT COUNT(*) FROM users WHERE CAST(id AS VARCHAR(36)) = @p1`
	err = db.QueryRow(check2, userIDStr).Scan(&count2)
	if err != nil {
		fmt.Printf("   ❌ Method 2 (String) failed: %v\n", err)
	} else {
		fmt.Printf("   ✅ Method 2 (String): count = %d\n", count2)
	}

	// Method 3: Binary comparison
	var count3 int
	check3 := `SELECT COUNT(*) FROM users WHERE CAST(id AS VARBINARY(16)) = @p1`
	err = db.QueryRow(check3, userIDBytes).Scan(&count3)
	if err != nil {
		fmt.Printf("   ❌ Method 3 (Bytes) failed: %v\n", err)
	} else {
		fmt.Printf("   ✅ Method 3 (Bytes): count = %d\n", count3)
	}
	fmt.Println()

	// Try to insert session with different UUID formats
	fmt.Println("Step 3: Testing session insertion with different UUID formats...")
	sessionID := uuid.New()

	// Test with UUID
	fmt.Println("   Test 1: With UUID...")
	insert1 := `
		INSERT INTO sessions (id, user_id, refresh_token_hash, expires_at, revoked_at, ip_address, user_agent, created_at, updated_at)
		VALUES (@p1, @p2, @p3, @p4, @p5, @p6, @p7, @p8, @p9)
	`
	_, err = db.Exec(insert1,
		sessionID,
		userID,
		"test-hash",
		"2025-12-21T00:00:00Z",
		nil,
		"",
		"",
		"2025-12-14T00:00:00Z",
		"2025-12-14T00:00:00Z",
	)
	if err != nil {
		fmt.Printf("      ❌ Failed: %v\n", err)
	} else {
		fmt.Println("      ✅ Success!")
		db.Exec(`DELETE FROM sessions WHERE id = @p1`, sessionID)
	}

	// Test with string
	fmt.Println("   Test 2: With String...")
	sessionID2 := uuid.New()
	insert2 := `
		INSERT INTO sessions (id, user_id, refresh_token_hash, expires_at, revoked_at, ip_address, user_agent, created_at, updated_at)
		VALUES (CAST(@p1 AS UNIQUEIDENTIFIER), CAST(@p2 AS UNIQUEIDENTIFIER), @p3, @p4, @p5, @p6, @p7, @p8, @p9)
	`
	_, err = db.Exec(insert2,
		sessionID2.String(),
		userIDStr,
		"test-hash-2",
		"2025-12-21T00:00:00Z",
		nil,
		"",
		"",
		"2025-12-14T00:00:00Z",
		"2025-12-14T00:00:00Z",
	)
	if err != nil {
		fmt.Printf("      ❌ Failed: %v\n", err)
	} else {
		fmt.Println("      ✅ Success!")
		db.Exec(`DELETE FROM sessions WHERE id = CAST(@p1 AS UNIQUEIDENTIFIER)`, sessionID2.String())
	}
}
