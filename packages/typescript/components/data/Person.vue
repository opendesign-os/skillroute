<script setup lang="ts">
import { Avatar, AvatarFallback } from '@skillroute/shadcn'
import { computed } from 'vue'
import { accent, wash } from './accent'

const props = withDefaults(defineProps<{ name: string; detail?: string }>(), { detail: undefined })

const color = computed(() => accent(props.name))
</script>

<template>
  <span class="inline-flex min-w-0 items-center gap-2">
    <Avatar :class="detail ? 'size-7 text-xs' : 'size-5 text-[11px]'" aria-hidden="true">
      <AvatarFallback class="font-semibold" :style="{ background: wash(color), color }">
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
