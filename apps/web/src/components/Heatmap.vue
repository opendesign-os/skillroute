<script setup lang="ts">
import type { ChartConfig } from '@skillroute/shadcn/components/chart'
import type { HeatmapCellDatum } from '@unovis/ts'
import { ChartContainer, ChartTooltip, ChartTooltipContent, componentToString } from '@skillroute/shadcn/components/chart'
import { Heatmap, HeatmapLayoutType } from '@unovis/ts'
import { VisHeatmap, VisSingleContainer } from '@unovis/vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { mix, ramp, stops, tip } from '../utils'
import Stage from './Stage.vue'

interface Cell {
  row: string
  column: string
  amount: number
}

const props = defineProps<{
  rows: Array<{ key: string; label: string }>
  columns: Array<{ key: string; label: string }>
  value: (row: string, column: string) => number
  format: (value: number) => string
  measure: string
  selected: string
}>()

const emit = defineEmits<{ select: [row: string, column: string] }>()

const { t } = useI18n()

const cells = computed<Cell[]>(() => props.rows.flatMap((row) => props.columns.map((column) => ({ row: row.key, column: column.key, amount: props.value(row.key, column.key) }))))
const peak = computed(() => Math.max(1, ...cells.value.map((cell) => cell.amount)))
const shade = (cell: Cell) => ramp(Math.sqrt(cell.amount / peak.value))

const amount = (cell: Cell) => cell.amount || undefined
const color = computed(() => {
  const chosen = props.selected
  return (cell: Cell) => (cell.amount ? (chosen && chosen !== `${cell.row}|${cell.column}` ? mix(shade(cell), 0.35, 'var(--card)') : shade(cell)) : undefined)
})
const rowLabel = computed(() => (index: number) => props.rows[index]?.label)
const columnLabel = computed(() => (index: number) => props.columns[index]?.label)
const cursor = (cell: Cell) => (cell.amount ? 'pointer' : 'default')

const config = computed(() => ({ value: { label: props.measure } }) satisfies ChartConfig)
const tooltip = computed(() => componentToString(config.value, ChartTooltipContent, { labelKey: 'label', class: tip }))
const triggers = computed(() => {
  const template = tooltip.value
  return {
    [Heatmap.selectors.cell]: ({ datum }: HeatmapCellDatum<Cell>) => {
      const row = props.rows.find((item) => item.key === datum.row)
      const column = props.columns.find((item) => item.key === datum.column)
      return template?.({ label: `${row?.label} × ${column?.label}`, value: props.format(datum.amount), fill: shade(datum) }, 0)
    },
  }
})

const events = {
  [Heatmap.selectors.cell]: {
    click: (cell: Cell) => {
      if (cell.amount) emit('select', cell.row, cell.column)
    },
  },
}

const variables = {
  '--vis-heatmap-cell-fill-color': 'var(--muted)',
  '--vis-heatmap-label-color': 'var(--muted-foreground)',
  '--vis-heatmap-label-font-size': '12px',
}
const scale = `linear-gradient(to right, ${stops.join(', ')})`
</script>

<template>
  <Stage>
    <div class="absolute inset-x-6 top-5 bottom-16" :style="variables">
      <ChartContainer :config="config" class="aspect-auto">
        <VisSingleContainer :data="cells" :duration="700">
          <VisHeatmap
            :value="amount"
            :color="color"
            :layout="HeatmapLayoutType.Row"
            :num-rows="rows.length"
            :num-columns="columns.length"
            :cell-padding="5"
            :cell-corner-radius="7"
            :row-label="rowLabel"
            :column-label="columnLabel"
            :label-hide-overlapping="false"
            :cursor="cursor"
            :events="events"
          />
          <ChartTooltip :triggers="triggers" />
        </VisSingleContainer>
      </ChartContainer>
    </div>
    <div class="pointer-events-none absolute bottom-5 left-1/2 flex -translate-x-1/2 items-center gap-2.5 text-[11px] text-muted-foreground">
      {{ t('atlas.low') }}
      <span class="h-2 w-48 rounded-full" :style="{ background: scale }" aria-hidden="true" />
      {{ t('atlas.high') }}
    </div>
  </Stage>
</template>
