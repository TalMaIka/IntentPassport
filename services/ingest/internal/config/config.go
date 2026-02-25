package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	ServiceName string
	Environment string
	LogLevel    string

	KafkaBrokers    []string
	KafkaGroupID    string
	KafkaTopic      string
	KafkaAutoCommit bool

	RedisHost     string
	RedisPort     int
	RedisPassword string
	RedisDB       int

	DITStoreGRPCAddr string
	PSimGRPCAddr     string

	MetricsPort int
}

func Load() (*Config, error) {
	return &Config{
		ServiceName: getEnvOrDefault("SERVICE_NAME", "intent-gate-ingest"),
		Environment: getEnvOrDefault("ENVIRONMENT", "development"),
		LogLevel:    getEnvOrDefault("LOG_LEVEL", "info"),

		KafkaBrokers:    strings.Split(getEnvOrDefault("KAFKA_BROKERS", "localhost:9092"), ","),
		KafkaGroupID:    getEnvOrDefault("KAFKA_GROUP_ID", "intent-gate-ingest"),
		KafkaTopic:      getEnvOrDefault("KAFKA_TOPIC", "telemetry-events"),
		KafkaAutoCommit: getEnvOrDefault("KAFKA_AUTO_COMMIT", "false") == "true",

		RedisHost:     getEnvOrDefault("REDIS_HOST", "localhost"),
		RedisPort:     getEnvAsInt("REDIS_PORT", 6379),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		RedisDB:       getEnvAsInt("REDIS_DB", 0),

		DITStoreGRPCAddr: getEnvOrDefault("DIT_STORE_GRPC_ADDR", "localhost:50051"),
		PSimGRPCAddr:     getEnvOrDefault("PSIM_GRPC_ADDR", "localhost:50052"),

		MetricsPort: getEnvAsInt("METRICS_PORT", 9090),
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
