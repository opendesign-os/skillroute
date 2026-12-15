import type { ColumnFiltersState, RowData, SortingState } from '@tanstack/vue-table'
import {
  columnFilteringFeature,
  columnVisibilityFeature,
  createColumnHelper,
  createSortedRowModel,
  metaHelper,
  rowSelectionFeature,
  rowSortingFeature,
  sortFn_alphanumeric,
  sortFn_basic,
  sortFn_datetime,
  sortFn_text,
  tableFeatures,
} from '@tanstack/vue-table'

export type Width = '2xl' | '3xl' | '4xl' | '5xl' | '6xl'

export const features = tableFeatures({
  rowSortingFeature,
  sortedRowModel: createSortedRowModel(),
  sortFns: { alphanumeric: sortFn_alphanumeric, basic: sortFn_basic, datetime: sortFn_datetime, text: sortFn_text },
  columnFilteringFeature,
  columnVisibilityFeature,
  rowSelectionFeature,
  columnMeta: metaHelper<{ align?: 'start' | 'end'; muted?: boolean; class?: string; facet?: (value: string) => string; hidden?: boolean; from?: Width }>(),
})

export type Features = typeof features

export type Facets = Record<string, Record<string, number>>

export interface Remote<T> {
  items: T[]
  sorting: SortingState
  filters: ColumnFiltersState
  search: string
  total: number | undefined
  facets: Facets
  more: boolean
  loading: boolean
  pending: boolean
  error: unknown
  next: () => void
  download?: () => void
}

export const columnHelper = <T extends RowData>() => createColumnHelper<Features, T>()
