<script setup lang="ts">
import type { Component, HTMLAttributes } from 'vue'
import { Inbox } from '@lucide/vue'
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@skillroute/shadcn/components/empty'
import { cn } from 'cn'

const props = withDefaults(defineProps<{ icon?: Component; title?: string; description: string; class?: HTMLAttributes['class'] }>(), {
  icon: () => Inbox,
  title: undefined,
  class: undefined,
})
</script>

<template>
  <Empty :class="cn('border border-dashed', props.class)">
    <EmptyHeader>
      <EmptyMedia variant="icon">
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
