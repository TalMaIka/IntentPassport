package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/intent-gate/services/dit-store/internal/config"
	"github.com/intent-gate/services/dit-store/internal/grpc"
	"github.com/intent-gate/services/dit-store/internal/metrics"
	"github.com/intent-gate/services/dit-store/internal/store"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	level, err := zerolog.ParseLevel(cfg.LogLevel)
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)

	log.Info().
		Str("service", cfg.ServiceName).
		Str("env", cfg.Environment).
		Msg("Starting Intent Gate DIT Store Service")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go metrics.StartServer(cfg.MetricsPort)

	ditStore, err := store.NewDITStore(ctx, cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create DIT store")
	}
	defer ditStore.Close()

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		log.Fatal().Err(err).Str("addr", cfg.GRPCAddr).Msg("Failed to listen")
	}

	grpcServer := grpc.NewServer(ditStore)

	go func() {
		log.Info().Str("addr", cfg.GRPCAddr).Msg("Starting gRPC server")
		if err := grpcServer.Serve(lis); err != nil {
			log.Error().Err(err).Msg("gRPC server error")
			cancel()
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	log.Info().Msg("Shutdown signal received, stopping...")
	grpcServer.GracefulStop()
	cancel()

	log.Info().Msg("DIT Store service stopped")
}
