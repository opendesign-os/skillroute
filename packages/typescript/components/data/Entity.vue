<script setup lang="ts">
import Monogram from './Monogram.vue'

withDefaults(defineProps<{ name: string; detail?: string; size?: 'sm' | 'md' }>(), { detail: undefined, size: 'md' })

const sizes = { sm: 'size-6 text-[11px]', md: 'size-8 text-xs' }
</script>

<template>
  <span class="flex min-w-0 items-center gap-2">
    <Monogram :name="name" :class="sizes[size]" />
    <span class="min-w-0">
      <span class="flex min-w-0 items-center gap-1.5">
        <span class="truncate group-hover:underline" :class="size === 'md' && 'font-medium'">{{ name }}</span>
        <slot />
      </span>
      <span v-if="detail" class="block truncate text-xs text-muted-foreground" :title="detail">{{ detail }}</span>
    </span>
  </span>
</template>
