# Intent Gate Quick Start Guide

Get Intent Gate running in 15 minutes with this step-by-step guide.

---

## Prerequisites

| Requirement | Version | Check Command |
|-------------|---------|---------------|
| Docker | 24+ | `docker --version` |
| Docker Compose | v2+ | `docker compose version` |
| curl | any | `curl --version` |

---

## Step 1: Download and Configure

```bash
# Clone the repository
git clone https://github.com/your-org/intent-gate.git
cd intent-gate

# Copy example configuration
cp deploy/docker/.env.example deploy/docker/.env
```

No configuration changes needed for local testing.

---

## Step 2: Start the Platform

```bash
cd deploy/docker

# Start all services
docker compose up -d

# Wait for services to be healthy (~60 seconds)
sleep 60

# Verify everything is running
docker compose ps
```

**Expected output**:

```
NAME                      STATUS
intent-gate-kafka         running (healthy)
intent-gate-redis         running (healthy)
intent-gate-cockroachdb   running (healthy)
intent-gate-ingest        running
intent-gate-dit-store     running
intent-gate-psim          running
intent-gate-attestation   running (healthy)
intent-gate-secrets-broker running (healthy)
intent-gate-dashboard     running
```

---

## Step 3: Access the Dashboard

Open your browser to: **http://localhost:3000**

You'll see the Intent Gate dashboard with:
- Overview statistics
- Attestation trends
- Recent attestations
- Digital Identity Twin explorer

---

## Step 4: Create Your First Attestation

### 4.1 Simulate a CI Job Telemetry Event

```bash
# Send a telemetry event simulating a Jenkins job starting
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "eventId": "evt-001",
    "timestamp": "'$(date -u +%Y-%m-%dT%H:%M:%SZ)'",
    "source": {
      "type": "jenkins-job",
      "identifier": "my-company/deploy-pipeline",
      "environment": "production"
    },
    "context": {
      "pipelineName": "deploy-pipeline",
      "triggerUser": "developer@company.com",
      "codeHash": "abc123def456",
      "repository": "https://github.com/my-company/app"
    },
    "action": {
      "type": "build-start",
      "details": {
        "buildNumber": "42"
      }
    }
  }'
```

### 4.2 Request an Intent Attestation

```bash
# Request attestation for a secret read operation
curl -X POST http://localhost:8081/api/v1/attest \
  -H "Content-Type: application/json" \
  -d '{
    "subjectDid": "did:intent:job:my-company-deploy-pipeline",
    "predictedIntent": {
      "action": "read",
      "resources": ["arn:aws:secretsmanager:us-east-1:123456789:secret/db-credentials"],
      "confidence": 0.92
    },
    "scope": {
      "permissions": ["secretsmanager:GetSecretValue"],
      "resources": ["arn:aws:secretsmanager:us-east-1:123456789:secret/db-credentials"],
      "ttlSeconds": 60
    }
  }' | jq .
```

**Expected response**:

```json
{
  "id": "urn:uuid:a1b2c3d4-...",
  "credential": {
    "@context": ["https://www.w3.org/2018/credentials/v1"],
    "type": ["VerifiableCredential", "IntentAttestation"],
    "issuer": "did:intent:issuer:local-dev",
    "validFrom": "2026-02-25T10:00:00Z",
    "validUntil": "2026-02-25T10:01:00Z",
    "credentialSubject": {
      "id": "did:intent:job:my-company-deploy-pipeline",
      "predictedIntent": {
        "action": "read",
        "confidence": 0.92
      },
      "scope": {
        "permissions": ["secretsmanager:GetSecretValue"]
      }
    }
  },
  "jwt": "eyJhbGciOiJFZERTQSIsInR5cCI6IkpXVCJ9...",
  "expiresAt": "2026-02-25T10:01:00Z"
}
```

### 4.3 Use the Attestation to Access a Secret

