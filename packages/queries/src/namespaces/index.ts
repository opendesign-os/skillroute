import type { Input } from '@skillroute/schemas'
import type { MaybeRefOrGetter } from 'vue'
import { mutationOptions, queryOptions } from '@tanstack/vue-query'
import { toValue } from 'vue'
import { invalidate, request } from '../client'

const all = ['namespaces'] as const

export const namespaces = {
  all,
  grants: (namespace: MaybeRefOrGetter<string>) =>
    queryOptions(() => ({
      queryKey: [...all, 'grants', toValue(namespace)] as const,
      queryFn: () => request('namespaces.grants', { namespace: toValue(namespace) }),
    })),
  policy: (namespace: MaybeRefOrGetter<string>) =>
    queryOptions(() => ({
      queryKey: [...all, 'policy', toValue(namespace)] as const,
      queryFn: () => request('namespaces.policy', { namespace: toValue(namespace) }),
    })),
  grant: () =>
    mutationOptions({
      mutationFn: (input: Input<'namespaces.grant'>) => request('namespaces.grant', input),
      onSuccess: invalidate([...all, 'grants']),
    }),
  revoke: () =>
    mutationOptions({
      mutationFn: (input: Input<'namespaces.revoke'>) => request('namespaces.revoke', input),
      onSuccess: invalidate([...all, 'grants']),
    }),
  configure: () =>
    mutationOptions({
      mutationFn: (input: Input<'namespaces.configure'>) => request('namespaces.configure', input),
      onSuccess: invalidate([...all, 'policy']),
    }),
}
