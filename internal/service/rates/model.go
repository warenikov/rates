package rates

// Rate holds the calculated ask/bid prices and the timestamp from the order book.
type Rate struct {
	Ask       float64
	Bid       float64
	Timestamp int64
}
