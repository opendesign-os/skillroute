<script setup lang="ts">
import type { Tile } from './series'
import { CircleHelp } from '@lucide/vue'
import { Tooltip, TooltipContent, TooltipTrigger } from '@skillroute/shadcn/components/tooltip'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Delta from './Delta.vue'
import { palette } from './series'
import Split from './Split.vue'

const props = defineProps<Tile>()

const { t } = useI18n()

const legend = computed(() => props.parts?.map((part, index) => ({ ...part, color: part.color ?? palette[index % palette.length] })))
</script>

<template>
  <div class="@container flex min-w-0 flex-col px-4 py-3.5">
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
    <div class="mt-1 flex h-10 min-w-0 items-center gap-2">
      <p class="min-w-0 truncate text-[26px] leading-none font-semibold tracking-tight tabular-nums">
        {{ value }}
      </p>
      <Delta v-if="change" :change="change" :title="t('ui.compare')" class="hidden shrink-0 @min-[14rem]:inline-flex" />
    </div>
    <p class="mt-1 flex h-5 min-w-0 items-center gap-1.5 text-xs text-muted-foreground" :title="detail">
      <Delta v-if="change" :change="change" :title="t('ui.compare')" class="shrink-0 @min-[14rem]:hidden" />
      <span class="truncate">{{ detail }}</span>
    </p>
    <template v-if="legend">
      <div class="mt-3 flex h-8 items-end">
        <Split v-if="legend.length" :parts="legend" class="w-full" />
      </div>
      <div class="mt-1.5 flex h-4 min-w-0 items-center justify-between gap-3 overflow-hidden text-xs leading-4 whitespace-nowrap text-muted-foreground tabular-nums">
        <span v-for="part in legend" :key="part.label" class="flex min-w-0 items-center gap-1.5">
          <span class="size-2 shrink-0 rounded-full" :style="{ background: part.color }" aria-hidden="true" />
          <span class="truncate">{{ part.label }}</span>
          <span v-if="part.detail" class="font-medium text-foreground">{{ part.detail }}</span>
        </span>
      </div>
    </template>
  </div>
</template>
