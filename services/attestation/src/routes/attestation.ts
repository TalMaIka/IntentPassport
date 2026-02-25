import { Router } from 'express';
import { z } from 'zod';
import type { AttestationService } from '../services/attestation.js';

const AttestationRequestSchema = z.object({
  subjectDid: z.string().startsWith('did:intent:'),
  predictedIntent: z.object({
    action: z.enum(['read', 'write', 'execute', 'delete', 'admin']),
    resources: z.array(z.string()).optional(),
    confidence: z.number().min(0).max(1),
    topSignals: z.array(z.string()).optional(),
    riskScore: z.number().min(0).max(1).optional(),
  }),
  scope: z.object({
    permissions: z.array(z.string()),
    ttlSeconds: z.number().min(1).max(3600).optional(),
    constraints: z.object({
      ipRange: z.array(z.string()).optional(),
      sourceIdentity: z.string().optional(),
      maxUsageCount: z.number().optional(),
    }).optional(),
  }).optional(),
  context: z.object({
    requestId: z.string().optional(),
    pipelineRun: z.string().optional(),
    environment: z.enum(['development', 'staging', 'production']).optional(),
    region: z.string().optional(),
    simulationId: z.string().optional(),
  }).optional(),
});

const VerifyRequestSchema = z.object({
  credential: z.string(),
  resource: z.string(),
  requiredPermissions: z.array(z.string()).optional(),
});

const RevokeRequestSchema = z.object({
  credentialId: z.string(),
  reason: z.string(),
});

export function attestationRouter(service: AttestationService): Router {
  const router = Router();

  router.post('/attest', async (req, res, next) => {
    try {
      const parsed = AttestationRequestSchema.safeParse(req.body);
      if (!parsed.success) {
        return res.status(400).json({
          error: {
            code: 'VALIDATION_ERROR',
            message: 'Invalid request',
            details: parsed.error.errors,
          },
        });
      }

      const attestation = await service.issueAttestation(parsed.data);

      res.json({
        id: attestation.id,
        credential: attestation.credential,
        jwt: attestation.jwt,
        expiresAt: attestation.expiresAt,
      });
    } catch (error) {
      next(error);
    }
  });

  router.post('/verify', async (req, res, next) => {
    try {
      const parsed = VerifyRequestSchema.safeParse(req.body);
      if (!parsed.success) {
        return res.status(400).json({
          error: {
            code: 'VALIDATION_ERROR',
            message: 'Invalid request',
            details: parsed.error.errors,
          },
        });
      }

      const result = await service.verifyAttestation(
        parsed.data.credential,
        parsed.data.resource,
        parsed.data.requiredPermissions,
      );

      res.json(result);
    } catch (error) {
      next(error);
    }
  });

  router.post('/revoke', async (req, res, next) => {
    try {
      const parsed = RevokeRequestSchema.safeParse(req.body);
      if (!parsed.success) {
        return res.status(400).json({
          error: {
            code: 'VALIDATION_ERROR',
            message: 'Invalid request',
            details: parsed.error.errors,
          },
        });
      }

      await service.revokeAttestation(parsed.data.credentialId, parsed.data.reason);

      res.json({ success: true });
    } catch (error) {
      next(error);
    }
  });

  router.get('/attestations/:id', async (req, res, next) => {
    try {
      const attestation = await service.getAttestation(req.params.id);
      if (!attestation) {
        return res.status(404).json({
          error: { code: 'NOT_FOUND', message: 'Attestation not found' },
        });
      }

      res.json(attestation);
    } catch (error) {
      next(error);
    }
  });

  router.get('/status/:id', async (req, res, next) => {
    try {
      const status = await service.getAttestationStatus(req.params.id);
      res.json(status);
    } catch (error) {
      next(error);
    }
  });

  return router;
}
