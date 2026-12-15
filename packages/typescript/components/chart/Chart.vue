<script setup lang="ts">
import type { Series } from './series'
import type { ChartConfig } from '@skillroute/shadcn/components/chart'
import { ChartContainer, ChartCrosshair, ChartLegendContent, ChartTooltip, ChartTooltipContent, componentToString } from '@skillroute/shadcn/components/chart'
import { CurveType } from '@unovis/ts'
import { VisArea, VisAxis, VisLine, VisStackedBar, VisXYContainer } from '@unovis/vue'
import { useElementSize } from '@vueuse/core'
import { extent, max, nice, sum, ticks as spread } from 'd3-array'
import { computed, useId, useTemplateRef } from 'vue'

type Row = { index: number } & Record<string, number | null>
type Read = (row: Row) => number | undefined

const props = withDefaults(
  defineProps<{
    labels: string[]
    titles: string[]
    series: Series[]
    format: (value: number) => string
    tick?: (value: number) => string
    partial?: boolean
    height?: number
  }>(),
  { tick: undefined, partial: false, height: 200 },
)

const id = useId()
const frame = useTemplateRef<HTMLElement>('frame')
const { width } = useElementSize(frame)

const last = computed(() => props.labels.length - 1)
const rows = computed(() => props.labels.map((_label, index) => ({ index, ...Object.fromEntries(props.series.map((item) => [item.key, item.values[index] ?? null])) }) as Row))
const config = computed(() => Object.fromEntries(props.series.map((item) => [item.key, { label: item.label, color: item.color }])) satisfies ChartConfig)

const read = (key: string): Read => (row) => row[key] ?? undefined
const bars = computed(() => props.series.filter((item) => item.mark === 'bar'))
const areas = computed(() => props.series.filter((item) => item.mark === 'area'))
const strokes = computed(() => [
  ...areas.value.map((item, position) => ({
    color: item.color,
    read: ((row) => (row[item.key] === null ? undefined : sum(areas.value.slice(0, position + 1), (other) => row[other.key] ?? 0))) as Read,
  })),
  ...props.series.filter((item) => item.mark === 'line').map((item) => ({ color: item.color, read: read(item.key) })),
])
const solid = computed(() => strokes.value.map((stroke): Read => (row) => (props.partial && row.index === last.value ? undefined : stroke.read(row))))
const dashed = computed(() => strokes.value.map((stroke): Read => (row) => (row.index >= last.value - 1 ? stroke.read(row) : undefined)))

const domain = computed<[number, number]>(() => {
  if (bars.value.length || areas.value.length) {
    const peak = max(rows.value, (row) => Math.max(sum(bars.value, (item) => row[item.key] ?? 0), ...strokes.value.map((stroke) => stroke.read(row) ?? 0))) ?? 0
    return [0, nice(0, peak || 1, 4)[1]]
  }
  const [low = 0, high = 0] = extent(rows.value.flatMap((row) => strokes.value.map((stroke) => stroke.read(row) ?? Number.NaN)).filter(Number.isFinite))
  const pad = (high - low) * 0.2 || Math.abs(high) * 0.1 || 1
  return nice(Math.max(0, low - pad), high + pad, 4)
})
const integral = computed(() => props.series.every((item) => item.values.every((value) => value === null || Number.isInteger(value))))
const steps = computed(() => (integral.value ? spread(domain.value[0], domain.value[1], 4).filter(Number.isInteger) : undefined))
const measure = (label: string) => [...label].reduce((total, character) => total + (character.charCodeAt(0) > 0x2e80 ? 11 : 6), 6)
const ticks = computed(() => {
  const marked = props.labels.flatMap((label, index) => (label ? [index] : []))
  const widest = Math.max(0, ...marked.map((index) => measure(props.labels[index] ?? '')))
  const step = Math.max(1, Math.ceil((marked.length * widest) / Math.max(1, width.value - 36)))
  return marked.filter((_index, position) => (marked.length - 1 - position) % step === 0)
})

const x = (row: Row) => row.index
const capsule = () => domain.value[1]
const fill = (_rows: Row[], layer: number) => `url(#${id}-${layer})`
const stops = (color: string, from: number, to: number) => `<stop offset="0%" style="stop-color:${color};stop-opacity:${from}"/><stop offset="100%" style="stop-color:${color};stop-opacity:${to}"/>`
const defs = computed(() => areas.value.map((item, layer) => `<linearGradient id="${id}-${layer}" x1="0" y1="0" x2="0" y2="1">${areas.value.length > 1 ? stops(item.color, 0.5, 0.18) : stops(item.color, 0.28, 0.02)}</linearGradient>`).join(''))
const stroke = (_rows: Row[], index: number) => strokes.value[index]?.color ?? ''
const tooltip = computed(() => componentToString(config.value, ChartTooltipContent, { labelFormatter: (index: number | Date) => props.titles[Number(index)] ?? '', valueFormatter: props.format, indicator: 'line' }))
</script>

<template>
  <div ref="frame" class="relative">
    <ChartContainer :config="config" :cursor="strokes.length > 0" class="aspect-auto h-auto justify-start">
      <ChartLegendContent v-if="series.length > 1" vertical-align="top" class="justify-start gap-x-4 gap-y-1 pt-0 pb-3 flex-wrap text-muted-foreground" />
      <VisXYContainer :data="rows" :height="height" :y-domain="domain" :margin="{ top: 4, right: 4 }" :svg-defs="defs">
        <VisStackedBar v-if="bars.length" :x="x" :y="capsule" color="var(--muted)" :rounded-corners="true" :bar-max-width="20" :bar-padding="0.3" />
        <VisStackedBar
          v-if="bars.length"
          :x="x"
          :y="bars.map((item) => read(item.key))"
          :color="(_row: Row, layer: number) => bars[layer]?.color ?? ''"
          :bar-style="(row: Row) => (partial && row.index === last ? { opacity: '0.45' } : {})"
          :rounded-corners="true"
          :bar-max-width="20"
          :bar-padding="0.3"
        />
        <VisArea v-if="areas.length" :x="x" :y="areas.map((item) => read(item.key))" :color="fill" :opacity="1" :curve-type="CurveType.MonotoneX" />
        <VisLine v-if="strokes.length" :x="x" :y="solid" :color="stroke" :line-width="2" :curve-type="CurveType.MonotoneX" />
        <VisLine v-if="partial && strokes.length" :x="x" :y="dashed" :color="stroke" :line-width="2" :line-dash-array="[4, 4]" :curve-type="CurveType.MonotoneX" />
        <VisAxis type="x" :tick-values="ticks" :tick-format="(index: number | Date) => labels[Number(index)] ?? ''" :tick-line="false" :grid-line="false" />
        <VisAxis type="y" :num-ticks="4" :tick-values="steps" :tick-format="(value: number | Date) => (tick ?? format)(Number(value))" :tick-line="false" :domain-line="false" />
        <ChartTooltip />
        <ChartCrosshair :template="tooltip" :x="x" :y="strokes.map((item) => item.read)" :color="(_row: Row, index: number) => strokes[index]?.color ?? ''" />
      </VisXYContainer>
    </ChartContainer>
    <table class="sr-only">
      <thead>
        <tr>
          <td />
          <th v-for="item in series" :key="item.key" scope="col">
            {{ item.label }}
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(title, index) in titles" :key="index">
          <th scope="row">
            {{ title }}
          </th>
          <td v-for="item in series" :key="item.key">
            {{ item.values[index] === null || item.values[index] === undefined ? '—' : format(item.values[index]) }}
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
