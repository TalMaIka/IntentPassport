package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/intent-gate/collectors/k8s-sidecar/internal/config"
	"github.com/intent-gate/collectors/k8s-sidecar/internal/collector"
	"github.com/intent-gate/collectors/k8s-sidecar/internal/emitter"
	"github.com/intent-gate/collectors/k8s-sidecar/internal/webhook"
	"github.com/prometheus/client_golang/prometheus/promhttp"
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
		Str("mode", cfg.Mode).
		Str("podName", cfg.PodName).
		Str("namespace", cfg.Namespace).
		Msg("Starting Intent Gate K8s Collector")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	telemetryEmitter, err := emitter.NewKafkaEmitter(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create telemetry emitter")
	}
	defer telemetryEmitter.Close()

	if cfg.Mode == "webhook" {
		runWebhookServer(ctx, cfg)
	} else {
		runSidecar(ctx, cfg, telemetryEmitter)
	}
}

func runWebhookServer(ctx context.Context, cfg *config.Config) {
	webhookHandler := webhook.NewMutatingWebhook(cfg)

	mux := http.NewServeMux()
	mux.HandleFunc("/mutate", webhookHandler.Handle)
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/ready", readyHandler)
	mux.Handle("/metrics", promhttp.Handler())

	server := &http.Server{
		Addr:         cfg.WebhookAddr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		log.Info().Str("addr", cfg.WebhookAddr).Msg("Starting webhook server")
		var err error
		if cfg.TLSCertFile != "" && cfg.TLSKeyFile != "" {
			err = server.ListenAndServeTLS(cfg.TLSCertFile, cfg.TLSKeyFile)
		} else {
			err = server.ListenAndServe()
		}
		if err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Webhook server failed")
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Info().Msg("Shutting down webhook server")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()
	server.Shutdown(shutdownCtx)
}

func runSidecar(ctx context.Context, cfg *config.Config, em *emitter.KafkaEmitter) {
	col := collector.NewPodCollector(cfg, em)

	go col.Start(ctx)

	go func() {
		mux := http.NewServeMux()
		mux.HandleFunc("/health", healthHandler)
		mux.HandleFunc("/ready", readyHandler)
		mux.Handle("/metrics", promhttp.Handler())

		addr := fmt.Sprintf(":%d", cfg.MetricsPort)
		log.Info().Str("addr", addr).Msg("Starting metrics server")
		http.ListenAndServe(addr, mux)
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Info().Msg("Shutting down sidecar")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

func readyHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ready"})
}
