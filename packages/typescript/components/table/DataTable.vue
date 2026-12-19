<script setup lang="ts" generic="T extends RowData">
import type { Features, Width } from './columns'
import type { useDataTable } from './table'
import type { Column, RowData } from '@tanstack/vue-table'
import { ArrowDown, ArrowUp, ChevronLeft, ChevronRight, ChevronsUpDown, Columns3, Ellipsis, ListFilter } from '@lucide/vue'
import {
  Button,
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuTrigger,
  Pagination,
  PaginationContent,
  PaginationEllipsis,
  PaginationItem,
  PaginationNext,
  PaginationPrevious,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  Skeleton,
  Table,
  TableBody,
  TableCell,
  TableEmpty,
  TableHead,
  TableHeader,
  TableRow,
} from '@skillroute/shadcn'
import { FlexRender } from '@tanstack/vue-table'
import { useResizeObserver, useScroll } from '@vueuse/core'
import { computed, nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Notice from '../page/Notice.vue'
import { sizes } from './table'

const props = withDefaults(defineProps<{ table: ReturnType<typeof useDataTable<T>>; loading?: boolean; more?: () => Promise<unknown> }>(), { loading: false, more: undefined })

const slots = defineSlots<{
  filters?: () => unknown
  actions?: () => unknown
  empty?: () => unknown
}>()

const { t, n } = useI18n()

const rows = computed(() => props.table.getRowModel().rows)
const filtered = computed(() => props.table.getPreFilteredRowModel().rows.length > 0)
const columns = computed(() => props.table.getVisibleLeafColumns())
const count = computed(() => props.table.getRowCount())
const page = computed(() => props.table.atoms.pagination.get())
const total = computed(() => (props.more ? (props.table.getPageCount() + 1) * page.value.pageSize : count.value))
const range = computed(() => ({
  from: n(page.value.pageIndex * page.value.pageSize + 1, 'integer'),
  to: n(Math.min((page.value.pageIndex + 1) * page.value.pageSize, count.value), 'integer'),
  total: props.more ? t('ui.over', { n: n(count.value, 'integer') }) : n(count.value, 'integer'),
}))
const fetching = ref(false)

async function go(target: number) {
  fetching.value = true
  try {
    for (let loaded = count.value; props.more && target * page.value.pageSize > loaded;) {
      await props.more()
      await nextTick()
      if (count.value === loaded) break
      loaded = count.value
    }
  } finally {
    fetching.value = false
  }
  props.table.setPageIndex(Math.max(0, Math.min(target, props.table.getPageCount()) - 1))
}

const title = (column: Column<Features, T, unknown>) => {
  const header = column.columnDef.header
  return typeof header === 'function' ? String(header({ column, table: props.table } as never)) : String(header ?? column.id)
}
const hideable = computed(() => props.table.getAllLeafColumns().filter((column) => column.getCanHide() && column.columnDef.header))
const settings = computed(() => hideable.value.length > 1)
const toolbar = computed(() => !!slots.filters || !!slots.actions)
const groups = computed(() => props.table.getHeaderGroups())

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

const frame = ref<HTMLElement>()
const scroller = computed(() => frame.value?.querySelector<HTMLElement>('[data-slot="table-container"]'))
const { arrivedState, measure } = useScroll(scroller)
useResizeObserver(() => [scroller.value, scroller.value?.querySelector<HTMLElement>('table')], () => measure())
const clipped = computed(() => !arrivedState.right)
const anchored = computed(() => props.table.getEndVisibleLeafColumns().length > 0)
const shade = 'shadow-[-8px_0_8px_-8px_rgb(0_0_0/0.18)]'
const heading = 'bg-[color-mix(in_oklab,var(--muted)_60%,var(--card))]'
const surface = 'bg-card group-hover:bg-[color-mix(in_oklab,var(--muted)_50%,var(--card))]'
const stick = (column: Column<Features, T, unknown>, fill: string) => (column.getIsPinned() === 'end' ? ['sticky z-10', settings.value ? 'right-12' : 'right-0', fill, { [shade]: clipped.value }] : '')
const corner = (fill: string) => ['sticky right-0 z-10', fill, { [shade]: clipped.value && !anchored.value }]
</script>

<template>
  <div class="bg-card">
    <div v-if="toolbar" class="flex flex-wrap items-center gap-2 border-b px-5 py-2.5">
      <slot name="filters" />
      <div class="ml-auto flex items-center gap-2">
        <slot name="actions" />
      </div>
    </div>
    <div ref="frame" class="@container/table">
      <Table>
        <TableHeader>
          <TableRow v-for="(group, index) in groups" :key="group.id" class="border-0 bg-muted/60 hover:bg-muted/60">
            <TableHead
              v-for="header in group.headers"
              :key="header.id"
              :class="[align(header.column.columnDef.meta?.align), narrow(header.column.columnDef.meta?.from), header.column.columnDef.meta?.class, stick(header.column, heading), 'h-9 text-xs font-medium text-muted-foreground first:pl-5 last:pr-5']"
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
            <TableHead v-if="settings" :class="['h-9 p-0', corner(heading)]">
              <div class="flex w-12 justify-center">
                <DropdownMenu v-if="index === groups.length - 1">
                  <DropdownMenuTrigger as-child>
                    <Button variant="ghost" size="icon-xs" class="text-muted-foreground" :aria-label="t('ui.columns')" :title="t('ui.columns')">
                      <Columns3 />
                    </Button>
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end" class="w-52">
                    <DropdownMenuCheckboxItem v-for="column in hideable" :key="column.id" :model-value="column.getIsVisible()" @select.prevent @update:model-value="(on: boolean) => column.toggleVisibility(on)">
                      {{ title(column) }}
                    </DropdownMenuCheckboxItem>
                  </DropdownMenuContent>
                </DropdownMenu>
              </div>
            </TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <template v-if="rows.length">
            <TableRow v-for="row in rows" :key="row.id" class="group">
              <TableCell
                v-for="cell in row.getVisibleCells()"
                :key="cell.id"
                :class="[align(cell.column.columnDef.meta?.align), narrow(cell.column.columnDef.meta?.from), cell.column.columnDef.meta?.class, { 'text-muted-foreground': cell.column.columnDef.meta?.muted }, stick(cell.column, surface), 'h-12 first:pl-5 last:pr-5']"
              >
                <FlexRender :cell="cell" />
              </TableCell>
              <TableCell v-if="settings" :class="['p-0', corner(surface)]">
                <div class="w-12" />
              </TableCell>
            </TableRow>
          </template>
          <template v-else-if="loading">
            <TableRow v-for="index in 6" :key="index" class="hover:bg-transparent" aria-hidden="true">
              <TableCell v-for="column in columns" :key="column.id" :class="[narrow(column.columnDef.meta?.from), stick(column, 'bg-card'), 'h-12 first:pl-5 last:pr-5']">
                <Skeleton class="h-4 w-full max-w-40" />
              </TableCell>
              <TableCell v-if="settings" :class="['p-0', corner('bg-card')]">
                <div class="w-12" />
              </TableCell>
            </TableRow>
          </template>
          <TableEmpty v-else :colspan="columns.length + (settings ? 1 : 0)">
            <Notice v-if="filtered" :icon="ListFilter" :description="t('ui.filtered')">
              <Button variant="outline" size="sm" @click="clear">
                {{ t('ui.clear') }}
              </Button>
            </Notice>
            <slot v-else-if="slots.empty" name="empty" />
            <Notice v-else :description="t('ui.empty')" />
          </TableEmpty>
        </TableBody>
      </Table>
    </div>
    <div v-if="count" class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 border-t px-5 py-2.5 text-xs text-muted-foreground">
      <span class="tabular-nums">{{ t('ui.range', range) }}</span>
      <div class="flex items-center gap-3">
        <Select :model-value="String(page.pageSize)" @update:model-value="(value) => table.setPageSize(Number(value))">
          <SelectTrigger size="sm" class="text-xs shadow-none" :aria-label="t('ui.size')">
            <SelectValue />
          </SelectTrigger>
          <SelectContent align="end">
            <SelectItem v-for="option in sizes" :key="option" :value="String(option)" class="text-xs">
              {{ t('ui.per', { n: option }) }}
            </SelectItem>
          </SelectContent>
        </Select>
        <Pagination
          v-slot="{ page: current }"
          :page="page.pageIndex + 1"
          :total="total"
          :items-per-page="page.pageSize"
          :sibling-count="1"
          :disabled="fetching"
          show-edges
          class="mx-0 w-auto"
          :aria-label="t('ui.pages')"
          @update:page="go"
        >
          <PaginationContent v-slot="{ items }" class="gap-0.5">
            <PaginationPrevious size="icon-sm" :aria-label="t('ui.previous')">
              <ChevronLeft />
            </PaginationPrevious>
            <template v-for="(item, position) in items" :key="position">
              <PaginationItem v-if="item.type === 'page'" :value="item.value" :is-active="item.value === current" size="icon-sm" class="text-xs tabular-nums" :aria-label="t('ui.page', { n: n(item.value, 'integer') })">
                {{ n(item.value, 'integer') }}
              </PaginationItem>
              <PaginationEllipsis v-else :index="position" class="size-8">
                <Ellipsis class="size-4" aria-hidden="true" />
              </PaginationEllipsis>
            </template>
            <PaginationNext size="icon-sm" :aria-label="t('ui.next')">
              <ChevronRight />
            </PaginationNext>
          </PaginationContent>
        </Pagination>
      </div>
    </div>
  </div>
</template>
