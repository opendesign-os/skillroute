<script setup lang="ts">
import type { Tile } from './series'
import { computed } from 'vue'
import Metric from './Metric.vue'

const props = defineProps<{ items: Tile[] }>()

const columns = computed(() => ['', '', '@md:grid-cols-2', '@2xl:grid-cols-3', '@md:grid-cols-2 @4xl:grid-cols-4'][props.items.length] ?? '@md:grid-cols-2 @4xl:grid-cols-3')
const visual = computed(() => props.items.every((item) => (item.parts?.length ?? 0) > 0))
</script>

<template>
  <div class="@container">
    <div class="grid gap-4" :class="columns">
      <Metric v-for="item in items" :key="item.label" v-bind="item" :visual="visual" />
    </div>
  </div>
</template>
