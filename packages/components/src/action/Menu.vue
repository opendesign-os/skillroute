<script setup lang="ts">
import type { Component } from 'vue'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@skillroute/shadcn/components/dropdown-menu'

defineProps<{ items: Array<{ label: string; icon?: Component; destructive?: boolean; select: () => void }> }>()
</script>

<template>
  <DropdownMenu>
    <DropdownMenuTrigger as-child>
      <slot />
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end" class="min-w-44">
      <DropdownMenuItem v-for="item in items" :key="item.label" :variant="item.destructive ? 'destructive' : 'default'" @select="item.select">
        <component :is="item.icon" v-if="item.icon" />
        {{ item.label }}
      </DropdownMenuItem>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
