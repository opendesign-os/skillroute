<script setup lang="ts">
import { Avatar, AvatarFallback } from '@skillroute/shadcn/components/avatar'
import { computed } from 'vue'

const props = withDefaults(defineProps<{ name: string; detail?: string }>(), { detail: undefined })

const color = computed(() => `var(--chart-${([...props.name].reduce((sum, character) => sum + (character.codePointAt(0) ?? 0), 0) % 5) + 1})`)
</script>

<template>
  <span class="inline-flex min-w-0 items-center gap-2">
    <Avatar :class="detail ? 'size-7 text-xs' : 'size-5 text-[11px]'" aria-hidden="true">
      <AvatarFallback class="font-semibold text-white" :style="{ background: color }">
        {{ [...name][0] }}
      </AvatarFallback>
    </Avatar>
    <span class="flex min-w-0 flex-col">
      <span class="truncate">{{ name }}</span>
      <span v-if="detail" class="truncate text-xs text-muted-foreground">{{ detail }}</span>
      <slot />
    </span>
  </span>
</template>
