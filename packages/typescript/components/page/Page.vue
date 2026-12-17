<script setup lang="ts">
defineProps<{ title: string; description?: string }>()

const chips = [
  '[&_[data-slot=button]]:rounded-full [&_[data-slot=button]]:border-transparent [&_[data-slot=button]]:bg-card [&_[data-slot=button]]:shadow-card',
  '[&_[data-slot=combobox-anchor]]:rounded-full [&_[data-slot=combobox-anchor]]:border-transparent [&_[data-slot=combobox-anchor]]:bg-card [&_[data-slot=combobox-anchor]]:shadow-card',
  '[&_[data-slot=dropdown-menu-trigger]]:rounded-full [&_[data-slot=dropdown-menu-trigger]]:border-transparent [&_[data-slot=dropdown-menu-trigger]]:bg-card [&_[data-slot=dropdown-menu-trigger]]:shadow-card',
  '[&_[data-slot=input-group]]:rounded-full [&_[data-slot=input-group]]:border-transparent [&_[data-slot=input-group]]:bg-card [&_[data-slot=input-group]]:shadow-card',
]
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
      <div v-if="$slots.filters" class="flex flex-wrap items-center gap-2" :class="chips">
        <slot name="filters" />
      </div>
      <slot />
    </div>
  </div>
</template>
