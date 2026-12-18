<script setup lang="ts">
import type { ChartConfig } from '@skillroute/shadcn'
import { ChartContainer } from '@skillroute/shadcn'
import { CurveType } from '@unovis/ts'
import { VisArea, VisLine, VisXYContainer } from '@unovis/vue'
import { computed } from 'vue'

const props = withDefaults(defineProps<{ values: number[]; mark?: 'line' | 'area'; color?: string; height?: number }>(), { mark: 'line', color: 'var(--chart-1)', height: 32 })

type Point = { index: number; value: number }

const config = computed(() => ({ value: { color: props.color } }) satisfies ChartConfig)
const data = computed<Point[]>(() => props.values.map((value, index) => ({ index, value })))
const domain = computed<[number, number]>(() => {
  const top = Math.max(1, ...props.values)
  if (props.mark === 'area') return [0, top]
  const bottom = Math.min(...props.values)
  return [bottom, bottom === top ? top + 1 : top]
})
const x = (point: Point) => point.index
const y = (point: Point) => point.value
const color = 'var(--color-value)'
</script>

<template>
  <div aria-hidden="true">
    <ChartContainer :config="config" class="aspect-auto h-auto">
      <VisXYContainer :data="data" :height="height" :y-domain="domain" :margin="{ top: 2, bottom: 2, left: 1, right: 1 }">
        <VisArea v-if="mark === 'area'" :x="x" :y="y" :color="color" :opacity="0.16" :curve-type="CurveType.MonotoneX" />
        <VisLine :x="x" :y="y" :color="color" :line-width="1.5" :curve-type="CurveType.MonotoneX" />
      </VisXYContainer>
    </ChartContainer>
  </div>
</template>
