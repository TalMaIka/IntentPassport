package handlers

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/intent-gate/services/secrets-broker/internal/metrics"
	"github.com/intent-gate/services/secrets-broker/internal/providers"
	"github.com/intent-gate/services/secrets-broker/internal/verifier"
	"github.com/rs/zerolog/log"
)

type SecretsHandler struct {
	verifier      *verifier.AttestationVerifier
	awsProvider   *providers.AWSSecretsProvider
	vaultProvider *providers.VaultProvider
}

type SecretResponse struct {
	SecretID     string `json:"secretId"`
	SecretString string `json:"secretString,omitempty"`
	VersionID    string `json:"versionId,omitempty"`
	ARN          string `json:"arn,omitempty"`
}

type ErrorResponse struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func NewSecretsHandler(v *verifier.AttestationVerifier, aws *providers.AWSSecretsProvider, vault *providers.VaultProvider) *SecretsHandler {
	return &SecretsHandler{
		verifier:      v,
		awsProvider:   aws,
		vaultProvider: vault,
	}
}

func (h *SecretsHandler) GetSecret(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	provider := vars["provider"]
	secretID := vars["secretId"]

	log.Info().
		Str("provider", provider).
		Str("secretId", secretID).
		Msg("Processing secret request")

	var secret *providers.SecretValue
	var err error

	switch provider {
	case "aws":
		secret, err = h.awsProvider.GetSecret(r.Context(), secretID)
	case "vault":
		if h.vaultProvider == nil {
			writeError(w, http.StatusBadRequest, "VAULT_NOT_CONFIGURED", "Vault provider is not configured")
			return
		}
		secret, err = h.vaultProvider.GetSecret(r.Context(), secretID)
	default:
		writeError(w, http.StatusBadRequest, "INVALID_PROVIDER", "Unsupported provider: "+provider)
		return
	}

	if err != nil {
		log.Error().Err(err).Str("secretId", secretID).Msg("Failed to get secret")
		metrics.SecretsErrors.WithLabelValues(provider, "get").Inc()
		writeError(w, http.StatusInternalServerError, "SECRET_FETCH_ERROR", "Failed to retrieve secret")
		return
	}

	metrics.SecretsGranted.WithLabelValues(provider).Inc()

	response := SecretResponse{
		SecretID:     secret.SecretID,
		SecretString: secret.SecretString,
		VersionID:    secret.VersionID,
		ARN:          secret.ARN,
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *SecretsHandler) PutSecret(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	provider := vars["provider"]
	secretID := vars["secretId"]

	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_BODY", "Failed to read request body")
		return
	}

	var payload struct {
		SecretString string `json:"secretString"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON payload")
		return
	}

	log.Info().
		Str("provider", provider).
		Str("secretId", secretID).
		Msg("Processing secret update")

	switch provider {
	case "aws":
		err = h.awsProvider.PutSecret(r.Context(), secretID, payload.SecretString)
	case "vault":
		if h.vaultProvider == nil {
			writeError(w, http.StatusBadRequest, "VAULT_NOT_CONFIGURED", "Vault provider is not configured")
			return
		}
		err = h.vaultProvider.PutSecret(r.Context(), secretID, payload.SecretString)
	default:
		writeError(w, http.StatusBadRequest, "INVALID_PROVIDER", "Unsupported provider: "+provider)
		return
	}

	if err != nil {
		log.Error().Err(err).Str("secretId", secretID).Msg("Failed to put secret")
		metrics.SecretsErrors.WithLabelValues(provider, "put").Inc()
		writeError(w, http.StatusInternalServerError, "SECRET_UPDATE_ERROR", "Failed to update secret")
		return
	}

	writeJSON(w, http.StatusOK, map[string]bool{"success": true})
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}

func ReadyHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	resp := ErrorResponse{}
	resp.Error.Code = code
	resp.Error.Message = message
	writeJSON(w, status, resp)
}
