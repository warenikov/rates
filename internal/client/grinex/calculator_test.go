package grinex_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/warenikov/rates/internal/client/grinex"
)

func TestTopN(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		prices    []string
		n         int
		want      float64
		wantErr   error
	}{
		{
			name:    "first element",
			prices:  []string{"80.91", "81.00", "81.50"},
			n:       0,
			want:    80.91,
		},
		{
			name:    "middle element",
			prices:  []string{"80.91", "81.00", "81.50"},
			n:       1,
			want:    81.00,
		},
		{
			name:    "last element",
			prices:  []string{"80.91", "81.00", "81.50"},
			n:       2,
			want:    81.50,
		},
		{
			name:    "single element",
			prices:  []string{"99.99"},
			n:       0,
			want:    99.99,
		},
		{
			name:    "empty slice",
			prices:  []string{},
			n:       0,
			wantErr: grinex.ErrEmptyOrderBook,
		},
		{
			name:    "n out of range positive",
			prices:  []string{"80.91"},
			n:       1,
			wantErr: grinex.ErrIndexOutOfRange,
		},
		{
			name:    "n negative",
			prices:  []string{"80.91"},
			n:       -1,
			wantErr: grinex.ErrIndexOutOfRange,
		},
		{
			name:    "invalid price format",
			prices:  []string{"not-a-number"},
			n:       0,
			wantErr: grinex.ErrInvalidPriceFormat,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := grinex.TopN(tt.prices, tt.n)

			if tt.wantErr != nil {
				require.Error(t, err)
				assert.True(t, errors.Is(err, tt.wantErr), "expected %v, got %v", tt.wantErr, err)
				return
			}

			require.NoError(t, err)
			assert.InDelta(t, tt.want, got, 0.0001)
		})
	}
}

func TestAvgNM(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		prices  []string
		n       int
		m       int
		want    float64
		wantErr error
	}{
		{
			name:   "single element range",
			prices: []string{"80.00", "82.00", "84.00"},
			n:      1,
			m:      1,
			want:   82.00,
		},
		{
			name:   "full range",
			prices: []string{"80.00", "82.00", "84.00"},
			n:      0,
			m:      2,
			want:   82.00,
		},
		{
			name:   "partial range",
			prices: []string{"80.00", "82.00", "84.00", "86.00"},
			n:      1,
			m:      2,
			want:   83.00,
		},
		{
			name:    "empty slice",
			prices:  []string{},
			n:       0,
			m:       0,
			wantErr: grinex.ErrEmptyOrderBook,
		},
		{
			name:    "n out of range",
			prices:  []string{"80.00"},
			n:       1,
			m:       1,
			wantErr: grinex.ErrIndexOutOfRange,
		},
		{
			name:    "m out of range",
			prices:  []string{"80.00", "82.00"},
			n:       0,
			m:       2,
			wantErr: grinex.ErrIndexOutOfRange,
		},
		{
			name:    "m less than n",
			prices:  []string{"80.00", "82.00", "84.00"},
			n:       2,
			m:       1,
			wantErr: grinex.ErrIndexOutOfRange,
		},
		{
			name:    "n negative",
			prices:  []string{"80.00"},
			n:       -1,
			m:       0,
			wantErr: grinex.ErrIndexOutOfRange,
		},
		{
			name:    "invalid price format",
			prices:  []string{"80.00", "bad", "84.00"},
			n:       0,
			m:       2,
			wantErr: grinex.ErrInvalidPriceFormat,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := grinex.AvgNM(tt.prices, tt.n, tt.m)

			if tt.wantErr != nil {
				require.Error(t, err)
				assert.True(t, errors.Is(err, tt.wantErr), "expected %v, got %v", tt.wantErr, err)
				return
			}

			require.NoError(t, err)
			assert.InDelta(t, tt.want, got, 0.0001)
		})
	}
}
