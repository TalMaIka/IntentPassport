import { v4 as uuidv4 } from 'uuid';
import * as jose from 'jose';
import type { Config } from '../config.js';
import type { RedisClient } from './redis.js';
import type { KMSSigner } from './kms-signer.js';
import { createLogger } from '../logger.js';

const logger = createLogger('attestation-service');

export interface AttestationRequest {
  subjectDid: string;
  predictedIntent: {
    action: string;
    resources?: string[];
    confidence: number;
    topSignals?: string[];
    riskScore?: number;
  };
  scope?: {
    permissions: string[];
    ttlSeconds?: number;
    constraints?: {
      ipRange?: string[];
      sourceIdentity?: string;
      maxUsageCount?: number;
    };
  };
  context?: {
    requestId?: string;
    pipelineRun?: string;
    environment?: string;
    region?: string;
    simulationId?: string;
  };
}

export interface IssuedAttestation {
  id: string;
  credential: IntentAttestation;
  jwt: string;
  expiresAt: string;
}

export interface IntentAttestation {
  '@context': string[];
  id: string;
  type: string[];
  issuer: string;
  validFrom: string;
  validUntil: string;
  credentialSubject: {
    id: string;
    predictedIntent: {
      action: string;
      resources?: string[];
      confidence: number;
      topSignals?: string[];
      riskScore?: number;
      simulationId?: string;
    };
    scope: {
      permissions: string[];
      ttlSeconds: number;
      constraints?: {
        ipRange?: string[];
        sourceIdentity?: string;
        maxUsageCount?: number;
      };
    };
    context?: {
      requestId?: string;
      pipelineRun?: string;
      environment?: string;
      region?: string;
    };
  };
  credentialStatus?: {
    id: string;
    type: string;
    statusPurpose: string;
    statusListIndex: string;
    statusListCredential: string;
  };
  proof?: {
    type: string;
    cryptosuite: string;
    verificationMethod: string;
    proofPurpose: string;
    created: string;
    proofValue: string;
  };
}

export interface VerificationResult {
  valid: boolean;
  expired: boolean;
  revoked: boolean;
  permissionsGranted: string[];
  errors?: string[];
}

export class AttestationService {
  private redis: RedisClient;
  private signer: KMSSigner;
  private config: Config;
  private statusListIndex: number = 0;

  constructor(redis: RedisClient, signer: KMSSigner, config: Config) {
    this.redis = redis;
    this.signer = signer;
    this.config = config;
  }

  async issueAttestation(request: AttestationRequest): Promise<IssuedAttestation> {
    const id = `urn:uuid:${uuidv4()}`;
    const now = new Date();
    const ttlSeconds = request.scope?.ttlSeconds || this.config.defaultTtlSeconds;
    const expiresAt = new Date(now.getTime() + ttlSeconds * 1000);

    const defaultPermissions = this.derivePermissions(request.predictedIntent);
    const permissions = request.scope?.permissions || defaultPermissions;

    const credential: IntentAttestation = {
      '@context': [
        'https://www.w3.org/ns/credentials/v2',
        'https://intent-gate.io/contexts/attestation/v1',
      ],
      id,
      type: ['VerifiableCredential', 'IntentAttestation'],
      issuer: this.config.issuerDid,
      validFrom: now.toISOString(),
      validUntil: expiresAt.toISOString(),
      credentialSubject: {
        id: request.subjectDid,
        predictedIntent: {
          action: request.predictedIntent.action,
          resources: request.predictedIntent.resources,
          confidence: request.predictedIntent.confidence,
          topSignals: request.predictedIntent.topSignals,
          riskScore: request.predictedIntent.riskScore,
          simulationId: request.context?.simulationId,
        },
        scope: {
          permissions,
          ttlSeconds,
          constraints: request.scope?.constraints,
        },
        context: request.context ? {
          requestId: request.context.requestId,
          pipelineRun: request.context.pipelineRun,
          environment: request.context.environment,
          region: request.context.region,
        } : undefined,
      },
      credentialStatus: {
        id: `${this.config.issuerDid}/status/${this.statusListIndex}`,
        type: 'BitstringStatusListEntry',
        statusPurpose: 'revocation',
        statusListIndex: String(this.statusListIndex++),
        statusListCredential: `${this.config.issuerDid}/status-list`,
      },
    };

    const jwt = await this.signAsJWT(credential);

    await this.redis.setAttestationCache(id, {
      credential,
      jwt,
      issuedAt: now.toISOString(),
      expiresAt: expiresAt.toISOString(),
      revoked: false,
    }, ttlSeconds);

    logger.info({
      attestationId: id,
      subjectDid: request.subjectDid,
      action: request.predictedIntent.action,
      ttlSeconds,
    }, 'Attestation issued');

    return {
      id,
      credential,
      jwt,
      expiresAt: expiresAt.toISOString(),
    };
  }

