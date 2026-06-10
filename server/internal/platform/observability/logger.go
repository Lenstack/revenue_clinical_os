package observability

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/Lenstack/revenue_clinical_os/internal/platform/config"
)

// NewLogger creates a Zap logger based on the application environment.
// Dev: console encoder with debug level and color.
// Production/Staging: JSON encoder with info level and sampling.
func NewLogger(cfg *config.Config) (*zap.Logger, error) {
	var lcfg zap.Config

	if cfg.App.Env == "dev" || cfg.App.Env == "development" {
		lcfg = zap.NewDevelopmentConfig()
		lcfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		lcfg.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
		lcfg.EncoderConfig.TimeKey = "timestamp"
		lcfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	} else {
		lcfg = zap.NewProductionConfig()
		lcfg.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
		lcfg.Sampling = &zap.SamplingConfig{
			Initial:    100,
			Thereafter: 100,
		}
		lcfg.EncoderConfig.TimeKey = "timestamp"
		lcfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		lcfg.EncoderConfig.EncodeDuration = zapcore.MillisDurationEncoder
	}

	lcfg.OutputPaths = []string{"stdout"}
	lcfg.ErrorOutputPaths = []string{"stderr"}

	return lcfg.Build()
}

// NewLoggerWithLevel creates a logger with a specific level override.
func NewLoggerWithLevel(cfg *config.Config, level zapcore.Level) (*zap.Logger, error) {
	var lcfg zap.Config
	if cfg.App.Env == "dev" || cfg.App.Env == "development" {
		lcfg = zap.NewDevelopmentConfig()
	} else {
		lcfg = zap.NewProductionConfig()
	}
	lcfg.Level = zap.NewAtomicLevelAt(level)
	lcfg.OutputPaths = []string{"stdout"}
	lcfg.ErrorOutputPaths = []string{"stderr"}
	return lcfg.Build()
}
