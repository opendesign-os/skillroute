import type { Features } from './columns'
import type { ColumnDef, ColumnFiltersState, ColumnVisibilityState, PaginationState, RowData, SortingState } from '@tanstack/vue-table'
import type { MaybeRef, Ref } from 'vue'
import { functionalUpdate, useTable } from '@tanstack/vue-table'
import { useStorage } from '@vueuse/core'
import { computed, ref, unref, watch } from 'vue'
import { features } from './columns'

export const sizes = [5, 10, 20, 50, 100]

export interface DataTableOptions<T extends RowData> {
  name?: string
  columns: MaybeRef<ColumnDef<Features, T, any>[]>
  data: MaybeRef<T[]>
  size?: number
  pin?: string
  globalFilter?: Ref<string>
  columnFilters?: Ref<ColumnFiltersState>
}

const persist = <V>(name: string | undefined, key: string, initial: V): Ref<V> =>
  name ? useStorage<V>(`skillroute.${key}.${name}`, initial, undefined, { mergeDefaults: true }) : (ref(initial) as Ref<V>)

export function useDataTable<T extends RowData>(options: DataTableOptions<T>) {
  const sorting = persist<SortingState>(options.name, 'sorting', [])
  const visibility = persist<ColumnVisibilityState>(options.name, 'columns', {})
  const size = persist(options.name, 'size', options.size ?? 20)
  const index = ref(0)
  const pagination = computed<PaginationState>(() => ({ pageIndex: index.value, pageSize: size.value }))
  const globalFilter = options.globalFilter ?? ref('')
  const columnFilters = options.columnFilters ?? ref<ColumnFiltersState>([])
  const table = useTable({
    features,
    columns: options.columns,
    data: options.data,
    globalFilterFn: 'includesString',
    enableSortingRemoval: true,
    enableMultiSort: false,
    enableHiding: !!options.name,
    autoResetPageIndex: false,
    initialState: { columnPinning: { start: [], end: [options.pin ?? 'actions'] } },
    state: computed(() => ({ sorting: sorting.value, columnVisibility: visibility.value, globalFilter: globalFilter.value, columnFilters: columnFilters.value, pagination: pagination.value })),
    onSortingChange: (updater) => (sorting.value = functionalUpdate(updater, sorting.value)),
    onColumnVisibilityChange: (updater) => (visibility.value = functionalUpdate(updater, visibility.value)),
    onGlobalFilterChange: (updater) => (globalFilter.value = functionalUpdate(updater, globalFilter.value)),
    onColumnFiltersChange: (updater) => (columnFilters.value = functionalUpdate(updater, columnFilters.value)),
    onPaginationChange: (updater) => {
      const next = functionalUpdate(updater, pagination.value)
      index.value = next.pageIndex
      size.value = next.pageSize
    },
  })
  const restart = () => (index.value = 0)
  watch([sorting, globalFilter, columnFilters, size], restart, { deep: true })
  watch(() => unref(options.data)[0], restart)
  watch(() => table.getPageCount(), (count) => {
    if (index.value >= count) index.value = Math.max(0, count - 1)
  })
  return table
}
