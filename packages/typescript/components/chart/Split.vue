<script setup lang="ts">
import type { Bar } from './series'
import type { ChartConfig } from '@skillroute/shadcn'
import { ChartContainer, ChartLegendContent, ChartTooltip, ChartTooltipContent, componentToString } from '@skillroute/shadcn'
import { Orientation, StackedBar } from '@unovis/ts'
import { VisStackedBar, VisXYContainer } from '@unovis/vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = withDefaults(defineProps<{ parts: Array<Bar & { color: string }>; bar?: boolean }>(), { bar: true })

const { n } = useI18n()

const labeled = computed(() => props.parts.length <= 3)
const filled = computed(() => props.parts.filter((part) => part.value))
const listed = computed(() => (labeled.value || !filled.value.length ? props.parts : filled.value))
const total = computed(() => listed.value.reduce((sum, part) => sum + (part.value ?? 0), 0))
const amount = (part: Bar) => part.detail ?? n(part.value ?? 0, 'integer')
const share = (part: Bar) => (total.value ? n((part.value ?? 0) / total.value, 'percent') : '—')
const config = computed(() => Object.fromEntries(listed.value.map((part, index) => [index, { label: labeled.value ? part.label : `${part.label} ${amount(part)}`, color: part.color }])) satisfies ChartConfig)
const rows = computed(() => [listed.value.map((part) => part.value ?? 0)])

const track = () => total.value || 1
const lanes = computed(() => listed.value.map((_part, index) => (row: number[]) => row[index]))
const color = (_row: number[], index: number) => `var(--color-${index})`
const triggers = () => {
  const template = componentToString(config.value, ChartTooltipContent, { hideLabel: true })
  return { [StackedBar.selectors.bar]: (bar: { stackIndex: number }) => template?.({ [bar.stackIndex]: share(listed.value[bar.stackIndex]!) }, 0) }
}
</script>

<template>
  <ChartContainer :config="config" class="aspect-auto h-auto gap-1.5 leading-4 tabular-nums [--vis-stacked-bar-stroke-width:2px]">
    <div v-if="labeled" class="grid shrink-0 auto-cols-fr gap-x-3">
      <ChartLegendContent class="contents text-muted-foreground *:row-start-1 *:min-w-0 *:items-start *:*:mt-1" />
      <p v-for="(part, index) in listed" :key="index" class="row-start-2 min-w-0">
        <span class="font-medium" :class="!part.value && 'text-muted-foreground'">{{ amount(part) }}</span> <span class="text-muted-foreground">{{ share(part) }}</span>
      </p>
    </div>
    <ChartLegendContent v-else class="shrink-0 flex-wrap justify-between gap-x-3 gap-y-0.5 overflow-hidden pt-0 whitespace-nowrap text-muted-foreground" />
    <VisXYContainer v-if="bar" :data="rows" :height="12" :duration="0" :y-domain="[0, total || 1]" :margin="{ top: 0, bottom: 0, left: 0, right: 0 }" class="[&>svg]:rounded-full">
      <VisStackedBar :x="0" :y="track" color="var(--border)" :orientation="Orientation.Horizontal" :bar-padding="0" :rounded-corners="0" />
      <VisStackedBar :x="0" :y="lanes" :color="color" :orientation="Orientation.Horizontal" :bar-padding="0" :rounded-corners="0" />
      <ChartTooltip v-if="total" :triggers="triggers()" />
    </VisXYContainer>
  </ChartContainer>
</template>
