<script setup lang="ts">
import Toolbar from './Toolbar.vue'

defineProps<{ title: string; description?: string }>()
</script>

<template>
  <div class="flex min-h-full flex-col">
    <header class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 px-6 pt-5">
      <div class="min-w-0">
        <div class="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1.5">
          <h1 class="truncate text-xl font-semibold tracking-tight">
            {{ title }}
          </h1>
          <div v-if="$slots.badges" class="flex flex-wrap items-center gap-1.5">
            <slot name="badges" />
          </div>
        </div>
        <div v-if="description || $slots.description" class="mt-1 line-clamp-2 text-muted-foreground">
          <slot name="description">
            {{ description }}
          </slot>
        </div>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <slot name="actions" />
      </div>
    </header>
    <div class="flex flex-1 flex-col gap-4 p-6 pt-5">
      <Toolbar v-if="$slots.filters">
        <slot name="filters" />
      </Toolbar>
      <slot />
    </div>
  </div>
</template>
