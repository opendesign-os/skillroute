import pino from 'pino'

export const logger = pino(
  { serializers: { args: (values: unknown[]) => values.map((value) => (value instanceof Error ? pino.stdSerializers.err(value) : value)) } },
  pino.destination({ dest: 2, sync: true }),
)
