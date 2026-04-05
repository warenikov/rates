package rates

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
)

// Method defines the price calculation algorithm.
type Method string

const (
	MethodTopN  Method = "topN"
	MethodAvgNM Method = "avgNM"
)

// GrinexClient is the interface for fetching the order book.
// Returns raw price slices and timestamp as they come from the exchange.
type GrinexClient interface {
	FetchOrderBook(ctx context.Context) (asks []string, bids []string, timestamp int64, err error)
}

// RateRepository is the interface for persisting rates.
type RateRepository interface {
	Save(ctx context.Context, rate Rate) error
}

// Service calculates and persists USDT rates from the Grinex order book.
type Service struct {
	client       GrinexClient
	repo         RateRepository
	log          *zap.Logger
	fetchTimeout time.Duration
}

// NewService creates a new rates Service.
// fetchTimeout sets the deadline for the external Grinex HTTP call.
// It is applied as a child context of the incoming request context,
// so parent cancellation still propagates while enforcing an independent HTTP SLO.
func NewService(client GrinexClient, repo RateRepository, log *zap.Logger, fetchTimeout time.Duration) *Service {
	return &Service{
		client:       client,
		repo:         repo,
		log:          log,
		fetchTimeout: fetchTimeout,
	}
}

// GetRates fetches the order book, calculates ask/bid using the given method,
// persists the result and returns the Rate.
func (s *Service) GetRates(ctx context.Context, method Method, n, m int) (Rate, error) {
	s.log.Debug("getting rates", zap.String("method", string(method)), zap.Int("n", n), zap.Int("m", m))

	fetchCtx, cancel := context.WithTimeout(ctx, s.fetchTimeout)
	defer cancel()

	asks, bids, timestamp, err := s.client.FetchOrderBook(fetchCtx)
	if err != nil {
		return Rate{}, fmt.Errorf("get rates (method=%s, n=%d, m=%d): %w: %w", method, n, m, ErrFetchFailed, err)
	}

	ask, err := s.calculate(asks, method, n, m)
	if err != nil {
		return Rate{}, fmt.Errorf("get rates ask (method=%s, n=%d, m=%d): %w: %w", method, n, m, ErrCalculationFailed, err)
	}

	bid, err := s.calculate(bids, method, n, m)
	if err != nil {
		return Rate{}, fmt.Errorf("get rates bid (method=%s, n=%d, m=%d): %w: %w", method, n, m, ErrCalculationFailed, err)
	}

	rate := Rate{
		Ask:       ask,
		Bid:       bid,
		Timestamp: timestamp,
	}

	if err := s.repo.Save(ctx, rate); err != nil {
		return Rate{}, fmt.Errorf("get rates save (ask=%f, bid=%f, ts=%d): %w: %w", ask, bid, timestamp, ErrSaveFailed, err)
	}

	s.log.Info("rates calculated and saved",
		zap.String("method", string(method)),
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
		return 0, fmt.Errorf("calculate (method=%s): %w", method, ErrUnknownMethod)
	}
}
