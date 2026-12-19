import type { MaybeRefOrGetter } from 'vue'
import { computed, toValue } from 'vue'

interface Facet<F extends string> {
  field: F
  value: string
  count: number
}

export function useTallies<F extends string, T extends Facet<F>>(source: MaybeRefOrGetter<T[] | undefined>, fields: readonly F[]) {
  const counts = (field: F) => (toValue(source) ?? []).filter((item) => item.field === field).sort((first, second) => second.count - first.count)
  const tally = (field: F, value: string) => counts(field).find((item) => item.value === value)?.count ?? 0
  const groups = computed(() => fields.map((field) => ({ field, items: counts(field).slice(0, 6) })).filter((group) => group.items.length))
  return { counts, tally, groups }
}
