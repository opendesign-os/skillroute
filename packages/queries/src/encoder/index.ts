import type { Input } from '@skillroute/schemas'
import type { MaybeRefOrGetter } from 'vue'
import { keepPreviousData, mutationOptions, queryOptions } from '@tanstack/vue-query'
import { toValue } from 'vue'
import { invalidate, request } from '../client'

const all = ['encoder'] as const

export const encoder = {
  all,
  health: () =>
    queryOptions({
      queryKey: [...all, 'health'] as const,
      queryFn: () => request('encoder.health'),
    }),
  search: (query: MaybeRefOrGetter<Input<'encoder.search'>>) =>
    queryOptions(() => ({
      queryKey: [...all, 'search', toValue(query)] as const,
      queryFn: () => request('encoder.search', toValue(query)),
      placeholderData: keepPreviousData,
    })),
  duplicates: (draft: MaybeRefOrGetter<Input<'encoder.duplicates'>>) =>
    queryOptions(() => ({
      queryKey: [...all, 'duplicates', toValue(draft)] as const,
      queryFn: () => request('encoder.duplicates', toValue(draft)),
    })),
  similarity: (comparison: MaybeRefOrGetter<Input<'encoder.similarity'>>) =>
    queryOptions(() => ({
      queryKey: [...all, 'similarity', toValue(comparison)] as const,
      queryFn: () => request('encoder.similarity', toValue(comparison)),
    })),
  encode: () =>
    mutationOptions({
      mutationFn: (input: Input<'encoder.encode'>) => request('encoder.encode', input),
      onSuccess: invalidate(all),
    }),
  visibility: () =>
    mutationOptions({
      mutationFn: (input: Input<'encoder.visibility'>) => request('encoder.visibility', input),
      onSuccess: invalidate(all),
    }),
  delete: () =>
    mutationOptions({
      mutationFn: (input: Input<'encoder.delete'>) => request('encoder.delete', input),
      onSuccess: invalidate(all),
    }),
}
