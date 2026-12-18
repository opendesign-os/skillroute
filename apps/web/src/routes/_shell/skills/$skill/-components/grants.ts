import type * as models from '@skillroute/models'
import { ingest } from '@skillroute/queries'
import type { MaybeRefOrGetter } from 'vue'
import { computed, toValue } from 'vue'
import { useBindingText, useMe } from '../../../../../composables'

export const presets = ['reader', 'maintainer', 'admin'] as const

export function useGrants(path: MaybeRefOrGetter<string>) {
  const { tenant } = useMe()
  const text = useBindingText()
  const query = ingest.useListBindings(() => ({ scope_type: 'skill', scope_id: toValue(path), inherited: true }))
  const general = (binding: models.ingest.Binding) =>
    binding.principal_type === 'node' && binding.effect === 'allow' && !binding.inherited && binding.role_id === 'reader' && (binding.principal_id === '1' || binding.principal_id === String(tenant.value?.id))
  const live = (binding: models.ingest.Binding) => !binding.expires_at || Date.parse(binding.expires_at) > Date.now()
  const bindings = computed(() => (query.data.value?.bindings ?? []).filter((binding) => live(binding) && !general(binding)))
  const principal = (binding: models.ingest.Binding) => text.principal(binding.principal_type, binding.principal_id)
  const origin = (binding: models.ingest.Binding) => (binding.inherited && binding.scope_type === 'node' ? text.addresses.value.get(binding.scope_id) : undefined)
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
  return { query, bindings, addresses: text.addresses, principal, role: text.role, days: text.days, expiry: text.expiry, origin, draft }
}
