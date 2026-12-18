<script setup lang="ts">
import type { Series } from '@skillroute/components'
import { Chart, Heatmap, hours } from '@skillroute/components'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = withDefaults(defineProps<{ items: Array<{ at: string; count: number }>; measure: string; grain?: 'hour' | 'day' }>(), { grain: 'hour' })

const { n, d } = useI18n()

const rows = computed(() => Array.from({ length: 7 }, (_, index) => ({ key: String(index), label: d(new Date(2024, 0, 1 + index), 'weekday') })))
const labels = computed(() => rows.value.map((row) => row.label))
const columns = Array.from({ length: 24 }, (_, hour) => ({ key: String(hour), label: String(hour) }))
const matrix = computed(() => hours(props.items))
const value = (row: string, column: string) => matrix.value[Number(row)]?.[Number(column)] ?? 0

const weekday = (at: Date) => (at.getDay() + 6) % 7
const series = computed<Series[]>(() => {
  const totals = [0, 0, 0, 0, 0, 0, 0]
  const seen = [0, 0, 0, 0, 0, 0, 0]
  const stamps = props.items.map((item) => new Date(item.at).getTime())
  props.items.forEach((item, index) => {
    const day = weekday(new Date(stamps[index] ?? 0))
    totals[day] = (totals[day] ?? 0) + item.count
  })
  if (stamps.length) {
    const end = Math.max(...stamps)
    for (const at = new Date(Math.min(...stamps)); at.getTime() <= end; at.setDate(at.getDate() + 1)) {
      const day = weekday(at)
      seen[day] = (seen[day] ?? 0) + 1
    }
  }
  return [{ key: 'count', label: props.measure, color: 'var(--chart-1)', mark: 'bar', values: totals.map((total, index) => total / Math.max(1, seen[index] ?? 0)) }]
})
</script>

<template>
  <Chart v-if="grain === 'day'" :labels="labels" :titles="labels" :series="series" :format="(amount: number) => n(amount, 'decimal')" :height="216" />
  <Heatmap v-else :rows="rows" :columns="columns" :value="value" :format="(amount: number) => n(amount, 'integer')" :measure="measure" square />
</template>
