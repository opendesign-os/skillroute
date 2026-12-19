import type * as models from '@skillroute/models'
import { day, useLabel } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { useQuery } from '@tanstack/vue-query'
import type { MaybeRefOrGetter } from 'vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { paginate } from '../utils'
import { useDirectory } from './directory'

type Binding = models.ingest.Binding

export function useBindings(enabled: MaybeRefOrGetter<boolean> = true) {
  return useQuery({
    queryKey: ['bindings', 'all'],
    staleTime: 60_000,
    enabled,
    queryFn: () => paginate('bindings', (after?: number) => ingest.listBindings({ after, limit: 100 })),
  })
}

export function useBindingText() {
  const { t } = useI18n()
  const display = useLabel()
  const directory = useDirectory()
  const nodes = ingest.useListNodes(undefined, { query: { staleTime: 5 * 60_000 } })
  const custom = ingest.useListRoles(undefined, { query: { staleTime: 5 * 60_000 } })
  const addresses = computed(() => new Map((nodes.data.value?.nodes ?? []).map((node) => [String(node.id), node.address])))
  const roles = computed(() => new Map((custom.data.value?.roles ?? []).map((role) => [String(role.id), role.name])))
  const principal = (type: string, id: string) => {
    if (type !== 'node') return directory.principal(type, id)
    return id === '1' ? t('node.platform') : (addresses.value.get(id) ?? directory.principal(type, id))
  }
  const role = (binding: Binding) => (binding.role_type === 'preset' ? display('role', binding.role_id) : (roles.value.get(binding.role_id) ?? binding.role_id))
  const scope = (binding: Binding) => {
    if (binding.scope_type === 'node') return addresses.value.get(binding.scope_id) ?? `${display('object', 'node')} #${binding.scope_id}`
    if (binding.scope_type === 'relative') return display('relative', binding.scope_id)
    return `${display('object', binding.scope_type)} ${binding.scope_id}`
  }
  const place = (binding: Binding) => addresses.value.get(String(binding.node_id))
  const days = (binding: Binding) => (binding.expires_at ? Math.max(0, Math.ceil((Date.parse(binding.expires_at) - Date.now()) / day)) : undefined)
  const expiry = (binding: Binding) => {
    const left = days(binding)
    return left === undefined ? t('share.forever') : t('share.expires', { n: left }, left)
  }
  return { addresses, principal, role, scope, place, days, expiry }
}
