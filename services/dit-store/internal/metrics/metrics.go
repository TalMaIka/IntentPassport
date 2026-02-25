package metrics

import (
	"fmt"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog/log"
)

var (
	DITOperations = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "intent_gate_dit_operations_total",
		Help: "Total number of DIT operations by type",
	}, []string{"operation"})

	DITOperationDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "intent_gate_dit_operation_duration_seconds",
		Help:    "Duration of DIT operations in seconds",
		Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5},
	}, []string{"operation"})

	CacheHits = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "intent_gate_dit_cache_hits_total",
		Help: "Total number of cache hits",
	})

	CacheMisses = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "intent_gate_dit_cache_misses_total",
		Help: "Total number of cache misses",
	})

	AttestationsStored = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "intent_gate_attestations_stored_total",
		Help: "Total number of attestations stored",
	})

	AttestationsRevoked = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "intent_gate_attestations_revoked_total",
		Help: "Total number of attestations revoked",
	})
)

func init() {
	prometheus.MustRegister(DITOperations)
	prometheus.MustRegister(DITOperationDuration)
	prometheus.MustRegister(CacheHits)
	prometheus.MustRegister(CacheMisses)
	prometheus.MustRegister(AttestationsStored)
	prometheus.MustRegister(AttestationsRevoked)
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
