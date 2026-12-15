<script setup lang="ts">
import type { Bar } from './series'
import { Tooltip, TooltipContent } from '@skillroute/shadcn/components/tooltip'
import { useElementSize } from '@vueuse/core'
import { scaleLinear } from 'd3-scale'
import { computed, shallowRef, useId, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { muted, palette } from './series'

type Segment = Bar & { color: string; x: number; width: number; share: number }

const props = withDefaults(defineProps<{ parts: Bar[]; format?: (value: number) => string; height?: number }>(), { format: undefined, height: 10 })

const { n } = useI18n()

const id = useId()
const frame = useTemplateRef<HTMLElement>('frame')
const { width } = useElementSize(frame)
const active = shallowRef<{ segment: Segment; element: Element }>()

const gap = 2
const colored = computed(() => props.parts.map((part, index) => ({ ...part, color: part.color ?? palette[index] ?? muted })))
const total = computed(() => colored.value.reduce((sum, part) => sum + (part.value ?? 0), 0))
const segments = computed<Segment[]>(() => {
  const x = scaleLinear()
    .domain([0, total.value || 1])
    .range([0, width.value])
  const shown = colored.value.filter((part) => part.value)
  let start = 0
  return shown.map((part, index) => {
    const from = x(start)
    start += part.value ?? 0
    return { ...part, x: from, width: Math.max(0, x(start) - from - (index < shown.length - 1 ? gap : 0)), share: (part.value ?? 0) / (total.value || 1) }
  })
})
const text = (segment: Segment) => (props.format && segment.value !== null ? props.format(segment.value) : (segment.detail ?? ''))
</script>

<template>
  <div ref="frame" class="min-w-0">
    <svg v-if="width" :width="width" :height="height" class="block" aria-hidden="true">
      <clipPath :id="id">
        <rect :width="width" :height="height" :rx="height / 2" />
      </clipPath>
      <g :clip-path="`url(#${id})`">
        <rect :width="width" :height="height" fill="var(--muted)" />
        <rect
          v-for="segment in segments"
          :key="segment.label"
          :x="segment.x"
          :width="segment.width"
          :height="height"
          :fill="segment.color"
          :opacity="active && active.segment.label !== segment.label ? 0.55 : 1"
          @pointerenter="(event) => (active = { segment, element: event.currentTarget as Element })"
          @pointerleave="active = undefined"
        />
      </g>
    </svg>
    <Tooltip :open="!!active">
      <TooltipContent v-if="active" :reference="active.element" side="top">
        {{ active.segment.label }} · {{ text(active.segment) }} · {{ n(active.segment.share, 'ratio') }}
      </TooltipContent>
    </Tooltip>
  </div>
</template>
