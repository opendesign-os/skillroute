<script setup lang="ts">
import { Skeleton } from '@skillroute/shadcn'
import { computedAsync } from '@vueuse/core'
import { markup } from './markup'

const props = defineProps<{ path: string; source: string }>()

const emit = defineEmits<{ open: [path: string] }>()

const result = computedAsync(() => markup(props.path, props.source))

function follow(event: MouseEvent) {
  const anchor = (event.target as Element).closest('a')
  if (!anchor || anchor.target === '_blank') return
  event.preventDefault()
  if (anchor.dataset.path) emit('open', anchor.dataset.path)
}
</script>

<template>
  <Skeleton v-if="!result" class="h-64 w-full" />
  <div v-else class="flex min-w-0 flex-col gap-5">
    <dl v-if="result.properties.length" class="grid grid-cols-[max-content_minmax(0,1fr)] gap-x-6 gap-y-2 rounded-lg border bg-muted/40 px-4 py-3 text-[13px] leading-5">
      <template v-for="item in result.properties" :key="item.key">
        <dt class="font-mono text-xs leading-5 text-muted-foreground">
          {{ item.key }}
        </dt>
        <dd class="min-w-0 break-words">
          {{ item.value }}
        </dd>
      </template>
    </dl>
    <article
      class="prose prose-sm max-w-none prose-zinc dark:prose-invert prose-headings:tracking-tight prose-a:text-primary prose-code:before:content-none prose-code:after:content-none prose-pre:border prose-pre:text-xs"
      @click="follow"
      v-html="result.html"
    />
  </div>
</template>
