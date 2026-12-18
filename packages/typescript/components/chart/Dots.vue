<script setup lang="ts">
import { ChartContainer } from '@skillroute/shadcn'
import { VisScatter, VisXYContainer } from '@unovis/vue'
import { useElementSize } from '@vueuse/core'
import { computed, useTemplateRef } from 'vue'

const props = withDefaults(defineProps<{ values: number[]; color?: string }>(), { color: 'var(--chart-1)' })

interface Dot {
  column: number
  row: number
}

const pitch = 6

const box = useTemplateRef<HTMLElement>('box')
const { width, height } = useElementSize(box)

const rows = computed(() => Math.max(1, Math.floor(height.value / pitch)))
const slots = computed(() => Math.floor(width.value / pitch))
const levels = computed(() => {
  const count = Math.min(props.values.length, slots.value)
  const size = props.values.length / count
  const means = Array.from({ length: count }, (_, index) => {
    const bucket = props.values.slice(Math.floor(index * size), Math.floor((index + 1) * size))
    return bucket.reduce((sum, value) => sum + value, 0) / bucket.length
  })
  const peak = Math.max(...means, 0) || 1
  return means.map((value) => (value > 0 ? Math.max(1, Math.round((value / peak) * rows.value)) : 0))
})
const dots = computed<Dot[]>(() => {
  const count = levels.value.length
  if (!count) return []
  const band = Math.floor(slots.value / count)
  const span = band > 1 ? band - 1 : 1
  const offset = slots.value - count * band + (band > 1 ? 1 : 0)
  return levels.value.flatMap((level, index) => Array.from({ length: span * level }, (_, cell) => ({ column: offset + index * band + Math.floor(cell / level), row: cell % level })))
})

const x = (dot: Dot) => dot.column
const y = (dot: Dot) => dot.row
</script>

<template>
  <div ref="box" aria-hidden="true">
    <ChartContainer v-if="slots" :config="{}" class="aspect-auto">
      <VisXYContainer :data="dots" :height="height" :x-domain="[-0.5, slots - 0.5]" :y-domain="[-0.5, rows - 0.5]" :duration="0">
        <VisScatter :x="x" :y="y" :size="pitch * 0.7" :color="color" />
      </VisXYContainer>
    </ChartContainer>
  </div>
</template>
