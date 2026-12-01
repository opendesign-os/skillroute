<script setup lang="ts">
import type { Component } from 'vue'
import { Card } from '@skillroute/shadcn/components/card'

withDefaults(
  defineProps<{
    label: string
    icon: Component
    value: string
    suffix?: string
    change?: { text: string; up: boolean; good: boolean; basis?: string }
    rows?: Array<{ label: string; value: string; icon: Component }>
  }>(),
  { suffix: undefined, change: undefined, rows: () => [] },
)
</script>

<template>
  <Card class="h-full min-w-0 gap-0 p-4 shadow-none">
    <div class="flex items-center gap-2 text-foreground/80">
      <component :is="icon" class="size-4 shrink-0" aria-hidden="true" />
      <span class="truncate">{{ label }}</span>
    </div>
    <div class="mt-3 flex items-baseline gap-0.5">
      <span class="text-2xl leading-none font-semibold tracking-tight tabular-nums">{{ value }}</span>
      <span v-if="suffix" class="text-sm text-muted-foreground">{{ suffix }}</span>
    </div>
    <p v-if="change" class="mt-2 flex items-center gap-1 text-xs">
      <svg viewBox="0 0 10 8" class="size-2.5 fill-current" :class="[change.good ? 'text-good' : 'text-bad', { 'rotate-180': !change.up }]" aria-hidden="true">
        <path d="M5 0 10 8H0z" />
      </svg>
      <span class="font-medium" :class="change.good ? 'text-good' : 'text-bad'">{{ change.text }}</span>
      <span v-if="change.basis" class="truncate text-muted-foreground">{{ change.basis }}</span>
    </p>
    <ul v-if="rows.length" class="mt-4 space-y-2.5 border-t border-dashed pt-3.5">
      <li v-for="row in rows" :key="row.label" class="flex items-center gap-2">
        <component :is="row.icon" class="size-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />
        <span class="min-w-0 flex-1 truncate text-foreground/80">{{ row.label }}</span>
        <span class="font-medium tabular-nums">{{ row.value }}</span>
      </li>
    </ul>
  </Card>
</template>
