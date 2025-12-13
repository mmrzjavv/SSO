package main

import (
	"fmt"
	"log"
	"os"

	"sso/internal/infrastructure/persistence/sqlserver"
)

func main() {
	// Get connection string from environment
	dbConnStr := os.Getenv("DB_CONNECTION_STRING")
	if dbConnStr == "" {
		log.Fatal("DB_CONNECTION_STRING environment variable is required")
	}

	// Connect to database
	dbConfig := sqlserver.Config{
		ConnectionString: dbConnStr,
		MaxOpenConns:     10,
		MaxIdleConns:    5,
	}

	dbConn, err := sqlserver.NewConnection(dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	fmt.Println("Connected to database successfully!")

	// Run migrations
	migrator := sqlserver.NewMigrator(dbConn)
	migrationsPath := "./internal/infrastructure/persistence/sqlserver/migrations"
	
	if _, err := os.Stat(migrationsPath); err != nil {
		log.Fatalf("Migrations directory not found: %v", err)
	}

	fmt.Println("Running migrations...")
	if err := migrator.RunMigrations(migrationsPath); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	fmt.Println("Migrations completed successfully!")
}

