# Intent Gate: Real-Time Intent Attestation Platform

Intent Gate is an event-driven platform that creates lightweight Digital Identity Twins for machines/agents, runs fast predictive simulations to forecast immediate intent, issues short-lived cryptographic Intent Attestations (W3C Verifiable Credential style), and exposes enforcement APIs for just-in-time, just-enough access control.

## Architecture

```
┌─────────────────┐     ┌─────────────────┐
│  Jenkins Plugin │     │   K8s Sidecar   │
└────────┬────────┘     └────────┬────────┘
         │                       │
         └───────────┬───────────┘
                     ▼
            ┌────────────────┐
            │     Kafka      │
            └────────┬───────┘
                     ▼
            ┌────────────────┐
            │ Ingest Service │
            └────────┬───────┘
                     │
         ┌───────────┼───────────┐
         ▼           ▼           ▼
┌─────────────┐ ┌─────────┐ ┌─────────────┐
│  DIT Store  │ │  PSim   │ │ Attestation │
│ Redis+CRDB  │ │ Engine  │ │   Service   │
└─────────────┘ └─────────┘ └──────┬──────┘
                                   │
                           ┌───────┴───────┐
                           ▼               ▼
                    ┌─────────────┐  ┌──────────┐
                    │   Secrets   │  │Dashboard │
                    │   Broker    │  │    UI    │
                    └─────────────┘  └──────────┘
```

## Components

- **Collectors**: Jenkins plugin and K8s sidecar for telemetry collection
- **Ingest Service**: Kafka consumer for event processing (Go)
- **DIT Store**: Digital Identity Twin storage with Redis cache and CockroachDB persistence (Go)
- **PSim Engine**: Predictive Simulation with rule engine and ML inference (Python)
- **Attestation Service**: W3C VC issuance with KMS signing (Node.js)
- **Secrets Broker**: Enforcement connector for AWS Secrets Manager and Vault (Go)
- **Dashboard**: React UI for monitoring and explainability

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Node.js 22+
- Go 1.22+
- Python 3.12+

### Local Development

1. Start infrastructure services:

```bash
cd deploy/docker
docker-compose up -d kafka redis cockroachdb
```

2. Start the services:

```bash
docker-compose up -d
```

3. Access the dashboard at http://localhost:3000

### API Usage

Request an attestation:

```bash
curl -X POST http://localhost:8081/api/v1/attest \
  -H "Content-Type: application/json" \
  -d '{
    "subjectDid": "did:intent:job:jenkins-build-42",
    "predictedIntent": {
      "action": "read",
      "resources": ["arn:aws:secretsmanager:us-east-1:123:secret/db-creds"],
      "confidence": 0.94
    }
  }'
```

Access a secret with attestation:

```bash
curl http://localhost:8082/api/v1/secrets/aws/my-secret \
  -H "Authorization: Bearer <JWT_FROM_ATTESTATION>"
```

## Configuration

See `deploy/docker/.env.example` for all configuration options.

### Key Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `KAFKA_BROKERS` | Kafka broker addresses | localhost:9092 |
| `REDIS_HOST` | Redis host | localhost |
| `DATABASE_URL` | CockroachDB connection string | postgresql://... |
| `ISSUER_DID` | Attestation issuer DID | did:intent:issuer:local-dev |
| `DEFAULT_TTL_SECONDS` | Default attestation TTL | 60 |
| `KMS_KEY_ID` | AWS KMS key for signing | alias/intent-gate-signing |

## Deployment

### Kubernetes

```bash
kubectl apply -f deploy/k8s/namespace.yaml
kubectl apply -f deploy/k8s/configmap.yaml
kubectl apply -f deploy/k8s/secrets.yaml
kubectl apply -f deploy/k8s/
```

### Terraform (AWS)

```bash
cd deploy/terraform
terraform init
terraform plan -var="environment=prod"
terraform apply -var="environment=prod"
```

## Schema Definitions

- DIT Schema: `libs/dit-schema/schema.json`
- Attestation Schema: `libs/dit-schema/attestation.json`
- Telemetry Events: `libs/dit-schema/telemetry.json`
- API Specification: `docs/api/openapi.yaml`

## MVP Success Metrics

- % reduction in high-privilege credential grants (target: 40-60%)
- False positive rate ≤5% for blocking decisions
- Latency P95 for decision ≤500ms
- SOC/Dev adoption (NPS > 6 in pilot)

## Documentation

- **[Quick Start Guide](docs/QUICKSTART.md)** - Get running in 15 minutes
- **[Implementation Guide](docs/IMPLEMENTATION_GUIDE.md)** - Complete enterprise deployment guide
- **[Deployment Scenarios](docs/DEPLOYMENT_SCENARIOS.md)** - Choose the right deployment for your organization
- **[API Reference](docs/api/openapi.yaml)** - OpenAPI specification

## License

Proprietary - All rights reserved
