package grinex

import "errors"

var (
	// ErrRequest is returned when the HTTP request to Grinex API fails.
	ErrRequest = errors.New("grinex request failed")

	// ErrInvalidResponse is returned when the API response cannot be parsed.
	ErrInvalidResponse = errors.New("grinex invalid response")

	// ErrEmptyOrderBook is returned when asks or bids array is empty.
	ErrEmptyOrderBook = errors.New("grinex order book is empty")

	// ErrIndexOutOfRange is returned when N or M exceed the order book length.
	ErrIndexOutOfRange = errors.New("grinex index out of range")

	// ErrInvalidPriceFormat is returned when a price string cannot be parsed.
	ErrInvalidPriceFormat = errors.New("grinex invalid price format")

	// ErrUnknownMethod is returned when an unsupported calculation method is requested.
	ErrUnknownMethod = errors.New("grinex unknown calculation method")
)
