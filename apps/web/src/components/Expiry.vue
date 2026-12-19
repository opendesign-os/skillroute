<script setup lang="ts">
import { day } from '@skillroute/composables'
import { Progress } from '@skillroute/shadcn'
import { computed } from 'vue'

const props = defineProps<{ start: string; end: string; label: string }>()

const left = computed(() => Date.parse(props.end) - Date.now())
const share = computed(() => {
  const total = Date.parse(props.end) - Date.parse(props.start)
  return total > 0 ? Math.min(100, Math.max(0, (left.value / total) * 100)) : 0
})
const urgent = computed(() => left.value <= 3 * day)
</script>

<template>
  <span class="flex w-32 flex-col gap-1">
    <span :class="urgent ? 'text-xs font-medium text-bad' : 'text-xs text-muted-foreground'">{{ label }}</span>
    <Progress :model-value="share" :class="urgent ? 'h-1.5 bg-bad/15 [&>*]:bg-bad' : 'h-1.5'" aria-hidden="true" />
  </span>
</template>
