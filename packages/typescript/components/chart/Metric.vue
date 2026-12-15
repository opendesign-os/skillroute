<script setup lang="ts">
import type { Tile } from './series'
import { CircleHelp } from '@lucide/vue'
import { Card } from '@skillroute/shadcn/components/card'
import { Tooltip, TooltipContent, TooltipTrigger } from '@skillroute/shadcn/components/tooltip'
import { computed, defineAsyncComponent } from 'vue'
import { useI18n } from 'vue-i18n'
import Delta from './Delta.vue'
import Quota from './Quota.vue'
import { palette } from './series'
import Split from './Split.vue'
import Ticks from './Ticks.vue'

const props = withDefaults(defineProps<Tile & { bare?: boolean; color?: string; graphic?: boolean; annotated?: boolean }>(), {
  hint: undefined,
  detail: undefined,
  change: undefined,
  trend: undefined,
  ratio: undefined,
  parts: undefined,
  ticks: undefined,
  quota: undefined,
  gauge: undefined,
  bare: false,
  color: undefined,
  graphic: undefined,
  annotated: undefined,
})

const Dial = defineAsyncComponent(() => import('./Dial.vue'))
const Sparkline = defineAsyncComponent(() => import('./Sparkline.vue'))

const { t } = useI18n()

const scale = computed(() => props.ticks ?? props.quota)
const tint = computed(() => props.color ?? scale.value?.color ?? props.trend?.series.color ?? palette[0])
const line = computed(() => (props.trend ? { ...props.trend, series: { ...props.trend.series, color: tint.value } } : undefined))
const drawn = computed(() => !!(props.ticks || props.quota || props.parts?.length || props.trend))
const notes = computed(() => scale.value?.labels ?? props.trend?.labels)
const legend = computed(() => (props.parts?.length ? props.parts.map((part, index) => ({ ...part, color: part.color ?? palette[index] ?? palette[0] })) : undefined))
const shown = computed(() => props.graphic ?? drawn.value)
const marked = computed(() => props.annotated ?? !!(notes.value || legend.value))
</script>

<template>
  <component :is="bare ? 'div' : Card" class="@container flex min-w-0 flex-col gap-0" :class="bare ? 'px-4 py-3.5' : 'p-4'">
    <header class="flex h-5 min-w-0 items-center gap-1.5 text-muted-foreground">
      <h3 class="truncate">
        {{ label }}
      </h3>
      <Tooltip v-if="hint">
        <TooltipTrigger as-child>
          <button type="button" class="shrink-0 rounded-sm text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/50" :aria-label="hint">
            <CircleHelp class="size-3.5" aria-hidden="true" />
          </button>
        </TooltipTrigger>
        <TooltipContent class="max-w-64">
          {{ hint }}
        </TooltipContent>
      </Tooltip>
    </header>
    <div class="mt-1 flex h-10 min-w-0 items-center gap-2.5">
      <Dial v-if="gauge" :value="gauge.value" :color="tint" half />
      <Dial v-else-if="ratio !== undefined && ratio !== null" :value="ratio" :color="tint" />
      <div class="flex min-w-0 items-baseline gap-2">
        <p class="min-w-0 truncate text-[26px] leading-none font-semibold tracking-tight tabular-nums">
          {{ value }}
        </p>
        <Delta v-if="change" :change="change" :title="t('ui.compare')" class="hidden shrink-0 @min-[14rem]:inline-flex" />
      </div>
    </div>
    <p class="mt-1 flex h-5 min-w-0 items-center gap-1.5 text-xs text-muted-foreground" :title="detail">
      <Delta v-if="change" :change="change" :title="t('ui.compare')" class="shrink-0 @min-[14rem]:hidden" />
      <span class="truncate">{{ detail }}</span>
    </p>
    <div v-if="shown" class="mt-3 flex h-8 items-end">
      <Ticks v-if="ticks" v-bind="ticks" :color="tint" />
      <Quota v-else-if="quota" v-bind="quota" :color="tint" />
      <Split v-else-if="legend" :parts="legend" class="w-full" />
      <Sparkline v-else-if="line" v-bind="line" />
    </div>
    <div v-if="marked" class="mt-1.5 flex h-4 min-w-0 items-center justify-between gap-3 overflow-hidden text-xs leading-4 whitespace-nowrap text-muted-foreground tabular-nums">
      <template v-if="legend">
        <span v-for="part in legend" :key="part.label" class="flex min-w-0 items-center gap-1.5">
          <span class="size-2 shrink-0 rounded-full" :style="{ background: part.color }" aria-hidden="true" />
          <span class="truncate">{{ part.label }}</span>
          <span v-if="part.detail" class="font-medium text-foreground">{{ part.detail }}</span>
        </span>
      </template>
      <template v-else-if="notes">
        <span class="truncate">{{ notes[0] }}</span>
        <span class="truncate">{{ notes[1] }}</span>
      </template>
    </div>
  </component>
</template>
