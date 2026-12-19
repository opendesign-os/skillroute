import type * as models from '@skillroute/models'
import type { MaybeRefOrGetter } from 'vue'
import { useLabel } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { computed, toValue } from 'vue'
import { useI18n } from 'vue-i18n'
import { useMe } from './me'

type Place = Pick<models.ingest.Node, 'address' | 'path'>

export function useRoles(scope: MaybeRefOrGetter<Place | undefined>) {
  const { t } = useI18n()
  const display = useLabel()
  const { tenant, covers } = useMe()
  const registry = ingest.useGetRegistry({ query: { staleTime: Infinity } })
  const custom = ingest.useListRoles(undefined, { query: { staleTime: 5 * 60_000, enabled: () => covers('iam.roles.read', tenant.value?.address ?? '') } })
  const permissions = computed(() => new Map((registry.data.value?.permissions ?? []).map((item) => [item.name, item])))
  const options = computed(() => {
    const place = toValue(scope)
    if (!place) return []
    const labels = place.path.split('.')
    const effective = (name: string) => {
      const permission = permissions.value.get(name)
      if (!permission || permission.human) return false
      const kinds = permission.scopes
      return kinds.includes('node') || (labels.length <= 2 && kinds.includes('tenant')) || (labels.length === 1 && kinds.includes('platform'))
    }
    const option = (value: string, label: string, names: string[]) => {
      const granted = names.filter(effective)
      const beyond = granted.some((name) => !covers(name, place.address))
      return granted.length ? [{ value, label, disabled: beyond, detail: beyond ? t('keys.beyond') : undefined }] : []
    }
    return [
      ...(registry.data.value?.roles ?? []).flatMap((role) => option(`preset:${role.slug}`, display('role', role.slug), role.permissions)),
      ...(custom.data.value?.roles ?? []).filter((role) => String(role.node_id) === labels[1]).flatMap((role) => option(`role:${role.id}`, role.name, role.permissions)),
    ]
  })
  return { options, custom }
}
