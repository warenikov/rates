package grinex

// orderEntry represents a single entry in the order book (ask or bid).
// Only the Price field is used; Volume and Amount are ignored.
type orderEntry struct {
	Price  string `json:"price"`
	Volume string `json:"volume"`
	Amount string `json:"amount"`
}

// orderBookResponse is the response shape from the Grinex spot depth API.
type orderBookResponse struct {
	Timestamp int64        `json:"timestamp"`
	Asks      []orderEntry `json:"asks"`
	Bids      []orderEntry `json:"bids"`
}
