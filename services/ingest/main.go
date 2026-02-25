package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/intent-gate/services/ingest/internal/config"
	"github.com/intent-gate/services/ingest/internal/consumer"
	"github.com/intent-gate/services/ingest/internal/metrics"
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
		Msg("Starting Intent Gate Ingest Service")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go metrics.StartServer(cfg.MetricsPort)

	kafkaConsumer, err := consumer.NewKafkaConsumer(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create Kafka consumer")
	}
	defer kafkaConsumer.Close()

	go func() {
		if err := kafkaConsumer.Start(ctx); err != nil {
			log.Error().Err(err).Msg("Kafka consumer error")
			cancel()
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	log.Info().Msg("Shutdown signal received, stopping...")
	cancel()

	log.Info().Msg("Ingest service stopped")
}
