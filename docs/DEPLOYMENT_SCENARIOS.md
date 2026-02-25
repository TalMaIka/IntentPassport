# Intent Gate Deployment Scenarios

This guide covers different deployment scenarios based on your organization's size, infrastructure, and security requirements.

---

## Scenario Matrix

| Scenario | Team Size | Infrastructure | Complexity | Time to Deploy |
|----------|-----------|----------------|------------|----------------|
| [POC/Evaluation](#scenario-1-pocevaluation) | 1-5 developers | Local Docker | Low | 15 minutes |
| [Small Team](#scenario-2-small-team) | 5-20 developers | Single cloud account | Medium | 1-2 days |
| [Enterprise Single-Cloud](#scenario-3-enterprise-single-cloud) | 20-500 developers | AWS/GCP/Azure | Medium-High | 1-2 weeks |
| [Enterprise Multi-Cloud](#scenario-4-enterprise-multi-cloud) | 500+ developers | Multi-cloud | High | 2-4 weeks |
| [Air-Gapped/On-Premises](#scenario-5-air-gappedon-premises) | Any | Private data center | High | 2-4 weeks |

---

## Scenario 1: POC/Evaluation

**Best for**: Security teams evaluating Intent Gate, developers building proof-of-concept.

### Architecture

```
┌─────────────────────────────────────────┐
│           Developer Laptop              │
│                                         │
│  ┌─────────┐  ┌─────────┐  ┌─────────┐ │
│  │ Jenkins │  │ Intent  │  │ Mock    │ │
│  │ (local) │──│  Gate   │──│ Secrets │ │
│  └─────────┘  │ (Docker)│  │ Manager │ │
│               └─────────┘  └─────────┘ │
└─────────────────────────────────────────┘
```

### Setup

```bash
# Clone and start
git clone https://github.com/your-org/intent-gate.git
cd intent-gate/deploy/docker
docker compose up -d

# Access dashboard
open http://localhost:3000
```

### What You Get

- Full Intent Gate platform running locally
- Mock secrets manager (no cloud account needed)
- Sample telemetry generator for testing
- Pre-configured Grafana dashboards

### Limitations

- Not production-ready (no TLS, local signing keys)
- Single-node Kafka (no durability)
- In-memory storage (data lost on restart)

### Cost

**$0** - Runs entirely on local machine

---

## Scenario 2: Small Team

**Best for**: Startups, small engineering teams, single-project deployments.

### Architecture

```
┌──────────────────────────────────────────────────────────┐
│                      AWS Account                          │
│                                                          │
│  ┌─────────────┐     ┌─────────────────────────────────┐│
│  │   Jenkins   │     │       ECS/Fargate               ││
│  │  (EC2/ECS)  │     │  ┌─────────┐  ┌─────────────┐  ││
│  └──────┬──────┘     │  │ Intent  │  │  Secrets    │  ││
│         │            │  │  Gate   │──│   Broker    │  ││
│         │            │  │ (all-in │  └──────┬──────┘  ││
│         │            │  │  -one)  │         │         ││
│         ▼            │  └─────────┘         ▼         ││
│  ┌─────────────┐     │                ┌─────────────┐ ││
│  │   MSK or    │◀────┴────────────────│    AWS      │ ││
│  │   Kafka     │                      │  Secrets    │ ││
│  └─────────────┘                      └─────────────┘ ││
│                                                        ││
│  ┌─────────────┐     ┌─────────────┐                  ││
│  │ElastiCache  │     │    RDS      │                  ││
│  │  (Redis)    │     │ (Postgres)  │                  ││
│  └─────────────┘     └─────────────┘                  ││
└──────────────────────────────────────────────────────────┘
```

### Setup

**Step 1: Provision Infrastructure**

```bash
cd deploy/terraform

# Use the "small" preset
terraform apply \
  -var="environment=prod" \
  -var="preset=small" \
  -var="aws_region=us-west-2"
```

This provisions:
- Single-AZ ElastiCache (Redis) - t3.micro
- Single-node MSK (Kafka) - kafka.t3.small
- RDS PostgreSQL - db.t3.micro
- ECS Fargate cluster

**Step 2: Deploy Intent Gate**

```bash
# Get ECS cluster name
CLUSTER=$(terraform output -raw ecs_cluster_name)

# Deploy using ECS task definitions
aws ecs create-service \
  --cluster $CLUSTER \
  --service-name intent-gate \
  --task-definition intent-gate:1 \
  --desired-count 1
```

**Step 3: Configure Jenkins**

Install the Intent Gate plugin and configure:
- Kafka broker: `$(terraform output kafka_brokers)`
- Topic: `telemetry-events`

### What You Get

- Production-capable single-region deployment
- AWS Secrets Manager integration
- Managed Kafka and Redis
- CloudWatch metrics and logging

### Estimated Monthly Cost

| Resource | Type | Monthly Cost |
|----------|------|--------------|
| ECS Fargate | 2 vCPU, 4GB | ~$70 |
| ElastiCache | t3.micro | ~$12 |
| MSK | kafka.t3.small | ~$50 |
| RDS | db.t3.micro | ~$15 |
| Data Transfer | ~10GB | ~$1 |
| **Total** | | **~$150/month** |

---

## Scenario 3: Enterprise Single-Cloud

**Best for**: Large enterprises with single cloud strategy, regulated industries.

### Architecture

```
┌──────────────────────────────────────────────────────────────────────┐
│                           AWS (Primary Region)                        │
│                                                                      │
│  ┌──────────────────────────────────────────────────────────────┐   │
│  │                        VPC (10.0.0.0/16)                      │   │
│  │                                                               │   │
│  │  ┌─────────────────────────────────────────────────────────┐ │   │
│  │  │                    Private Subnets                       │ │   │
│  │  │                                                          │ │   │
│  │  │  ┌─────────────────────────────────────────────────────┐│ │   │
│  │  │  │                 EKS Cluster                         ││ │   │
│  │  │  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐  ││ │   │
│  │  │  │  │ Ingest  │ │   DIT   │ │  PSim   │ │ Attest. │  ││ │   │
│  │  │  │  │ (x3)    │ │  Store  │ │  (x5)   │ │  (x3)   │  ││ │   │
│  │  │  │  └────┬────┘ └────┬────┘ └────┬────┘ └────┬────┘  ││ │   │
│  │  │  │       │           │           │           │       ││ │   │
│  │  │  │       └───────────┼───────────┴───────────┘       ││ │   │
│  │  │  │                   ▼                               ││ │   │
│  │  │  │            ┌─────────────┐                        ││ │   │
│  │  │  │            │   Secrets   │                        ││ │   │
│  │  │  │            │   Broker    │                        ││ │   │
│  │  │  │            └──────┬──────┘                        ││ │   │
│  │  │  └───────────────────┼────────────────────────────────┘│ │   │
│  │  │                      │                                 │ │   │
│  │  │  ┌───────────────────┼────────────────────────────────┐│ │   │
│  │  │  │                   ▼          Data Layer            ││ │   │
│  │  │  │  ┌─────────────┐    ┌─────────────┐               ││ │   │
│  │  │  │  │ ElastiCache │    │    MSK      │               ││ │   │
│  │  │  │  │  (Cluster)  │    │  (3-node)   │               ││ │   │
│  │  │  │  └─────────────┘    └─────────────┘               ││ │   │
│  │  │  │                                                    ││ │   │
│  │  │  │  ┌─────────────┐    ┌─────────────┐               ││ │   │
│  │  │  │  │   Aurora    │    │     S3      │               ││ │   │
│  │  │  │  │ (PostgreSQL)│    │  (Backups)  │               ││ │   │
│  │  │  │  └─────────────┘    └─────────────┘               ││ │   │
│  │  │  └─────────────────────────────────────────────────────┘│ │   │
│  │  └──────────────────────────────────────────────────────────┘ │   │
│  │                                                               │   │
│  │  ┌─────────────────────────────────────────────────────────┐ │   │
│  │  │                    Public Subnets                        │ │   │
│  │  │  ┌─────────────┐    ┌─────────────┐                     │ │   │
│  │  │  │     ALB     │    │   NAT GW    │                     │ │   │
│  │  │  └─────────────┘    └─────────────┘                     │ │   │
│  │  └──────────────────────────────────────────────────────────┘ │   │
│  └───────────────────────────────────────────────────────────────┘   │
│                                                                      │
│  ┌─────────────────────┐    ┌─────────────────────┐                 │
│  │        KMS          │    │     CloudWatch      │                 │
│  │  (Signing Keys)     │    │  (Logs & Metrics)   │                 │
│  └─────────────────────┘    └─────────────────────┘                 │
└──────────────────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────────────────┐
│                        AWS (DR Region)                                │
│                                                                      │
│  ┌─────────────────────┐    ┌─────────────────────┐                 │
│  │   Aurora Replica    │    │    S3 Replication   │                 │
│  └─────────────────────┘    └─────────────────────┘                 │
└──────────────────────────────────────────────────────────────────────┘
```

### Setup

**Step 1: Provision Infrastructure**

```bash
cd deploy/terraform

terraform apply \
  -var="environment=prod" \
  -var="preset=enterprise" \
  -var="aws_region=us-east-1" \
  -var="enable_dr=true" \
  -var="dr_region=us-west-2"
```

**Step 2: Configure Network Policies**

```yaml
# deploy/k8s/network-policies.yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: intent-gate-network-policy
  namespace: intent-gate
spec:
  podSelector:
    matchLabels:
      app.kubernetes.io/part-of: intent-gate
  policyTypes:
    - Ingress
    - Egress
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              intent-gate.io/allowed: "true"
  egress:
    - to:
        - namespaceSelector:
            matchLabels:
              name: intent-gate
    - to:
        - ipBlock:
            cidr: 10.0.0.0/16  # VPC CIDR for managed services
```

**Step 3: Enable SSO Integration**

```yaml
# SSO configuration for dashboard
apiVersion: v1
kind: ConfigMap
metadata:
  name: intent-gate-sso
  namespace: intent-gate
data:
  OIDC_ISSUER: "https://login.your-company.com"
  OIDC_CLIENT_ID: "intent-gate-dashboard"
  OIDC_REDIRECT_URI: "https://intent-gate.your-company.com/callback"
```

**Step 4: Deploy with GitOps**

```bash
# Using ArgoCD
argocd app create intent-gate \
  --repo https://github.com/your-org/intent-gate-config \
  --path deploy/k8s \
  --dest-server https://kubernetes.default.svc \
  --dest-namespace intent-gate
```

### Enterprise Features

- **Multi-AZ deployment** for high availability
- **Aurora PostgreSQL** with read replicas
- **KMS with HSM** for key protection
- **VPC endpoints** for private AWS API access
- **WAF** on ALB for web protection
- **GuardDuty** integration for threat detection
- **SSO/SAML** for dashboard authentication
- **Audit logging** to CloudTrail

### Estimated Monthly Cost

| Resource | Configuration | Monthly Cost |
|----------|---------------|--------------|
| EKS | 3x m5.large nodes | ~$300 |
| ElastiCache | r6g.large cluster | ~$200 |
| MSK | kafka.m5.large (3-node) | ~$500 |
| Aurora | db.r5.large + replica | ~$400 |
| ALB | Application Load Balancer | ~$50 |
| NAT Gateway | 2x (multi-AZ) | ~$100 |
| KMS | HSM-backed keys | ~$50 |
| CloudWatch | Logs + Metrics | ~$100 |
| **Total** | | **~$1,700/month** |

---

## Scenario 4: Enterprise Multi-Cloud

**Best for**: Large enterprises with multi-cloud strategy, global operations.

### Architecture

```
                        ┌─────────────────────────┐
                        │    Global Load Balancer │
                        │   (Cloudflare/Akamai)   │
                        └───────────┬─────────────┘
                                    │
          ┌─────────────────────────┼─────────────────────────┐
          │                         │                         │
          ▼                         ▼                         ▼
┌─────────────────┐      ┌─────────────────┐      ┌─────────────────┐
│   AWS (US)      │      │   GCP (EU)      │      │  Azure (APAC)   │
│                 │      │                 │      │                 │
│ ┌─────────────┐ │      │ ┌─────────────┐ │      │ ┌─────────────┐ │
│ │ Intent Gate │ │      │ │ Intent Gate │ │      │ │ Intent Gate │ │
│ │   Cluster   │ │      │ │   Cluster   │ │      │ │   Cluster   │ │
│ └──────┬──────┘ │      │ └──────┬──────┘ │      │ └──────┬──────┘ │
│        │        │      │        │        │      │        │        │
│ ┌──────┴──────┐ │      │ ┌──────┴──────┐ │      │ ┌──────┴──────┐ │
│ │    Redis    │ │      │ │  Memorystore│ │      │ │    Redis    │ │
│ │    MSK      │ │      │ │   Pub/Sub   │ │      │ │  Event Hub  │ │
│ │   Aurora    │ │      │ │  Cloud SQL  │ │      │ │   CosmosDB  │ │
│ └─────────────┘ │      │ └─────────────┘ │      │ └─────────────┘ │
│                 │      │                 │      │                 │
│ ┌─────────────┐ │      │ ┌─────────────┐ │      │ ┌─────────────┐ │
│ │  Secrets    │ │      │ │   Secret    │ │      │ │  Key Vault  │ │
│ │  Manager    │ │      │ │   Manager   │ │      │ │             │ │
│ └─────────────┘ │      │ └─────────────┘ │      │ └─────────────┘ │
└────────┬────────┘      └────────┬────────┘      └────────┬────────┘
         │                        │                        │
         └────────────────────────┼────────────────────────┘
                                  │
                    ┌─────────────┴─────────────┐
                    │   Cross-Cloud Sync        │
                    │   (Event Replication)     │
                    └───────────────────────────┘
```

### Setup Overview

**Step 1: Deploy Regional Clusters**

```bash
# AWS (Primary)
cd deploy/terraform/aws
terraform apply -var="region=us-east-1" -var="role=primary"

# GCP (Secondary)
cd deploy/terraform/gcp
terraform apply -var="region=europe-west1" -var="role=secondary"

# Azure (Secondary)
cd deploy/terraform/azure
terraform apply -var="region=southeastasia" -var="role=secondary"
```

**Step 2: Configure Cross-Region Sync**

```yaml
# Event replication configuration
apiVersion: v1
kind: ConfigMap
metadata:
  name: intent-gate-federation
  namespace: intent-gate
data:
  FEDERATION_ENABLED: "true"
  FEDERATION_REGIONS: "us-east-1,europe-west1,southeastasia"
  PRIMARY_REGION: "us-east-1"
  SYNC_INTERVAL_MS: "1000"
```

**Step 3: Set Up Global DNS**

```bash
# Using Cloudflare for global load balancing
cloudflare-cli dns create \
  --zone your-company.com \
  --type CNAME \
  --name intent-gate \
  --content intent-gate-glb.cloudflare.com \
  --proxied true
```

### Multi-Cloud Considerations

| Aspect | AWS | GCP | Azure |
|--------|-----|-----|-------|
| Kafka | MSK | Pub/Sub adapter | Event Hubs adapter |
| Redis | ElastiCache | Memorystore | Azure Cache |
| Database | Aurora | Cloud SQL | CosmosDB |
| KMS | AWS KMS | Cloud KMS | Azure Key Vault |
| Secrets | Secrets Manager | Secret Manager | Key Vault |

### Estimated Monthly Cost

| Region | Resources | Monthly Cost |
|--------|-----------|--------------|
| AWS US | Full stack | ~$2,000 |
| GCP EU | Full stack | ~$1,800 |
| Azure APAC | Full stack | ~$1,900 |
| Cross-cloud networking | | ~$500 |
| Global LB | | ~$200 |
| **Total** | | **~$6,400/month** |

---

## Scenario 5: Air-Gapped/On-Premises

**Best for**: Government, defense, financial services with strict data sovereignty.

### Architecture

```
┌────────────────────────────────────────────────────────────────────┐
│                    On-Premises Data Center                          │
│                                                                    │
│  ┌──────────────────────────────────────────────────────────────┐ │
│  │                   DMZ Network                                 │ │
│  │  ┌─────────────┐                                             │ │
│  │  │   Reverse   │                                             │ │
│  │  │   Proxy     │                                             │ │
│  │  └──────┬──────┘                                             │ │
│  └─────────┼────────────────────────────────────────────────────┘ │
│            │                                                       │
│  ┌─────────┼────────────────────────────────────────────────────┐ │
│  │         ▼                 Internal Network                    │ │
│  │  ┌─────────────────────────────────────────────────────────┐ │ │
│  │  │              Kubernetes (OpenShift/Rancher)              │ │ │
│  │  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐       │ │ │
│  │  │  │ Ingest  │ │   DIT   │ │  PSim   │ │ Attest. │       │ │ │
│  │  │  └─────────┘ └─────────┘ └─────────┘ └─────────┘       │ │ │
│  │  └─────────────────────────────────────────────────────────┘ │ │
│  │                                                               │ │
│  │  ┌─────────────────────────────────────────────────────────┐ │ │
│  │  │                    Data Plane                            │ │ │
│  │  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐     │ │ │
│  │  │  │   Kafka     │  │   Redis     │  │ PostgreSQL  │     │ │ │
│  │  │  │  (Strimzi)  │  │  (Cluster)  │  │  (HA)       │     │ │ │
│  │  │  └─────────────┘  └─────────────┘  └─────────────┘     │ │ │
│  │  └─────────────────────────────────────────────────────────┘ │ │
│  │                                                               │ │
│  │  ┌─────────────────────────────────────────────────────────┐ │ │
│  │  │                  Security Services                       │ │ │
│  │  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐     │ │ │
│  │  │  │    HSM      │  │   Vault     │  │   SIEM      │     │ │ │
│  │  │  │ (Thales/    │  │  (On-prem)  │  │  (Splunk)   │     │ │ │
│  │  │  │  nShield)   │  │             │  │             │     │ │ │
│  │  │  └─────────────┘  └─────────────┘  └─────────────┘     │ │ │
│  │  └─────────────────────────────────────────────────────────┘ │ │
│  └───────────────────────────────────────────────────────────────┘ │
│                                                                    │
│  ┌──────────────────────────────────────────────────────────────┐ │
│  │                    CI/CD Network                              │ │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐          │ │
│  │  │   Jenkins   │  │   GitLab    │  │  Artifactory│          │ │
│  │  └─────────────┘  └─────────────┘  └─────────────┘          │ │
│  └──────────────────────────────────────────────────────────────┘ │
└────────────────────────────────────────────────────────────────────┘
```

### Setup Overview

**Step 1: Prepare Air-Gapped Installation**

```bash
# On internet-connected machine, download all images
./scripts/air-gap-bundle.sh --output intent-gate-bundle.tar.gz

# Transfer to air-gapped environment via secure media
# On air-gapped machine:
./scripts/air-gap-install.sh --input intent-gate-bundle.tar.gz
```

**Step 2: Deploy Kafka with Strimzi**

```yaml
apiVersion: kafka.strimzi.io/v1beta2
kind: Kafka
metadata:
  name: intent-gate-kafka
  namespace: intent-gate
spec:
  kafka:
    replicas: 3
    storage:
      type: persistent-claim
      size: 100Gi
  zookeeper:
    replicas: 3
    storage:
      type: persistent-claim
      size: 50Gi
```

**Step 3: Configure HSM Integration**

```yaml
# HSM configuration for on-prem deployment
apiVersion: v1
kind: Secret
metadata:
  name: hsm-credentials
  namespace: intent-gate
data:
  HSM_TYPE: dGhhbGVz  # "thales" base64 encoded
  HSM_SLOT: MA==       # "0" base64 encoded
  HSM_PIN: <encrypted-pin>
```

**Step 4: Configure Network Segmentation**

```yaml
# Strict network policies for air-gapped deployment
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: deny-all-egress
  namespace: intent-gate
spec:
  podSelector: {}
  policyTypes:
    - Egress
  egress:
    - to:
        - namespaceSelector:
            matchLabels:
              name: intent-gate
    - to:
        - namespaceSelector:
            matchLabels:
              name: kube-system
          podSelector:
            matchLabels:
              k8s-app: kube-dns
      ports:
        - protocol: UDP
          port: 53
```

### Air-Gapped Considerations

| Component | Cloud Alternative | On-Prem Solution |
|-----------|-------------------|------------------|
| Kafka | MSK/Confluent Cloud | Strimzi/Confluent Platform |
| Redis | ElastiCache | Redis Cluster (self-managed) |
| Database | Aurora/Cloud SQL | PostgreSQL HA (Patroni) |
| KMS | Cloud KMS | Thales Luna / nShield HSM |
| Secrets | Cloud Secrets Manager | HashiCorp Vault Enterprise |
| Monitoring | CloudWatch | Prometheus + Grafana |
| Logging | CloudWatch Logs | ELK Stack / Splunk |

### Estimated Cost

| Component | Type | Annual Cost |
|-----------|------|-------------|
| Hardware (servers) | 6x Dell PowerEdge | ~$60,000 (one-time) |
| HSM | Thales Luna Network | ~$30,000 (one-time) |
| Vault Enterprise | License | ~$25,000/year |
| Red Hat OpenShift | License | ~$50,000/year |
| **Total (Year 1)** | | **~$165,000** |
| **Total (Year 2+)** | | **~$75,000/year** |

---

## Deployment Decision Tree

```
START
  │
  ├─▶ Is this for evaluation/POC?
  │     │
  │     ├─▶ YES ──▶ Use Scenario 1 (Docker Compose)
  │     │
  │     └─▶ NO
  │           │
  │           ├─▶ Must data stay on-premises?
  │           │     │
  │           │     ├─▶ YES ──▶ Use Scenario 5 (Air-Gapped)
  │           │     │
  │           │     └─▶ NO
  │           │           │
  │           │           ├─▶ Multi-cloud requirement?
  │           │           │     │
  │           │           │     ├─▶ YES ──▶ Use Scenario 4 (Multi-Cloud)
  │           │           │     │
  │           │           │     └─▶ NO
  │           │           │           │
  │           │           │           ├─▶ >20 developers?
  │           │           │           │     │
  │           │           │           │     ├─▶ YES ──▶ Scenario 3 (Enterprise)
  │           │           │           │     │
  │           │           │           │     └─▶ NO ──▶ Scenario 2 (Small Team)
  │           │           │           │
```

---

## Next Steps

1. **Choose your scenario** based on the decision tree above
2. **Review the detailed setup** in [IMPLEMENTATION_GUIDE.md](./IMPLEMENTATION_GUIDE.md)
3. **Start with Quick Start** for hands-on experience: [QUICKSTART.md](./QUICKSTART.md)
4. **Contact support** for enterprise deployment assistance

---

*Last updated: February 2026*
