package logger

import (
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Format defines the log output format.
type Format string

const (
	FormatJSON Format = "json"
	FormatText Format = "text"
)

// New creates a zap logger with the layer field pre-baked in.
// All log entries from this logger will carry layer=<layer>.
func New(layer string, level zapcore.Level, format Format) (*zap.Logger, error) {
	cfg, err := buildConfig(level, format)
	if err != nil {
		return nil, fmt.Errorf("build logger config (layer=%s, format=%s): %w", layer, format, err)
	}

	base, err := cfg.Build()
	if err != nil {
		return nil, fmt.Errorf("build logger (layer=%s): %w", layer, err)
	}

	return base.With(zap.String("layer", layer)), nil
}

// buildConfig returns a zap.Config for the given level and format.
func buildConfig(level zapcore.Level, format Format) (zap.Config, error) {
	switch format {
	case FormatJSON:
		cfg := zap.NewProductionConfig()
		cfg.Level = zap.NewAtomicLevelAt(level)
		return cfg, nil
	case FormatText:
		cfg := zap.NewDevelopmentConfig()
		cfg.Level = zap.NewAtomicLevelAt(level)
		return cfg, nil
	default:
		return zap.Config{}, fmt.Errorf("unknown log format %q: %w", format, ErrUnknownFormat)
	}
}
