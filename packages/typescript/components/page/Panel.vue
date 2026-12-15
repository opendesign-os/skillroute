<script setup lang="ts">
import type { ComponentPublicInstance, HTMLAttributes } from 'vue'
import { Inbox } from '@lucide/vue'
import { Card, CardAction, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@skillroute/shadcn/components/card'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia } from '@skillroute/shadcn/components/empty'
import { Skeleton } from '@skillroute/shadcn/components/skeleton'
import { unrefElement, useIntersectionObserver } from '@vueuse/core'
import { cn } from 'cn'
import { shallowRef, useTemplateRef } from 'vue'

const props = defineProps<{ title: string; description?: string; flush?: boolean; loading?: boolean; message?: string; lazy?: boolean; class?: HTMLAttributes['class'] }>()

const card = useTemplateRef<ComponentPublicInstance>('card')
const shown = shallowRef(!props.lazy)
const { stop } = useIntersectionObserver(
  card,
  (entries) => {
    if (!entries.some((entry) => entry.isIntersecting)) return
    shown.value = true
    stop()
  },
  { root: () => unrefElement(card)?.closest<HTMLElement>('[data-scroll-restoration-id]'), rootMargin: '200px', immediate: props.lazy },
)
</script>

<template>
  <Card ref="card" :class="cn('min-w-0 gap-0 overflow-hidden py-0', props.class)">
    <CardHeader class="min-h-14 gap-0.5 px-5 pt-4 pb-3">
      <CardTitle class="truncate text-[15px] tracking-tight">
        {{ title }}
      </CardTitle>
      <CardDescription v-if="description" class="truncate text-xs" :title="description">
        {{ description }}
      </CardDescription>
      <CardAction v-if="$slots.actions" class="flex items-center gap-2 self-center">
        <slot name="actions" />
      </CardAction>
    </CardHeader>
    <CardContent v-if="loading || !shown" class="flex flex-1 flex-col px-5 pb-5">
      <Skeleton class="min-h-40 flex-1 rounded-lg bg-foreground/5" />
    </CardContent>
    <CardContent v-else-if="message" class="flex flex-1 flex-col px-5 pb-5">
      <Empty class="flex-1 gap-3 bg-muted/60 p-6 shadow-none md:p-6">
        <EmptyHeader>
          <EmptyMedia variant="icon">
            <Inbox />
          </EmptyMedia>
          <EmptyDescription>{{ message }}</EmptyDescription>
        </EmptyHeader>
      </Empty>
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
