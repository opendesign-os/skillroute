import type { Features } from './columns'
import type { ColumnDef, ColumnFiltersState, ColumnVisibilityState, RowData, SortingState } from '@tanstack/vue-table'
import type { MaybeRef, Ref } from 'vue'
import { functionalUpdate, useTable } from '@tanstack/vue-table'
import { useStorage } from '@vueuse/core'
import { computed, ref } from 'vue'
import { features } from './columns'

export interface DataTableOptions<T extends RowData> {
  name?: string
  columns: MaybeRef<ColumnDef<Features, T, any>[]>
  data: MaybeRef<T[]>
  globalFilter?: Ref<string>
  columnFilters?: Ref<ColumnFiltersState>
}

const persist = <V extends object>(name: string | undefined, key: string, initial: V): Ref<V> =>
  name ? useStorage<V>(`skillroute.${key}.${name}`, initial, undefined, { mergeDefaults: true }) : ref(initial) as Ref<V>

export function useDataTable<T extends RowData>(options: DataTableOptions<T>) {
  const sorting = persist<SortingState>(options.name, 'sorting', [])
  const visibility = persist<ColumnVisibilityState>(options.name, 'columns', {})
  const globalFilter = options.globalFilter ?? ref('')
  const columnFilters = options.columnFilters ?? ref<ColumnFiltersState>([])
  return useTable({
    features,
    columns: options.columns,
    data: options.data,
    globalFilterFn: 'includesString',
    enableSortingRemoval: true,
    enableMultiSort: false,
    enableHiding: !!options.name,
    state: computed(() => ({ sorting: sorting.value, columnVisibility: visibility.value, globalFilter: globalFilter.value, columnFilters: columnFilters.value })),
    onSortingChange: (updater) => (sorting.value = functionalUpdate(updater, sorting.value)),
    onColumnVisibilityChange: (updater) => (visibility.value = functionalUpdate(updater, visibility.value)),
    onGlobalFilterChange: (updater) => (globalFilter.value = functionalUpdate(updater, globalFilter.value)),
    onColumnFiltersChange: (updater) => (columnFilters.value = functionalUpdate(updater, columnFilters.value)),
  })
}
