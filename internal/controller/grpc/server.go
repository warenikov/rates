package grpc

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"

	"github.com/warenikov/rates/internal/metrics"
	svcrates "github.com/warenikov/rates/internal/service/rates"
	ratesv1 "github.com/warenikov/rates/pkg/pb/rates/v1"
)

// RateService is the interface the controller depends on.
type RateService interface {
	GetRates(ctx context.Context, method svcrates.Method, n, m int) (svcrates.Rate, error)
}

// Server implements the gRPC RatesService.
type Server struct {
	ratesv1.UnimplementedRatesServiceServer
	svc RateService
	log *zap.Logger
}

// NewServer creates a new gRPC Server and registers it.
// When tracingEnabled is true, an OTel stats handler is added alongside the metrics interceptor.
func NewServer(svc RateService, log *zap.Logger, tracingEnabled bool) *grpc.Server {
	opts := []grpc.ServerOption{grpc.UnaryInterceptor(metricsInterceptor)}
	if tracingEnabled {
		opts = append(opts, grpc.StatsHandler(otelgrpc.NewServerHandler()))
	}
	srv := grpc.NewServer(opts...)
	ratesv1.RegisterRatesServiceServer(srv, &Server{svc: svc, log: log})
	return srv
}

// metricsInterceptor records request count and duration for every unary gRPC call.
func metricsInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	code := status.Code(err).String()
	metrics.GRPCRequestsTotal.WithLabelValues(info.FullMethod, code).Inc()
	metrics.GRPCRequestDuration.WithLabelValues(info.FullMethod).Observe(time.Since(start).Seconds())
	return resp, err
}

// GetRates handles the GetRates gRPC request.
func (s *Server) GetRates(ctx context.Context, req *ratesv1.GetRatesRequest) (*ratesv1.GetRatesResponse, error) {
	method, err := toServiceMethod(req.GetMethod())
	if err != nil {
		s.log.Error("GetRates invalid method", zap.Error(err), zap.Int32("method", int32(req.GetMethod())))
		return nil, toGRPCError(err)
	}

	rate, err := s.svc.GetRates(ctx, method, int(req.GetN()), int(req.GetM()))
	if err != nil {
		s.log.Error("GetRates failed", zap.Error(err))
		return nil, toGRPCError(err)
	}

	return &ratesv1.GetRatesResponse{
		Ask:       fmt.Sprintf("%.2f", rate.Ask),
		Bid:       fmt.Sprintf("%.2f", rate.Bid),
		Timestamp: rate.Timestamp,
	}, nil
}

// toServiceMethod maps the proto CalculationMethod enum to the service Method type.
func toServiceMethod(m ratesv1.CalculationMethod) (svcrates.Method, error) {
	switch m {
	case ratesv1.CalculationMethod_CALCULATION_METHOD_TOP_N:
		return svcrates.MethodTopN, nil
	case ratesv1.CalculationMethod_CALCULATION_METHOD_AVG_N_M:
		return svcrates.MethodAvgNM, nil
	default:
		return "", fmt.Errorf("toServiceMethod (method=%v): %w", m, svcrates.ErrUnknownMethod)
	}
}
