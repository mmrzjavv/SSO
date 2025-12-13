package migration

import (
	"os"

	"sso/internal/infrastructure/persistence/sqlserver"
	"sso/internal/shared/logger"
)

// RunMigrations runs database migrations from the specified paths
func RunMigrations(dbConn sqlserver.Connection, appLogger logger.Logger) error {
	appLogger.Info("Running database migrations...")

	migrator := sqlserver.NewMigrator(dbConn)

	// Try multiple migration paths
	migrationPaths := []string{
		"/app/migrations",
		"./internal/infrastructure/persistence/sqlserver/migrations",
		"./migrations",
	}

	var migrationsPath string
	for _, path := range migrationPaths {
		if _, err := os.Stat(path); err == nil {
			migrationsPath = path
			break
		}
	}

	if migrationsPath == "" {
		appLogger.Warn("Migrations directory not found, skipping migrations")
		return nil
	}

	if err := migrator.RunMigrations(migrationsPath); err != nil {
		return err
	}

	appLogger.Info("Database migrations completed")
	return nil
}
