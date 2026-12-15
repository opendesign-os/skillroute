<script setup lang="ts">
import type { Tile } from './series'
import { Card } from '@skillroute/shadcn/components/card'
import { computed } from 'vue'
import Metric from './Metric.vue'
import { palette } from './series'

const props = defineProps<{ items: Tile[] }>()

const columns = computed(() => ['', '', '@md:grid-cols-2', '@2xl:grid-cols-3', '@md:grid-cols-2 @4xl:grid-cols-4'][props.items.length] ?? '@md:grid-cols-2 @4xl:grid-cols-3')
const graphic = computed(() => props.items.some((item) => item.ticks || item.quota || item.parts?.length || item.trend))
const annotated = computed(() => props.items.some((item) => item.ticks || item.quota || item.parts?.length || item.trend?.labels))
</script>

<template>
  <div class="@container">
    <Card class="grid gap-px overflow-hidden bg-border py-0" :class="columns">
      <Metric v-for="(item, index) in items" :key="item.label" v-bind="item" :color="palette[index % palette.length]" :graphic="graphic" :annotated="annotated" bare class="bg-card" />
    </Card>
  </div>
</template>
