<script setup lang="ts">
const chips = [
  '[&_[data-slot=button]]:rounded-full [&_[data-slot=button]]:border-transparent [&_[data-slot=button]]:bg-card [&_[data-slot=button]]:shadow-card',
  '[&_[data-slot=combobox-anchor]]:rounded-full [&_[data-slot=combobox-anchor]]:border-transparent [&_[data-slot=combobox-anchor]]:bg-card [&_[data-slot=combobox-anchor]]:shadow-card',
  '[&_[data-slot=dropdown-menu-trigger]]:rounded-full [&_[data-slot=dropdown-menu-trigger]]:border-transparent [&_[data-slot=dropdown-menu-trigger]]:bg-card [&_[data-slot=dropdown-menu-trigger]]:shadow-card',
  '[&_[data-slot=input-group]]:rounded-full [&_[data-slot=input-group]]:border-transparent [&_[data-slot=input-group]]:bg-card [&_[data-slot=input-group]]:shadow-card',
]
</script>

<template>
  <div class="flex flex-wrap items-center gap-2" :class="chips">
    <slot />
  </div>
</template>
