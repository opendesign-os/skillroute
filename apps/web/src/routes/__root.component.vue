<script setup lang="ts">
import { useLanguage, useTheme } from '@skillroute/composables'
import { Toaster } from '@skillroute/shadcn/components/sonner'
import { Outlet } from '@tanstack/vue-router'
import { TanStackRouterDevtools } from '@tanstack/vue-router-devtools'

useLanguage()
useTheme()
</script>

<template>
  <Outlet />
  <Toaster />
  <TanStackRouterDevtools position="bottom-right" />
</template>
