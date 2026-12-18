<script setup lang="ts">
import type { Bar } from './series'
import type { ChartConfig } from '@skillroute/shadcn'
import { ChartContainer, ChartTooltip, ChartTooltipContent, componentToString } from '@skillroute/shadcn'
import { Donut } from '@unovis/ts'
import { VisDonut, VisSingleContainer } from '@unovis/vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { palette } from './series'

const props = withDefaults(defineProps<{ parts: Bar[]; label?: string; caption?: string; pie?: boolean }>(), { label: '', caption: '', pie: false })

const { n } = useI18n()

const config = computed(() => Object.fromEntries(props.parts.map((part, index) => [index, { label: part.label, color: part.color ?? palette[index % palette.length]! }])) satisfies ChartConfig)
const total = computed(() => props.parts.reduce((sum, part) => sum + (part.value ?? 0), 0))
const amount = (part: Bar) => part.detail ?? n(part.value ?? 0, 'integer')
const share = (part: Bar) => (total.value ? n((part.value ?? 0) / total.value, 'percent') : '—')
const tones = { good: 'text-good', bad: 'text-bad', neutral: 'text-muted-foreground' }

const value = (part: Bar) => part.value ?? 0
const color = (_part: Bar, index: number) => `var(--color-${index})`
const triggers = () => {
  const template = componentToString(config.value, ChartTooltipContent, { hideLabel: true })
  return { [Donut.selectors.segment]: (arc: { data: Bar; index: number }) => template?.({ [arc.index]: amount(arc.data) }, 0) }
}
</script>

<template>
  <ChartContainer :config="config" class="aspect-auto min-h-0 flex-1 items-center justify-center gap-5">
    <div class="relative h-52 w-full shrink-0">
      <VisSingleContainer :data="parts" class="absolute inset-0">
        <VisDonut :value="value" :color="color" :arc-width="pie ? 0 : 22" :pad-angle="0.02" :corner-radius="pie ? 2 : 3" :central-label="pie ? '' : label" :central-sub-label="pie ? '' : caption" :show-empty-segments="false" :show-background="false" />
        <ChartTooltip :triggers="triggers()" />
      </VisSingleContainer>
    </div>
    <ul class="grid w-full grid-cols-[repeat(2,minmax(0,16rem))] justify-center gap-x-6 text-[13px] tabular-nums">
      <li v-for="(part, index) in parts" :key="index" class="flex min-w-0 items-center gap-2 py-1">
        <span class="size-2 shrink-0 rounded-xs" :style="{ backgroundColor: `var(--color-${index})` }" aria-hidden="true" />
        <span class="min-w-0 flex-1 truncate" :title="part.label">{{ part.label }}</span>
        <span class="font-semibold">{{ amount(part) }}</span>
        <span class="w-10 text-right text-muted-foreground">{{ share(part) }}</span>
        <span v-if="part.change" class="text-xs font-medium" :class="tones[part.change.tone]">{{ part.change.text }}</span>
      </li>
    </ul>
  </ChartContainer>
</template>
