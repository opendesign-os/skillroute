<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { Card, CardContent, CardHeader, CardTitle } from '@skillroute/shadcn/components/card'
import { cn } from 'cn'

defineProps<{ title: string; flush?: boolean; class?: HTMLAttributes['class'] }>()
</script>

<template>
  <Card :class="cn('min-w-0 gap-0 overflow-hidden py-0 shadow-none', $props.class)">
    <CardHeader class="flex min-h-14 items-center justify-between gap-3 px-5 pt-3 pb-2">
      <CardTitle class="truncate text-[15px] tracking-tight">
        {{ title }}
      </CardTitle>
      <div class="flex shrink-0 items-center gap-2">
        <slot name="actions" />
      </div>
    </CardHeader>
    <CardContent :class="flush ? 'border-t px-0' : 'flex flex-1 flex-col gap-4 px-5 pb-5'">
      <slot />
    </CardContent>
  </Card>
</template>
