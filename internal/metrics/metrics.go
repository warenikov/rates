package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// gRPC metrics.
var (
	GRPCRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "rates_grpc_requests_total",
			Help: "Total number of gRPC requests by method and gRPC status code.",
		},
		[]string{"method", "code"},
	)

	GRPCRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "rates_grpc_request_duration_seconds",
			Help:    "Duration of gRPC requests in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method"},
	)
)

// Grinex HTTP client metrics.
var (
	GrinexRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "rates_grinex_requests_total",
			Help: "Total number of HTTP requests to Grinex API by status.",
		},
		[]string{"status"},
	)

	GrinexRequestDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "rates_grinex_request_duration_seconds",
			Help:    "Duration of HTTP requests to Grinex API in seconds.",
			Buckets: prometheus.DefBuckets,
		},
	)
)

// Repository metrics.
var (
	DBSavesTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "rates_db_saves_total",
			Help: "Total number of rate save operations by status.",
		},
		[]string{"status"},
	)
)
