export interface Config {
  serviceName: string;
  environment: string;
  port: number;
  issuerDid: string;
  defaultTtlSeconds: number;
  maxTtlSeconds: number;
  redis: {
    host: string;
    port: number;
    password?: string;
    db: number;
  };
  kms: {
    region: string;
    keyId: string;
    endpoint?: string;
  };
}

function getEnv(key: string, defaultValue?: string): string {
  const value = process.env[key];
  if (!value && defaultValue === undefined) {
    throw new Error(`Missing required environment variable: ${key}`);
  }
  return value || defaultValue!;
}

function getEnvInt(key: string, defaultValue: number): number {
  const value = process.env[key];
  if (!value) return defaultValue;
  const parsed = parseInt(value, 10);
  return isNaN(parsed) ? defaultValue : parsed;
}

export const config: Config = {
  serviceName: getEnv('SERVICE_NAME', 'intent-gate-attestation'),
  environment: getEnv('ENVIRONMENT', 'development'),
  port: getEnvInt('PORT', 8081),
  issuerDid: getEnv('ISSUER_DID', 'did:intent:issuer:local-dev'),
  defaultTtlSeconds: getEnvInt('DEFAULT_TTL_SECONDS', 60),
  maxTtlSeconds: getEnvInt('MAX_TTL_SECONDS', 3600),
  redis: {
    host: getEnv('REDIS_HOST', 'localhost'),
    port: getEnvInt('REDIS_PORT', 6379),
    password: process.env.REDIS_PASSWORD,
    db: getEnvInt('REDIS_DB', 0),
  },
  kms: {
    region: getEnv('AWS_REGION', 'us-east-1'),
    keyId: getEnv('KMS_KEY_ID', 'alias/intent-gate-signing'),
    endpoint: process.env.KMS_ENDPOINT,
  },
};
