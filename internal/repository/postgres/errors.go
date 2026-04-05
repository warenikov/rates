package postgres

import "errors"

var (
	// ErrSaveFailed is returned when inserting a rate record fails.
	ErrSaveFailed = errors.New("postgres: save rate failed")
)
