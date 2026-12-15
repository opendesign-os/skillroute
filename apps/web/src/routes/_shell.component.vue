<script setup lang="ts">
import { ShieldOff } from '@lucide/vue'
import { Notice } from '@skillroute/components'
import { Button } from '@skillroute/shadcn/components/button'
import { SidebarProvider } from '@skillroute/shadcn/components/sidebar'
import { Link, Outlet, useMatches } from '@tanstack/vue-router'
import { useTitle } from '@vueuse/core'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useViewer } from '../composables'
import { Navigation, Palette, Rail, Topbar, usePage } from './_shell/-components'

const { t } = useI18n()
const page = usePage()
const matches = useMatches()
const palette = ref(false)

const { permits, ready } = useViewer()
const role = computed(() => matches.value.map((match) => match.staticData.role).filter(Boolean).at(-1))
const permitted = computed(() => !ready.value || permits(role.value))

useTitle(computed(() => (page.value ? `${t(`shell.pages.${page.value}`)} · ${t('app.name')}` : t('app.name'))))
</script>

<template>
  <SidebarProvider class="relative h-svh overflow-hidden bg-muted">
    <a href="#main" class="sr-only z-50 rounded-md bg-card px-3 py-2 text-sm shadow-card focus:not-sr-only focus:absolute focus:top-3 focus:left-3 focus:ring-2 focus:ring-ring/50">{{ t('shell.skip') }}</a>
    <Rail @command="palette = true" />
    <div class="my-2 mr-2 flex min-w-0 flex-1 overflow-hidden rounded-2xl border bg-card shadow-xs">
      <Navigation @command="palette = true" />
      <div class="flex min-w-0 flex-1 flex-col">
        <Topbar @search="palette = true" />
        <main id="main" tabindex="-1" class="relative min-h-0 flex-1 overflow-y-auto bg-canvas outline-none" data-scroll-restoration-id="main">
          <Outlet v-if="permitted" />
          <Notice v-else :icon="ShieldOff" :title="t('forbidden.title')" :description="t('forbidden.detail')" class="m-6">
            <Button variant="outline" size="sm" as-child>
              <Link to="/">
                {{ t('missing.back') }}
              </Link>
            </Button>
          </Notice>
        </main>
      </div>
    </div>
    <Palette v-model:open="palette" />
  </SidebarProvider>
</template>
