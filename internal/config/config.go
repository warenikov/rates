package config

import (
	"flag"
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
	"go.uber.org/zap/zapcore"

	"github.com/warenikov/rates/internal/logger"
)

// Config holds all application configuration parameters.
// Resolution order: defaults → env variables → flags.
type Config struct {
	GRPCHost         string
	GRPCPort         string
	MetricsHost      string
	MetricsPort      string
	DBDSN            string
	LogLevel         zapcore.Level
	LogFormat        logger.Format
	FetchTimeout     time.Duration
	TracingEnabled   bool
	TracingEndpoint  string
}

// rawConfig is used for env parsing — string fields allow custom validation.
type rawConfig struct {
	GRPCHost        string `env:"GRPC_HOST"`
	GRPCPort        string `env:"GRPC_PORT"`
	MetricsHost     string `env:"METRICS_HOST"`
	MetricsPort     string `env:"METRICS_PORT"`
	DBDSN           string `env:"DB_DSN"`
	LogLevel        string `env:"LOG_LEVEL"`
	LogFormat       string `env:"LOG_FORMAT"`
	FetchTimeout    string `env:"FETCH_TIMEOUT"`
	TracingEnabled  bool   `env:"TRACING_ENABLED"`
	TracingEndpoint string `env:"TRACING_ENDPOINT"`
}

// defaults returns a rawConfig pre-filled with hardcoded default values.
// These are always applied before env and flag resolution.
func defaults() rawConfig {
	return rawConfig{
		GRPCHost:     "0.0.0.0",
		GRPCPort:     "50051",
		MetricsHost:  "0.0.0.0",
		MetricsPort:  "9090",
		DBDSN:           "postgres://rates:rates@localhost:5432/rates?sslmode=disable",
		LogLevel:        "info",
		LogFormat:       "json",
		FetchTimeout:    "5s",
		TracingEnabled:  false,
		TracingEndpoint: "http://localhost:4318",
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
	metricsHost := fs.String("metrics-host", raw.MetricsHost, "Prometheus metrics HTTP host")
	metricsPort := fs.String("metrics-port", raw.MetricsPort, "Prometheus metrics HTTP port")
	dbDSN := fs.String("db-dsn", raw.DBDSN, "PostgreSQL DSN")
	logLevel := fs.String("log-level", raw.LogLevel, "log level (debug, info, warn, error)")
	logFormat := fs.String("log-format", raw.LogFormat, "log format (json, text)")
	fetchTimeout := fs.String("fetch-timeout", raw.FetchTimeout, "Grinex HTTP fetch timeout (e.g. 5s, 500ms)")
	tracingEnabled := fs.Bool("tracing-enabled", raw.TracingEnabled, "enable OpenTelemetry tracing")
	tracingEndpoint := fs.String("tracing-endpoint", raw.TracingEndpoint, "OTLP HTTP collector endpoint")

	if err := fs.Parse(flag.Args()); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}

	raw.GRPCHost = *grpcHost
	raw.GRPCPort = *grpcPort
	raw.MetricsHost = *metricsHost
	raw.MetricsPort = *metricsPort
	raw.DBDSN = *dbDSN
	raw.LogLevel = *logLevel
	raw.LogFormat = *logFormat
	raw.FetchTimeout = *fetchTimeout
	raw.TracingEnabled = *tracingEnabled
	raw.TracingEndpoint = *tracingEndpoint

	return nil
}

// convert validates and converts rawConfig string fields to their final types.
func convert(raw rawConfig) (*Config, error) {
	level, err := zapcore.ParseLevel(raw.LogLevel)
	if err != nil {
		return nil, fmt.Errorf("load config: parse log level (value=%q): %w", raw.LogLevel, ErrInvalidLogLevel)
	}

	format, err := parseFormat(raw.LogFormat)
	if err != nil {
		return nil, fmt.Errorf("load config: parse log format (value=%q): %w", raw.LogFormat, ErrInvalidLogFormat)
	}

	timeout, err := time.ParseDuration(raw.FetchTimeout)
	if err != nil {
		return nil, fmt.Errorf("load config: parse fetch timeout (value=%q): %w", raw.FetchTimeout, ErrInvalidFetchTimeout)
	}
	if timeout <= 0 {
		return nil, fmt.Errorf("load config: fetch timeout must be positive (value=%q): %w", raw.FetchTimeout, ErrInvalidFetchTimeout)
	}

	return &Config{
		GRPCHost:        raw.GRPCHost,
		GRPCPort:        raw.GRPCPort,
		MetricsHost:     raw.MetricsHost,
		MetricsPort:     raw.MetricsPort,
		DBDSN:           raw.DBDSN,
		LogLevel:        level,
		LogFormat:       format,
		FetchTimeout:    timeout,
		TracingEnabled:  raw.TracingEnabled,
		TracingEndpoint: raw.TracingEndpoint,
	}, nil
}

// parseFormat converts a string to logger.Format.
func parseFormat(s string) (logger.Format, error) {
	switch logger.Format(s) {
	case logger.FormatJSON, logger.FormatText:
		return logger.Format(s), nil
	default:
		return "", fmt.Errorf("unknown format %q", s)
	}
}
