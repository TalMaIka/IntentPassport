package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/intent-gate/services/secrets-broker/internal/metrics"
	"github.com/intent-gate/services/secrets-broker/internal/verifier"
	"github.com/rs/zerolog/log"
)

type contextKey string

const (
	AttestationContextKey contextKey = "attestation"
)

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(wrapped, r)

		log.Info().
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Int("status", wrapped.statusCode).
			Dur("duration", time.Since(start)).
			Msg("Request completed")
	})
}

func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Error().Interface("panic", err).Msg("Panic recovered")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(map[string]interface{}{
					"error": map[string]string{
						"code":    "INTERNAL_ERROR",
						"message": "Internal server error",
					},
				})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func AttestationRequired(v *verifier.AttestationVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				metrics.AttestationDenied.Inc()
				writeErrorResponse(w, http.StatusUnauthorized, "MISSING_ATTESTATION", "Authorization header required")
				return
			}

			token := strings.TrimPrefix(authHeader, "Bearer ")
			if token == authHeader {
				metrics.AttestationDenied.Inc()
				writeErrorResponse(w, http.StatusUnauthorized, "INVALID_AUTH_FORMAT", "Bearer token required")
				return
			}

			resource := r.URL.Path
			requiredPermissions := getRequiredPermissions(r.Method)

			result, err := v.Verify(token, resource, requiredPermissions)
			if err != nil {
				log.Error().Err(err).Msg("Attestation verification error")
				metrics.AttestationDenied.Inc()
				writeErrorResponse(w, http.StatusInternalServerError, "VERIFICATION_ERROR", "Failed to verify attestation")
				return
			}

			if !result.Valid {
				log.Warn().
					Strs("errors", result.Errors).
					Str("subject", result.SubjectDID).
					Bool("expired", result.Expired).
					Bool("revoked", result.Revoked).
					Msg("Attestation verification failed")

				metrics.AttestationDenied.Inc()

				if result.Expired {
					writeErrorResponse(w, http.StatusUnauthorized, "ATTESTATION_EXPIRED", "Attestation has expired")
				} else if result.Revoked {
					writeErrorResponse(w, http.StatusUnauthorized, "ATTESTATION_REVOKED", "Attestation has been revoked")
				} else {
					writeErrorResponse(w, http.StatusForbidden, "ATTESTATION_INVALID", strings.Join(result.Errors, "; "))
				}
				return
			}

			metrics.AttestationVerified.Inc()

			ctx := context.WithValue(r.Context(), AttestationContextKey, result)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func getRequiredPermissions(method string) []string {
	switch method {
	case "GET":
		return []string{"secretsmanager:GetSecretValue"}
	case "PUT", "POST":
		return []string{"secretsmanager:PutSecretValue"}
	case "DELETE":
		return []string{"secretsmanager:DeleteSecret"}
	default:
		return []string{}
	}
}

func writeErrorResponse(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
