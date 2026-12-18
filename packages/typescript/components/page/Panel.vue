<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { Card, CardAction, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@skillroute/shadcn'
import { cn } from 'cn'
import Notice from './Notice.vue'

const props = defineProps<{ title: string; description?: string; flush?: boolean; message?: string; class?: HTMLAttributes['class'] }>()
</script>

<template>
  <Card :class="cn('min-w-0 gap-0 overflow-hidden py-0', props.class)">
    <CardHeader class="min-h-14 gap-0.5 px-5 pt-4 pb-3">
      <CardTitle class="flex min-w-0 items-center gap-2 text-[15px] tracking-tight">
        <span class="truncate">{{ title }}</span>
        <slot name="badges" />
      </CardTitle>
      <CardDescription v-if="description" class="truncate text-xs" :title="description">
        {{ description }}
      </CardDescription>
      <CardAction v-if="$slots.actions" class="flex items-center gap-2 self-center">
        <slot name="actions" />
      </CardAction>
    </CardHeader>
    <CardContent v-if="message" class="flex flex-1 flex-col px-5 pb-5">
      <Notice :description="message" class="flex-1 gap-3 p-6 md:p-6" />
    </CardContent>
    <template v-else>
      <CardContent :class="flush ? 'flex flex-1 flex-col px-0' : 'flex flex-1 flex-col gap-4 px-5 pb-5'">
        <slot />
      </CardContent>
      <CardFooter v-if="$slots.footer" class="flex-wrap gap-x-6 gap-y-2 border-t px-5 py-3 text-[13px] [.border-t]:pt-3">
        <slot name="footer" />
      </CardFooter>
    </template>
  </Card>
</template>
