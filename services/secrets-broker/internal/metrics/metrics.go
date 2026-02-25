package metrics

import (
	"fmt"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog/log"
)

var (
	SecretsRequests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "intent_gate_secrets_requests_total",
		Help: "Total number of secret requests by provider and operation",
	}, []string{"provider", "operation"})

	SecretsGranted = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "intent_gate_secrets_granted_total",
		Help: "Total number of secrets granted by provider",
	}, []string{"provider"})

	SecretsErrors = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "intent_gate_secrets_errors_total",
		Help: "Total number of secret errors by provider and operation",
	}, []string{"provider", "operation"})

	AttestationVerified = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "intent_gate_attestation_verified_total",
		Help: "Total number of attestations verified successfully",
	})

	AttestationDenied = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "intent_gate_attestation_denied_total",
		Help: "Total number of attestations denied",
	})

	RequestDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "intent_gate_secrets_broker_request_duration_seconds",
		Help:    "Duration of requests in seconds",
		Buckets: []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5},
	}, []string{"method", "path"})
)

func init() {
	prometheus.MustRegister(SecretsRequests)
	prometheus.MustRegister(SecretsGranted)
	prometheus.MustRegister(SecretsErrors)
	prometheus.MustRegister(AttestationVerified)
	prometheus.MustRegister(AttestationDenied)
	prometheus.MustRegister(RequestDuration)
}

func StartServer(port int) {
	http.Handle("/metrics", promhttp.Handler())
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	addr := fmt.Sprintf(":%d", port)
	log.Info().Str("addr", addr).Msg("Starting metrics server")
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal().Err(err).Msg("Metrics server failed")
	}
}
