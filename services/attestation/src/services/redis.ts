import Redis from 'ioredis';
import { createLogger } from '../logger.js';

const logger = createLogger('redis-client');

export interface RedisConfig {
  host: string;
  port: number;
  password?: string;
  db: number;
}

interface CachedAttestation {
  credential: any;
  jwt: string;
  issuedAt: string;
  expiresAt: string;
  revoked: boolean;
  revokedAt?: string;
  revocationReason?: string;
}

export class RedisClient {
  private client: Redis;
  private subscriber: Redis;
  private config: RedisConfig;

  constructor(config: RedisConfig) {
    this.config = config;
    this.client = new Redis({
      host: config.host,
      port: config.port,
      password: config.password,
      db: config.db,
      lazyConnect: true,
    });

    this.subscriber = new Redis({
      host: config.host,
      port: config.port,
      password: config.password,
      db: config.db,
      lazyConnect: true,
    });
  }

  async connect(): Promise<void> {
    await this.client.connect();
    await this.subscriber.connect();
    logger.info({ host: this.config.host, port: this.config.port }, 'Connected to Redis');
  }

  async disconnect(): Promise<void> {
    await this.client.quit();
    await this.subscriber.quit();
    logger.info('Disconnected from Redis');
  }

  getSubscriber(): Redis {
    return this.subscriber;
  }

  async publish(channel: string, message: string): Promise<void> {
    await this.client.publish(channel, message);
  }

  async setAttestationCache(id: string, data: CachedAttestation, ttlSeconds: number): Promise<void> {
    const key = `attestation:${id}`;
    await this.client.setex(key, ttlSeconds, JSON.stringify(data));
  }

  async getAttestationCache(id: string): Promise<CachedAttestation | null> {
    const key = `attestation:${id}`;
    const data = await this.client.get(key);
    if (!data) return null;
    return JSON.parse(data);
  }

  async deleteAttestationCache(id: string): Promise<void> {
    const key = `attestation:${id}`;
    await this.client.del(key);
  }

  async getDIT(did: string): Promise<Record<string, string> | null> {
    const key = `dit:${did}`;
    const data = await this.client.hgetall(key);
    if (Object.keys(data).length === 0) return null;
    return data;
  }
}
