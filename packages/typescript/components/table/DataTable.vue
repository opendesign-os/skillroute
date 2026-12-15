<script setup lang="ts" generic="T extends RowData">
import type { Column, ColumnDef, ColumnFiltersState, ColumnVisibilityState, RowData, RowSelectionState, SortingState } from '@tanstack/vue-table'
import type { Features, Remote, Width } from './columns'
import { ArrowDown, ArrowUp, ChevronDown, ChevronsUpDown, Columns3, Download, Inbox, ListFilter, LoaderCircle, Search, X } from '@lucide/vue'
import { Button } from '@skillroute/shadcn/components/button'
import { Checkbox } from '@skillroute/shadcn/components/checkbox'
import { DropdownMenu, DropdownMenuCheckboxItem, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger } from '@skillroute/shadcn/components/dropdown-menu'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia } from '@skillroute/shadcn/components/empty'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@skillroute/shadcn/components/input-group'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@skillroute/shadcn/components/table'
import { createColumnHelper, FlexRender, functionalUpdate, useTable } from '@tanstack/vue-table'
import { useVirtualizer } from '@tanstack/vue-virtual'
import { useElementSize, useStorage } from '@vueuse/core'
import { computed, h, nextTick, ref, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { features } from './columns'

const props = withDefaults(
  defineProps<{
    columns: ColumnDef<Features, T, any>[]
    data?: T[]
    collection?: Remote<T>
    sort?: SortingState
    sortable?: boolean
    name?: string
    selectable?: boolean
    identify?: (row: T) => string
    height?: string
    onOpen?: (row: T) => void
  }>(),
  {
    data: () => [],
    collection: undefined,
    sort: () => [],
    sortable: true,
    name: undefined,
    selectable: false,
    identify: undefined,
    height: 'min(70svh, 44rem)',
    onOpen: undefined,
  },
)

const remote = props.collection
const local = ref<ColumnFiltersState>([])
const filters = computed<ColumnFiltersState>({
  get: () => remote?.filters ?? local.value,
  set: (value) => {
    if (remote) remote.filters = value
    else local.value = value
  },
})
const search = computed({
  get: () => remote?.search,
  set: (value) => {
    if (remote) remote.search = value ?? ''
  },
})
const total = computed(() => remote?.total)
const loading = computed(() => !!remote?.loading)
const preset = JSON.stringify(filters.value)
const unmatched = computed(() => (!!search.value || (filters.value.length > 0 && JSON.stringify(filters.value) !== preset)) && !remote?.pending && !remote?.error)
const selection = defineModel<string[]>('selection', { default: () => [] })

const slots = defineSlots<{
  empty?: () => unknown
  bulk?: (props: { selection: string[]; clear: () => void }) => unknown
  filters?: () => unknown
  actions?: () => unknown
}>()

const { t, n } = useI18n()

const frame = useTemplateRef<HTMLElement>('frame')
const order = ref<SortingState>(remote ? remote.sorting : props.sort)
const hidden = Object.fromEntries(props.columns.flatMap((column) => {
  const id = column.id ?? ('accessorKey' in column ? String(column.accessorKey) : undefined)
  return column.meta?.hidden && id ? [[id, false]] : []
}))
const visibility = props.name ? useStorage<ColumnVisibilityState>(`skillroute.columns.${props.name}`, hidden) : ref<ColumnVisibilityState>(hidden)
const rowSelection = computed<RowSelectionState>(() => Object.fromEntries(selection.value.map((id) => [id, true])))
const clear = () => (selection.value = [])

const helper = createColumnHelper<Features, T>()
const select = helper.display({
  id: 'select',
  header: ({ table }) =>
    h(Checkbox, {
      'modelValue': table.getIsAllRowsSelected() ? true : table.getIsSomeRowsSelected() ? 'indeterminate' : false,
      'aria-label': t('ui.select.all'),
      'onUpdate:modelValue': (value: boolean | 'indeterminate') => table.toggleAllRowsSelected(value === true),
    }),
  cell: ({ row }) =>
    h(Checkbox, {
      'modelValue': row.getIsSelected(),
      'aria-label': t('ui.select.row'),
      'onClick': (event: Event) => event.stopPropagation(),
      'onUpdate:modelValue': (value: boolean | 'indeterminate') => row.toggleSelected(value === true),
    }),
  enableSorting: false,
  enableHiding: false,
  meta: { class: 'w-10' },
})

const table = useTable({
  features,
  columns: props.selectable ? [select, ...props.columns] : props.columns,
  data: computed(() => remote?.items ?? props.data),
  getRowId: props.identify && ((row: T) => props.identify?.(row) ?? ''),
  enableSorting: props.sortable,
  enableSortingRemoval: true,
  enableMultiSort: false,
  enableRowSelection: props.selectable,
  manualSorting: !!remote,
  manualFiltering: true,
  state: computed(() => ({ sorting: order.value, columnFilters: filters.value, columnVisibility: visibility.value, rowSelection: rowSelection.value })),
  onSortingChange: (updater) => {
    order.value = functionalUpdate(updater, order.value)
    if (remote) remote.sorting = order.value
  },
  onColumnFiltersChange: (updater) => (filters.value = functionalUpdate(updater, filters.value)),
  onColumnVisibilityChange: (updater) => (visibility.value = functionalUpdate(updater, visibility.value)),
  onRowSelectionChange: (updater) => {
    const next = functionalUpdate(updater, rowSelection.value)
    selection.value = Object.keys(next).filter((id) => next[id])
  },
})

watch(
  () => remote?.sorting,
  (value) => {
    if (value) order.value = value
  },
)

const rows = computed(() => table.getRowModel().rows)
const virtualizer = useVirtualizer(
  computed(() => ({
    count: rows.value.length,
    getScrollElement: () => frame.value?.querySelector<HTMLElement>('[data-slot=table-container]') ?? null,
    estimateSize: () => 48,
    overscan: 10,
  })),
)
const items = computed(() => virtualizer.value.getVirtualItems())
const before = computed(() => items.value[0]?.start ?? 0)
const after = computed(() => Math.max(0, virtualizer.value.getTotalSize() - (items.value.at(-1)?.end ?? 0)))
const measure = (element: unknown) => element instanceof Element && virtualizer.value.measureElement(element)

watch(
  () => items.value.at(-1)?.index,
  (index) => {
    if (index !== undefined && index >= rows.value.length - 8 && remote?.more && !remote.loading) remote.next()
  },
)

type Field = Column<Features, T, unknown>

const title = (column: Field) => {
  const header = column.columnDef.header
  return typeof header === 'function' ? String(header({ column, table } as never)) : String(header ?? column.id)
}
const faceted = computed(() => table.getAllLeafColumns().filter((column) => column.columnDef.meta?.facet && remote?.facets[column.id]))
const hideable = computed(() => table.getAllLeafColumns().filter((column) => column.getCanHide() && column.columnDef.header))
const options = (column: Field) =>
  Object.entries(remote?.facets[column.id] ?? {})
    .map(([value, count]) => ({ value, label: column.columnDef.meta?.facet?.(value) ?? value, count }))
    .sort((a, b) => b.count - a.count)
const chosen = (column: Field) => (column.getFilterValue() as string[] | undefined) ?? []
function choose(column: Field, values: string[]) {
  filters.value = [...filters.value.filter((filter) => filter.id !== column.id), ...(values.length ? [{ id: column.id, value: values }] : [])]
}
function pick(column: Field, value: string, on: boolean) {
  choose(column, on ? [...chosen(column), value] : chosen(column).filter((item) => item !== value))
}
const toolbar = computed(() => !!remote || faceted.value.length > 0 || !!props.name || !!slots.filters || !!slots.actions)
const filtered = computed(() => faceted.value.reduce((sum, column) => sum + chosen(column).length, 0))

const bar = useTemplateRef<HTMLElement>('bar')
const field = useTemplateRef<{ $el: HTMLElement }>('field')
const { width: span } = useElementSize(bar)
const level = ref(0)
const searching = ref(false)
const grouped = computed(() => faceted.value.length > 3 || level.value > 2)
const wrapped = () => {
  const items = [...(bar.value?.children ?? [])] as HTMLElement[]
  const top = Math.min(...items.map((item) => item.offsetTop))
  return items.some((item) => item.offsetTop >= top + 20)
}
async function fit() {
  level.value = 0
  await nextTick()
  while (level.value < 3 && wrapped()) {
    level.value += 1
    await nextTick()
  }
}
async function expand() {
  searching.value = true
  await nextTick()
  field.value?.$el.focus()
}
watch([span, () => faceted.value.length, () => total.value === undefined], () => void fit())

const widths: Record<Width, string> = {
  '2xl': 'hidden @2xl/table:table-cell',
  '3xl': 'hidden @3xl/table:table-cell',
  '4xl': 'hidden @4xl/table:table-cell',
  '5xl': 'hidden @5xl/table:table-cell',
  '6xl': 'hidden @6xl/table:table-cell',
}
const narrow = (width: Width | undefined) => (width ? widths[width] : '')

const align = (value: 'start' | 'end' | undefined) => (value === 'end' ? 'text-right tabular-nums' : '')
const sorted = (value: false | 'asc' | 'desc') => (value === 'asc' ? 'ascending' : value === 'desc' ? 'descending' : undefined)
</script>

<template>
  <div class="bg-card">
    <div v-if="toolbar" ref="bar" class="flex flex-wrap items-center gap-2 border-b px-5 py-2.5">
      <slot name="filters" />
      <DropdownMenu v-if="grouped">
        <DropdownMenuTrigger as-child>
          <Button variant="outline" size="sm" class="font-normal" :class="{ 'border-primary/40 bg-primary/5': filtered }">
            <ListFilter class="text-muted-foreground" />
            {{ t('ui.filter') }}
            <span v-if="filtered" class="rounded-full bg-primary/10 px-1.5 text-[11px] font-medium text-primary tabular-nums">{{ filtered }}</span>
            <ChevronDown class="text-muted-foreground" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="start" class="max-h-96 w-60 overflow-y-auto">
          <template v-for="(column, index) in faceted" :key="column.id">
            <DropdownMenuSeparator v-if="index" />
            <DropdownMenuLabel class="text-xs font-normal text-muted-foreground">
              {{ title(column) }}
            </DropdownMenuLabel>
            <DropdownMenuCheckboxItem
              v-for="option in options(column)"
              :key="option.value"
              :model-value="chosen(column).includes(option.value)"
              @select.prevent
              @update:model-value="(on: boolean) => pick(column, option.value, on)"
            >
              <span class="flex-1 truncate">{{ option.label }}</span>
              <span class="text-xs text-muted-foreground tabular-nums">{{ n(option.count, 'integer') }}</span>
            </DropdownMenuCheckboxItem>
          </template>
          <template v-if="filtered">
            <DropdownMenuSeparator />
            <DropdownMenuItem @select="filters = []">
              <X />
              {{ t('ui.clear') }}
            </DropdownMenuItem>
          </template>
        </DropdownMenuContent>
      </DropdownMenu>
      <template v-else>
        <DropdownMenu v-for="column in faceted" :key="column.id">
          <DropdownMenuTrigger as-child>
            <Button variant="outline" size="sm" class="font-normal" :class="{ 'border-primary/40 bg-primary/5': chosen(column).length }">
              {{ title(column) }}
              <span v-if="chosen(column).length" class="rounded-full bg-primary/10 px-1.5 text-[11px] font-medium text-primary tabular-nums">{{ chosen(column).length }}</span>
              <ChevronDown class="text-muted-foreground" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="start" class="w-56">
            <DropdownMenuLabel class="text-xs font-normal text-muted-foreground">
              {{ title(column) }}
            </DropdownMenuLabel>
            <DropdownMenuSeparator />
            <DropdownMenuCheckboxItem
              v-for="option in options(column)"
              :key="option.value"
              :model-value="chosen(column).includes(option.value)"
              @select.prevent
              @update:model-value="(on: boolean) => pick(column, option.value, on)"
            >
              <span class="flex-1 truncate">{{ option.label }}</span>
              <span class="text-xs text-muted-foreground tabular-nums">{{ n(option.count, 'integer') }}</span>
            </DropdownMenuCheckboxItem>
            <template v-if="chosen(column).length">
              <DropdownMenuSeparator />
              <DropdownMenuItem @select="choose(column, [])">
                <X />
                {{ t('ui.clear') }}
              </DropdownMenuItem>
            </template>
          </DropdownMenuContent>
        </DropdownMenu>
      </template>
      <span v-if="total !== undefined" class="text-xs whitespace-nowrap text-muted-foreground tabular-nums">{{ t('ui.total', { n: n(total, 'integer') }, total) }}</span>
      <div class="ml-auto flex items-center gap-2">
        <template v-if="search !== undefined">
          <InputGroup v-if="level < 2 || searching || search" class="h-8 w-56">
            <InputGroupInput
              ref="field"
              :model-value="search"
              class="text-[13px]"
              :placeholder="t('ui.search')"
              :aria-label="t('ui.search')"
              @update:model-value="(value: string | number) => (search = String(value))"
              @blur="searching = false"
            />
            <InputGroupAddon>
              <Search />
            </InputGroupAddon>
          </InputGroup>
          <Button v-else variant="outline" size="icon-sm" :aria-label="t('ui.search')" @click="expand">
            <Search class="text-muted-foreground" />
          </Button>
        </template>
        <DropdownMenu v-if="name && hideable.length > 1">
          <DropdownMenuTrigger as-child>
            <Button variant="outline" :size="level ? 'icon-sm' : 'sm'" class="font-normal" :aria-label="t('ui.columns')">
              <Columns3 class="text-muted-foreground" />
              <template v-if="!level">
                {{ t('ui.columns') }}
              </template>
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" class="w-52">
            <DropdownMenuCheckboxItem v-for="column in hideable" :key="column.id" :model-value="column.getIsVisible()" @select.prevent @update:model-value="(on: boolean) => column.toggleVisibility(on)">
              {{ title(column) }}
            </DropdownMenuCheckboxItem>
          </DropdownMenuContent>
        </DropdownMenu>
        <Button v-if="remote?.download" variant="outline" :size="level ? 'icon-sm' : 'sm'" class="font-normal" :aria-label="t('ui.export')" @click="remote.download?.()">
          <Download class="text-muted-foreground" />
          <template v-if="!level">
            {{ t('ui.export') }}
          </template>
        </Button>
        <slot name="actions" />
      </div>
    </div>
    <div ref="frame" :style="{ '--table-height': height }" class="@container/table [&_[data-slot=table-container]]:max-h-(--table-height)">
      <Table>
        <TableHeader class="sticky top-0 z-10 bg-card">
          <TableRow v-for="group in table.getHeaderGroups()" :key="group.id" class="border-0 bg-muted/60 hover:bg-muted/60">
            <TableHead
              v-for="header in group.headers"
              :key="header.id"
              :class="[align(header.column.columnDef.meta?.align), narrow(header.column.columnDef.meta?.from), header.column.columnDef.meta?.class, 'h-9 text-xs font-medium text-muted-foreground first:pl-5 last:pr-5']"
              :aria-sort="sorted(header.column.getIsSorted())"
            >
              <button
                v-if="!header.isPlaceholder && header.column.getCanSort()"
                type="button"
                class="inline-flex items-center gap-1 rounded-sm outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/50"
                @click="header.column.getToggleSortingHandler()?.($event)"
              >
                <FlexRender :header="header" />
                <ArrowUp v-if="header.column.getIsSorted() === 'asc'" class="size-3.5" aria-hidden="true" />
                <ArrowDown v-else-if="header.column.getIsSorted() === 'desc'" class="size-3.5" aria-hidden="true" />
                <ChevronsUpDown v-else class="size-3.5 opacity-40" aria-hidden="true" />
              </button>
              <FlexRender v-else-if="!header.isPlaceholder" :header="header" />
            </TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <template v-if="rows.length">
            <tr v-if="before" :style="{ height: `${before}px` }" aria-hidden="true" />
            <TableRow
              v-for="item in items"
              :key="rows[item.index]!.id"
              :ref="(element) => measure((element as { $el?: unknown } | null)?.$el)"
              :data-index="item.index"
              :class="onOpen && 'cursor-pointer outline-none focus-visible:bg-muted/50 focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:ring-inset'"
              :tabindex="onOpen ? 0 : undefined"
              @click="onOpen?.(rows[item.index]!.original)"
              @keydown.enter.self="onOpen?.(rows[item.index]!.original)"
            >
              <TableCell
                v-for="cell in rows[item.index]!.getVisibleCells()"
                :key="cell.id"
                :class="[align(cell.column.columnDef.meta?.align), narrow(cell.column.columnDef.meta?.from), cell.column.columnDef.meta?.class, { 'text-muted-foreground': cell.column.columnDef.meta?.muted }, 'h-12 first:pl-5 last:pr-5']"
              >
                <FlexRender :cell="cell" />
              </TableCell>
            </TableRow>
            <tr v-if="after" :style="{ height: `${after}px` }" aria-hidden="true" />
            <tr v-if="loading">
              <td :colspan="table.getVisibleLeafColumns().length" class="py-3 text-center text-muted-foreground">
                <LoaderCircle class="inline size-4 animate-spin" aria-hidden="true" />
              </td>
            </tr>
          </template>
          <TableEmpty v-else :colspan="table.getVisibleLeafColumns().length">
            <Empty class="bg-transparent p-4 shadow-none md:p-4">
              <EmptyHeader>
                <EmptyMedia variant="icon">
                  <Inbox />
                </EmptyMedia>
                <EmptyDescription>
                  <template v-if="unmatched">
                    {{ t('ui.empty') }}
                  </template>
                  <slot v-else name="empty">
                    {{ t('ui.empty') }}
                  </slot>
                </EmptyDescription>
              </EmptyHeader>
            </Empty>
          </TableEmpty>
        </TableBody>
      </Table>
    </div>
    <div v-if="selectable && selection.length" class="fixed bottom-6 left-1/2 z-40 flex -translate-x-1/2 items-center gap-2 rounded-xl bg-foreground py-1.5 pr-1.5 pl-4 text-[13px] text-background shadow-lg">
      <span class="font-medium whitespace-nowrap tabular-nums">{{ t('ui.selected', { n: selection.length }) }}</span>
      <span class="mx-1 h-4 w-px bg-background/20" aria-hidden="true" />
      <slot name="bulk" :selection="selection" :clear="clear" />
      <Button variant="ghost" size="icon-sm" class="text-background/70 hover:bg-background/10 hover:text-background" :aria-label="t('ui.deselect')" @click="clear">
        <X />
      </Button>
    </div>
  </div>
</template>
