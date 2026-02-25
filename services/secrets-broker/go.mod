module github.com/intent-gate/services/secrets-broker

go 1.22

require (
	github.com/aws/aws-sdk-go-v2 v1.32.7
	github.com/aws/aws-sdk-go-v2/config v1.28.7
	github.com/aws/aws-sdk-go-v2/service/secretsmanager v1.34.8
	github.com/aws/aws-sdk-go-v2/service/sts v1.33.3
	github.com/go-redis/redis/v8 v8.11.5
	github.com/golang-jwt/jwt/v5 v5.2.1
	github.com/gorilla/mux v1.8.1
	github.com/hashicorp/vault-client-go v0.4.3
	github.com/prometheus/client_golang v1.20.5
	github.com/rs/zerolog v1.33.0
)
