package config_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"

	"github.com/warenikov/rates/internal/config"
	"github.com/warenikov/rates/internal/logger"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    *config.Config
		wantErr error
	}{
		{
			name: "defaults when no env set",
			env:  map[string]string{},
			want: &config.Config{
				GRPCHost:     "0.0.0.0",
				GRPCPort:     "50051",
				DBDSN:        "postgres://rates:rates@localhost:5432/rates?sslmode=disable",
				LogLevel:     zapcore.InfoLevel,
				LogFormat:    logger.FormatJSON,
				FetchTimeout: 5 * time.Second,
			},
		},
		{
			name: "env overrides defaults",
			env: map[string]string{
				"GRPC_HOST":     "127.0.0.1",
				"GRPC_PORT":     "9090",
				"DB_DSN":        "postgres://user:pass@db:5432/mydb?sslmode=disable",
				"LOG_LEVEL":     "debug",
				"LOG_FORMAT":    "text",
				"FETCH_TIMEOUT": "10s",
			},
			want: &config.Config{
				GRPCHost:     "127.0.0.1",
				GRPCPort:     "9090",
				DBDSN:        "postgres://user:pass@db:5432/mydb?sslmode=disable",
				LogLevel:     zapcore.DebugLevel,
				LogFormat:    logger.FormatText,
				FetchTimeout: 10 * time.Second,
			},
		},
		{
			name:    "invalid log level returns error",
			env:     map[string]string{"LOG_LEVEL": "superverbose"},
			wantErr: config.ErrInvalidLogLevel,
		},
		{
			name:    "invalid log format returns error",
			env:     map[string]string{"LOG_FORMAT": "xml"},
			wantErr: config.ErrInvalidLogFormat,
		},
		{
			name:    "invalid fetch timeout returns error",
			env:     map[string]string{"FETCH_TIMEOUT": "not-a-duration"},
			wantErr: config.ErrInvalidFetchTimeout,
		},
		{
			name:    "fetch timeout without unit returns error",
			env:     map[string]string{"FETCH_TIMEOUT": "10"},
			wantErr: config.ErrInvalidFetchTimeout,
		},
		{
			name:    "fetch timeout negative returns error",
			env:     map[string]string{"FETCH_TIMEOUT": "-5s"},
			wantErr: config.ErrInvalidFetchTimeout,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			cfg, err := config.Load()

			if tt.wantErr != nil {
				require.Error(t, err)
				assert.True(t, errors.Is(err, tt.wantErr), "expected %v, got %v", tt.wantErr, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want.GRPCHost, cfg.GRPCHost)
			assert.Equal(t, tt.want.GRPCPort, cfg.GRPCPort)
			assert.Equal(t, tt.want.DBDSN, cfg.DBDSN)
			assert.Equal(t, tt.want.LogLevel, cfg.LogLevel)
			assert.Equal(t, tt.want.LogFormat, cfg.LogFormat)
			assert.Equal(t, tt.want.FetchTimeout, cfg.FetchTimeout)
		})
	}
}
