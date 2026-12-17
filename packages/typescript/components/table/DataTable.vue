<script setup lang="ts" generic="T extends RowData">
import type { Features, Width } from './columns'
import type { useDataTable } from './table'
import type { Column, RowData } from '@tanstack/vue-table'
import { ArrowDown, ArrowUp, ChevronsUpDown, Columns3, ListFilter } from '@lucide/vue'
import { Button, DropdownMenu, DropdownMenuCheckboxItem, DropdownMenuContent, DropdownMenuTrigger, Skeleton, Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@skillroute/shadcn'
import { FlexRender } from '@tanstack/vue-table'
import { useVirtualizer } from '@tanstack/vue-virtual'
import { computed, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import Notice from '../page/Notice.vue'

const props = withDefaults(defineProps<{ table: ReturnType<typeof useDataTable<T>>; loading?: boolean }>(), { loading: false })

const slots = defineSlots<{
  filters?: () => unknown
  actions?: () => unknown
  empty?: () => unknown
}>()

const { t } = useI18n()

const frame = useTemplateRef<HTMLElement>('frame')

const rows = computed(() => props.table.getRowModel().rows)
const filtered = computed(() => props.table.getPreFilteredRowModel().rows.length > 0)
const columns = computed(() => props.table.getVisibleLeafColumns())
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

const title = (column: Column<Features, T, unknown>) => {
  const header = column.columnDef.header
  return typeof header === 'function' ? String(header({ column, table: props.table } as never)) : String(header ?? column.id)
}
const hideable = computed(() => props.table.getAllLeafColumns().filter((column) => column.getCanHide() && column.columnDef.header))
const toolbar = computed(() => hideable.value.length > 1 || !!slots.filters || !!slots.actions)

function clear() {
  props.table.resetColumnFilters(true)
  props.table.resetGlobalFilter(true)
}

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
    <div v-if="toolbar" class="flex flex-wrap items-center gap-2 border-b px-5 py-2.5">
      <slot name="filters" />
      <div class="ml-auto flex items-center gap-2">
        <DropdownMenu v-if="hideable.length > 1">
          <DropdownMenuTrigger as-child>
            <Button variant="outline" size="sm" class="font-normal">
              <Columns3 class="text-muted-foreground" />
              {{ t('ui.columns') }}
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" class="w-52">
            <DropdownMenuCheckboxItem v-for="column in hideable" :key="column.id" :model-value="column.getIsVisible()" @select.prevent @update:model-value="(on: boolean) => column.toggleVisibility(on)">
              {{ title(column) }}
            </DropdownMenuCheckboxItem>
          </DropdownMenuContent>
        </DropdownMenu>
        <slot name="actions" />
      </div>
    </div>
    <div ref="frame" class="@container/table [&_[data-slot=table-container]]:max-h-[min(70svh,44rem)]">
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
            <TableRow v-for="item in items" :key="rows[item.index]!.id" :ref="(element) => measure((element as { $el?: unknown } | null)?.$el)" :data-index="item.index">
              <TableCell
                v-for="cell in rows[item.index]!.getVisibleCells()"
                :key="cell.id"
                :class="[align(cell.column.columnDef.meta?.align), narrow(cell.column.columnDef.meta?.from), cell.column.columnDef.meta?.class, { 'text-muted-foreground': cell.column.columnDef.meta?.muted }, 'h-12 first:pl-5 last:pr-5']"
              >
                <FlexRender :cell="cell" />
              </TableCell>
            </TableRow>
            <tr v-if="after" :style="{ height: `${after}px` }" aria-hidden="true" />
          </template>
          <template v-else-if="loading">
            <TableRow v-for="index in 6" :key="index" class="hover:bg-transparent" aria-hidden="true">
              <TableCell v-for="column in columns" :key="column.id" :class="[narrow(column.columnDef.meta?.from), 'h-12 first:pl-5 last:pr-5']">
                <Skeleton class="h-4 w-full max-w-40" />
              </TableCell>
            </TableRow>
          </template>
          <TableEmpty v-else :colspan="columns.length">
            <Notice v-if="filtered" :icon="ListFilter" :description="t('ui.filtered')" class="border-0 bg-transparent p-4 shadow-none md:p-4">
              <Button variant="outline" size="sm" @click="clear">
                {{ t('ui.clear') }}
              </Button>
            </Notice>
            <slot v-else-if="slots.empty" name="empty" />
            <Notice v-else :description="t('ui.empty')" class="border-0 bg-transparent p-4 shadow-none md:p-4" />
          </TableEmpty>
        </TableBody>
      </Table>
    </div>
  </div>
</template>
