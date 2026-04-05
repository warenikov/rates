package grinex

import (
	"fmt"
	"strconv"
)

// TopN returns the price at position n (0-based) in the prices slice.
func TopN(prices []string, n int) (float64, error) {
	if len(prices) == 0 {
		return 0, ErrEmptyOrderBook
	}
	if n < 0 || n >= len(prices) {
		return 0, fmt.Errorf("top_n (n=%d, len=%d): %w", n, len(prices), ErrIndexOutOfRange)
	}

	price, err := strconv.ParseFloat(prices[n], 64)
	if err != nil {
		return 0, fmt.Errorf("top_n parse price (n=%d, value=%q): %w", n, prices[n], ErrInvalidPriceFormat)
	}

	return price, nil
}

// AvgNM returns the average price across positions n to m (inclusive).
func AvgNM(prices []string, n, m int) (float64, error) {
	if len(prices) == 0 {
		return 0, ErrEmptyOrderBook
	}
	if n < 0 || n >= len(prices) {
		return 0, fmt.Errorf("avg_nm (n=%d, len=%d): %w", n, len(prices), ErrIndexOutOfRange)
	}
	if m < n || m >= len(prices) {
		return 0, fmt.Errorf("avg_nm (n=%d, m=%d, len=%d): %w", n, m, len(prices), ErrIndexOutOfRange)
	}

	var sum float64
	for i := n; i <= m; i++ {
		price, err := strconv.ParseFloat(prices[i], 64)
		if err != nil {
			return 0, fmt.Errorf("avg_nm parse price (i=%d, value=%q): %w", i, prices[i], ErrInvalidPriceFormat)
		}
		sum += price
	}

	return sum / float64(m-n+1), nil
}
