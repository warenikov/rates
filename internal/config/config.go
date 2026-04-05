package config

import (
	"flag"
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
	"go.uber.org/zap/zapcore"
)

// Config holds all application configuration parameters.
// Resolution order: defaults → env variables → flags.
type Config struct {
	GRPCHost     string
	GRPCPort     string
	DBDSN        string
	LogLevel     zapcore.Level
	FetchTimeout time.Duration
}

// rawConfig is used for env parsing — string fields allow custom validation.
type rawConfig struct {
	GRPCHost     string `env:"GRPC_HOST"`
	GRPCPort     string `env:"GRPC_PORT"`
	DBDSN        string `env:"DB_DSN"`
	LogLevel     string `env:"LOG_LEVEL"`
	FetchTimeout string `env:"FETCH_TIMEOUT"`
}

// defaults returns a rawConfig pre-filled with hardcoded default values.
// These are always applied before env and flag resolution.
func defaults() rawConfig {
	return rawConfig{
		GRPCHost:     "0.0.0.0",
		GRPCPort:     "50051",
		DBDSN:        "postgres://rates:rates@localhost:5432/rates?sslmode=disable",
		LogLevel:     "info",
		FetchTimeout: "5s",
	}
}

// Load builds Config in three steps: defaults → env → flags.
func Load() (*Config, error) {
	raw := defaults()

	if err := env.Parse(&raw); err != nil {
		return nil, fmt.Errorf("load config: parse env: %w", err)
	}

	if err := parseFlags(&raw); err != nil {
		return nil, fmt.Errorf("load config: parse flags: %w", err)
	}

	return convert(raw)
}

// parseFlags defines CLI flags whose defaults are the already env-resolved values.
// Explicitly passed flags take final priority.
func parseFlags(raw *rawConfig) error {
	fs := flag.NewFlagSet("rates", flag.ContinueOnError)

	grpcHost := fs.String("grpc-host", raw.GRPCHost, "gRPC server host")
	grpcPort := fs.String("grpc-port", raw.GRPCPort, "gRPC server port")
	dbDSN := fs.String("db-dsn", raw.DBDSN, "PostgreSQL DSN")
	logLevel := fs.String("log-level", raw.LogLevel, "log level (debug, info, warn, error)")
	fetchTimeout := fs.String("fetch-timeout", raw.FetchTimeout, "Grinex HTTP fetch timeout (e.g. 5s, 500ms)")

	if err := fs.Parse(flag.Args()); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}

	raw.GRPCHost = *grpcHost
	raw.GRPCPort = *grpcPort
	raw.DBDSN = *dbDSN
	raw.LogLevel = *logLevel
	raw.FetchTimeout = *fetchTimeout

	return nil
}

// convert validates and converts rawConfig string fields to their final types.
func convert(raw rawConfig) (*Config, error) {
	level, err := zapcore.ParseLevel(raw.LogLevel)
	if err != nil {
		return nil, fmt.Errorf("load config: parse log level (value=%q): %w", raw.LogLevel, ErrInvalidLogLevel)
	}

	timeout, err := time.ParseDuration(raw.FetchTimeout)
	if err != nil {
		return nil, fmt.Errorf("load config: parse fetch timeout (value=%q): %w", raw.FetchTimeout, ErrInvalidFetchTimeout)
	}
	if timeout <= 0 {
		return nil, fmt.Errorf("load config: fetch timeout must be positive (value=%q): %w", raw.FetchTimeout, ErrInvalidFetchTimeout)
	}

	return &Config{
		GRPCHost:     raw.GRPCHost,
		GRPCPort:     raw.GRPCPort,
		DBDSN:        raw.DBDSN,
		LogLevel:     level,
		FetchTimeout: timeout,
	}, nil
}
