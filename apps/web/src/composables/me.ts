import { ingest } from '@skillroute/queries'
import { computed } from 'vue'

const self = 'relative:self'

export function useMe() {
  const query = ingest.useGetMe({ query: { staleTime: 5 * 60_000 } })
  const me = computed(() => query.data.value)
  const scopes = (permission: string) => (me.value?.permissions ?? []).filter((item) => item.permission === permission).flatMap((item) => item.scopes)
  const held = (permission: string) => scopes(permission).length > 0
  const granted = (permission: string) => scopes(permission).some((scope) => scope !== self)
  const covers = (permission: string, address: string) =>
    scopes(permission).some((scope) => scope === 'node:*' || scope === `node:${address}` || (scope.startsWith('node:') && address.startsWith(`${scope.slice(5)}/`)))
  const tenant = computed(() => me.value?.tenant)
  const member = computed(() => me.value?.member)
  const impersonating = computed(() => Boolean(me.value?.impersonation))
  return { query, me, tenant, member, impersonating, held, granted, covers }
}
