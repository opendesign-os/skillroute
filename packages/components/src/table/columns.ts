import type { RowData } from '@tanstack/vue-table'
import { createColumnHelper, createPaginatedRowModel, metaHelper, rowPaginationFeature, tableFeatures } from '@tanstack/vue-table'

export const features = tableFeatures({
  rowPaginationFeature,
  paginatedRowModel: createPaginatedRowModel(),
  columnMeta: metaHelper<{ align?: 'start' | 'end'; muted?: boolean; mono?: boolean }>(),
})

export type Features = typeof features

export const columnHelper = <T extends RowData>() => createColumnHelper<Features, T>()
