import type { ErrorModel } from '@skillroute/models/ingest'

export type ApiError = Error & { status?: number; info?: ErrorModel }

export const violations = (error: unknown): Record<string, string> =>
  Object.fromEntries(
    ((error as ApiError | null)?.info?.errors ?? []).flatMap((item) => {
      const path = item.location?.split('.').slice(1).join('.')
      return path ? [[path, item.message]] : []
    }),
  )

export const reason = (error: unknown): string => (error as ApiError | null)?.info?.detail || (error as ApiError | null)?.message || ''
