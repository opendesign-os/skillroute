<script setup lang="ts">
import type { Scale } from './series'
import { useElementSize } from '@vueuse/core'
import { scaleBand } from 'd3-scale'
import { computed, useTemplateRef } from 'vue'
import { palette } from './series'

const props = withDefaults(defineProps<Scale & { count?: number; height?: number }>(), { color: palette[0], count: 40, height: 32 })

const frame = useTemplateRef<HTMLElement>('frame')
const { width } = useElementSize(frame)

const filled = computed(() => Math.round(Math.min(1, Math.max(0, props.total ? props.value / props.total : 0)) * props.count))
const x = computed(() =>
  scaleBand<number>()
    .domain(Array.from({ length: props.count }, (_, index) => index))
    .range([0, width.value])
    .paddingInner(0.45),
)
</script>

<template>
  <div ref="frame" class="w-full min-w-0">
    <svg v-if="width" :width="width" :height="height" class="block" role="img" :aria-label="`${labels[0]} · ${labels[1]}`">
      <rect v-for="index in count" :key="index" :x="x(index - 1)" :width="x.bandwidth()" :height="height" rx="1.5" :fill="index <= filled ? color : 'var(--muted)'" />
    </svg>
  </div>
</template>
