package grinex_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/warenikov/rates/internal/client/grinex"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *grinex.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return grinex.NewTestClient(resty.New(), srv.URL, zap.NewNop())
}

func validBody(t *testing.T, asks, bids []map[string]string, ts int64) []byte {
	t.Helper()
	b, err := json.Marshal(map[string]any{
		"timestamp": ts,
		"asks":      asks,
		"bids":      bids,
	})
	require.NoError(t, err)
	return b
}

func TestClient_FetchOrderBook(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		handler   http.HandlerFunc
		wantAsks  []string
		wantBids  []string
		wantTS    int64
		wantErr   error
	}{
		{
			name: "success",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write(validBody(t,
					[]map[string]string{{"price": "80.91", "volume": "503.0", "amount": "40697.73"}},
					[]map[string]string{{"price": "80.90", "volume": "100.0", "amount": "8090.0"}},
					1775387540,
				))
			},
			wantAsks: []string{"80.91"},
			wantBids: []string{"80.90"},
			wantTS:   1775387540,
		},
		{
			name: "server error 500",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			},
			wantErr: grinex.ErrRequest,
		},
		{
			name: "empty asks",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write(validBody(t,
					[]map[string]string{},
					[]map[string]string{{"price": "80.90"}},
					1775387540,
				))
			},
			wantErr: grinex.ErrInvalidResponse,
		},
		{
			name: "empty bids",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write(validBody(t,
					[]map[string]string{{"price": "80.91"}},
					[]map[string]string{},
					1775387540,
				))
			},
			wantErr: grinex.ErrInvalidResponse,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client := newTestClient(t, tt.handler)
			asks, bids, ts, err := client.FetchOrderBook(context.Background())

			if tt.wantErr != nil {
				require.Error(t, err)
				assert.True(t, errors.Is(err, tt.wantErr), "expected %v, got %v", tt.wantErr, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.wantAsks, asks)
			assert.Equal(t, tt.wantBids, bids)
			assert.Equal(t, tt.wantTS, ts)
		})
	}
}
