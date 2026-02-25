export interface BaseConfig {
  serviceName: string;
  environment: 'development' | 'staging' | 'production';
  logLevel: string;
}

export interface KafkaConfig {
  brokers: string[];
  clientId: string;
  groupId?: string;
  ssl?: boolean;
  sasl?: {
    mechanism: 'plain' | 'scram-sha-256' | 'scram-sha-512';
    username: string;
    password: string;
  };
}

export interface RedisConfig {
  host: string;
  port: number;
  password?: string;
  tls?: boolean;
  db?: number;
}

export interface DatabaseConfig {
  connectionString: string;
  maxConnections?: number;
  ssl?: boolean;
}

export interface KMSConfig {
  region: string;
  keyId: string;
  endpoint?: string;
}

export function getEnvOrThrow(key: string): string {
  const value = process.env[key];
  if (!value) {
    throw new Error(`Missing required environment variable: ${key}`);
  }
  return value;
}

export function getEnvOrDefault(key: string, defaultValue: string): string {
  return process.env[key] || defaultValue;
}

export function getEnvAsNumber(key: string, defaultValue: number): number {
  const value = process.env[key];
  if (!value) return defaultValue;
  const parsed = parseInt(value, 10);
  if (isNaN(parsed)) return defaultValue;
  return parsed;
}

export function getEnvAsBoolean(key: string, defaultValue: boolean): boolean {
  const value = process.env[key];
  if (!value) return defaultValue;
  return value.toLowerCase() === 'true' || value === '1';
}

export function loadKafkaConfig(): KafkaConfig {
  return {
    brokers: getEnvOrThrow('KAFKA_BROKERS').split(','),
    clientId: getEnvOrDefault('KAFKA_CLIENT_ID', 'intent-gate'),
    groupId: process.env.KAFKA_GROUP_ID,
    ssl: getEnvAsBoolean('KAFKA_SSL', false),
    sasl: process.env.KAFKA_SASL_USERNAME
      ? {
          mechanism: (process.env.KAFKA_SASL_MECHANISM as 'plain' | 'scram-sha-256' | 'scram-sha-512') || 'plain',
          username: getEnvOrThrow('KAFKA_SASL_USERNAME'),
          password: getEnvOrThrow('KAFKA_SASL_PASSWORD'),
        }
      : undefined,
  };
}

export function loadRedisConfig(): RedisConfig {
  return {
    host: getEnvOrDefault('REDIS_HOST', 'localhost'),
    port: getEnvAsNumber('REDIS_PORT', 6379),
    password: process.env.REDIS_PASSWORD,
    tls: getEnvAsBoolean('REDIS_TLS', false),
    db: getEnvAsNumber('REDIS_DB', 0),
  };
}

export function loadDatabaseConfig(): DatabaseConfig {
  return {
    connectionString: getEnvOrThrow('DATABASE_URL'),
    maxConnections: getEnvAsNumber('DATABASE_MAX_CONNECTIONS', 10),
    ssl: getEnvAsBoolean('DATABASE_SSL', true),
  };
}
