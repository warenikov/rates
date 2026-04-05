package grinex

import "errors"

var (
	// ErrRequest is returned when the HTTP request to Grinex API fails.
	ErrRequest = errors.New("grinex request failed")

	// ErrInvalidResponse is returned when the API response cannot be parsed.
	ErrInvalidResponse = errors.New("grinex invalid response")
)
