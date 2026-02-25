module github.com/intent-gate/collectors/k8s-sidecar

go 1.22

require (
	github.com/confluentinc/confluent-kafka-go/v2 v2.6.1
	github.com/google/uuid v1.6.0
	github.com/prometheus/client_golang v1.20.5
	github.com/rs/zerolog v1.33.0
	k8s.io/api v0.32.0
	k8s.io/apimachinery v0.32.0
	k8s.io/client-go v0.32.0
)
