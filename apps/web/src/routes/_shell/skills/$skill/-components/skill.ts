import type { MaybeRefOrGetter } from 'vue'
import { useAccess } from '@skillroute/composables'
import { useGetSkill, useListVersions } from '@skillroute/queries/ingest'
import { computed, toValue } from 'vue'
import { useSkills } from '../../../../../composables'
import { digest, param, short, versionOf } from '../../../../../utils'

export const list = (value: unknown) => (value === undefined ? [] : ([] as unknown[]).concat(value).map(String).filter(Boolean))

export function useSkill(skill: MaybeRefOrGetter<string>) {
  const path = computed(() => short(toValue(skill)))
  const key = computed(() => param(path.value))
  const query = useGetSkill(key)
  const listed = useListVersions(key)
  const catalog = useSkills()
  const detail = computed(() => query.data.value)
  const listing = computed(() => catalog.data.value?.find((item) => short(item.uri) === path.value))
  const access = useAccess(() => detail.value?.role ?? 'none')
  const versions = computed(() => listed.data.value?.versions ?? [])
  const label = (id: string) => {
    const found = versions.value.find((version) => version.id === id)
    return found ? versionOf(found) : digest(id)
  }
  const stable = computed(() => detail.value?.channels.find((channel) => channel.name === 'stable')?.version)
  const pointers = computed(() => (detail.value?.channels ?? []).map((channel) => ({ ...channel, label: label(channel.version) })))
  return { path, key, query, listing, detail, access, versions, stable, pointers, label }
}
