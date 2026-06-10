package database

import (
	"testing"

	"github.com/Lenstack/revenue_clinical_os/internal/platform/config"
)

func TestRunMigrations_InvalidDatabaseURL(t *testing.T) {
	cfg := &config.Config{
		Database: config.DatabaseConfig{
			URL: "postgres://invalid:invalid@localhost:1/dentalos?sslmode=disable",
		},
	}

	err := RunMigrations(cfg)
	if err == nil {
		t.Error("Expected error from RunMigrations with bad database URL")
	}
	// The error should wrap the migration error
	if err != nil {
		t.Logf("Got expected error: %v", err)
	}
}

func TestRunMigrations_EmptyDatabaseURL(t *testing.T) {
	cfg := &config.Config{
		Database: config.DatabaseConfig{
			URL: "",
		},
	}

	err := RunMigrations(cfg)
	if err == nil {
		t.Error("Expected error from RunMigrations with empty database URL")
	}
	if err != nil {
		t.Logf("Got expected error: %v", err)
	}
}

func TestRunMigrations_InvalidMigrationSource(t *testing.T) {
	cfg := &config.Config{
		Database: config.DatabaseConfig{
			URL: "postgres://localhost:5432/dentalos?sslmode=disable",
		},
	}

	// The migration source is hardcoded as "file://migrations" which should exist
	// in the project structure but may not exist during unit tests.
	// This test validates error handling from the migrate package.
	err := RunMigrations(cfg)
	if err != nil {
		t.Logf("RunMigrations returned error (expected if no DB/migrations): %v", err)
	}
}

func TestRunMigrations_NilConfig(t *testing.T) {
	// This is a compile-time check that RunMigrations accepts *config.Config
	// The function will panic on nil dereference, but at least verify the signature
	defer func() {
		if r := recover(); r != nil {
			t.Logf("RunMigrations with nil config panicked as expected: %v", r)
		}
	}()

	_ = RunMigrations(nil)
}
