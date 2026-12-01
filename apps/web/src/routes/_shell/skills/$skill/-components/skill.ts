import type { Field, Version } from '@skillroute/models'
import type { MaybeRefOrGetter } from 'vue'
import { useAccess } from '@skillroute/composables'
import { computed, toValue } from 'vue'
import { digest, short, versionOf } from '../../../../../display'
import { detailOf, find, versionsOf } from '../../../../../samples'

export const fields = ['domain', 'tags', 'requires', 'questions'] as const satisfies readonly Field[]

export const list = (value: string | string[] | undefined) => (value === undefined ? [] : ([] as string[]).concat(value))

const hidden = new Set<Version['state']>(['draft', 'review', 'rejected', 'revoked'])

export function useSkill(skill: MaybeRefOrGetter<string>) {
  const path = computed(() => short(toValue(skill)))
  const listing = computed(() => find(path.value))
  const detail = computed(() => detailOf(path.value))
  const access = useAccess(() => detail.value?.role ?? 'none')
  const versions = computed(() => versionsOf(path.value).filter((version) => access.can('write') || !hidden.has(version.state)))
  const label = (id: string) => {
    const found = versionsOf(path.value).find((version) => version.id === id)
    return found ? versionOf(found) : digest(id)
  }
  const pointers = computed(() => (detail.value?.channels ?? []).map((channel) => ({ ...channel, label: label(channel.version) })))
  return { path, listing, detail, access, versions, pointers, label }
}
