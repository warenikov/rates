package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"github.com/warenikov/rates/internal/client/grinex"
	"github.com/warenikov/rates/internal/config"
	grpcctrl "github.com/warenikov/rates/internal/controller/grpc"
	"github.com/warenikov/rates/internal/logger"
	postgresrepo "github.com/warenikov/rates/internal/repository/postgres"
	svcrates "github.com/warenikov/rates/internal/service/rates"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// --- loggers ---
	mainLog, err := logger.New("main", cfg.LogLevel, cfg.LogFormat)
	if err != nil {
		return fmt.Errorf("init main logger: %w", err)
	}
	defer mainLog.Sync() //nolint:errcheck

	clientLog, err := logger.New("client", cfg.LogLevel, cfg.LogFormat)
	if err != nil {
		return fmt.Errorf("init client logger: %w", err)
	}
	defer clientLog.Sync() //nolint:errcheck

	repoLog, err := logger.New("repository", cfg.LogLevel, cfg.LogFormat)
	if err != nil {
		return fmt.Errorf("init repository logger: %w", err)
	}
	defer repoLog.Sync() //nolint:errcheck

	serviceLog, err := logger.New("service", cfg.LogLevel, cfg.LogFormat)
	if err != nil {
		return fmt.Errorf("init service logger: %w", err)
	}
	defer serviceLog.Sync() //nolint:errcheck

	ctrlLog, err := logger.New("controller", cfg.LogLevel, cfg.LogFormat)
	if err != nil {
		return fmt.Errorf("init controller logger: %w", err)
	}
	defer ctrlLog.Sync() //nolint:errcheck

	// --- database ---
	db, err := postgresrepo.NewDB(cfg.DBDSN)
	if err != nil {
		return fmt.Errorf("init database: %w", err)
	}

	if err := postgresrepo.MigrateScheme(db); err != nil {
		return fmt.Errorf("migrate schema: %w", err)
	}

	mainLog.Info("database ready")

	// --- DI ---
	grinexClient := grinex.NewClient(clientLog)
	repo := postgresrepo.NewRepository(db, repoLog)
	svc := svcrates.NewService(grinexClient, repo, serviceLog, cfg.FetchTimeout)
	grpcServer := grpcctrl.NewServer(svc, ctrlLog)

	// --- listener ---
	addr := net.JoinHostPort(cfg.GRPCHost, cfg.GRPCPort)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen (addr=%s): %w", addr, err)
	}

	// --- graceful shutdown ---
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		mainLog.Info("gRPC server starting", zap.String("addr", addr))
		if err := grpcServer.Serve(lis); err != nil {
			errCh <- fmt.Errorf("grpc serve: %w", err)
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		mainLog.Info("shutdown signal received, stopping gRPC server")
		grpcServer.GracefulStop()
		mainLog.Info("gRPC server stopped")
	}

	return <-errCh
}
