import pino from 'pino';

export interface LogContext {
  service: string;
  version?: string;
  environment?: string;
  traceId?: string;
  spanId?: string;
}

export function createLogger(context: LogContext): pino.Logger {
  return pino({
    name: context.service,
    level: process.env.LOG_LEVEL || 'info',
    base: {
      service: context.service,
      version: context.version,
      env: context.environment || process.env.NODE_ENV,
    },
    timestamp: pino.stdTimeFunctions.isoTime,
    formatters: {
      level: (label) => ({ level: label }),
    },
  });
}

export type Logger = pino.Logger;
