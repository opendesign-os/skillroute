<script setup lang="ts">
import type { Change } from '../chart'
import { Delta } from '../chart'

defineProps<{ items: Array<{ label: string; value: string; change?: Change }> }>()
</script>

<template>
  <dl class="flex w-full flex-wrap items-center gap-x-6 gap-y-2">
    <div v-for="item in items" :key="item.label" class="flex min-w-0 items-center gap-1.5">
      <dt class="text-muted-foreground">
        {{ item.label }}
      </dt>
      <dd class="truncate font-medium tabular-nums">
        {{ item.value }}
      </dd>
      <dd v-if="item.change">
        <Delta :change="item.change" />
      </dd>
    </div>
  </dl>
</template>
