import type { Input } from '@skillroute/schemas'
import type { MaybeRefOrGetter } from 'vue'
import { mutationOptions, queryOptions } from '@tanstack/vue-query'
import { toValue } from 'vue'
import { invalidate, request } from '../client'

const all = ['versions'] as const

export const versions = {
  all,
  list: (skill: MaybeRefOrGetter<string>) =>
    queryOptions(() => ({
      queryKey: [...all, 'list', toValue(skill)] as const,
      queryFn: () => request('versions.list', { skill: toValue(skill) }),
    })),
  get: (skill: MaybeRefOrGetter<string>, version: MaybeRefOrGetter<string>) =>
    queryOptions(() => ({
      queryKey: [...all, 'get', toValue(skill), toValue(version)] as const,
      queryFn: () => request('versions.get', { skill: toValue(skill), version: toValue(version) }),
    })),
  withdraw: () =>
    mutationOptions({
      mutationFn: (input: Input<'versions.withdraw'>) => request('versions.withdraw', input),
      onSuccess: invalidate(all, ['skills'], ['reviews']),
    }),
  delete: () =>
    mutationOptions({
      mutationFn: (input: Input<'versions.delete'>) => request('versions.delete', input),
      onSuccess: invalidate(all, ['skills']),
    }),
  review: () =>
    mutationOptions({
      mutationFn: (input: Input<'versions.review'>) => request('versions.review', input),
      onSuccess: invalidate(all, ['skills'], ['reviews']),
    }),
}
