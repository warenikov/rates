package app

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/uptrace/opentelemetry-go-extra/otelgorm"
	"go.uber.org/zap"
	"google.golang.org/grpc"

	"github.com/warenikov/rates/internal/client/grinex"
	"github.com/warenikov/rates/internal/config"
	grpcctrl "github.com/warenikov/rates/internal/controller/grpc"
	"github.com/warenikov/rates/internal/logger"
	postgresrepo "github.com/warenikov/rates/internal/repository/postgres"
	svcrates "github.com/warenikov/rates/internal/service/rates"
	"github.com/warenikov/rates/internal/tracing"
)

// App holds all wired dependencies and runs the service.
type App struct {
	cfg            *config.Config
	log            *zap.Logger
	grpcServer     *grpc.Server
	grpcListener   net.Listener
	metricsServer  *http.Server
	tracingProvider *tracing.Provider
}

// New builds all dependencies and wires them together.
func New(cfg *config.Config) (*App, error) {
	mainLog, err := logger.New("main", cfg.LogLevel, cfg.LogFormat)
	if err != nil {
		return nil, fmt.Errorf("init main logger: %w", err)
	}

	clientLog, err := logger.New("client", cfg.LogLevel, cfg.LogFormat)
	if err != nil {
		return nil, fmt.Errorf("init client logger: %w", err)
	}

	repoLog, err := logger.New("repository", cfg.LogLevel, cfg.LogFormat)
	if err != nil {
		return nil, fmt.Errorf("init repository logger: %w", err)
	}

	serviceLog, err := logger.New("service", cfg.LogLevel, cfg.LogFormat)
	if err != nil {
		return nil, fmt.Errorf("init service logger: %w", err)
	}

	ctrlLog, err := logger.New("controller", cfg.LogLevel, cfg.LogFormat)
	if err != nil {
		return nil, fmt.Errorf("init controller logger: %w", err)
	}

	// --- tracing ---
	var tp *tracing.Provider
	if cfg.TracingEnabled {
		tp, err = tracing.NewProvider(context.Background(), cfg.TracingEndpoint)
		if err != nil {
			return nil, fmt.Errorf("init tracing: %w", err)
		}
		mainLog.Info("tracing enabled", zap.String("endpoint", cfg.TracingEndpoint))
	}

	// --- database ---
	db, err := postgresrepo.NewDB(cfg.DBDSN)
	if err != nil {
		return nil, fmt.Errorf("init database: %w", err)
	}

	if cfg.TracingEnabled {
		if err := db.Use(otelgorm.NewPlugin()); err != nil {
			return nil, fmt.Errorf("init otelgorm: %w", err)
		}
	}

	if err := postgresrepo.MigrateScheme(db); err != nil {
		return nil, fmt.Errorf("migrate schema: %w", err)
	}

	mainLog.Info("database ready")

	// --- DI ---
	grinexClient := grinex.NewClient(clientLog)
	repo := postgresrepo.NewRepository(db, repoLog)
	svc := svcrates.NewService(grinexClient, repo, serviceLog, cfg.FetchTimeout)
	grpcServer := grpcctrl.NewServer(svc, ctrlLog, cfg.TracingEnabled)

	grpcAddr := net.JoinHostPort(cfg.GRPCHost, cfg.GRPCPort)
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		return nil, fmt.Errorf("listen grpc (addr=%s): %w", grpcAddr, err)
	}

	metricsAddr := net.JoinHostPort(cfg.MetricsHost, cfg.MetricsPort)
	metricsMux := http.NewServeMux()
	metricsMux.Handle("/metrics", promhttp.Handler())
	metricsServer := &http.Server{Addr: metricsAddr, Handler: metricsMux}

	return &App{
		cfg:             cfg,
		log:             mainLog,
		grpcServer:      grpcServer,
		grpcListener:    lis,
		metricsServer:   metricsServer,
		tracingProvider: tp,
	}, nil
}

// Run starts both servers and blocks until a signal is received.
func (a *App) Run() error {
	defer a.log.Sync() //nolint:errcheck

	go func() {
		a.log.Info("metrics server starting", zap.String("addr", a.metricsServer.Addr))
		if err := a.metricsServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			a.log.Error("metrics server error", zap.Error(err))
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		a.log.Info("gRPC server starting", zap.String("addr", a.grpcListener.Addr().String()))
		if err := a.grpcServer.Serve(a.grpcListener); err != nil {
			errCh <- fmt.Errorf("grpc serve: %w", err)
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		a.log.Info("shutdown signal received, stopping gRPC server")
		a.grpcServer.GracefulStop()
		a.metricsServer.Close() //nolint:errcheck
		if a.tracingProvider != nil {
			a.tracingProvider.Shutdown(context.Background()) //nolint:errcheck
		}
		a.log.Info("gRPC server stopped")
	}

	return <-errCh
}
