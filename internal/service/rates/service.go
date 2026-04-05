package rates

import (
	"fmt"

	"go.uber.org/zap"
)

// Method defines the price calculation algorithm.
type Method int

const (
	MethodUnspecified Method = iota
	MethodTopN
	MethodAvgNM
)

// GrinexClient is the interface for fetching the order book.
// Returns raw price slices and timestamp as they come from the exchange.
type GrinexClient interface {
	FetchOrderBook() (asks []string, bids []string, timestamp int64, err error)
}

// RateRepository is the interface for persisting rates.
type RateRepository interface {
	Save(rate Rate) error
}

// Service calculates and persists USDT rates from the Grinex order book.
type Service struct {
	client GrinexClient
	repo   RateRepository
	log    *zap.Logger
}

// NewService creates a new rates Service.
func NewService(client GrinexClient, repo RateRepository, log *zap.Logger) *Service {
	return &Service{
		client: client,
		repo:   repo,
		log:    log,
	}
}

// GetRates fetches the order book, calculates ask/bid using the given method,
// persists the result and returns the Rate.
func (s *Service) GetRates(method Method, n, m int) (Rate, error) {
	s.log.Debug("getting rates", zap.Int("method", int(method)), zap.Int("n", n), zap.Int("m", m))

	asks, bids, timestamp, err := s.client.FetchOrderBook()
	if err != nil {
		return Rate{}, fmt.Errorf("get rates (method=%d, n=%d, m=%d): %w: %w", method, n, m, ErrFetchFailed, err)
	}

	ask, err := s.calculate(asks, method, n, m)
	if err != nil {
		return Rate{}, fmt.Errorf("get rates ask (method=%d, n=%d, m=%d): %w: %w", method, n, m, ErrCalculationFailed, err)
	}

	bid, err := s.calculate(bids, method, n, m)
	if err != nil {
		return Rate{}, fmt.Errorf("get rates bid (method=%d, n=%d, m=%d): %w: %w", method, n, m, ErrCalculationFailed, err)
	}

	rate := Rate{
		Ask:       ask,
		Bid:       bid,
		Timestamp: timestamp,
	}

	if err := s.repo.Save(rate); err != nil {
		return Rate{}, fmt.Errorf("get rates save (ask=%f, bid=%f, ts=%d): %w: %w", ask, bid, timestamp, ErrSaveFailed, err)
	}

	s.log.Info("rates calculated and saved",
		zap.Float64("ask", ask),
		zap.Float64("bid", bid),
		zap.Int64("timestamp", timestamp),
	)

	return rate, nil
}

func (s *Service) calculate(prices []string, method Method, n, m int) (float64, error) {
	switch method {
	case MethodTopN:
		return topN(prices, n)
	case MethodAvgNM:
		return avgNM(prices, n, m)
	default:
		return 0, fmt.Errorf("calculate (method=%d): %w", method, ErrUnknownMethod)
	}
}
