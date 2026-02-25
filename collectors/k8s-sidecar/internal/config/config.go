package config

import (
	"os"
	"strconv"
)

type Config struct {
	Mode        string
	LogLevel    string
	MetricsPort int

	PodName        string
	Namespace      string
	ServiceAccount string
	NodeName       string

	KafkaBrokers string
	KafkaTopic   string

	WebhookAddr    string
	TLSCertFile    string
	TLSKeyFile     string
	SidecarImage   string
	InjectLabel    string
}

func Load() (*Config, error) {
	return &Config{
		Mode:        getEnvOrDefault("MODE", "sidecar"),
		LogLevel:    getEnvOrDefault("LOG_LEVEL", "info"),
		MetricsPort: getEnvAsInt("METRICS_PORT", 9094),

		PodName:        os.Getenv("POD_NAME"),
		Namespace:      getEnvOrDefault("NAMESPACE", "default"),
		ServiceAccount: os.Getenv("SERVICE_ACCOUNT"),
		NodeName:       os.Getenv("NODE_NAME"),

		KafkaBrokers: getEnvOrDefault("KAFKA_BROKERS", "localhost:9092"),
		KafkaTopic:   getEnvOrDefault("KAFKA_TOPIC", "telemetry-events"),

		WebhookAddr:  getEnvOrDefault("WEBHOOK_ADDR", ":8443"),
		TLSCertFile:  os.Getenv("TLS_CERT_FILE"),
		TLSKeyFile:   os.Getenv("TLS_KEY_FILE"),
		SidecarImage: getEnvOrDefault("SIDECAR_IMAGE", "intent-gate/k8s-sidecar:latest"),
		InjectLabel:  getEnvOrDefault("INJECT_LABEL", "intent-gate.io/inject"),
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
