<script setup lang="ts">
import type { ChartConfig } from '@skillroute/shadcn'
import type { HeatmapCellDatum } from '@unovis/ts'
import { ChartContainer, ChartTooltip, ChartTooltipContent, componentToString } from '@skillroute/shadcn'
import { Heatmap, HeatmapLayoutType } from '@unovis/ts'
import { VisHeatmap, VisSingleContainer } from '@unovis/vue'
import { useElementSize } from '@vueuse/core'
import { computed, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'

interface Cell {
  row: string
  column: string
  amount: number
}

const props = withDefaults(
  defineProps<{
    rows: Array<{ key: string; label: string }>
    columns: Array<{ key: string; label: string }>
    value: (row: string, column: string) => number
    format: (value: number) => string
    measure: string
    selected?: string
    padding?: number
    radius?: number
    square?: boolean
  }>(),
  {
    selected: '',
    padding: 3,
    radius: 3,
    square: false,
  },
)

const emit = defineEmits<{ select: [row: string, column: string] }>()

const { t } = useI18n()

const gutter = { left: 40, top: 20 }
const box = useTemplateRef<HTMLElement>('box')
const { width, height } = useElementSize(box)
const dimensions = computed(() => {
  if (!props.square || !width.value || !height.value) return undefined
  const cell = Math.min(36, (width.value - gutter.left) / props.columns.length, (height.value - gutter.top) / props.rows.length)
  return { width: `${gutter.left + cell * props.columns.length}px`, height: `${gutter.top + cell * props.rows.length}px` }
})

const stops = [2, 3, 4, 5].map((step) => `var(--ramp-${step})`)
const shade = (ratio: number) => {
  const scaled = Math.min(1, Math.max(0, ratio)) * (stops.length - 1)
  const index = Math.min(stops.length - 2, Math.floor(scaled))
  return `color-mix(in oklab, ${stops[index + 1]} ${Math.round((scaled - index) * 100)}%, ${stops[index]})`
}

const cells = computed<Cell[]>(() => props.rows.flatMap((row) => props.columns.map((column) => ({ row: row.key, column: column.key, amount: props.value(row.key, column.key) }))))
const peak = computed(() => Math.max(1, ...cells.value.map((cell) => cell.amount)))
const tone = (cell: Cell) => shade(Math.sqrt(cell.amount / peak.value))
const amount = (cell: Cell) => cell.amount || undefined
const color = computed(() => (cell: Cell) => (cell.amount ? (props.selected && props.selected !== `${cell.row}|${cell.column}` ? `color-mix(in oklab, ${tone(cell)} 35%, var(--card))` : tone(cell)) : undefined))
const rowLabel = computed(() => (index: number) => props.rows[index]?.label)
const columnLabel = computed(() => (index: number) => props.columns[index]?.label)
const cursor = (cell: Cell) => (cell.amount ? 'pointer' : 'default')

const config = computed(() => ({ value: { label: props.measure } }) satisfies ChartConfig)
const triggers = () => {
  const template = componentToString(config.value, ChartTooltipContent, { labelKey: 'label', class: '[&_.justify-between]:gap-5' })
  return {
    [Heatmap.selectors.cell]: ({ datum }: HeatmapCellDatum<Cell>) => {
      const row = props.rows.find((item) => item.key === datum.row)
      const column = props.columns.find((item) => item.key === datum.column)
      return template?.({ label: `${row?.label} × ${column?.label}`, value: props.format(datum.amount), fill: tone(datum) }, 0)
    },
  }
}
const events = { [Heatmap.selectors.cell]: { click: (cell: Cell) => cell.amount && emit('select', cell.row, cell.column) } }
const variables = { '--vis-heatmap-cell-fill-color': 'var(--ramp-1)', '--vis-heatmap-label-color': 'var(--muted-foreground)', '--vis-heatmap-label-font-size': '11px' }
const scale = `linear-gradient(to right, ${stops.join(', ')})`
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-3">
    <div ref="box" class="min-h-0 flex-1" :style="variables">
      <ChartContainer :config="config" class="mx-auto aspect-auto h-full" :style="dimensions">
        <VisSingleContainer :data="cells" :duration="600">
          <VisHeatmap
            :value="amount"
            :color="color"
            :layout="HeatmapLayoutType.Row"
            :num-rows="rows.length"
            :num-columns="columns.length"
            :cell-padding="padding"
            :cell-corner-radius="radius"
            :row-label="rowLabel"
            :column-label="columnLabel"
            :label-hide-overlapping="true"
            :cursor="cursor"
            :events="events"
          />
          <ChartTooltip :triggers="triggers()" />
        </VisSingleContainer>
      </ChartContainer>
    </div>
    <div class="flex items-center justify-center gap-2.5 text-[11px] text-muted-foreground">
      {{ t('ui.low') }}
      <span class="h-2 w-40 rounded-full" :style="{ background: scale }" aria-hidden="true" />
      {{ t('ui.high') }}
    </div>
  </div>
</template>
