<script setup lang="ts">
import type { Bar } from './series'
import { Tooltip, TooltipContent, TooltipTrigger } from '@skillroute/shadcn/components/tooltip'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ parts: Array<Bar & { color: string }> }>()

const { n } = useI18n()

const total = computed(() => props.parts.reduce((sum, part) => sum + (part.value ?? 0), 0))
const segments = computed(() => props.parts.filter((part) => part.value))
</script>

<template>
  <div class="group flex h-2.5 min-w-0 gap-0.5 overflow-hidden rounded-full bg-muted">
    <Tooltip v-for="part in segments" :key="part.label">
      <TooltipTrigger as-child>
        <span class="h-full min-w-0 basis-0 transition-opacity group-hover:[&:not(:hover)]:opacity-55" :style="{ flexGrow: part.value ?? 0, background: part.color }" />
      </TooltipTrigger>
      <TooltipContent side="top">
        {{ part.label }} · {{ part.detail }} · {{ n((part.value ?? 0) / total, 'ratio') }}
      </TooltipContent>
    </Tooltip>
  </div>
</template>
