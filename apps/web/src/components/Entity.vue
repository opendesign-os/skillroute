<script setup lang="ts">
import { accent, wash } from '@skillroute/components'
import { Avatar, AvatarFallback } from '@skillroute/shadcn'
import { computed } from 'vue'

const props = withDefaults(defineProps<{ name: string; detail?: string }>(), { detail: undefined })

const color = computed(() => accent(props.name))
</script>

<template>
  <span class="flex min-w-0 items-center gap-2.5">
    <Avatar class="size-8" aria-hidden="true">
      <AvatarFallback class="text-xs font-semibold uppercase" :style="{ background: wash(color), color }">
        {{ [...name][0] }}
      </AvatarFallback>
    </Avatar>
    <span class="min-w-0">
      <span class="flex min-w-0 items-center gap-1.5">
        <span class="truncate font-medium group-hover:underline">{{ name }}</span>
        <slot />
      </span>
      <span v-if="detail" class="block truncate text-xs text-muted-foreground" :title="detail">{{ detail }}</span>
    </span>
  </span>
</template>
