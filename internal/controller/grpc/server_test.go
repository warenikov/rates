package grpc_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	googlegrpc "google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	grpcctrl "github.com/warenikov/rates/internal/controller/grpc"
	"github.com/warenikov/rates/internal/service/rates"
	ratesv1 "github.com/warenikov/rates/pkg/pb/rates/v1"
)

// --- mock ---

type mockRateService struct{ mock.Mock }

func (m *mockRateService) GetRates(ctx context.Context, method rates.Method, n, m2 int) (rates.Rate, error) {
	args := m.Called(ctx, method, n, m2)
	return args.Get(0).(rates.Rate), args.Error(1)
}

// --- helpers ---

func newTestServer(t *testing.T, svc *mockRateService) ratesv1.RatesServiceClient {
	t.Helper()

	const bufSize = 1024 * 1024
	lis := bufconn.Listen(bufSize)

	srv := grpcctrl.NewServer(svc, zap.NewNop(), false)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.GracefulStop)

	conn, err := googlegrpc.NewClient("passthrough://bufnet",
		googlegrpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		googlegrpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	return ratesv1.NewRatesServiceClient(conn)
}

// --- tests ---

func TestServer_GetRates(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		req       *ratesv1.GetRatesRequest
		setupMock func(svc *mockRateService)
		wantAsk   string
		wantBid   string
		wantTS    int64
		wantCode  codes.Code
	}{
		{
			name: "topN success",
			req: &ratesv1.GetRatesRequest{
				Method: ratesv1.CalculationMethod_CALCULATION_METHOD_TOP_N,
				N:      0,
			},
			setupMock: func(svc *mockRateService) {
				svc.On("GetRates", mock.Anything, rates.MethodTopN, 0, 0).
					Return(rates.Rate{Ask: 80.91, Bid: 80.90, Timestamp: 1775387540}, nil)
			},
			wantAsk: "80.91",
			wantBid: "80.90",
			wantTS:  1775387540,
		},
		{
			name: "avgNM success",
			req: &ratesv1.GetRatesRequest{
				Method: ratesv1.CalculationMethod_CALCULATION_METHOD_AVG_N_M,
				N:      0,
				M:      2,
			},
			setupMock: func(svc *mockRateService) {
				svc.On("GetRates", mock.Anything, rates.MethodAvgNM, 0, 2).
					Return(rates.Rate{Ask: 81.14, Bid: 80.85, Timestamp: 1775387540}, nil)
			},
			wantAsk: "81.14",
			wantBid: "80.85",
			wantTS:  1775387540,
		},
		{
			name: "unspecified method returns InvalidArgument",
			req: &ratesv1.GetRatesRequest{
				Method: ratesv1.CalculationMethod_CALCULATION_METHOD_UNSPECIFIED,
			},
			setupMock: func(svc *mockRateService) {},
			wantCode:  codes.InvalidArgument,
		},
		{
			name: "service fetch error returns Unavailable",
			req: &ratesv1.GetRatesRequest{
				Method: ratesv1.CalculationMethod_CALCULATION_METHOD_TOP_N,
				N:      0,
			},
			setupMock: func(svc *mockRateService) {
				svc.On("GetRates", mock.Anything, rates.MethodTopN, 0, 0).
					Return(rates.Rate{}, rates.ErrFetchFailed)
			},
			wantCode: codes.Unavailable,
		},
		{
			name: "service save error returns Internal",
			req: &ratesv1.GetRatesRequest{
				Method: ratesv1.CalculationMethod_CALCULATION_METHOD_TOP_N,
				N:      0,
			},
			setupMock: func(svc *mockRateService) {
				svc.On("GetRates", mock.Anything, rates.MethodTopN, 0, 0).
					Return(rates.Rate{}, rates.ErrSaveFailed)
			},
			wantCode: codes.Internal,
		},
		{
			name: "service calculation error returns InvalidArgument",
			req: &ratesv1.GetRatesRequest{
				Method: ratesv1.CalculationMethod_CALCULATION_METHOD_TOP_N,
				N:      99,
			},
			setupMock: func(svc *mockRateService) {
				svc.On("GetRates", mock.Anything, rates.MethodTopN, 99, 0).
					Return(rates.Rate{}, fmt.Errorf("wrap: %w", rates.ErrCalculationFailed))
			},
			wantCode: codes.InvalidArgument,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			svc := &mockRateService{}
			tt.setupMock(svc)

			client := newTestServer(t, svc)
			resp, err := client.GetRates(context.Background(), tt.req)

			if tt.wantCode != codes.OK {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				assert.Equal(t, tt.wantCode, st.Code())
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.wantAsk, resp.GetAsk())
			assert.Equal(t, tt.wantBid, resp.GetBid())
			assert.Equal(t, tt.wantTS, resp.GetTimestamp())

			svc.AssertExpectations(t)
		})
	}
}

func TestServer_Healthcheck(t *testing.T) {
	t.Parallel()

	svc := &mockRateService{}
	client := newTestServer(t, svc)

	resp, err := client.Healthcheck(context.Background(), &ratesv1.HealthcheckRequest{})

	require.NoError(t, err)
	assert.True(t, resp.GetOk())
}

func TestServer_GetRates_UnexpectedError(t *testing.T) {
	t.Parallel()

	svc := &mockRateService{}
	svc.On("GetRates", mock.Anything, rates.MethodTopN, 0, 0).
		Return(rates.Rate{}, errors.New("unexpected"))

	client := newTestServer(t, svc)
	_, err := client.GetRates(context.Background(), &ratesv1.GetRatesRequest{
		Method: ratesv1.CalculationMethod_CALCULATION_METHOD_TOP_N,
		N:      0,
	})

	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Internal, st.Code())
}
