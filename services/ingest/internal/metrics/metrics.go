package metrics

import (
	"fmt"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog/log"
)

var (
	IngestEventsReceived = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "intent_gate_ingest_events_received_total",
		Help: "Total number of telemetry events received",
	})

	IngestEventsProcessed = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "intent_gate_ingest_events_processed_total",
		Help: "Total number of telemetry events successfully processed",
	})

	IngestErrors = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "intent_gate_ingest_errors_total",
		Help: "Total number of errors by type",
	}, []string{"type"})

	IngestProcessingDuration = prometheus.NewHistogram(prometheus.HistogramOpts{
		Name:    "intent_gate_ingest_processing_duration_seconds",
		Help:    "Duration of event processing in seconds",
		Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0},
	})

	SecretRequestsForwarded = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "intent_gate_ingest_secret_requests_forwarded_total",
		Help: "Total number of secret requests forwarded to PSim",
	})

	DITUpdates = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "intent_gate_ingest_dit_updates_total",
		Help: "Total number of DIT updates",
	})
)

func init() {
	prometheus.MustRegister(IngestEventsReceived)
	prometheus.MustRegister(IngestEventsProcessed)
	prometheus.MustRegister(IngestErrors)
	prometheus.MustRegister(IngestProcessingDuration)
	prometheus.MustRegister(SecretRequestsForwarded)
	prometheus.MustRegister(DITUpdates)
}

func StartServer(port int) {
	http.Handle("/metrics", promhttp.Handler())
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	http.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	addr := fmt.Sprintf(":%d", port)
	log.Info().Str("addr", addr).Msg("Starting metrics server")
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal().Err(err).Msg("Metrics server failed")
	}
}
