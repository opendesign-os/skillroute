<script setup lang="ts">
import type { Tile } from './series'
import { Card } from '@skillroute/shadcn/components/card'
import { computed } from 'vue'
import Metric from './Metric.vue'

const props = defineProps<{ items: Tile[] }>()

const columns = computed(() => ['', '', '@md:grid-cols-2', '@2xl:grid-cols-3', '@md:grid-cols-2 @4xl:grid-cols-4'][props.items.length] ?? '@md:grid-cols-2 @4xl:grid-cols-3')
const aligned = computed(() => props.items.some((item) => item.parts?.length))
</script>

<template>
  <div class="@container">
    <Card class="grid gap-px overflow-hidden bg-border py-0" :class="columns">
      <Metric v-for="item in items" :key="item.label" v-bind="item" :parts="item.parts ?? (aligned ? [] : undefined)" class="bg-card" />
    </Card>
  </div>
</template>
