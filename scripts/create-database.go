package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/microsoft/go-mssqldb"
)

func main() {
	// Get connection string from environment
	dbConnStr := os.Getenv("DB_CONNECTION_STRING")
	if dbConnStr == "" {
		log.Fatal("DB_CONNECTION_STRING environment variable is required")
	}

	// Connect to master database first
	masterConnStr := strings.Replace(dbConnStr, "Initial Catalog=maskansso", "Initial Catalog=master", 1)
	
	db, err := sql.Open("sqlserver", masterConnStr)
	if err != nil {
		log.Fatalf("Failed to open database connection: %v", err)
	}
	defer db.Close()

	// Test connection
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	// Create database if it doesn't exist
	fmt.Println("Creating database maskansso...")
	_, err = db.Exec(`
		IF NOT EXISTS (SELECT * FROM sys.databases WHERE name = 'maskansso')
		BEGIN
			CREATE DATABASE maskansso;
		END
	`)
	if err != nil {
		log.Fatalf("Failed to create database: %v", err)
	}

	fmt.Println("Database maskansso created successfully!")
}

