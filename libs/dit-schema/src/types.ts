export type IdentityType = 'jenkins-job' | 'k8s-pod' | 'github-action' | 'gitlab-pipeline' | 'ai-agent';

export type ActionType = 
  | 'build-start' 
  | 'build-end' 
  | 'step-execute' 
  | 'secret-request' 
  | 'secret-access' 
  | 'deploy' 
  | 'api-call' 
  | 'resource-access';

export type ActionOutcome = 'success' | 'failure' | 'denied' | 'pending';

export type ResourceType = 'secret' | 'database' | 'storage' | 'api' | 'compute' | 'other';

export type Sensitivity = 'public' | 'internal' | 'confidential' | 'restricted';

export type RiskLevel = 'low' | 'medium' | 'high' | 'critical';

export type IntentAction = 'read' | 'write' | 'execute' | 'delete' | 'admin';

export type TriggerType = 'push' | 'pull_request' | 'schedule' | 'manual' | 'api' | 'webhook';

export type Environment = 'development' | 'staging' | 'production';

export interface Action {
  timestamp: string;
  type: ActionType;
  target?: string;
  outcome?: ActionOutcome;
  metadata?: Record<string, unknown>;
}

export interface ResourceTarget {
  resourceId: string;
  resourceType?: ResourceType;
  sensitivity: Sensitivity;
  accessCount?: number;
  lastAccess?: string;
  permissions?: string[];
}

export interface DigitalIdentityTwin {
  did: string;
  type: IdentityType;
  identity: {
    codeHash: string;
    sbom?: Array<{
      name: string;
      version: string;
      purl?: string;
    }>;
    pipelineName?: string;
    triggerUser?: string;
    repoUrl?: string;
    commitHash?: string;
    branch?: string;
    imageDigest?: string;
    namespace?: string;
    serviceAccount?: string;
  };
  behavior: {
    recentActions?: Action[];
    resourceTargets?: ResourceTarget[];
    lastAttestation?: string;
    attestationCount?: number;
    anomalyScore?: number;
    riskLevel?: RiskLevel;
  };
  metadata: {
    created: string;
    updated: string;
    version?: number;
    owners?: string[];
    tags?: Record<string, string>;
    ttl?: number;
  };
}

export interface PredictedIntent {
  action: IntentAction;
  resources?: string[];
  confidence: number;
  topSignals?: string[];
  riskScore?: number;
  simulationId?: string;
}

export interface Scope {
  permissions: string[];
  ttlSeconds: number;
  constraints?: {
    ipRange?: string[];
    sourceIdentity?: string;
    maxUsageCount?: number;
  };
}

export interface AttestationContext {
  requestId?: string;
  pipelineRun?: string;
  environment?: Environment;
  region?: string;
}

export interface DataIntegrityProof {
  type: 'DataIntegrityProof';
  cryptosuite: 'eddsa-rdfc-2022' | 'ecdsa-rdfc-2019' | 'ecdsa-sd-2023';
  verificationMethod: string;
  proofPurpose: 'assertionMethod' | 'authentication';
  created?: string;
  proofValue: string;
  challenge?: string;
  domain?: string;
}

export interface CredentialStatus {
  id: string;
  type: 'BitstringStatusListEntry' | 'RevocationList2020Status';
  statusPurpose?: 'revocation' | 'suspension';
  statusListIndex?: string;
  statusListCredential?: string;
}

export interface IntentAttestation {
  '@context': string[];
  id?: string;
  type: string[];
  issuer: string | { id: string; name?: string };
  validFrom: string;
  validUntil: string;
  credentialSubject: {
    id: string;
    predictedIntent: PredictedIntent;
    scope: Scope;
    context?: AttestationContext;
  };
  credentialStatus?: CredentialStatus;
  proof?: DataIntegrityProof | DataIntegrityProof[];
}

export interface TelemetryEventSource {
  type: 'jenkins' | 'k8s-pod' | 'github-action' | 'gitlab-pipeline' | 'ai-agent' | 'custom';
  id: string;
  did?: string;
  collector?: {
    name: string;
    version: string;
  };
}

export interface TelemetryEventContext {
  pipelineName?: string;
  buildNumber?: number;
  triggerUser?: string;
  triggerType?: TriggerType;
  repoUrl?: string;
  commitHash?: string;
  codeHash?: string;
  branch?: string;
  environment?: Environment;
  kubernetes?: {
    namespace?: string;
    podName?: string;
    containerName?: string;
    serviceAccount?: string;
    nodeId?: string;
  };
}

export type TelemetryActionType =
  | 'build-start'
  | 'build-end'
  | 'step-start'
  | 'step-end'
  | 'secret-request'
  | 'secret-access'
  | 'deploy-start'
  | 'deploy-end'
  | 'api-call'
  | 'resource-access'
  | 'attestation-request'
  | 'error';

export interface TelemetryEventAction {
  type: TelemetryActionType;
  target?: string;
  outcome?: 'success' | 'failure' | 'denied' | 'pending' | 'timeout';
  duration?: number;
  metadata?: Record<string, unknown>;
  secretRequest?: {
    secretId: string;
    secretType: 'aws-secrets-manager' | 'vault' | 'k8s-secret' | 'env-var';
    requestedPermissions?: string[];
  };
  error?: {
    code: string;
    message: string;
    stack?: string;
  };
}

export interface TracingInfo {
  traceId?: string;
  spanId?: string;
  parentSpanId?: string;
}

export interface TelemetryEvent {
  eventId: string;
  timestamp: string;
  source: TelemetryEventSource;
  context?: TelemetryEventContext;
  action: TelemetryEventAction;
  tracing?: TracingInfo;
}

export interface AttestationRequest {
  subjectDid: string;
  requestedResources: string[];
  requestedPermissions: string[];
  context?: TelemetryEventContext;
  ttlSeconds?: number;
}

export interface AttestationResponse {
  attestation: IntentAttestation;
  jwt?: string;
  expiresAt: string;
}

export interface VerificationRequest {
  credential: string;
  resource: string;
  requiredPermissions?: string[];
}

export interface VerificationResult {
  valid: boolean;
  expired: boolean;
  revoked: boolean;
  permissionsGranted: string[];
  errors?: string[];
}
