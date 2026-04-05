package grpc

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	svcrates "github.com/warenikov/rates/internal/service/rates"
)

// toGRPCError maps service-layer errors to gRPC status errors.
func toGRPCError(err error) error {
	switch {
	case errors.Is(err, svcrates.ErrUnknownMethod):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, svcrates.ErrFetchFailed):
		return status.Error(codes.Unavailable, err.Error())
	case errors.Is(err, svcrates.ErrCalculationFailed),
		errors.Is(err, svcrates.ErrIndexOutOfRange),
		errors.Is(err, svcrates.ErrEmptyOrderBook),
		errors.Is(err, svcrates.ErrInvalidPriceFormat):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, svcrates.ErrSaveFailed):
		return status.Error(codes.Internal, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