```bash
# Save the JWT from the previous response
ATTESTATION_JWT="eyJhbGciOiJFZERTQSIsInR5cCI6IkpXVCJ9..."

# Use the attestation to request a secret (mock response in dev mode)
curl http://localhost:8082/api/v1/secrets/aws/db-credentials \
  -H "Authorization: Bearer $ATTESTATION_JWT" | jq .
```

**Expected response**:

```json
{
  "secretId": "db-credentials",
  "secretString": "{ \"username\": \"admin\", \"password\": \"***\" }",
  "versionId": "v1",
  "accessedAt": "2026-02-25T10:00:30Z",
  "attestationId": "urn:uuid:a1b2c3d4-..."
}
```

---

## Step 5: Explore the Dashboard

Return to **http://localhost:3000** and explore:

### Attestations Tab
- View the attestation you just created
- Click to expand and see full details
- Note the confidence score and permitted actions

### DIT Explorer Tab
- Search for `did:intent:job:my-company-deploy-pipeline`
- View the Digital Identity Twin that was created
- See behavioral metrics and recent actions

### Settings Tab
- Adjust default TTL for attestations
- Configure confidence thresholds
- Enable/disable features

---

## Step 6: Run the Simulation Test Suite

```bash
# Run end-to-end tests
./scripts/test-e2e.sh

# Expected output:
# ✓ Telemetry ingestion working
# ✓ DIT created successfully
# ✓ PSim prediction returned
# ✓ Attestation issued
# ✓ Secret access granted
# All tests passed!
```

---

## What's Next?

### Integrate with Jenkins

1. Build the Jenkins plugin:
   ```bash
   cd collectors/jenkins-plugin
   mvn clean package
   ```

2. Install in Jenkins:
   - Upload `target/intent-gate-plugin.hpi`
   - Configure Kafka broker address
   - Enable telemetry

3. See [IMPLEMENTATION_GUIDE.md](./IMPLEMENTATION_GUIDE.md#phase-2-jenkins-integration-week-2) for details.

### Integrate with Kubernetes

1. Deploy the sidecar injector:
   ```bash
   kubectl apply -f deploy/k8s/sidecar-injector-deployment.yaml
   ```

2. Label your pods:
   ```yaml
   metadata:
     labels:
       intent-gate.io/inject: "true"
   ```

3. See [IMPLEMENTATION_GUIDE.md](./IMPLEMENTATION_GUIDE.md#phase-3-kubernetes-integration-week-3) for details.

### Deploy to Production

1. Set up AWS infrastructure:
   ```bash
   cd deploy/terraform
   terraform apply -var="environment=prod"
   ```

2. Deploy to EKS:
   ```bash
   kubectl apply -f deploy/k8s/
   ```

3. See [IMPLEMENTATION_GUIDE.md](./IMPLEMENTATION_GUIDE.md#phase-4-production-deployment-week-4) for details.

---

## Cleanup

```bash
# Stop all services
cd deploy/docker
docker compose down

# Remove all data (optional)
docker compose down -v
```

---

## Troubleshooting

### Services not starting

```bash
# Check logs for specific service
docker compose logs attestation

# Restart a specific service
docker compose restart psim
```

### Attestation denied

```bash
# Check PSim logs for reason
docker compose logs psim | grep "denied"

# Common reasons:
# - Confidence too low (need more telemetry history)
# - Unknown identity (DIT not created yet)
# - Requested resources not in allowed scope
```

### Dashboard not loading

```bash
# Verify dashboard is running
docker compose ps dashboard

# Check dashboard logs
docker compose logs dashboard

# Try accessing directly
curl http://localhost:3000
```

---

## Need Help?

- **Full documentation**: [IMPLEMENTATION_GUIDE.md](./IMPLEMENTATION_GUIDE.md)
- **API reference**: [openapi.yaml](./api/openapi.yaml)
- **Community support**: https://intent-gate.slack.com
