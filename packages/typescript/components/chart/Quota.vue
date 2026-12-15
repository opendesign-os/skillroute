<script setup lang="ts">
import type { Scale } from './series'
import { Progress } from '@skillroute/shadcn/components/progress'
import { computed } from 'vue'
import { palette } from './series'

const props = withDefaults(defineProps<Scale>(), { color: palette[0] })

const share = computed(() => Math.min(1, Math.max(0, props.total ? props.value / props.total : 0)) * 100)
</script>

<template>
  <Progress
    :model-value="share"
    :aria-label="`${labels[0]} · ${labels[1]}`"
    class="h-2.5 w-full rounded-full bg-muted [&_[data-slot=progress-indicator]]:rounded-full [&_[data-slot=progress-indicator]]:bg-[repeating-linear-gradient(-45deg,var(--quota)_0_3px,color-mix(in_oklab,var(--quota)_60%,transparent)_3px_6px)]"
    :style="{ '--quota': color }"
  />
</template>
