package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/intent-gate/services/secrets-broker/internal/config"
	"github.com/intent-gate/services/secrets-broker/internal/handlers"
	"github.com/intent-gate/services/secrets-broker/internal/metrics"
	"github.com/intent-gate/services/secrets-broker/internal/middleware"
	"github.com/intent-gate/services/secrets-broker/internal/providers"
	"github.com/intent-gate/services/secrets-broker/internal/verifier"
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
		Msg("Starting Intent Gate Secrets Broker")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go metrics.StartServer(cfg.MetricsPort)

	attestationVerifier, err := verifier.NewAttestationVerifier(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create attestation verifier")
	}

	awsProvider, err := providers.NewAWSSecretsProvider(ctx, cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create AWS secrets provider")
	}

	var vaultProvider *providers.VaultProvider
	if cfg.VaultEnabled {
		vaultProvider, err = providers.NewVaultProvider(cfg)
		if err != nil {
			log.Warn().Err(err).Msg("Failed to create Vault provider, continuing without it")
		}
	}

	handler := handlers.NewSecretsHandler(attestationVerifier, awsProvider, vaultProvider)

	r := mux.NewRouter()
	r.Use(middleware.Logging)
	r.Use(middleware.Recovery)

	r.HandleFunc("/health", handlers.HealthHandler).Methods("GET")
	r.HandleFunc("/ready", handlers.ReadyHandler).Methods("GET")

	api := r.PathPrefix("/api/v1").Subrouter()
	api.Use(middleware.AttestationRequired(attestationVerifier))

	api.HandleFunc("/secrets/{provider}/{secretId:.*}", handler.GetSecret).Methods("GET")
	api.HandleFunc("/secrets/{provider}/{secretId:.*}", handler.PutSecret).Methods("PUT")

	srv := &http.Server{
		Addr:         cfg.ListenAddr,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info().Str("addr", cfg.ListenAddr).Msg("Starting HTTP server")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("HTTP server failed")
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	log.Info().Msg("Shutdown signal received, stopping...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("HTTP server shutdown error")
	}

	cancel()
	log.Info().Msg("Secrets broker stopped")
}
