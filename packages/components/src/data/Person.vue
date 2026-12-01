<script setup lang="ts">
import { Avatar, AvatarFallback } from '@skillroute/shadcn/components/avatar'
import { computed } from 'vue'

const props = defineProps<{ name: string }>()

const color = computed(() => `var(--chart-${([...props.name].reduce((sum, char) => sum + char.charCodeAt(0), 0) % 5) + 1})`)
</script>

<template>
  <span class="inline-flex min-w-0 items-center gap-2">
    <Avatar class="size-5 rounded-[5px]">
      <AvatarFallback class="rounded-[5px] text-[11px] font-semibold text-white" :style="{ background: color }">
        {{ [...name][0] }}
      </AvatarFallback>
    </Avatar>
    <span class="truncate">{{ name }}</span>
  </span>
</template>
