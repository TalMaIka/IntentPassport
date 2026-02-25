# Intent Gate Implementation Guide

A comprehensive guide for enterprises to deploy and operationalize Intent Gate for secure, just-in-time machine identity access control.

---

## Table of Contents

1. [Executive Summary](#executive-summary)
2. [Use Cases & Value Proposition](#use-cases--value-proposition)
3. [Architecture Overview](#architecture-overview)
4. [Deployment Options](#deployment-options)
5. [Step-by-Step Implementation](#step-by-step-implementation)
6. [Integration Guides](#integration-guides)
7. [Operations & Monitoring](#operations--monitoring)
8. [Security Best Practices](#security-best-practices)
9. [Troubleshooting](#troubleshooting)
10. [FAQ](#faq)

---

## Executive Summary

### What is Intent Gate?

Intent Gate is a real-time intent attestation platform that answers the question **"What will this machine/agent do next?"** before granting access to sensitive resources. Instead of relying on static permissions or risk scores, Intent Gate:

1. **Creates Digital Identity Twins** for each CI/CD job, Kubernetes pod, or AI agent
2. **Predicts immediate intent** using behavioral patterns and ML
3. **Issues cryptographic attestations** (W3C Verifiable Credentials) with precise, short-lived permissions
4. **Enforces just-in-time access** at secrets managers, cloud APIs, and PAM systems

### Key Benefits

| Benefit | Typical Result |
|---------|----------------|
| Reduce over-privileged access | 40-60% reduction in high-privilege grants |
| Faster incident response | Attestations provide forensic timeline |
| Compliance automation | Signed, auditable access decisions |
| Zero standing privileges | 60-second default credential lifetime |

---

## Use Cases & Value Proposition

### Primary Use Case: CI/CD Secrets Access

**Problem**: Jenkins jobs and GitHub Actions have broad, long-lived access to production secrets.

**Solution**: Intent Gate validates each secret request against the job's predicted behavior before issuing a scoped, short-lived credential.

```
┌─────────────┐    ┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│  Jenkins    │───▶│ Intent Gate │───▶│  Secrets    │───▶│    AWS      │
│    Job      │    │   (verify)  │    │   Broker    │    │  Secrets    │
└─────────────┘    └─────────────┘    └─────────────┘    └─────────────┘
                          │
                          ▼
                   Only grants read
                   access to specific
                   secret for 60 seconds
```

### Secondary Use Cases

| Use Case | Description |
|----------|-------------|
| **Kubernetes Pod Access** | Validate pod identity before granting service account tokens |
| **AI Agent Boundaries** | Constrain LLM-powered agents to declared tool permissions |
| **Cloud Workload Identity** | Replace static IAM roles with intent-verified temporary credentials |
| **PAM Session Control** | Require intent attestation before privileged session initiation |

---

## Architecture Overview

### Component Summary

```
┌────────────────────────────────────────────────────────────────────┐
│                        YOUR INFRASTRUCTURE                         │
├────────────────────────────────────────────────────────────────────┤
│                                                                    │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐             │
│  │   Jenkins    │  │  Kubernetes  │  │   GitHub     │  Collectors │
│  │   Plugin     │  │   Sidecar    │  │   Actions    │             │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘             │
│         │                 │                 │                      │
│         └─────────────────┼─────────────────┘                      │
│                           ▼                                        │
│                    ┌─────────────┐                                 │
│                    │    Kafka    │  Event Stream                   │
│                    └──────┬──────┘                                 │
│                           │                                        │
├───────────────────────────┼────────────────────────────────────────┤
│                           ▼           INTENT GATE PLATFORM         │
│         ┌─────────────────────────────────────────┐                │
│         │                                         │                │
│    ┌────┴────┐    ┌──────────┐    ┌─────────────┐│                │
│    │ Ingest  │───▶│ DIT      │◀──▶│    PSim     ││  Core         │
│    │ Service │    │ Store    │    │   Engine    ││  Services     │
│    └─────────┘    └──────────┘    └──────┬──────┘│                │
│                                          │       │                │
│                                   ┌──────┴──────┐│                │
│                                   │ Attestation ││                │
│                                   │  Service    ││                │
│                                   └──────┬──────┘│                │
│         └────────────────────────────────┼───────┘                │
│                                          │                        │
├──────────────────────────────────────────┼────────────────────────┤
│                                          ▼        ENFORCEMENT     │
│    ┌──────────────┐    ┌──────────────┐  │  ┌──────────────┐      │
│    │    AWS       │◀───│   Secrets    │◀─┘  │   HashiCorp  │      │
│    │  Secrets Mgr │    │   Broker     │────▶│    Vault     │      │
│    └──────────────┘    └──────────────┘     └──────────────┘      │
│                                                                    │
└────────────────────────────────────────────────────────────────────┘
```

### Data Flow

1. **Telemetry Collection**: Collectors emit events (build start, step execution, secret request) to Kafka
2. **DIT Update**: Ingest service updates the Digital Identity Twin with latest behavior
3. **Intent Prediction**: PSim analyzes patterns and predicts what the identity will do next
4. **Attestation Issuance**: If intent matches expected behavior, a signed attestation (JWT/VC) is issued
5. **Enforcement**: Secrets Broker validates attestation before releasing credentials

---

## Deployment Options

### Option 1: Docker Compose (Development/POC)

**Best for**: Initial evaluation, development, small-scale pilots

**Requirements**:
- Docker 24+
- Docker Compose v2
- 4GB RAM minimum
- 20GB disk space

**Deployment time**: ~15 minutes

### Option 2: Kubernetes (Production)

**Best for**: Production deployments, high availability, scalability

**Requirements**:
- Kubernetes 1.28+
- Helm 3.x
- Managed Kafka (Confluent Cloud, AWS MSK)
- Managed Redis (ElastiCache, Memorystore)
- AWS KMS or CloudHSM for signing

**Deployment time**: ~2 hours

### Option 3: Managed Cloud (Enterprise)

**Best for**: Enterprises wanting fully managed solution

**Requirements**:
- AWS, Azure, or GCP account
- Terraform 1.0+

**Deployment time**: ~1 hour with Terraform

---

## Step-by-Step Implementation

### Phase 1: POC Deployment (Week 1)

#### Step 1.1: Clone and Configure

```bash
# Clone the repository
git clone https://github.com/your-org/intent-gate.git
cd intent-gate

# Copy and configure environment
cp deploy/docker/.env.example deploy/docker/.env

# Edit configuration
nano deploy/docker/.env
```

**Minimum configuration**:

```bash
# Required settings
KAFKA_BROKERS=kafka:29092
REDIS_HOST=redis
DATABASE_URL=postgresql://root@cockroachdb:26257/intentgate?sslmode=disable

# Attestation settings
ISSUER_DID=did:intent:issuer:your-company
DEFAULT_TTL_SECONDS=60
MAX_TTL_SECONDS=300

# For POC, local signing (no KMS required)
# Production should use AWS KMS
```

#### Step 1.2: Start Infrastructure

```bash
cd deploy/docker

# Start core infrastructure
docker-compose up -d zookeeper kafka redis cockroachdb

# Wait for services to be healthy (~30 seconds)
docker-compose ps

# Start Intent Gate services
docker-compose up -d ingest dit-store psim attestation secrets-broker

# Start monitoring (optional but recommended)
docker-compose up -d prometheus grafana

# Start dashboard
docker-compose up -d dashboard
```

#### Step 1.3: Verify Installation

```bash
# Check all services are running
docker-compose ps

# Test attestation service
curl http://localhost:8081/health
# Expected: {"status":"healthy"}

# Test secrets broker
curl http://localhost:8082/health
# Expected: {"status":"healthy"}

# Access dashboard
open http://localhost:3000
```

#### Step 1.4: Create Your First Attestation

```bash
# Request an attestation
curl -X POST http://localhost:8081/api/v1/attest \
  -H "Content-Type: application/json" \
  -d '{
    "subjectDid": "did:intent:job:test-pipeline-1",
    "predictedIntent": {
      "action": "read",
      "resources": ["arn:aws:secretsmanager:us-east-1:123456789:secret/test-secret"],
      "confidence": 0.95,
      "topSignals": ["manual-test"]
    },
    "scope": {
      "permissions": ["secretsmanager:GetSecretValue"],
      "ttlSeconds": 60
    }
  }'
```

**Expected Response**:

```json
{
  "id": "urn:uuid:abc123...",
  "credential": { /* W3C VC */ },
  "jwt": "eyJhbGciOiJFUzI1NiIs...",
  "expiresAt": "2026-02-25T10:01:00Z"
}
```

---

### Phase 2: Jenkins Integration (Week 2)

#### Step 2.1: Install Jenkins Plugin

**Option A: Manual Installation**

```bash
# Build the plugin
cd collectors/jenkins-plugin
mvn clean package

# Copy to Jenkins
cp target/intent-gate-plugin.hpi /var/jenkins_home/plugins/

# Restart Jenkins
docker restart jenkins
```

**Option B: Jenkins Plugin Manager**

1. Navigate to **Manage Jenkins > Manage Plugins**
2. Go to **Advanced** tab
3. Upload `intent-gate-plugin.hpi`
4. Restart Jenkins

#### Step 2.2: Configure Plugin

1. Navigate to **Manage Jenkins > Configure System**
2. Find **Intent Gate Configuration** section
3. Configure:

| Setting | Value |
|---------|-------|
| Enable Telemetry | ✓ Checked |
| Kafka Brokers | `kafka.your-domain.com:9092` |
| Kafka Topic | `telemetry-events` |
| Issuer DID | `did:intent:issuer:your-company` |

4. Click **Test Connection**
5. **Save**

#### Step 2.3: Update Jenkinsfile

Modify your pipelines to request attestations before accessing secrets:

```groovy
pipeline {
    agent any
    
    environment {
        // Intent Gate will intercept these requests
        DB_CREDS = credentials('production-db-credentials')
    }
    
    stages {
        stage('Build') {
            steps {
                // Normal build steps
                sh 'npm install'
                sh 'npm run build'
            }
        }
        
        stage('Deploy') {
            steps {
                // Secret access triggers attestation flow
                script {
                    // The Intent Gate plugin automatically:
                    // 1. Sends telemetry about this access request
                    // 2. Requests an attestation from PSim
                    // 3. Uses the attestation to get scoped credentials
                    withCredentials([
                        usernamePassword(
                            credentialsId: 'production-db-credentials',
                            usernameVariable: 'DB_USER',
                            passwordVariable: 'DB_PASS'
                        )
                    ]) {
                        sh './deploy.sh'
                    }
                }
            }
        }
    }
}
```

#### Step 2.4: Verify Jenkins Integration

1. Run a test pipeline
2. Check the Intent Gate dashboard for the telemetry
3. View the attestation in the Attestations tab
4. Confirm the secret was accessed with scoped permissions

---

### Phase 3: Kubernetes Integration (Week 3)

#### Step 3.1: Deploy Sidecar Injector

```bash
# Create namespace
kubectl create namespace intent-gate

# Apply configurations
kubectl apply -f deploy/k8s/namespace.yaml
kubectl apply -f deploy/k8s/configmap.yaml
kubectl apply -f deploy/k8s/secrets.yaml

# Deploy sidecar injector webhook
kubectl apply -f deploy/k8s/sidecar-injector-deployment.yaml

# Verify deployment
kubectl get pods -n intent-gate
```

#### Step 3.2: Label Namespaces for Injection

```bash
# Enable injection for a namespace
kubectl label namespace my-app intent-gate.io/inject=enabled

# Verify label
kubectl get namespace my-app --show-labels
```

#### Step 3.3: Label Pods for Injection

Add the injection label to your pod specs:

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: my-app
  labels:
    intent-gate.io/inject: "true"  # Add this label
spec:
  containers:
    - name: app
      image: my-app:latest
      # ... rest of spec
```

Or patch existing deployments:

```bash
kubectl patch deployment my-app -p '{"spec":{"template":{"metadata":{"labels":{"intent-gate.io/inject":"true"}}}}}'
```

#### Step 3.4: Configure Pod Secret Access

Update your pods to use the Intent Gate secrets broker:

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: my-app
  labels:
    intent-gate.io/inject: "true"
spec:
  containers:
    - name: app
      image: my-app:latest
      env:
        - name: SECRET_BROKER_URL
          value: "http://secrets-broker.intent-gate.svc:8082"
        # Instead of direct secret mount, fetch via broker
```

**Application code change**:

```python
# Before: Direct AWS SDK call
# client = boto3.client('secretsmanager')
# secret = client.get_secret_value(SecretId='my-secret')

# After: Through Intent Gate broker
import requests

def get_secret(secret_id: str, attestation_jwt: str) -> str:
    response = requests.get(
        f"{os.environ['SECRET_BROKER_URL']}/api/v1/secrets/aws/{secret_id}",
        headers={"Authorization": f"Bearer {attestation_jwt}"}
    )
    return response.json()['secretString']
```

---

### Phase 4: Production Deployment (Week 4)

#### Step 4.1: Set Up AWS Infrastructure

```bash
cd deploy/terraform

# Initialize Terraform
terraform init

# Review the plan
terraform plan \
  -var="environment=prod" \
  -var="aws_region=us-east-1" \
  -var="cluster_name=intent-gate-prod"

# Apply (this creates EKS, MSK, ElastiCache, KMS)
terraform apply \
  -var="environment=prod" \
  -var="aws_region=us-east-1"
```

**Resources Created**:
- EKS cluster with managed node groups
- MSK (Kafka) cluster
- ElastiCache (Redis) cluster
- KMS key for attestation signing
- VPC with public/private subnets
- Security groups and IAM roles

#### Step 4.2: Deploy to Kubernetes

```bash
# Get EKS credentials
aws eks update-kubeconfig --name intent-gate-prod --region us-east-1

# Create namespace and secrets
kubectl apply -f deploy/k8s/namespace.yaml

# Update configmap with production values
kubectl create configmap intent-gate-config \
  --from-literal=KAFKA_BROKERS="$(terraform output -raw kafka_brokers)" \
  --from-literal=REDIS_HOST="$(terraform output -raw redis_endpoint)" \
  --from-literal=ISSUER_DID="did:intent:issuer:prod-001" \
  -n intent-gate

# Create secrets
kubectl create secret generic intent-gate-secrets \
  --from-literal=KMS_KEY_ID="$(terraform output -raw kms_key_arn)" \
  -n intent-gate

# Deploy services
kubectl apply -f deploy/k8s/
```

#### Step 4.3: Configure High Availability

**Recommended replica counts**:

| Service | Min Replicas | Max Replicas | HPA Target |
|---------|--------------|--------------|------------|
| Ingest | 3 | 10 | 70% CPU |
| DIT Store | 3 | 5 | 70% CPU |
| PSim | 3 | 20 | 500ms latency |
| Attestation | 3 | 10 | 70% CPU |
| Secrets Broker | 3 | 10 | 70% CPU |

```yaml
# Example HPA for PSim
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: psim-hpa
  namespace: intent-gate
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: psim
  minReplicas: 3
  maxReplicas: 20
  metrics:
    - type: Pods
      pods:
        metric:
          name: http_request_duration_seconds
        target:
          type: AverageValue
          averageValue: 500m
```

#### Step 4.4: Enable TLS

```bash
# Install cert-manager
kubectl apply -f https://github.com/cert-manager/cert-manager/releases/download/v1.14.0/cert-manager.yaml

# Create ClusterIssuer for Let's Encrypt
kubectl apply -f - <<EOF
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-prod
spec:
  acme:
    server: https://acme-v02.api.letsencrypt.org/directory
    email: security@your-company.com
    privateKeySecretRef:
      name: letsencrypt-prod
    solvers:
      - http01:
          ingress:
            class: nginx
EOF

# Create Ingress with TLS
kubectl apply -f - <<EOF
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: intent-gate-ingress
  namespace: intent-gate
  annotations:
    cert-manager.io/cluster-issuer: letsencrypt-prod
spec:
  tls:
    - hosts:
        - intent-gate.your-company.com
      secretName: intent-gate-tls
  rules:
    - host: intent-gate.your-company.com
      http:
        paths:
          - path: /api
            pathType: Prefix
            backend:
              service:
                name: attestation
                port:
                  number: 8081
          - path: /
            pathType: Prefix
            backend:
              service:
                name: dashboard
                port:
                  number: 80
EOF
```

---

## Integration Guides

### AWS Secrets Manager Integration

#### Step 1: Configure IAM Policies

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "secretsmanager:GetSecretValue",
        "secretsmanager:DescribeSecret"
      ],
      "Resource": "arn:aws:secretsmanager:*:*:secret:*",
      "Condition": {
        "StringEquals": {
          "aws:PrincipalTag/intent-gate-verified": "true"
        }
      }
    }
  ]
}
```

#### Step 2: Configure Secrets Broker

```yaml
# Environment variables for secrets-broker
ATTESTATION_SERVICE_URL: http://attestation.intent-gate.svc:8081
AWS_REGION: us-east-1
VAULT_ENABLED: "false"
```

#### Step 3: Update Application Code

```python
import os
import requests

class IntentGateSecretsClient:
    def __init__(self, broker_url: str):
        self.broker_url = broker_url
        self.attestation = None
    
    def get_attestation(self, resources: list[str], permissions: list[str]) -> str:
        """Request attestation from Intent Gate"""
        response = requests.post(
            f"{self.broker_url}/api/v1/attest",
            json={
                "subjectDid": os.environ.get("INTENT_GATE_DID"),
                "predictedIntent": {
                    "action": "read",
                    "resources": resources,
                    "confidence": 0.95
                },
                "scope": {
                    "permissions": permissions,
                    "ttlSeconds": 60
                }
            }
        )
        return response.json()["jwt"]
    
    def get_secret(self, secret_id: str) -> str:
        """Get secret using attestation"""
        if not self.attestation:
            self.attestation = self.get_attestation(
                resources=[f"arn:aws:secretsmanager:*:*:secret:{secret_id}"],
                permissions=["secretsmanager:GetSecretValue"]
            )
        
        response = requests.get(
            f"{self.broker_url}/api/v1/secrets/aws/{secret_id}",
            headers={"Authorization": f"Bearer {self.attestation}"}
        )
        return response.json()["secretString"]

# Usage
client = IntentGateSecretsClient(os.environ["SECRET_BROKER_URL"])
db_password = client.get_secret("production/db-credentials")
```

### HashiCorp Vault Integration

#### Step 1: Configure Vault

```bash
# Enable AppRole auth
vault auth enable approle

# Create policy for Intent Gate
vault policy write intent-gate-policy - <<EOF
path "secret/data/*" {
  capabilities = ["read"]
}
EOF

# Create AppRole
vault write auth/approle/role/intent-gate \
  token_policies="intent-gate-policy" \
  token_ttl=60s \
  token_max_ttl=120s
```

#### Step 2: Configure Secrets Broker

```yaml
VAULT_ENABLED: "true"
VAULT_ADDR: https://vault.your-company.com
VAULT_TOKEN: <approle-token>
```

#### Step 3: Access Secrets via Broker

```bash
# Get secret through Intent Gate
curl -X GET "http://localhost:8082/api/v1/secrets/vault/secret/data/my-app/config" \
  -H "Authorization: Bearer $ATTESTATION_JWT"
```

---

## Operations & Monitoring

### Grafana Dashboards

Access Grafana at `http://localhost:3001` (local) or your ingress URL.

**Pre-built Dashboards**:

1. **Intent Gate Overview**
   - Total attestations issued
   - Attestation latency (P50, P95, P99)
   - Denial rate
   - Active DITs

2. **PSim Performance**
   - Simulation latency
   - Rule vs ML decision ratio
   - Confidence distribution
   - Top denial reasons

3. **Secrets Access**
   - Requests per minute by secret
   - Access denials by reason
   - Latency by provider (AWS/Vault)

### Key Metrics to Monitor

| Metric | Alert Threshold | Description |
|--------|-----------------|-------------|
| `intent_gate_attestation_latency_p95` | > 500ms | Attestation decision time |
| `intent_gate_attestation_denied_total` | > 10/min | Unusual denial spike |
| `intent_gate_psim_errors_total` | > 0 | PSim processing failures |
| `intent_gate_secrets_errors_total` | > 5/min | Secret access failures |

### Log Analysis

```bash
# View attestation service logs
kubectl logs -l app=attestation -n intent-gate --tail=100 -f

# Search for denied attestations
kubectl logs -l app=attestation -n intent-gate | grep "denied"

# View PSim decisions
kubectl logs -l app=psim -n intent-gate | grep "decision"
```

### Runbook: High Latency

1. Check PSim pod resource utilization
   ```bash
   kubectl top pods -l app=psim -n intent-gate
   ```

2. Verify Redis connectivity
   ```bash
   kubectl exec -it deploy/psim -n intent-gate -- redis-cli -h redis ping
   ```

3. Scale up if needed
   ```bash
   kubectl scale deployment psim -n intent-gate --replicas=10
   ```

4. Check for slow rules in PSim logs
   ```bash
   kubectl logs -l app=psim -n intent-gate | grep "latency"
   ```

---

## Security Best Practices

### Production Checklist

- [ ] **KMS Signing**: Use AWS KMS or CloudHSM, not local keys
- [ ] **TLS Everywhere**: Enable TLS for all service communication
- [ ] **Network Policies**: Restrict pod-to-pod communication
- [ ] **RBAC**: Minimal Kubernetes RBAC for service accounts
- [ ] **Secrets Encryption**: Enable etcd encryption at rest
- [ ] **Audit Logging**: Enable Kubernetes audit logs
- [ ] **Rate Limiting**: Configure rate limits on public endpoints

### Key Rotation

```bash
# Rotate KMS key (AWS handles this automatically with aliases)
aws kms update-alias \
  --alias-name alias/intent-gate-signing \
  --target-key-id <new-key-id>

# Restart attestation service to pick up new key
kubectl rollout restart deployment/attestation -n intent-gate
```

### Incident Response

**If attestations are being issued incorrectly**:

```bash
# Emergency: Disable attestation issuance
kubectl scale deployment attestation -n intent-gate --replicas=0

# Review recent attestations
curl "http://localhost:8081/api/v1/attestations?limit=100"

# Revoke specific attestation
curl -X POST "http://localhost:8081/api/v1/revoke" \
  -H "Content-Type: application/json" \
  -d '{"credentialId": "urn:uuid:...", "reason": "Security incident"}'

# Re-enable after investigation
kubectl scale deployment attestation -n intent-gate --replicas=3
```

---

## Troubleshooting

### Common Issues

#### "Attestation denied: confidence too low"

**Cause**: PSim couldn't confidently predict intent based on available signals.

**Solutions**:
1. Ensure collectors are sending complete telemetry
2. Wait for DIT to build history (first few requests may be denied)
3. Add the identity to an allowlist for bootstrapping

#### "Secret broker: invalid attestation"

**Cause**: Attestation JWT is expired or malformed.

**Solutions**:
1. Check system clock synchronization
2. Verify attestation was issued recently (default TTL: 60s)
3. Request a fresh attestation before retrying

#### "DIT not found"

**Cause**: No telemetry has been received for this identity.

**Solutions**:
1. Verify collector is installed and sending events
2. Check Kafka topic for messages from this source
3. Manually create DIT for testing

### Debug Mode

Enable debug logging for detailed diagnostics:

```bash
# Set log level to debug
kubectl set env deployment/psim LOG_LEVEL=DEBUG -n intent-gate
kubectl set env deployment/attestation LOG_LEVEL=debug -n intent-gate

# Watch logs
kubectl logs -l app=psim -n intent-gate -f

# Reset to info level
kubectl set env deployment/psim LOG_LEVEL=INFO -n intent-gate
```

---

## FAQ

### General Questions

**Q: How does Intent Gate differ from traditional PAM?**

A: Traditional PAM grants access based on who you are (static identity). Intent Gate grants access based on what you will do (predicted behavior). This enables more precise, context-aware access decisions.

**Q: What happens if Intent Gate is unavailable?**

A: By default, the system fails open with logging. You can configure fail-closed mode for high-security environments. We recommend running in "monitor mode" initially to avoid blocking legitimate access.

**Q: How long does it take to see value?**

A: Most organizations see measurable reduction in over-privileged access within 2 weeks of deployment. Full value (40-60% reduction) typically requires 4-6 weeks of DIT learning.

### Technical Questions

**Q: What's the latency overhead?**

A: Typical attestation latency is 50-200ms (P95). With caching, repeated requests to the same resource complete in <10ms.

**Q: Can I use this without Kafka?**

A: Yes, for smaller deployments. The collectors can send directly to the Ingest service via HTTP. However, Kafka is recommended for reliability and scale.

**Q: Does this work with GitLab CI?**

A: Currently, Jenkins and Kubernetes are supported. GitLab CI support is on the roadmap. You can use the generic webhook collector for other CI systems.

### Compliance Questions

**Q: Is Intent Gate SOC 2 compliant?**

A: Intent Gate is designed to support SOC 2 compliance. All attestations are cryptographically signed, timestamped, and stored in an immutable audit log.

**Q: How is PII handled?**

A: Intent Gate stores minimal identity data. User identifiers can be anonymized/hashed. Attestations use DIDs (decentralized identifiers) rather than personal information.

**Q: What about GDPR?**

A: Data residency is configurable per deployment. All stored data can be exported or deleted per subject request. Retention periods are configurable.

---

## Support

- **Documentation**: https://docs.intent-gate.io
- **Community Slack**: https://intent-gate.slack.com
- **Enterprise Support**: support@intent-gate.io
- **Security Issues**: security@intent-gate.io

---

*Last updated: February 2026*
