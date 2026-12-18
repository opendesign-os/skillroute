<script setup lang="ts">
import type { Bar } from './series'
import type { ChartConfig } from '@skillroute/shadcn'
import { ChartContainer, ChartLegendContent } from '@skillroute/shadcn'
import { VisScatter, VisXYContainer } from '@unovis/vue'
import { useElementSize } from '@vueuse/core'
import { computed, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ parts: Array<Bar & { color: string }> }>()

interface Dot {
  column: number
  row: number
  color: string
}

const pitch = 8

const { n } = useI18n()

const box = useTemplateRef<HTMLElement>('box')
const { width, height } = useElementSize(box)

const config = computed(() => Object.fromEntries(props.parts.map((part, index) => [index, { label: part.label, color: part.color }])) satisfies ChartConfig)
const slots = computed(() => Math.floor(width.value / pitch))
const dots = computed<Dot[]>(() =>
  props.parts.flatMap((part, index) =>
    Array.from({ length: slots.value }, (_, column) => ({ column, row: props.parts.length - 1 - index, color: column < (part.value ?? 0) ? part.color : 'var(--border)' })),
  ),
)

const x = (dot: Dot) => dot.column
const y = (dot: Dot) => dot.row
const color = (dot: Dot) => dot.color
</script>

<template>
  <ChartContainer :config="config" class="grid aspect-auto h-auto grid-flow-dense auto-rows-[20px] grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-3 leading-4 tabular-nums">
    <ChartLegendContent class="contents text-muted-foreground *:col-start-1 *:whitespace-nowrap" />
    <div ref="box" class="col-start-2 h-full" :style="{ gridRow: `1 / span ${parts.length}` }" aria-hidden="true">
      <VisXYContainer v-if="slots" :data="dots" :height="height" :x-domain="[-0.5, slots - 0.5]" :y-domain="[-0.5, parts.length - 0.5]" :duration="0">
        <VisScatter :x="x" :y="y" :size="pitch * 0.7" :color="color" />
      </VisXYContainer>
    </div>
    <span v-for="(part, index) in parts" :key="index" class="col-start-3 text-right font-medium" :class="!part.value && 'text-muted-foreground'">{{ part.detail ?? n(part.value ?? 0, 'integer') }}</span>
  </ChartContainer>
</template>
