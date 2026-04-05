package logger

import "errors"

var (
	// ErrUnknownFormat is returned when an unsupported log format is requested.
	ErrUnknownFormat = errors.New("logger: unknown format")
)
