<script setup lang="ts">
import type { HTMLAttributes } from "vue"
import { cn } from "cn"

const props = defineProps<{
  class?: HTMLAttributes["class"]
}>()
</script>

<template>
  <div
    data-slot="empty"
    :class="cn(
      'flex min-w-0 flex-1 flex-col items-center justify-center gap-5 text-balance rounded-xl border-transparent bg-card p-6 text-center shadow-card md:p-10',
      props.class,
    )"
  >
    <slot />
  </div>
</template>
