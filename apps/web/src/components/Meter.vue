<script setup lang="ts">
import { Progress } from '@skillroute/shadcn'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ value: number; total: number }>()

const { n } = useI18n()

const share = computed(() => (props.total > 0 ? Math.min(1, Math.max(0, props.value / props.total)) : 0))
</script>

<template>
  <span class="inline-flex items-center justify-end gap-2.5 tabular-nums">
    <span>{{ n(value, 'integer') }}</span>
    <Progress :model-value="share * 100" class="h-1.5 w-20 shrink-0" aria-hidden="true" />
    <span class="w-9 text-right text-xs text-muted-foreground">{{ n(share, 'percent') }}</span>
  </span>
</template>
