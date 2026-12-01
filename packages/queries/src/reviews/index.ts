import { queryOptions } from '@tanstack/vue-query'
import { request } from '../client'

const all = ['reviews'] as const

export const reviews = {
  all,
  list: () =>
    queryOptions({
      queryKey: [...all, 'list'] as const,
      queryFn: () => request('reviews.list'),
    }),
}
