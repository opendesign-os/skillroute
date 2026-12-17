import type * as models from '@skillroute/models'
import { useLabel } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

export type Details = { uri?: string; role_type?: string; role_id?: string; days?: number; principal?: string; tier?: string }

export const details = (request: models.ingest.Request) => (request.details ?? {}) as Details

export function useRequestText() {
  const { t } = useI18n()
  const display = useLabel()
  const nodes = ingest.useListNodes(undefined, { query: { staleTime: 5 * 60_000 } })
  const addresses = computed(() => new Map((nodes.data.value?.nodes ?? []).map((node) => [String(node.id), node.address])))
  const object = (request: models.ingest.Request) => {
    const found = details(request)
    if (request.object_type === 'skill') return found.uri ?? `skill:${request.object_id}`
    return addresses.value.get(request.object_id) ?? `${request.object_type}:${request.object_id}`
  }
  const content = (request: models.ingest.Request) => {
    const found = details(request)
    if (request.type === 'iam.access') return t('requests.access', { role: found.role_type === 'preset' ? display('role', found.role_id ?? '') : (found.role_id ?? ''), days: found.days ?? 30 })
    return found.tier ? t(`tier.${found.tier}`) : ''
  }
  return { object, content }
}
