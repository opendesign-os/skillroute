<script setup lang="ts">
import type { Tile } from './series'
import { ArrowUpRight, CircleHelp } from '@lucide/vue'
import { Button, Card, Skeleton, Tooltip, TooltipContent, TooltipTrigger } from '@skillroute/shadcn'
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import Columns from './Columns.vue'
import Delta from './Delta.vue'
import Gauge from './Gauge.vue'
import { anchor, palette, useParts } from './series'
import Split from './Split.vue'
import Tally from './Tally.vue'

const props = withDefaults(defineProps<Tile & { visual?: boolean }>(), { visual: true })

const { t } = useI18n()
const Link = inject(anchor, null)

const parts = computed(() => props.parts?.map((part, index) => ({ ...part, color: part.color ?? palette[index % palette.length]! })) ?? [])
const { amount } = useParts(parts)
const drawn = computed(() => props.visual && props.value !== undefined && parts.value.length > 0)
const summary = computed(() =>
  props.visual
    ? ''
    : [...parts.value]
        .filter((part) => part.value)
        .sort((first, second) => (second.value ?? 0) - (first.value ?? 0))
        .slice(0, 3)
        .map((part) => `${part.label} ${amount(part)}`)
        .join(' · '),
)
const note = computed(() => [props.detail, summary.value].filter(Boolean).join(' · '))
</script>

<template>
  <Card class="@container min-w-0 gap-3 px-4 py-3.5">
    <header class="flex h-8 min-w-0 items-center gap-2">
      <component :is="icon" v-if="icon" class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
      <h3 class="truncate font-medium">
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
      <Button v-if="Link && link" variant="outline" size="icon" class="ml-auto size-8 shrink-0 rounded-full" as-child>
        <component :is="Link" v-bind="link" :aria-label="label">
          <ArrowUpRight />
        </component>
      </Button>
    </header>
    <div class="flex min-w-0 items-end gap-3">
      <div class="min-w-0 flex-1">
        <template v-if="value === undefined">
          <Skeleton class="h-8 w-20" />
          <Skeleton class="mt-1.5 h-4 w-32 max-w-full" />
        </template>
        <template v-else>
          <p class="flex min-w-0 items-center gap-2">
            <span class="truncate text-[26px] leading-8 font-semibold tracking-tight tabular-nums">{{ value }}</span>
            <Delta v-if="change" :change="change" :title="t('ui.compare')" class="shrink-0" />
          </p>
          <p class="mt-1.5 truncate text-xs leading-4 text-muted-foreground" :title="note">
            {{ note }}
          </p>
        </template>
      </div>
      <Gauge v-if="drawn && mark === 'gauge'" :parts="parts" class="h-14 w-28 shrink-0" />
    </div>
    <template v-if="drawn">
      <Tally v-if="mark === 'tally'" :parts="parts" class="mt-auto" />
      <Columns v-else-if="mark === 'columns'" :parts="parts" :color="color" class="mt-auto" />
      <Split v-else :parts="parts" :bar="mark !== 'gauge'" class="mt-auto" />
    </template>
  </Card>
</template>
