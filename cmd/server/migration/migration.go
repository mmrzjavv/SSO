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

	migrationPaths := []string{
		"/app/migrations",
		"./internal/infrastructure/persistence/sqlserver/migrations",
		"./migrations",
	}

	appLogger.Info("Searching for migrations directory...",
		logger.NewField("search_paths", migrationPaths),
	)

	var migrationsPath string
	for _, path := range migrationPaths {
		if _, err := os.Stat(path); err == nil {
			migrationsPath = path
			appLogger.Info("Migrations directory found",
				logger.NewField("path", path),
			)
			break
		}
	}

	if migrationsPath == "" {
		appLogger.Warn("Migrations directory not found, skipping migrations",
			logger.NewField("searched_paths", migrationPaths),
		)
		return nil
	}

	appLogger.Info("Executing migrations...",
		logger.NewField("migrations_path", migrationsPath),
	)
	if err := migrator.RunMigrations(migrationsPath); err != nil {
		appLogger.Error("Migration execution failed",
			logger.NewField(logger.FieldError, err.Error()),
			logger.NewField("migrations_path", migrationsPath),
		)
		return err
	}

	appLogger.Info("Database migrations completed successfully",
		logger.NewField("migrations_path", migrationsPath),
	)
	return nil
}
