<script setup lang="ts">
import { useLanguage, useTheme } from '@skillroute/composables'
import { Toaster } from '@skillroute/shadcn'
import { Outlet } from '@tanstack/vue-router'
import { TanStackRouterDevtools } from '@tanstack/vue-router-devtools'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()

useLanguage()
useTheme()
</script>

<template>
  <Outlet />
  <Toaster :container-aria-label="t('ui.notifications')" />
  <TanStackRouterDevtools position="bottom-right" />
</template>
