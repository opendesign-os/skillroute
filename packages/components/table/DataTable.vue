<script setup lang="ts" generic="T extends RowData">
import type { ColumnDef, RowData } from '@tanstack/vue-table'
import type { Features } from './columns'
import { ChevronLeft, ChevronRight } from '@lucide/vue'
import { Button } from '@skillroute/shadcn/components/button'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@skillroute/shadcn/components/table'
import { FlexRender, useTable } from '@tanstack/vue-table'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { features } from './columns'

const props = defineProps<{ columns: ColumnDef<Features, T, any>[]; data: T[] }>()

const { t, n } = useI18n()

const table = useTable({
  features,
  columns: props.columns,
  data: computed(() => [...props.data]),
  initialState: { pagination: { pageIndex: 0, pageSize: 50 } },
})

const pagination = computed(() => table.atoms.pagination.get())

const style = (meta?: { align?: 'start' | 'end'; muted?: boolean; mono?: boolean }) => [
  meta?.align === 'end' && 'text-right tabular-nums',
  meta?.muted && 'text-muted-foreground',
  meta?.mono && 'font-mono text-xs',
]
</script>

<template>
  <div class="space-y-3 bg-card">
    <div class="overflow-x-auto">
      <Table>
        <TableHeader>
          <TableRow v-for="group in table.getHeaderGroups()" :key="group.id" class="bg-muted/60 hover:bg-muted/60">
            <TableHead
              v-for="header in group.headers"
              :key="header.id"
              class="h-9 text-xs font-normal text-muted-foreground first:pl-5 last:pr-5"
              :class="header.column.columnDef.meta?.align === 'end' && 'text-right'"
            >
              <FlexRender v-if="!header.isPlaceholder" :header="header" />
            </TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <template v-if="table.getRowModel().rows.length">
            <TableRow v-for="row in table.getRowModel().rows" :key="row.id">
              <TableCell v-for="cell in row.getAllCells()" :key="cell.id" class="h-10 first:pl-5 last:pr-5" :class="style(cell.column.columnDef.meta)">
                <FlexRender :cell="cell" />
              </TableCell>
            </TableRow>
          </template>
          <TableEmpty v-else :colspan="table.getAllLeafColumns().length">
            <slot name="empty">
              {{ t('ui.empty') }}
            </slot>
          </TableEmpty>
        </TableBody>
      </Table>
    </div>
    <div v-if="table.getPageCount() > 1" class="flex items-center justify-between px-5 pb-4 text-xs text-muted-foreground">
      <span>{{ t('ui.page', { total: n(data.length, 'integer'), page: pagination.pageIndex + 1, pages: table.getPageCount() }) }}</span>
      <div class="flex gap-2">
        <Button variant="outline" size="sm" :disabled="!table.getCanPreviousPage()" @click="table.previousPage()">
          <ChevronLeft aria-hidden="true" />{{ t('ui.previous') }}
        </Button>
        <Button variant="outline" size="sm" :disabled="!table.getCanNextPage()" @click="table.nextPage()">
          {{ t('ui.next') }}<ChevronRight aria-hidden="true" />
        </Button>
      </div>
    </div>
  </div>
</template>
