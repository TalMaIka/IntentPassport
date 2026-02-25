import Ajv from 'ajv';
import addFormats from 'ajv-formats';
import type { DigitalIdentityTwin, IntentAttestation, TelemetryEvent } from './types';

import ditSchema from '../schema.json';
import attestationSchema from '../attestation.json';
import telemetrySchema from '../telemetry.json';

const ajv = new Ajv({ allErrors: true, strict: false });
addFormats(ajv);

const validateDIT = ajv.compile<DigitalIdentityTwin>(ditSchema);
const validateAttestation = ajv.compile<IntentAttestation>(attestationSchema);
const validateTelemetry = ajv.compile<TelemetryEvent>(telemetrySchema);

export interface ValidationResult<T> {
  valid: boolean;
  data?: T;
  errors?: string[];
}

export function validateDigitalIdentityTwin(data: unknown): ValidationResult<DigitalIdentityTwin> {
  const valid = validateDIT(data);
  if (valid) {
    return { valid: true, data: data as DigitalIdentityTwin };
  }
  return {
    valid: false,
    errors: validateDIT.errors?.map(e => `${e.instancePath} ${e.message}`) || ['Unknown validation error'],
  };
}

export function validateIntentAttestation(data: unknown): ValidationResult<IntentAttestation> {
  const valid = validateAttestation(data);
  if (valid) {
    return { valid: true, data: data as IntentAttestation };
  }
  return {
    valid: false,
    errors: validateAttestation.errors?.map(e => `${e.instancePath} ${e.message}`) || ['Unknown validation error'],
  };
}

export function validateTelemetryEvent(data: unknown): ValidationResult<TelemetryEvent> {
  const valid = validateTelemetry(data);
  if (valid) {
    return { valid: true, data: data as TelemetryEvent };
  }
  return {
    valid: false,
    errors: validateTelemetry.errors?.map(e => `${e.instancePath} ${e.message}`) || ['Unknown validation error'],
  };
}

export function generateDID(type: string, id: string): string {
  const sanitizedId = id.replace(/[^a-zA-Z0-9_-]/g, '-');
  return `did:intent:${type}:${sanitizedId}`;
}

export function parseDID(did: string): { method: string; type: string; id: string } | null {
  const match = did.match(/^did:intent:(job|pod|action|agent):(.+)$/);
  if (!match) return null;
  return {
    method: 'intent',
    type: match[1],
    id: match[2],
  };
}

export function isAttestationExpired(attestation: IntentAttestation): boolean {
  return new Date(attestation.validUntil) < new Date();
}

export function getAttestationTTL(attestation: IntentAttestation): number {
  const expiresAt = new Date(attestation.validUntil).getTime();
  const now = Date.now();
  return Math.max(0, Math.floor((expiresAt - now) / 1000));
}
