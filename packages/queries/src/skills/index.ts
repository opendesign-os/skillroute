import type { Input } from '@skillroute/schemas'
import type { MaybeRefOrGetter } from 'vue'
import { keepPreviousData, mutationOptions, queryOptions } from '@tanstack/vue-query'
import { toValue } from 'vue'
import { invalidate, request } from '../client'

const all = ['skills'] as const

export const skills = {
  all,
  list: (filter: MaybeRefOrGetter<Input<'skills.list'>> = {}) =>
    queryOptions(() => ({
      queryKey: [...all, 'list', toValue(filter)] as const,
      queryFn: () => request('skills.list', toValue(filter)),
      placeholderData: keepPreviousData,
    })),
  get: (skill: MaybeRefOrGetter<string>) =>
    queryOptions(() => ({
      queryKey: [...all, 'get', toValue(skill)] as const,
      queryFn: () => request('skills.get', { skill: toValue(skill) }),
    })),
  events: (filter: MaybeRefOrGetter<Input<'skills.events'>>) =>
    queryOptions(() => ({
      queryKey: [...all, 'events', toValue(filter)] as const,
      queryFn: () => request('skills.events', toValue(filter)),
      placeholderData: keepPreviousData,
    })),
  update: () =>
    mutationOptions({
      mutationFn: (input: Input<'skills.update'>) => request('skills.update', input),
      onSuccess: invalidate(all),
    }),
  override: () =>
    mutationOptions({
      mutationFn: (input: Input<'skills.override'>) => request('skills.override', input),
      onSuccess: invalidate(all, ['versions']),
    }),
  restore: () =>
    mutationOptions({
      mutationFn: (input: Input<'skills.restore'>) => request('skills.restore', input),
      onSuccess: invalidate(all, ['versions']),
    }),
  visibility: () =>
    mutationOptions({
      mutationFn: (input: Input<'skills.visibility'>) => request('skills.visibility', input),
      onSuccess: invalidate(all, ['reviews']),
    }),
  review: () =>
    mutationOptions({
      mutationFn: (input: Input<'skills.review'>) => request('skills.review', input),
      onSuccess: invalidate(all, ['reviews']),
    }),
}
