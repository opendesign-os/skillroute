import type { Option } from '../filter'
import type { Features } from './columns'
import type { Column, RowData } from '@tanstack/vue-table'
import { useI18n } from 'vue-i18n'

export function useFacets() {
  const { n } = useI18n()
  return <T extends RowData>(column: Column<Features, T, unknown> | undefined): Option[] => {
    if (!column) return []
    const counts = column.getFacetedUniqueValues()
    const selected = [column.getFilterValue()].flat().filter((value): value is string => typeof value === 'string')
    return [...new Set([...counts.keys(), ...selected])]
      .filter((value): value is string => typeof value === 'string' && value !== '')
      .sort()
      .map((value) => ({ value, label: value, detail: n(counts.get(value) ?? 0, 'integer') }))
  }
}
