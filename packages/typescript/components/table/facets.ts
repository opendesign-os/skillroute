import type { Option } from '../filter'
import type { Features } from './columns'
import type { Column, RowData } from '@tanstack/vue-table'
import { useI18n } from 'vue-i18n'

export function useFacets() {
  const { n, locale } = useI18n()
  return <T extends RowData>(column: Column<Features, T, unknown> | undefined, label = (value: string) => value): Option[] => {
    if (!column) return []
    const counts = column.getFacetedUniqueValues()
    const selected = [column.getFilterValue()].flat().filter((value): value is string => typeof value === 'string')
    return [...new Set([...counts.keys(), ...selected])]
      .filter((value): value is string => typeof value === 'string' && value !== '')
      .map((value) => ({ value, label: label(value), detail: n(counts.get(value) ?? 0, 'integer') }))
      .sort((first, second) => first.label.localeCompare(second.label, locale.value))
  }
}
