package config

import (
	"os"
	"strconv"
)

type Config struct {
	ServiceName string
	Environment string
	LogLevel    string

	ListenAddr  string
	MetricsPort int

	RedisHost     string
	RedisPort     int
	RedisPassword string
	RedisDB       int

	AttestationServiceURL string
	IssuerDID             string

	AWSRegion string

	VaultEnabled bool
	VaultAddr    string
	VaultToken   string

	DefaultTTLSeconds int
	MaxTTLSeconds     int
}

func Load() (*Config, error) {
	return &Config{
		ServiceName: getEnvOrDefault("SERVICE_NAME", "intent-gate-secrets-broker"),
		Environment: getEnvOrDefault("ENVIRONMENT", "development"),
		LogLevel:    getEnvOrDefault("LOG_LEVEL", "info"),

		ListenAddr:  getEnvOrDefault("LISTEN_ADDR", ":8082"),
		MetricsPort: getEnvAsInt("METRICS_PORT", 9093),

		RedisHost:     getEnvOrDefault("REDIS_HOST", "localhost"),
		RedisPort:     getEnvAsInt("REDIS_PORT", 6379),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		RedisDB:       getEnvAsInt("REDIS_DB", 0),

		AttestationServiceURL: getEnvOrDefault("ATTESTATION_SERVICE_URL", "http://localhost:8081"),
		IssuerDID:             getEnvOrDefault("ISSUER_DID", "did:intent:issuer:local-dev"),

		AWSRegion: getEnvOrDefault("AWS_REGION", "us-east-1"),

		VaultEnabled: getEnvOrDefault("VAULT_ENABLED", "false") == "true",
		VaultAddr:    getEnvOrDefault("VAULT_ADDR", "http://localhost:8200"),
		VaultToken:   os.Getenv("VAULT_TOKEN"),

		DefaultTTLSeconds: getEnvAsInt("DEFAULT_TTL_SECONDS", 60),
		MaxTTLSeconds:     getEnvAsInt("MAX_TTL_SECONDS", 3600),
	}, nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
