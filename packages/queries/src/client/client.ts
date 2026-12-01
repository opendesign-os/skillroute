import type { QueryClientConfig } from '@tanstack/vue-query'
import { QueryClient } from '@tanstack/vue-query'
import { ApiError } from './request'

export function createClient(config: QueryClientConfig = {}) {
  return new QueryClient({
    ...config,
    defaultOptions: {
      queries: {
        staleTime: 60_000,
        refetchOnWindowFocus: false,
        retry: (count, error) => !(error instanceof ApiError && error.status < 500) && count < 2,
      },
    },
  })
}
