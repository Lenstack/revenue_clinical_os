package database

import (
	"errors"
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"github.com/Lenstack/revenue_clinical_os/internal/platform/config"
)

// RunMigrations runs all pending database migrations.
func RunMigrations(cfg *config.Config) error {
	m, err := migrate.New(
		"file://migrations",
		cfg.Database.URL,
	)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Println("[migrator] database migrations completed successfully")
	return nil
}
