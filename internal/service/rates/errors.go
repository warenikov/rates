package rates

import "errors"

var (
	// ErrFetchFailed is returned when the order book cannot be fetched.
	ErrFetchFailed = errors.New("service: fetch order book failed")

	// ErrCalculationFailed is returned when price calculation fails.
	ErrCalculationFailed = errors.New("service: price calculation failed")

	// ErrSaveFailed is returned when saving the rate to the repository fails.
	ErrSaveFailed = errors.New("service: save rate failed")

	// ErrUnknownMethod is returned when an unsupported calculation method is requested.
	ErrUnknownMethod = errors.New("service: unknown calculation method")

	// ErrEmptyOrderBook is returned when asks or bids array is empty.
	ErrEmptyOrderBook = errors.New("service: order book is empty")

	// ErrIndexOutOfRange is returned when N or M exceed the order book length.
	ErrIndexOutOfRange = errors.New("service: index out of range")

	// ErrInvalidPriceFormat is returned when a price string cannot be parsed as float.
	ErrInvalidPriceFormat = errors.New("service: invalid price format")
)
