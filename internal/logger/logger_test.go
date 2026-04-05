package logger_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"

	"github.com/warenikov/rates/internal/logger"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		layer   string
		level   zapcore.Level
		format  logger.Format
		wantErr error
	}{
		{
			name:   "json format info level",
			layer:  "repository",
			level:  zapcore.InfoLevel,
			format: logger.FormatJSON,
		},
		{
			name:   "text format debug level",
			layer:  "service",
			level:  zapcore.DebugLevel,
			format: logger.FormatText,
		},
		{
			name:   "json format warn level",
			layer:  "controller",
			level:  zapcore.WarnLevel,
			format: logger.FormatJSON,
		},
		{
			name:   "text format error level",
			layer:  "client",
			level:  zapcore.ErrorLevel,
			format: logger.FormatText,
		},
		{
			name:    "unknown format returns error",
			layer:   "main",
			level:   zapcore.InfoLevel,
			format:  logger.Format("xml"),
			wantErr: logger.ErrUnknownFormat,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log, err := logger.New(tt.layer, tt.level, tt.format)

			if tt.wantErr != nil {
				require.Error(t, err)
				assert.True(t, errors.Is(err, tt.wantErr), "expected %v, got %v", tt.wantErr, err)
				return
			}

			require.NoError(t, err)
			assert.NotNil(t, log)
		})
	}
}
