import type { Version } from '@skillroute/models/ingest'
import type { MaybeRefOrGetter } from 'vue'
import { useAccess } from '@skillroute/composables'
import { computed, toValue } from 'vue'
import { detailOf, find, labelOf, short, versionsOf } from '../../../../../utils'

export const list = (value: unknown) => (value === undefined ? [] : ([] as unknown[]).concat(value).map(String))

const hidden = new Set<Version['state']>(['draft', 'review', 'rejected', 'revoked'])

export function useSkill(skill: MaybeRefOrGetter<string>) {
  const path = computed(() => short(toValue(skill)))
  const listing = computed(() => find(path.value))
  const detail = computed(() => detailOf(path.value))
  const access = useAccess(() => detail.value?.role ?? 'none')
  const versions = computed(() => versionsOf(path.value).filter((version) => access.can('write') || !hidden.has(version.state)))
  const label = (id: string) => labelOf(path.value, id)
  const pointers = computed(() => (detail.value?.channels ?? []).map((channel) => ({ ...channel, label: label(channel.version) })))
  return { path, listing, detail, access, versions, pointers, label }
}
