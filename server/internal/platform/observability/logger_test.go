package observability

import (
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/Lenstack/revenue_clinical_os/internal/platform/config"
)

func TestNewLogger_Dev(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{Env: "dev"},
	}

	logger, err := NewLogger(cfg)
	if err != nil {
		t.Fatalf("NewLogger() error = %v", err)
	}

	if logger == nil {
		t.Fatal("NewLogger() returned nil")
	}

	// Verify it's a development logger (debug enabled)
	core := logger.Core()
	if !core.Enabled(zapcore.DebugLevel) {
		t.Error("Dev logger should have debug level enabled")
	}

	logger.Sync()
}

func TestNewLogger_Prod(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{Env: "production"},
	}

	logger, err := NewLogger(cfg)
	if err != nil {
		t.Fatalf("NewLogger() error = %v", err)
	}

	core := logger.Core()
	if core.Enabled(zapcore.DebugLevel) {
		t.Error("Prod logger should not have debug level enabled")
	}

	if !core.Enabled(zapcore.InfoLevel) {
		t.Error("Prod logger should have info level enabled")
	}

	logger.Sync()
}

func TestNewLogger_Staging(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{Env: "staging"},
	}

	logger, err := NewLogger(cfg)
	if err != nil {
		t.Fatalf("NewLogger() error = %v", err)
	}

	core := logger.Core()
	if core.Enabled(zapcore.DebugLevel) {
		t.Error("Staging logger should not have debug level enabled")
	}

	logger.Sync()
}

func TestLoggerOutput_Dev(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{Env: "dev"},
	}

	logger, err := NewLogger(cfg)
	if err != nil {
		t.Fatalf("NewLogger() error = %v", err)
	}

	// Log a test message (verifies no crash)
	logger.Info("Test dev log message",
		zap.String("test", "value"),
		zap.Int("count", 42),
	)

	logger.Sync()
}

func TestLoggerOutput_Prod(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{Env: "production"},
	}

	logger, err := NewLogger(cfg)
	if err != nil {
		t.Fatalf("NewLogger() error = %v", err)
	}

	logger.Info("Test prod log message",
		zap.String("test", "value"),
	)

	logger.Sync()
}

func TestLoggerObserver(t *testing.T) {
	// Use zap's observer to verify log output
	observedCore, observedLogs := observer.New(zapcore.InfoLevel)
	observedLogger := zap.New(observedCore)

	observedLogger.Info("test message",
		zap.String("key", "value"),
	)

	// Check log entries
	entries := observedLogs.All()
	if len(entries) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(entries))
	}

	entry := entries[0]
	if entry.Level != zapcore.InfoLevel {
		t.Errorf("Expected info level, got %v", entry.Level)
	}
	if entry.Message != "test message" {
		t.Errorf("Expected 'test message', got %q", entry.Message)
	}

	// Check field
	if entry.Context[0].Key != "key" || entry.Context[0].String != "value" {
		t.Errorf("Expected field key=value, got %s=%s", entry.Context[0].Key, entry.Context[0].String)
	}
}

func TestNewLoggerWithLevel(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{Env: "dev"},
	}

	logger, err := NewLoggerWithLevel(cfg, zapcore.WarnLevel)
	if err != nil {
		t.Fatalf("NewLoggerWithLevel() error = %v", err)
	}

	core := logger.Core()
	if core.Enabled(zapcore.InfoLevel) {
		t.Error("Logger with WarnLevel should not have info level enabled")
	}

	if !core.Enabled(zapcore.WarnLevel) {
		t.Error("Logger with WarnLevel should have warn level enabled")
	}

	logger.Sync()
}
