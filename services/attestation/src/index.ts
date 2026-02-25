import express from 'express';
import pinoHttp from 'pino-http';
import { createLogger } from './logger.js';
import { config } from './config.js';
import { attestationRouter } from './routes/attestation.js';
import { healthRouter } from './routes/health.js';
import { AttestationService } from './services/attestation.js';
import { RedisClient } from './services/redis.js';
import { KMSSigner } from './services/kms-signer.js';

const logger = createLogger('attestation-service');

async function main() {
  logger.info({ config: { ...config, kmsKeyId: '***' } }, 'Starting Attestation Service');

  const redis = new RedisClient(config.redis);
  await redis.connect();

  const signer = new KMSSigner(config.kms);
  await signer.initialize();

  const attestationService = new AttestationService(redis, signer, config);

  const app = express();

  app.use(express.json());
  app.use(pinoHttp({ logger }));

  app.use('/health', healthRouter);
  app.use('/api/v1', attestationRouter(attestationService));

  app.use((err: Error, req: express.Request, res: express.Response, next: express.NextFunction) => {
    logger.error({ err }, 'Unhandled error');
    res.status(500).json({ error: { code: 'INTERNAL_ERROR', message: 'Internal server error' } });
  });

  const server = app.listen(config.port, () => {
    logger.info({ port: config.port }, 'Attestation service listening');
  });

  async function shutdown() {
    logger.info('Shutting down...');
    server.close();
    await redis.disconnect();
    process.exit(0);
  }

  process.on('SIGINT', shutdown);
  process.on('SIGTERM', shutdown);

  await subscribeToRequests(redis, attestationService);
}

async function subscribeToRequests(redis: RedisClient, service: AttestationService) {
  const subscriber = redis.getSubscriber();

  await subscriber.subscribe('attestation:requests', async (message) => {
    try {
      const request = JSON.parse(message);
      logger.info({ eventId: request.eventId }, 'Processing attestation request from PSim');

      const attestation = await service.issueAttestation({
        subjectDid: request.did,
        predictedIntent: request.predictedIntent,
        context: {
          requestId: request.eventId,
          simulationId: request.simulationId,
        },
      });

      await redis.publish('attestation:issued', JSON.stringify({
        eventId: request.eventId,
        attestationId: attestation.id,
        jwt: attestation.jwt,
        expiresAt: attestation.expiresAt,
      }));

      logger.info({ eventId: request.eventId, attestationId: attestation.id }, 'Attestation issued');
    } catch (error) {
      logger.error({ error, message }, 'Failed to process attestation request');
    }
  });

  logger.info('Subscribed to attestation:requests channel');
}

main().catch((err) => {
  console.error('Fatal error:', err);
  process.exit(1);
});
