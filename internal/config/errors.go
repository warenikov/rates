package config

import "errors"

var (
	// ErrInvalidLogLevel is returned when the log level string cannot be parsed.
	ErrInvalidLogLevel = errors.New("config: invalid log level")

	// ErrInvalidLogFormat is returned when the log format string cannot be parsed.
	ErrInvalidLogFormat = errors.New("config: invalid log format")

	// ErrInvalidFetchTimeout is returned when the fetch timeout string cannot be parsed.
	ErrInvalidFetchTimeout = errors.New("config: invalid fetch timeout")
)
