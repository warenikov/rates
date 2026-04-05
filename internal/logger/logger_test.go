package logger_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"

	"github.com/warenikov/rates/internal/logger"
)

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		layer   string
		level   zapcore.Level
		wantErr bool
	}{
		{
			name:  "repository layer info level",
			layer: "repository",
			level: zapcore.InfoLevel,
		},
		{
			name:  "service layer debug level",
			layer: "service",
			level: zapcore.DebugLevel,
		},
		{
			name:  "controller layer warn level",
			layer: "controller",
			level: zapcore.WarnLevel,
		},
		{
			name:  "empty layer name",
			layer: "",
			level: zapcore.InfoLevel,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			log, err := logger.New(tt.layer, tt.level)

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.NotNil(t, log)
		})
	}
}
