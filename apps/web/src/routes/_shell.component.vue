<script setup lang="ts">
import { ShieldOff } from '@lucide/vue'
import { Notice } from '@skillroute/components'
import { Button, SidebarProvider } from '@skillroute/shadcn'
import { Outlet } from '@tanstack/vue-router'
import { useTitle } from '@vueuse/core'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Apply } from '../components'
import { useMe } from '../composables'
import { Banner, gates, Navigation, Palette, Rail, Topbar, useCrumbs, usePage } from './_shell/-components'

const { t } = useI18n()
const crumbs = useCrumbs()
const page = usePage()
const access = useMe()
const palette = ref(false)
const applying = ref(false)

const allowed = computed(() => !access.me.value || !page.value || (gates[page.value] ?? (() => true))(access))

useTitle(computed(() => [crumbs.value.at(-1)?.label, t('app.name')].filter(Boolean).join(' · ')))
</script>

<template>
  <SidebarProvider class="relative h-svh overflow-hidden bg-muted">
    <a href="#main" class="sr-only z-50 rounded-md bg-card px-3 py-2 text-sm shadow-card focus:not-sr-only focus:absolute focus:top-3 focus:left-3 focus:ring-2 focus:ring-ring/50">{{ t('shell.skip') }}</a>
    <Rail />
    <div class="my-2 mr-2 flex min-w-0 flex-1 overflow-hidden rounded-2xl border bg-card shadow-xs">
      <Navigation @command="palette = true" />
      <div class="flex min-w-0 flex-1 flex-col">
        <Topbar @search="palette = true" />
        <Banner />
        <main id="main" tabindex="-1" class="relative min-h-0 flex-1 overflow-y-auto bg-canvas outline-none" data-scroll-restoration-id="main">
          <Outlet v-if="allowed" />
          <Notice v-else :icon="ShieldOff" :title="t('shell.forbidden.title')" :description="t('shell.forbidden.description')" class="m-6">
            <Button variant="outline" size="sm" @click="applying = true">
              {{ t('apply.title') }}
            </Button>
          </Notice>
        </main>
      </div>
    </div>
    <Palette v-model:open="palette" />
    <Apply v-model:open="applying" />
  </SidebarProvider>
</template>
