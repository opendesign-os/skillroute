import type { MaybeRefOrGetter } from 'vue'
import { ingest } from '@skillroute/queries'
import { computed, toValue } from 'vue'
import { digest, label, param, short } from '../../../../../utils'

export const list = (value: unknown) => (value === undefined ? [] : ([] as unknown[]).concat(value).map(String).filter(Boolean))

export function useSkill(skill: MaybeRefOrGetter<string>) {
  const path = computed(() => short(toValue(skill)))
  const key = computed(() => param(path.value))
  const query = ingest.useGetSkill(key)
  const listed = ingest.useListVersions(key)
  const detail = computed(() => query.data.value)
  const versions = computed(() => listed.data.value?.versions ?? [])
  const can = (permission: string) => detail.value?.permissions.includes(permission) ?? false
  const caption = (id: string) => {
    const found = versions.value.find((version) => version.id === id)
    return found ? label(found) : digest(id)
  }
  const stable = computed(() => detail.value?.channels.find((channel) => channel.name === 'stable')?.version)
  const newest = computed(() => versions.value[0]?.id)
  const pointers = computed(() => (detail.value?.channels ?? []).map((channel) => ({ ...channel, caption: caption(channel.version) })))
  return { path, key, query, detail, versions, can, caption, stable, newest, pointers }
}
