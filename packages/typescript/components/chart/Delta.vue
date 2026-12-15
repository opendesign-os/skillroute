<script setup lang="ts">
import type { Change } from './series'
import { ArrowDownRight, ArrowRight, ArrowUpRight } from '@lucide/vue'
import { Badge } from '@skillroute/shadcn/components/badge'

defineProps<{ change: Change }>()

const arrows = { up: ArrowUpRight, down: ArrowDownRight, flat: ArrowRight }
const variants = { good: 'green', bad: 'red', neutral: 'gray' } as const
</script>

<template>
  <Badge :variant="variants[change.tone]" class="gap-0.5 px-1.5 tabular-nums">
    <component :is="arrows[change.direction]" />
    {{ change.text }}
  </Badge>
</template>
