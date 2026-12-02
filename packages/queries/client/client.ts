import type { QueryClientConfig } from '@tanstack/vue-query'
import type { ApiError } from './error'
import { QueryClient } from '@tanstack/vue-query'

export function createClient(config: QueryClientConfig = {}) {
  return new QueryClient({
    ...config,
    defaultOptions: {
      queries: {
        staleTime: 60_000,
        refetchOnWindowFocus: false,
        retry: (count, error) => ((error as ApiError).status ?? 500) >= 500 && count < 2,
      },
    },
  })
}
