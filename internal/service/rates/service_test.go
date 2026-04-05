package rates_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/warenikov/rates/internal/client/grinex"
	"github.com/warenikov/rates/internal/service/rates"
)

// --- mocks ---

type mockGrinexClient struct{ mock.Mock }

func (m *mockGrinexClient) FetchOrderBook(ctx context.Context) ([]string, []string, int64, error) {
	args := m.Called(ctx)
	return args.Get(0).([]string), args.Get(1).([]string), args.Get(2).(int64), args.Error(3)
}

type mockRateRepository struct{ mock.Mock }

func (m *mockRateRepository) Save(ctx context.Context, rate rates.Rate) error {
	return m.Called(ctx, rate).Error(0)
}

// --- helpers ---

func defaultBook() ([]string, []string, int64) {
	return []string{"80.91", "81.00", "81.50"},
		[]string{"80.90", "80.85", "80.80"},
		int64(1775387540)
}

func newService(client *mockGrinexClient, repo *mockRateRepository) *rates.Service {
	return rates.NewService(client, repo, zap.NewNop(), 5*time.Second)
}

// --- tests ---

func TestService_GetRates(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		method    rates.Method
		n         int
		m         int
		setupMock func(client *mockGrinexClient, repo *mockRateRepository)
		want      rates.Rate
		wantErr   error
	}{
		{
			name:   "topN success",
			method: rates.MethodTopN,
			n:      0,
			setupMock: func(c *mockGrinexClient, r *mockRateRepository) {
				asks, bids, ts := defaultBook()
				c.On("FetchOrderBook", mock.Anything).Return(asks, bids, ts, nil)
				r.On("Save", mock.Anything, rates.Rate{Ask: 80.91, Bid: 80.90, Timestamp: 1775387540}).Return(nil)
			},
			want: rates.Rate{Ask: 80.91, Bid: 80.90, Timestamp: 1775387540},
		},
		{
			name:   "avgNM success",
			method: rates.MethodAvgNM,
			n:      0,
			m:      2,
			setupMock: func(c *mockGrinexClient, r *mockRateRepository) {
				asks, bids, ts := defaultBook()
				c.On("FetchOrderBook", mock.Anything).Return(asks, bids, ts, nil)
				// ask avg: (80.91+81.00+81.50)/3 = 81.1367
				// bid avg: (80.90+80.85+80.80)/3 = 80.85
				r.On("Save", mock.Anything, mock.MatchedBy(func(rate rates.Rate) bool {
					return rate.Timestamp == 1775387540
				})).Return(nil)
			},
			want: rates.Rate{Ask: 81.1367, Bid: 80.85, Timestamp: 1775387540},
		},
		{
			name:   "fetch error",
			method: rates.MethodTopN,
			n:      0,
			setupMock: func(c *mockGrinexClient, r *mockRateRepository) {
				c.On("FetchOrderBook", mock.Anything).Return([]string{}, []string{}, int64(0), grinex.ErrRequest)
			},
			wantErr: rates.ErrFetchFailed,
		},
		{
			name:   "unknown method",
			method: rates.MethodUnspecified,
			setupMock: func(c *mockGrinexClient, r *mockRateRepository) {
				asks, bids, ts := defaultBook()
				c.On("FetchOrderBook", mock.Anything).Return(asks, bids, ts, nil)
			},
			wantErr: rates.ErrCalculationFailed,
		},
		{
			name:   "save error",
			method: rates.MethodTopN,
			n:      0,
			setupMock: func(c *mockGrinexClient, r *mockRateRepository) {
				asks, bids, ts := defaultBook()
				c.On("FetchOrderBook", mock.Anything).Return(asks, bids, ts, nil)
				r.On("Save", mock.Anything, mock.Anything).Return(errors.New("db error"))
			},
			wantErr: rates.ErrSaveFailed,
		},
		{
			name:   "index out of range",
			method: rates.MethodTopN,
			n:      99,
			setupMock: func(c *mockGrinexClient, r *mockRateRepository) {
				asks, bids, ts := defaultBook()
				c.On("FetchOrderBook", mock.Anything).Return(asks, bids, ts, nil)
			},
			wantErr: rates.ErrCalculationFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client := &mockGrinexClient{}
			repo := &mockRateRepository{}
			tt.setupMock(client, repo)

			svc := newService(client, repo)
			got, err := svc.GetRates(context.Background(), tt.method, tt.n, tt.m)

			if tt.wantErr != nil {
				require.Error(t, err)
				assert.True(t, errors.Is(err, tt.wantErr), "expected %v, got %v", tt.wantErr, err)
				return
			}

			require.NoError(t, err)
			assert.InDelta(t, tt.want.Ask, got.Ask, 0.001)
			assert.InDelta(t, tt.want.Bid, got.Bid, 0.001)
			assert.Equal(t, tt.want.Timestamp, got.Timestamp)

			client.AssertExpectations(t)
			repo.AssertExpectations(t)
		})
	}
}
