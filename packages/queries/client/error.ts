import type { ErrorModel } from '@skillroute/models/ingest'

export type ApiError = Error & { status?: number; info?: ErrorModel }

export const invalid = (error: unknown): Record<string, string> =>
  Object.fromEntries(((error as ApiError | null)?.info?.errors ?? []).flatMap((item) => (item.location ? [[item.location, item.message]] : [])))
