package config

import (
	"os"
	"strconv"
)

type Config struct {
	ServiceName string
	Environment string
	LogLevel    string

	GRPCAddr string

	RedisHost     string
	RedisPort     int
	RedisPassword string
	RedisDB       int

	DatabaseURL     string
	MaxDBConnections int

	MetricsPort int

	DITTTLSeconds int
}

func Load() (*Config, error) {
	return &Config{
		ServiceName: getEnvOrDefault("SERVICE_NAME", "intent-gate-dit-store"),
		Environment: getEnvOrDefault("ENVIRONMENT", "development"),
		LogLevel:    getEnvOrDefault("LOG_LEVEL", "info"),

		GRPCAddr: getEnvOrDefault("GRPC_ADDR", ":50051"),

		RedisHost:     getEnvOrDefault("REDIS_HOST", "localhost"),
		RedisPort:     getEnvAsInt("REDIS_PORT", 6379),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		RedisDB:       getEnvAsInt("REDIS_DB", 0),

		DatabaseURL:      getEnvOrDefault("DATABASE_URL", "postgresql://localhost:26257/intentgate?sslmode=disable"),
		MaxDBConnections: getEnvAsInt("MAX_DB_CONNECTIONS", 10),

		MetricsPort: getEnvAsInt("METRICS_PORT", 9091),

		DITTTLSeconds: getEnvAsInt("DIT_TTL_SECONDS", 86400),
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
