package grpc

import (
	"context"

	ratesv1 "github.com/warenikov/rates/pkg/pb/rates/v1"
)

// Healthcheck handles the Healthcheck gRPC request.
func (s *Server) Healthcheck(_ context.Context, _ *ratesv1.HealthcheckRequest) (*ratesv1.HealthcheckResponse, error) {
	return &ratesv1.HealthcheckResponse{Ok: true}, nil
}
