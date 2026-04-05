package logger

import (
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// New creates a zap logger with the layer field pre-baked in.
// All log entries from this logger will carry layer=<layer>.
func New(layer string, level zapcore.Level) (*zap.Logger, error) {
	cfg := zap.NewProductionConfig()
	cfg.Level = zap.NewAtomicLevelAt(level)

	base, err := cfg.Build()
	if err != nil {
		return nil, fmt.Errorf("build logger (layer=%s): %w", layer, err)
	}

	return base.With(zap.String("layer", layer)), nil
}
