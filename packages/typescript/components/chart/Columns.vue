<script setup lang="ts">
import type { Bar } from './series'
import { ChartContainer } from '@skillroute/shadcn'
import { VisStackedBar, VisXYContainer } from '@unovis/vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = withDefaults(defineProps<{ parts: Bar[]; color?: string }>(), { color: 'var(--chart-1)' })

const { n } = useI18n()

const values = computed(() => props.parts.map((part) => part.value ?? 0))
const peak = computed(() => Math.max(1, ...values.value))

const x = (_value: number, index: number) => index
const y = (value: number) => value
const track = () => peak.value
</script>

<template>
  <div class="flex min-w-0 flex-col gap-1 text-center leading-4 tabular-nums">
    <div class="grid auto-cols-fr grid-flow-col text-xs">
      <span v-for="(part, index) in parts" :key="index" class="truncate font-medium" :class="!part.value && 'text-muted-foreground'">{{ part.detail ?? n(part.value ?? 0, 'integer') }}</span>
    </div>
    <ChartContainer :config="{}" class="aspect-auto h-8" aria-hidden="true">
      <VisXYContainer :data="values" :height="32" :x-domain="[-0.5, parts.length - 0.5]" :y-domain="[0, peak]" :duration="0">
        <VisStackedBar :x="x" :y="track" color="var(--border)" :bar-max-width="16" :rounded-corners="3" />
        <VisStackedBar :x="x" :y="y" :color="color" :bar-max-width="16" :rounded-corners="3" />
      </VisXYContainer>
    </ChartContainer>
    <div class="grid auto-cols-fr grid-flow-col text-xs text-muted-foreground">
      <span v-for="(part, index) in parts" :key="index" class="truncate">{{ part.label }}</span>
    </div>
  </div>
</template>
