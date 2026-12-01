import { mutationOptions, queryOptions } from '@tanstack/vue-query'
import { request } from '../client'

const all = ['service'] as const

export const service = {
  all,
  health: () =>
    queryOptions({
      queryKey: [...all, 'health'] as const,
      queryFn: () => request('service.health'),
    }),
  rebuild: () =>
    mutationOptions({
      mutationFn: () => request('service.rebuild'),
    }),
}
