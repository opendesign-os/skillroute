import type * as models from '@skillroute/models'
import { useLabel } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import type { MaybeRefOrGetter } from 'vue'
import { computed, toValue } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDirectory, useMe } from '../../../../../composables'

export const presets = ['skills-reader', 'skills-maintainer', 'skills-admin'] as const

export function useGrants(path: MaybeRefOrGetter<string>) {
  const { t } = useI18n()
  const display = useLabel()
  const { tenant } = useMe()
  const { name, team } = useDirectory()
  const query = ingest.useListBindings(() => ({ scope_type: 'skill', scope_id: toValue(path), inherited: true }))
  const nodes = ingest.useListNodes(undefined, { query: { staleTime: 5 * 60_000 } })
  const custom = ingest.useListRoles(undefined, { query: { staleTime: 5 * 60_000 } })
  const addresses = computed(() => new Map((nodes.data.value?.nodes ?? []).map((node) => [String(node.id), node.address])))
  const roles = computed(() => new Map((custom.data.value?.roles ?? []).map((role) => [String(role.id), role.name])))
  const general = (binding: models.ingest.Binding) =>
    binding.principal_type === 'node' && binding.effect === 'allow' && !binding.inherited && binding.role_id === 'skills-reader' && (binding.principal_id === '1' || binding.principal_id === String(tenant.value?.id))
  const live = (binding: models.ingest.Binding) => !binding.expires_at || Date.parse(binding.expires_at) > Date.now()
  const bindings = computed(() => (query.data.value?.bindings ?? []).filter((binding) => live(binding) && !general(binding)))
  const principal = (binding: models.ingest.Binding) => {
    if (binding.principal_type === 'member') return name(binding.principal_id)
    if (binding.principal_type === 'group') return team(binding.principal_id)
    if (binding.principal_type === 'node') return addresses.value.get(binding.principal_id) ?? `node:${binding.principal_id}`
    return `${display('principal', binding.principal_type)} #${binding.principal_id}`
  }
  const role = (binding: models.ingest.Binding) => (binding.role_type === 'preset' ? display('role', binding.role_id) : (roles.value.get(binding.role_id) ?? binding.role_id))
  const days = (binding: models.ingest.Binding) => (binding.expires_at ? Math.max(0, Math.ceil((Date.parse(binding.expires_at) - Date.now()) / 86_400_000)) : undefined)
  const expiry = (binding: models.ingest.Binding) => {
    const left = days(binding)
    return left === undefined ? t('share.forever') : t('share.expires', { n: left })
  }
  const origin = (binding: models.ingest.Binding) => (binding.inherited && binding.scope_type === 'node' ? addresses.value.get(binding.scope_id) : undefined)
  const draft = (binding: models.ingest.Binding): models.ingest.CreateBindingBody => ({
    principal_type: binding.principal_type,
    principal_id: binding.principal_id,
    role_type: binding.role_type,
    role_id: binding.role_id,
    scope_type: binding.scope_type,
    scope_id: toValue(path),
    effect: binding.effect,
    exceptions: binding.exceptions,
    expires_at: binding.expires_at ?? undefined,
  })
  return { query, bindings, addresses, principal, role, days, expiry, origin, draft }
}
