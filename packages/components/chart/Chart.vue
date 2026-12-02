<script setup lang="ts">
import type { ChartConfig } from '@skillroute/shadcn/components/chart'
import { ChartContainer, ChartCrosshair, ChartTooltip, ChartTooltipContent, componentToString } from '@skillroute/shadcn/components/chart'
import { VisArea, VisAxis, VisLine, VisXYContainer } from '@unovis/vue'
import { computed, useId } from 'vue'

type Datum = Record<string, string | number>

const props = withDefaults(
  defineProps<{
    data: Datum[]
    x: string
    series: Array<{ key: string; label: string; color: string }>
    domain?: [number, number]
    step?: number
    height?: number
  }>(),
  { domain: undefined, step: undefined, height: 220 },
)

const id = useId()
const config = computed(() => Object.fromEntries(props.series.map((item) => [item.key, { label: item.label, color: item.color }])) satisfies ChartConfig)

const position = (_datum: Datum, index: number) => index
const read = (key: string) => (datum: Datum) => Number(datum[key] ?? 0)
const label = (index: number | Date) => String(props.data[Number(index)]?.[props.x] ?? '')
const every = computed(() => props.step ?? Math.max(1, Math.ceil(props.data.length / 7)))
const marks = computed(() => props.data.map((_datum, index) => index).filter((index) => index % every.value === 0))
const tooltip = computed(() => componentToString(config.value, ChartTooltipContent, { labelFormatter: label }))
</script>

<template>
  <div>
    <svg class="absolute size-0" aria-hidden="true">
      <defs>
        <linearGradient v-for="item in series" :id="`fade-${id}-${item.key}`" :key="item.key" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" :stop-color="item.color" stop-opacity="0.22" />
          <stop offset="100%" :stop-color="item.color" stop-opacity="0" />
        </linearGradient>
      </defs>
    </svg>
    <ul v-if="series.length > 1" class="mb-3 flex gap-4 text-xs text-muted-foreground">
      <li v-for="item in series" :key="item.key" class="flex items-center gap-1.5">
        <span class="size-2 rounded-[2px]" :style="{ background: item.color }" aria-hidden="true" />
        {{ item.label }}
      </li>
    </ul>
    <ChartContainer :config="config" cursor class="aspect-auto w-full" :style="{ height: `${height}px` }">
      <VisXYContainer :data="data" :y-domain="domain ?? [0, undefined]" :margin="{ top: 6, right: 6 }">
        <template v-for="item in series" :key="item.key">
          <VisArea :x="position" :y="read(item.key)" :color="`url(#fade-${id}-${item.key})`" :opacity="1" />
          <VisLine :x="position" :y="read(item.key)" :color="item.color" :line-width="1.75" curve-type="linear" />
        </template>
        <VisAxis type="x" :tick-values="marks" :tick-format="label" :tick-line="false" :grid-line="false" :domain-line="false" />
        <VisAxis type="y" :num-ticks="5" :tick-line="false" :domain-line="false" />
        <ChartTooltip />
        <ChartCrosshair :template="tooltip" />
      </VisXYContainer>
    </ChartContainer>
  </div>
</template>
