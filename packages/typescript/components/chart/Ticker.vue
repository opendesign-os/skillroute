<script setup lang="ts">
import type { Tile } from './series'
import { Card, Skeleton } from '@skillroute/shadcn'
import Dots from './Dots.vue'
import Spark from './Spark.vue'

defineProps<{ items: Tile[] }>()

const texts = { good: 'text-good', bad: 'text-bad', neutral: 'text-muted-foreground' }
</script>

<template>
  <div class="@container">
    <div class="grid grid-cols-2 gap-3 @xl:grid-cols-3 @6xl:grid-cols-6">
      <Card v-for="item in items" :key="item.label" class="min-w-0 flex-row items-center gap-3 px-3.5 py-3">
        <div class="min-w-0 flex-1">
          <p class="flex min-w-0 items-center gap-1.5 text-xs text-muted-foreground">
            <span class="truncate">{{ item.label }}</span>
          </p>
          <Skeleton v-if="item.value === undefined" class="mt-1 h-5 w-16" />
          <p v-else class="mt-0.5 truncate text-[15px] font-semibold tabular-nums">
            {{ item.value }}
          </p>
        </div>
        <div class="flex shrink-0 flex-col items-end gap-0.5">
          <template v-if="item.trend && item.trend.length > 1">
            <Dots v-if="item.mark === 'dots' && item.trend.some((value) => value > 0)" :values="item.trend" :color="item.color" class="h-6 w-16" />
            <Spark v-else :values="item.trend" :mark="item.mark === 'area' ? 'area' : 'line'" :color="item.color" :height="24" class="w-16" />
          </template>
          <span v-if="item.change" class="text-xs font-medium tabular-nums" :class="texts[item.change.tone]">{{ item.change.text }}</span>
        </div>
      </Card>
    </div>
  </div>
</template>
