<script setup lang="ts">
import type { Component, HTMLAttributes } from 'vue'
import { Inbox } from '@lucide/vue'
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@skillroute/shadcn'
import { cn } from 'cn'

const props = withDefaults(defineProps<{ icon?: Component; title?: string; description: string; card?: boolean; class?: HTMLAttributes['class'] }>(), {
  icon: () => Inbox,
  title: undefined,
  card: false,
  class: undefined,
})
</script>

<template>
  <Empty :class="cn(!card && 'bg-transparent p-4 shadow-none md:p-6', props.class)">
    <EmptyHeader>
      <EmptyMedia variant="icon" class="bg-primary/10 text-primary">
        <component :is="icon" />
      </EmptyMedia>
      <EmptyTitle v-if="title">{{ title }}</EmptyTitle>
      <EmptyDescription>{{ description }}</EmptyDescription>
    </EmptyHeader>
    <EmptyContent v-if="$slots.default">
      <slot />
    </EmptyContent>
  </Empty>
</template>
