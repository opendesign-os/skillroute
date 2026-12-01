import type { Input } from '@skillroute/schemas'
import type { MaybeRefOrGetter } from 'vue'
import { keepPreviousData, mutationOptions, queryOptions } from '@tanstack/vue-query'
import { toValue } from 'vue'
import { invalidate, request } from '../client'

const all = ['sources'] as const

export const sources = {
  all,
  list: (filter: MaybeRefOrGetter<Input<'sources.list'>> = {}) =>
    queryOptions(() => ({
      queryKey: [...all, 'list', toValue(filter)] as const,
      queryFn: () => request('sources.list', toValue(filter)),
      placeholderData: keepPreviousData,
    })),
  bind: () =>
    mutationOptions({
      mutationFn: (input: Input<'sources.bind'>) => request('sources.bind', input),
      onSuccess: invalidate(all),
    }),
  unbind: () =>
    mutationOptions({
      mutationFn: (input: Input<'sources.unbind'>) => request('sources.unbind', input),
      onSuccess: invalidate(all),
    }),
  sync: () =>
    mutationOptions({
      mutationFn: (input: Input<'sources.sync'>) => request('sources.sync', input),
      onSuccess: invalidate(all, ['skills'], ['versions'], ['reviews']),
    }),
}
