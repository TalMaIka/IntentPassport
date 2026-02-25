import { KMSClient, SignCommand, VerifyCommand, GetPublicKeyCommand } from '@aws-sdk/client-kms';
import * as jose from 'jose';
import { createLogger } from '../logger.js';

const logger = createLogger('kms-signer');

export interface KMSConfig {
  region: string;
  keyId: string;
  endpoint?: string;
}

export class KMSSigner {
  private client: KMSClient;
  private keyId: string;
  private publicKey: jose.KeyLike | null = null;
  private useLocalSigning: boolean = false;
  private localKeyPair: { privateKey: jose.KeyLike; publicKey: jose.KeyLike } | null = null;

  constructor(config: KMSConfig) {
    this.keyId = config.keyId;
    this.client = new KMSClient({
      region: config.region,
      endpoint: config.endpoint,
    });
  }

  async initialize(): Promise<void> {
    try {
      const command = new GetPublicKeyCommand({ KeyId: this.keyId });
      const response = await this.client.send(command);

      if (response.PublicKey) {
        this.publicKey = await jose.importSPKI(
          Buffer.from(response.PublicKey).toString('base64'),
          'ES256',
        );
        logger.info({ keyId: this.keyId }, 'KMS public key loaded');
      }
    } catch (error) {
      logger.warn({ error }, 'KMS not available, using local signing for development');
      this.useLocalSigning = true;
      await this.generateLocalKeyPair();
    }
  }

  private async generateLocalKeyPair(): Promise<void> {
    const { publicKey, privateKey } = await jose.generateKeyPair('ES256');
    this.localKeyPair = { publicKey, privateKey };
    this.publicKey = publicKey;
    logger.info('Generated local key pair for development');
  }

  async signJWT(header: jose.JWTHeaderParameters, payload: jose.JWTPayload): Promise<string> {
    if (this.useLocalSigning && this.localKeyPair) {
      const jwt = await new jose.SignJWT(payload)
        .setProtectedHeader(header)
        .sign(this.localKeyPair.privateKey);
      return jwt;
    }

    const encodedHeader = jose.base64url.encode(JSON.stringify(header));
    const encodedPayload = jose.base64url.encode(JSON.stringify(payload));
    const signingInput = `${encodedHeader}.${encodedPayload}`;

    const hash = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(signingInput));

    const command = new SignCommand({
      KeyId: this.keyId,
      Message: new Uint8Array(hash),
      MessageType: 'DIGEST',
      SigningAlgorithm: 'ECDSA_SHA_256',
    });

    const response = await this.client.send(command);

    if (!response.Signature) {
      throw new Error('KMS signing failed: no signature returned');
    }

    const derSignature = response.Signature;
    const r = derSignature.slice(4, 4 + derSignature[3]);
    const sOffset = 4 + derSignature[3] + 2;
    const s = derSignature.slice(sOffset);

    const rawSignature = new Uint8Array(64);
    rawSignature.set(r.length === 32 ? r : r.slice(-32), 32 - Math.min(r.length, 32));
    rawSignature.set(s.length === 32 ? s : s.slice(-32), 64 - Math.min(s.length, 32));

    const encodedSignature = jose.base64url.encode(rawSignature);

    return `${signingInput}.${encodedSignature}`;
  }

  async verifyJWT(token: string): Promise<boolean> {
    if (!this.publicKey) {
      throw new Error('Public key not initialized');
    }

    try {
      if (this.useLocalSigning) {
        await jose.jwtVerify(token, this.publicKey);
        return true;
      }

      const parts = token.split('.');
      if (parts.length !== 3) {
        return false;
      }

      const signingInput = `${parts[0]}.${parts[1]}`;
      const signature = jose.base64url.decode(parts[2]);

      const derSignature = this.rawToDer(signature);

      const hash = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(signingInput));

      const command = new VerifyCommand({
        KeyId: this.keyId,
        Message: new Uint8Array(hash),
        MessageType: 'DIGEST',
        Signature: derSignature,
        SigningAlgorithm: 'ECDSA_SHA_256',
      });

      const response = await this.client.send(command);
      return response.SignatureValid === true;
    } catch (error) {
      logger.error({ error }, 'JWT verification failed');
      return false;
    }
  }

  private rawToDer(raw: Uint8Array): Uint8Array {
    const r = raw.slice(0, 32);
    const s = raw.slice(32, 64);

    const rLen = r[0] & 0x80 ? 33 : 32;
    const sLen = s[0] & 0x80 ? 33 : 32;

    const der = new Uint8Array(6 + rLen + sLen);
    der[0] = 0x30;
    der[1] = 4 + rLen + sLen;
    der[2] = 0x02;
    der[3] = rLen;
    if (rLen === 33) {
      der[4] = 0x00;
      der.set(r, 5);
    } else {
      der.set(r, 4);
    }
    der[4 + rLen] = 0x02;
    der[5 + rLen] = sLen;
    if (sLen === 33) {
      der[6 + rLen] = 0x00;
      der.set(s, 7 + rLen);
    } else {
      der.set(s, 6 + rLen);
    }

    return der;
  }

  getPublicKey(): jose.KeyLike | null {
    return this.publicKey;
  }
}
