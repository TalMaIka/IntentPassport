import { createHash, randomBytes } from 'crypto';

export function sha256(data: string | Buffer): string {
  return createHash('sha256').update(data).digest('hex');
}

export function generateCodeHash(code: string): string {
  return `sha256:${sha256(code)}`;
}

export function generateRandomId(prefix: string = '', length: number = 16): string {
  const id = randomBytes(length).toString('hex');
  return prefix ? `${prefix}-${id}` : id;
}

export function generateNonce(): string {
  return randomBytes(32).toString('base64url');
}

export function constantTimeCompare(a: string, b: string): boolean {
  if (a.length !== b.length) {
    return false;
  }
  let result = 0;
  for (let i = 0; i < a.length; i++) {
    result |= a.charCodeAt(i) ^ b.charCodeAt(i);
  }
  return result === 0;
}

export function base64Encode(data: string | Buffer): string {
  const buffer = typeof data === 'string' ? Buffer.from(data) : data;
  return buffer.toString('base64url');
}

export function base64Decode(data: string): Buffer {
  return Buffer.from(data, 'base64url');
}

export interface JWTHeader {
  alg: string;
  typ: string;
  kid?: string;
}

export interface JWTPayload {
  iss: string;
  sub: string;
  aud?: string | string[];
  exp: number;
  nbf?: number;
  iat: number;
  jti?: string;
  [key: string]: unknown;
}

export function decodeJWT(token: string): { header: JWTHeader; payload: JWTPayload; signature: string } {
  const parts = token.split('.');
  if (parts.length !== 3) {
    throw new Error('Invalid JWT format');
  }

  const header = JSON.parse(base64Decode(parts[0]).toString('utf-8')) as JWTHeader;
  const payload = JSON.parse(base64Decode(parts[1]).toString('utf-8')) as JWTPayload;

  return { header, payload, signature: parts[2] };
}

export function isJWTExpired(payload: JWTPayload): boolean {
  return payload.exp < Math.floor(Date.now() / 1000);
}
