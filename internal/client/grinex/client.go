package grinex

import (
	"context"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.uber.org/zap"

	"github.com/warenikov/rates/internal/metrics"
)

const defaultURL = "https://grinex.io/api/v1/spot/depth?symbol=usdta7a5"

// Client fetches the USDT order book from the Grinex API.
type Client struct {
	http    *resty.Client
	baseURL string
	log     *zap.Logger
}

// NewClient creates a new Grinex HTTP client.
func NewClient(log *zap.Logger) *Client {
	return &Client{
		http:    resty.New(),
		baseURL: defaultURL,
		log:     log,
	}
}

// NewTestClient creates a client with a custom resty instance and base URL.
// Intended for use in tests only.
func NewTestClient(http *resty.Client, url string, log *zap.Logger) *Client {
	return &Client{
		http:    http,
		baseURL: url,
		log:     log,
	}
}

// FetchOrderBook fetches the current order book from Grinex API.
// Returns raw price strings as received from the exchange.
func (c *Client) FetchOrderBook(ctx context.Context) (asks []string, bids []string, timestamp int64, err error) {
	c.log.Debug("fetching order book", zap.String("url", c.baseURL))

	ctx, span := otel.Tracer("grinex").Start(ctx, "FetchOrderBook")
	defer span.End()

	start := time.Now()
	var resp orderBookResponse
	r, restyErr := c.http.R().
		SetContext(ctx).
		SetResult(&resp).
		Get(c.baseURL)

	metrics.GrinexRequestDuration.Observe(time.Since(start).Seconds())

	if restyErr != nil {
		span.RecordError(restyErr)
		span.SetStatus(codes.Error, restyErr.Error())
		metrics.GrinexRequestsTotal.WithLabelValues("error").Inc()
		return nil, nil, 0, fmt.Errorf("fetch order book (url=%s): %w", c.baseURL, ErrRequest)
	}
	if r.IsError() {
		span.SetStatus(codes.Error, r.Status())
		metrics.GrinexRequestsTotal.WithLabelValues("error").Inc()
		return nil, nil, 0, fmt.Errorf("fetch order book (url=%s, status=%d): %w", c.baseURL, r.StatusCode(), ErrRequest)
	}
	if len(resp.Asks) == 0 || len(resp.Bids) == 0 {
		span.SetStatus(codes.Error, ErrInvalidResponse.Error())
		metrics.GrinexRequestsTotal.WithLabelValues("error").Inc()
		return nil, nil, 0, fmt.Errorf("fetch order book (url=%s): %w", c.baseURL, ErrInvalidResponse)
	}

	metrics.GrinexRequestsTotal.WithLabelValues("ok").Inc()

	asks = make([]string, len(resp.Asks))
	for i, e := range resp.Asks {
		asks[i] = e.Price
	}

	bids = make([]string, len(resp.Bids))
	for i, e := range resp.Bids {
		bids[i] = e.Price
	}

	c.log.Debug("order book fetched",
		zap.Int("asks", len(asks)),
		zap.Int("bids", len(bids)),
		zap.Int64("timestamp", resp.Timestamp),
	)

	return asks, bids, resp.Timestamp, nil
}
