<script setup lang="ts">
import type { Bar } from './series'
import type { ChartConfig } from '@skillroute/shadcn'
import { ChartContainer, ChartLegendContent, ChartTooltip, ChartTooltipContent, componentToString } from '@skillroute/shadcn'
import { Donut } from '@unovis/ts'
import { VisDonut, VisSingleContainer } from '@unovis/vue'
import { computed } from 'vue'
import { palette, useParts } from './series'

const props = withDefaults(defineProps<{ parts: Bar[]; label?: string; caption?: string; pie?: boolean }>(), { label: '', caption: '', pie: false })

const { amount, share } = useParts(() => props.parts)

const config = computed(() => Object.fromEntries(props.parts.map((part, index) => [index, { label: part.label, color: part.color ?? palette[index % palette.length]! }])) satisfies ChartConfig)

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
    <div class="@container w-full">
      <div class="grid grid-flow-dense grid-cols-[minmax(0,1fr)_auto_2.5rem] justify-center gap-2 text-[13px] leading-4 tabular-nums @xs:grid-cols-[repeat(2,minmax(0,10rem)_auto_2.5rem)]">
        <ChartLegendContent class="contents *:col-start-1 *:items-start *:wrap-anywhere *:*:mt-1 @xs:*:even:col-start-4 @xs:*:even:ml-4" />
        <template v-for="(part, index) in parts" :key="index">
          <span class="col-start-2 text-right font-semibold" :class="{ '@xs:col-start-5': index % 2 }">{{ amount(part) }}</span>
          <span class="col-start-3 text-right text-muted-foreground" :class="{ '@xs:col-start-6': index % 2 }">{{ share(part) }}</span>
        </template>
      </div>
    </div>
  </ChartContainer>
</template>
