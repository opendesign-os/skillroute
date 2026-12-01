<script setup lang="ts">
import type { Component } from 'vue'
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@skillroute/shadcn/components/empty'

defineProps<{ icon: Component; title: string; detail: string }>()
</script>

<template>
  <Empty class="border border-dashed bg-card">
    <EmptyHeader>
      <EmptyMedia variant="icon">
        <component :is="icon" />
      </EmptyMedia>
      <EmptyTitle>{{ title }}</EmptyTitle>
      <EmptyDescription>{{ detail }}</EmptyDescription>
    </EmptyHeader>
    <EmptyContent v-if="$slots.default">
      <slot />
    </EmptyContent>
  </Empty>
</template>
