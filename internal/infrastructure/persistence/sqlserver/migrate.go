package sqlserver

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Migrator handles database migrations
type Migrator struct {
	db Connection
}

// NewMigrator creates a new migrator
func NewMigrator(db Connection) *Migrator {
	return &Migrator{db: db}
}

// RunMigrations runs all SQL migration files
func (m *Migrator) RunMigrations(migrationsPath string) error {
	files, err := os.ReadDir(migrationsPath)
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}

	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}

		filePath := filepath.Join(migrationsPath, file.Name())
		sql, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", file.Name(), err)
		}

		// Split by GO statements (SQL Server batch separator)
		batches := strings.Split(string(sql), "GO")
		for _, batch := range batches {
			batch = strings.TrimSpace(batch)
			if batch == "" {
				continue
			}

			_, err := m.db.GetDB().Exec(batch)
			if err != nil {
				return fmt.Errorf("failed to execute migration %s: %w", file.Name(), err)
			}
		}
	}

	return nil
}

// CheckDatabaseExists checks if the database exists
func (m *Migrator) CheckDatabaseExists(dbName string) (bool, error) {
	query := `
		SELECT COUNT(*) 
		FROM sys.databases 
		WHERE name = ?
	`
	var count int
	err := m.db.GetDB().QueryRow(query, dbName).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// CreateDatabase creates the database if it doesn't exist
func (m *Migrator) CreateDatabase(dbName string) error {
	exists, err := m.CheckDatabaseExists(dbName)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	query := fmt.Sprintf("CREATE DATABASE [%s]", dbName)
	_, err = m.db.GetDB().Exec(query)
	return err
}

