<script setup lang="ts">
import type { Trend } from './series'
import type { ChartConfig } from '@skillroute/shadcn/components/chart'
import { ChartContainer, ChartCrosshair, ChartTooltip, ChartTooltipContent, componentToString } from '@skillroute/shadcn/components/chart'
import { Tooltip, TooltipContent } from '@skillroute/shadcn/components/tooltip'
import { CurveType } from '@unovis/ts'
import { VisArea, VisLine, VisScatter, VisXYContainer } from '@unovis/vue'
import { useElementSize } from '@vueuse/core'
import { scaleBand, scaleLinear } from 'd3-scale'
import { computed, shallowRef, useId, useTemplateRef } from 'vue'

type Row = { index: number; value: number | null }

const props = withDefaults(defineProps<Trend & { height?: number }>(), { partial: false, labels: undefined, height: 32 })

const id = useId()
const frame = useTemplateRef<HTMLElement>('frame')
const { width } = useElementSize(frame)
const active = shallowRef<{ index: number; element: Element }>()

const color = computed(() => props.series.color)
const high = computed(() => Math.max(0, ...props.series.values.map((value) => value ?? 0)))

const slots = computed(() => Math.max(7, props.series.values.length))
const offset = computed(() => slots.value - props.series.values.length)
const latest = computed(() => props.series.values.reduce<number>((found, value, index) => (value === null ? found : index), -1))
const band = computed(() =>
  scaleBand<number>()
    .domain(Array.from({ length: slots.value }, (_, index) => index))
    .range([0, width.value])
    .paddingInner(0.3),
)
const bars = computed(() => {
  const y = scaleLinear()
    .domain([0, high.value || 1])
    .range([0, props.height - 2])
  return Array.from({ length: slots.value }, (_, slot) => {
    const index = slot - offset.value
    const value = index >= 0 ? (props.series.values[index] ?? null) : null
    const size = value ? Math.max(2, y(value) + 2) : 2
    return { slot, index, value, x: band.value(slot) ?? 0, y: props.height - size, size, fill: value ? color.value : 'var(--muted)', opacity: !value || index === latest.value ? 1 : 0.35 }
  })
})
const hovered = computed(() => (active.value ? bars.value[active.value.index] : undefined))
const summary = computed(() => {
  const index = latest.value
  const value = index >= 0 ? props.series.values[index] : null
  return [props.series.label, props.titles[0] && `${props.titles[0]} – ${props.titles.at(-1)}`, value === null || value === undefined ? '' : `${props.titles[index] ?? ''} ${props.format(value)}`].filter(Boolean).join(' · ')
})

const rows = computed<Row[]>(() => props.series.values.map((value, index) => ({ index, value })))
const last = computed(() => rows.value.length - 1)
const domain = computed<[number, number]>(() => [Math.min(0, ...props.series.values.map((value) => value ?? 0)), high.value * 1.1 || 1])
const config = computed(() => ({ value: { label: props.series.label, color: color.value } }) satisfies ChartConfig)
const x = (row: Row) => row.index
const value = (row: Row) => row.value ?? undefined
const solid = (row: Row) => (props.partial && row.index === last.value ? undefined : value(row))
const dashed = (row: Row) => (row.index >= last.value - 1 ? value(row) : undefined)
const end = (row: Row) => (row.index === last.value ? value(row) : undefined)
const defs = computed(() => `<linearGradient id="${id}" x1="0" y1="0" x2="0" y2="1"><stop offset="0%" style="stop-color:${color.value};stop-opacity:0.24"/><stop offset="100%" style="stop-color:${color.value};stop-opacity:0"/></linearGradient>`)
const tooltip = computed(() => componentToString(config.value, ChartTooltipContent, { labelFormatter: (index: number | Date) => props.titles[Number(index)] ?? '', valueFormatter: props.format, indicator: 'line' }))
</script>

<template>
  <div v-if="series.mark === 'bar'" ref="frame" class="w-full min-w-0" role="img" :aria-label="summary">
    <svg v-if="width" :width="width" :height="height" class="block" aria-hidden="true">
      <rect
        v-for="bar in bars"
        :key="bar.slot"
        :x="bar.x"
        :y="bar.y"
        :width="band.bandwidth()"
        :height="bar.size"
        rx="1.5"
        :fill="bar.fill"
        :fill-opacity="bar.opacity"
        @pointerenter="(event) => bar.index >= 0 && (active = { index: bar.slot, element: event.currentTarget as Element })"
        @pointerleave="active = undefined"
      />
    </svg>
    <Tooltip :open="!!hovered">
      <TooltipContent v-if="hovered && active" :reference="active.element" side="top">
        {{ titles[hovered.index] }} · {{ hovered.value === null ? '—' : format(hovered.value) }}
      </TooltipContent>
    </Tooltip>
  </div>
  <ChartContainer v-else :config="config" cursor class="aspect-auto h-auto w-full" role="img" :aria-label="summary">
    <VisXYContainer :data="rows" :height="height" :y-domain="domain" :margin="{ top: 4, bottom: 2, left: 3, right: 4 }" :svg-defs="defs">
      <VisArea :x="x" :y="solid" :color="`url(#${id})`" :opacity="1" :curve-type="CurveType.MonotoneX" />
      <VisLine :x="x" :y="solid" :color="color" :line-width="2" :curve-type="CurveType.MonotoneX" />
      <VisLine v-if="partial" :x="x" :y="dashed" :color="color" :line-width="2" :line-dash-array="[3, 3]" :curve-type="CurveType.MonotoneX" />
      <VisScatter :x="x" :y="end" :color="color" :size="7" stroke-color="var(--card)" :stroke-width="1.5" />
      <ChartTooltip />
      <ChartCrosshair :template="tooltip" :x="x" :y="[value]" :color="() => color" />
    </VisXYContainer>
  </ChartContainer>
</template>
