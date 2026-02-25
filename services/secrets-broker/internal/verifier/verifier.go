package verifier

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/intent-gate/services/secrets-broker/internal/config"
	"github.com/rs/zerolog/log"
)

type AttestationVerifier struct {
	issuerDID             string
	attestationServiceURL string
}

type VerificationResult struct {
	Valid              bool
	Expired            bool
	Revoked            bool
	SubjectDID         string
	PredictedAction    string
	Confidence         float64
	GrantedPermissions []string
	Resources          []string
	ExpiresAt          time.Time
	Errors             []string
}

type JWTHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
	Kid string `json:"kid"`
}

type JWTPayload struct {
	Iss string                 `json:"iss"`
	Sub string                 `json:"sub"`
	Jti string                 `json:"jti"`
	Nbf int64                  `json:"nbf"`
	Exp int64                  `json:"exp"`
	Iat int64                  `json:"iat"`
	VC  map[string]interface{} `json:"vc"`
}

func NewAttestationVerifier(cfg *config.Config) (*AttestationVerifier, error) {
	return &AttestationVerifier{
		issuerDID:             cfg.IssuerDID,
		attestationServiceURL: cfg.AttestationServiceURL,
	}, nil
}

func (v *AttestationVerifier) Verify(token string, resource string, requiredPermissions []string) (*VerificationResult, error) {
	result := &VerificationResult{
		Valid:   false,
		Errors:  []string{},
	}

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		result.Errors = append(result.Errors, "Invalid JWT format")
		return result, nil
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		result.Errors = append(result.Errors, "Failed to decode JWT header")
		return result, nil
	}

	var header JWTHeader
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		result.Errors = append(result.Errors, "Failed to parse JWT header")
		return result, nil
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		result.Errors = append(result.Errors, "Failed to decode JWT payload")
		return result, nil
	}

	var payload JWTPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		result.Errors = append(result.Errors, "Failed to parse JWT payload")
		return result, nil
	}

	if payload.Iss != v.issuerDID {
		result.Errors = append(result.Errors, fmt.Sprintf("Invalid issuer: expected %s, got %s", v.issuerDID, payload.Iss))
	}

	now := time.Now().Unix()
	if payload.Nbf > now {
		result.Errors = append(result.Errors, "Token not yet valid")
	}

	if payload.Exp < now {
		result.Expired = true
		result.Errors = append(result.Errors, "Token has expired")
	}

	result.ExpiresAt = time.Unix(payload.Exp, 0)
	result.SubjectDID = payload.Sub

	vc := payload.VC
	if vc == nil {
		result.Errors = append(result.Errors, "Missing verifiable credential")
		return result, nil
	}

	credSubject, ok := vc["credentialSubject"].(map[string]interface{})
	if !ok {
		result.Errors = append(result.Errors, "Invalid credential subject")
		return result, nil
	}

	if predictedIntent, ok := credSubject["predictedIntent"].(map[string]interface{}); ok {
		result.PredictedAction = getString(predictedIntent, "action")
		result.Confidence = getFloat(predictedIntent, "confidence")
		result.Resources = getStringSlice(predictedIntent, "resources")
	}

	if scope, ok := credSubject["scope"].(map[string]interface{}); ok {
		result.GrantedPermissions = getStringSlice(scope, "permissions")
	}

	if len(requiredPermissions) > 0 {
		for _, required := range requiredPermissions {
			found := false
			for _, granted := range result.GrantedPermissions {
				if granted == required || granted == "*" || strings.HasSuffix(granted, ":*") {
					found = true
					break
				}
			}
			if !found {
				result.Errors = append(result.Errors, fmt.Sprintf("Missing required permission: %s", required))
			}
		}
	}

	if len(result.Resources) > 0 && resource != "" {
		resourceMatch := false
		for _, r := range result.Resources {
			if r == "*" || resource == r || strings.HasPrefix(resource, r) {
				resourceMatch = true
				break
			}
		}
		if !resourceMatch {
			result.Errors = append(result.Errors, fmt.Sprintf("Resource not covered: %s", resource))
		}
	}

	result.Valid = len(result.Errors) == 0

	log.Debug().
		Bool("valid", result.Valid).
		Str("subject", result.SubjectDID).
		Str("action", result.PredictedAction).
		Float64("confidence", result.Confidence).
		Strs("errors", result.Errors).
		Msg("Attestation verification complete")

	return result, nil
}

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getFloat(m map[string]interface{}, key string) float64 {
	if v, ok := m[key].(float64); ok {
		return v
	}
	return 0
}

func getStringSlice(m map[string]interface{}, key string) []string {
	if v, ok := m[key].([]interface{}); ok {
		result := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				result = append(result, s)
			}
		}
		return result
	}
	return nil
}
