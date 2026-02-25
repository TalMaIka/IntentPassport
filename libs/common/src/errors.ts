export class IntentGateError extends Error {
  public readonly code: string;
  public readonly statusCode: number;
  public readonly details?: Record<string, unknown>;

  constructor(message: string, code: string, statusCode: number = 500, details?: Record<string, unknown>) {
    super(message);
    this.name = 'IntentGateError';
    this.code = code;
    this.statusCode = statusCode;
    this.details = details;
    Error.captureStackTrace(this, this.constructor);
  }

  toJSON() {
    return {
      error: {
        code: this.code,
        message: this.message,
        details: this.details,
      },
    };
  }
}

export class ValidationError extends IntentGateError {
  constructor(message: string, details?: Record<string, unknown>) {
    super(message, 'VALIDATION_ERROR', 400, details);
    this.name = 'ValidationError';
  }
}

export class NotFoundError extends IntentGateError {
  constructor(resource: string, id: string) {
    super(`${resource} not found: ${id}`, 'NOT_FOUND', 404, { resource, id });
    this.name = 'NotFoundError';
  }
}

export class UnauthorizedError extends IntentGateError {
  constructor(message: string = 'Unauthorized') {
    super(message, 'UNAUTHORIZED', 401);
    this.name = 'UnauthorizedError';
  }
}

export class ForbiddenError extends IntentGateError {
  constructor(message: string = 'Forbidden') {
    super(message, 'FORBIDDEN', 403);
    this.name = 'ForbiddenError';
  }
}

export class AttestationExpiredError extends IntentGateError {
  constructor(attestationId: string) {
    super(`Attestation expired: ${attestationId}`, 'ATTESTATION_EXPIRED', 401, { attestationId });
    this.name = 'AttestationExpiredError';
  }
}

export class AttestationRevokedError extends IntentGateError {
  constructor(attestationId: string) {
    super(`Attestation revoked: ${attestationId}`, 'ATTESTATION_REVOKED', 401, { attestationId });
    this.name = 'AttestationRevokedError';
  }
}

export class InsufficientPermissionsError extends IntentGateError {
  constructor(required: string[], granted: string[]) {
    super('Insufficient permissions in attestation', 'INSUFFICIENT_PERMISSIONS', 403, { required, granted });
    this.name = 'InsufficientPermissionsError';
  }
}

export class SimulationError extends IntentGateError {
  constructor(message: string, details?: Record<string, unknown>) {
    super(message, 'SIMULATION_ERROR', 500, details);
    this.name = 'SimulationError';
  }
}

export class SigningError extends IntentGateError {
  constructor(message: string) {
    super(message, 'SIGNING_ERROR', 500);
    this.name = 'SigningError';
  }
}
