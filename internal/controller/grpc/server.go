package grpc

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"google.golang.org/grpc"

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
func NewServer(svc RateService, log *zap.Logger) *grpc.Server {
	srv := grpc.NewServer()
	ratesv1.RegisterRatesServiceServer(srv, &Server{svc: svc, log: log})
	return srv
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
		return svcrates.MethodUnspecified, fmt.Errorf("toServiceMethod (method=%v): %w", m, svcrates.ErrUnknownMethod)
	}
}