  private derivePermissions(intent: AttestationRequest['predictedIntent']): string[] {
    const permissionMap: Record<string, string[]> = {
      read: ['secretsmanager:GetSecretValue', 'secretsmanager:DescribeSecret'],
      write: ['secretsmanager:GetSecretValue', 'secretsmanager:PutSecretValue'],
      execute: ['secretsmanager:GetSecretValue', 'lambda:InvokeFunction'],
      delete: ['secretsmanager:DeleteSecret'],
      admin: ['secretsmanager:*', 'iam:*'],
    };

    return permissionMap[intent.action] || ['secretsmanager:GetSecretValue'];
  }

  private async signAsJWT(credential: IntentAttestation): Promise<string> {
    const header = {
      alg: 'ES256',
      typ: 'JWT',
      kid: `${this.config.issuerDid}#key-1`,
    };

    const payload = {
      iss: this.config.issuerDid,
      sub: credential.credentialSubject.id,
      jti: credential.id,
      nbf: Math.floor(new Date(credential.validFrom).getTime() / 1000),
      exp: Math.floor(new Date(credential.validUntil).getTime() / 1000),
      iat: Math.floor(Date.now() / 1000),
      vc: credential,
    };

    const jwt = await this.signer.signJWT(header, payload);
    return jwt;
  }

  async verifyAttestation(
    credentialOrJwt: string,
    resource: string,
    requiredPermissions?: string[],
  ): Promise<VerificationResult> {
    const errors: string[] = [];
    let credential: IntentAttestation;

    try {
      if (credentialOrJwt.startsWith('ey')) {
        const decoded = jose.decodeJwt(credentialOrJwt);
        credential = decoded.vc as IntentAttestation;

        const verified = await this.signer.verifyJWT(credentialOrJwt);
        if (!verified) {
          return { valid: false, expired: false, revoked: false, permissionsGranted: [], errors: ['Invalid signature'] };
        }
      } else {
        credential = JSON.parse(credentialOrJwt);
      }
    } catch (e) {
      return { valid: false, expired: false, revoked: false, permissionsGranted: [], errors: ['Invalid credential format'] };
    }

    const now = new Date();
    const validFrom = new Date(credential.validFrom);
    const validUntil = new Date(credential.validUntil);

    if (now < validFrom) {
      errors.push('Credential not yet valid');
    }

    const expired = now > validUntil;
    if (expired) {
      errors.push('Credential has expired');
    }

    const cached = await this.redis.getAttestationCache(credential.id);
    const revoked = cached?.revoked === true;
    if (revoked) {
      errors.push('Credential has been revoked');
    }

    const grantedPermissions = credential.credentialSubject.scope.permissions;
    const hasPermissions = !requiredPermissions || requiredPermissions.every(
      (p) => grantedPermissions.includes(p) || grantedPermissions.includes('*'),
    );

    if (!hasPermissions) {
      errors.push('Insufficient permissions');
    }

    const resources = credential.credentialSubject.predictedIntent.resources || [];
    const resourceMatch = resources.length === 0 || resources.some(
      (r) => resource.startsWith(r) || r === '*',
    );

    if (!resourceMatch) {
      errors.push('Resource not covered by attestation');
    }

    return {
      valid: errors.length === 0,
      expired,
      revoked,
      permissionsGranted: grantedPermissions,
      errors: errors.length > 0 ? errors : undefined,
    };
  }

  async revokeAttestation(id: string, reason: string): Promise<void> {
    const cached = await this.redis.getAttestationCache(id);
    if (cached) {
      cached.revoked = true;
      cached.revokedAt = new Date().toISOString();
      cached.revocationReason = reason;
      await this.redis.setAttestationCache(id, cached, 86400);
    }

    logger.info({ attestationId: id, reason }, 'Attestation revoked');
  }

  async getAttestation(id: string): Promise<IntentAttestation | null> {
    const cached = await this.redis.getAttestationCache(id);
    return cached?.credential || null;
  }

  async getAttestationStatus(id: string): Promise<{ revoked: boolean; expiresAt?: string }> {
    const cached = await this.redis.getAttestationCache(id);
    if (!cached) {
      return { revoked: false };
    }

    return {
      revoked: cached.revoked,
      expiresAt: cached.expiresAt,
    };
  }
}
