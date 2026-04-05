package grinex_test

import (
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

func newTestClient(t *testing.T, handler http.HandlerFunc) (*grinex.Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	client := grinex.NewTestClient(resty.New(), srv.URL, zap.NewNop())
	return client, srv
}

func TestClient_FetchOrderBook(t *testing.T) {
	t.Parallel()

	validBody := func(asks, bids []map[string]string) []byte {
		t.Helper()
		b, err := json.Marshal(map[string]any{
			"timestamp": int64(1775387540),
			"asks":      asks,
			"bids":      bids,
		})
		require.NoError(t, err)
		return b
	}

	tests := []struct {
		name        string
		handler     http.HandlerFunc
		wantAsks    []string
		wantBids    []string
		wantTS      int64
		wantErr     error
	}{
		{
			name: "success",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write(validBody(
					[]map[string]string{{"price": "80.91", "volume": "503.0", "amount": "40697.73"}},
					[]map[string]string{{"price": "80.90", "volume": "100.0", "amount": "8090.0"}},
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
				_, _ = w.Write(validBody(
					[]map[string]string{},
					[]map[string]string{{"price": "80.90"}},
				))
			},
			wantErr: grinex.ErrInvalidResponse,
		},
		{
			name: "empty bids",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write(validBody(
					[]map[string]string{{"price": "80.91"}},
					[]map[string]string{},
				))
			},
			wantErr: grinex.ErrInvalidResponse,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, _ := newTestClient(t, tt.handler)
			book, err := client.FetchOrderBook()

			if tt.wantErr != nil {
				require.Error(t, err)
				assert.True(t, errors.Is(err, tt.wantErr), "expected %v, got %v", tt.wantErr, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.wantAsks, book.Asks)
			assert.Equal(t, tt.wantBids, book.Bids)
			assert.Equal(t, tt.wantTS, book.Timestamp)
		})
	}
}
