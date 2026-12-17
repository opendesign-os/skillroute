<script setup lang="ts">
defineProps<{ title: string, detail?: string }>()
</script>

<template>
  <section class="flex flex-col gap-4">
    <div class="flex items-start justify-between gap-4">
      <div class="flex flex-col gap-1">
        <h2 class="text-sm font-semibold">
          {{ title }}
        </h2>
        <p v-if="detail" class="text-xs text-muted-foreground">
          {{ detail }}
        </p>
      </div>
      <slot name="action" />
    </div>
    <slot />
  </section>
</template>
