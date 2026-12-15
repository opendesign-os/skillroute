<script setup lang="ts">
import type { BadgeVariants } from '@skillroute/shadcn/components/badge'
import { Badge } from '@skillroute/shadcn/components/badge'
import { Tooltip, TooltipContent, TooltipTrigger } from '@skillroute/shadcn/components/tooltip'
import { computed } from 'vue'

const props = withDefaults(defineProps<{ items: Array<{ key: string; label: string; title?: string }>; limit?: number; variant?: BadgeVariants['variant'] }>(), { limit: 3, variant: 'gray' })

const shown = computed(() => props.items.slice(0, props.limit))
const rest = computed(() => props.items.slice(props.limit))
</script>

<template>
  <span class="flex min-w-0 items-center gap-1">
    <Badge v-for="item in shown" :key="item.key" :variant="variant" class="min-w-0 shrink" :title="item.title ?? item.label">
      <span class="truncate">{{ item.label }}</span>
    </Badge>
    <Tooltip v-if="rest.length">
      <TooltipTrigger as-child>
        <Badge variant="outline" class="cursor-default tabular-nums" tabindex="0">+{{ rest.length }}</Badge>
      </TooltipTrigger>
      <TooltipContent class="max-w-64">
        <span class="flex flex-wrap gap-x-2 gap-y-1">
          <span v-for="item in rest" :key="item.key">{{ item.label }}</span>
        </span>
      </TooltipContent>
    </Tooltip>
  </span>
</template>
