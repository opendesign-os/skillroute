<script setup lang="ts">
import { ShieldOff } from '@lucide/vue'
import { Button } from '@skillroute/shadcn/components/button'
import { SidebarProvider } from '@skillroute/shadcn/components/sidebar'
import { Link, Outlet } from '@tanstack/vue-router'
import { useTitle } from '@vueuse/core'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Notice from '../components/Notice.vue'
import { allowed } from '../viewer'
import Navigation from './_shell/-components/Navigation.vue'
import Palette from './_shell/-components/Palette.vue'
import Rail from './_shell/-components/Rail.vue'
import Topbar from './_shell/-components/Topbar.vue'
import { usePage } from './_shell/-components/menu'

const { t } = useI18n()
const page = usePage()
const palette = ref(false)

const permitted = computed(() => !page.value || allowed(page.value))

useTitle(computed(() => (page.value ? `${t(`shell.pages.${page.value}`)} · ${t('app.name')}` : t('app.name'))))
</script>

<template>
  <SidebarProvider class="h-svh bg-background">
    <Rail @command="palette = true" />
    <div class="my-2 mr-2 flex min-w-0 flex-1 overflow-hidden rounded-2xl border bg-card shadow-xs">
      <Navigation @command="palette = true" />
      <div class="flex min-w-0 flex-1 flex-col">
        <Topbar @search="palette = true" />
        <main class="min-h-0 flex-1 overflow-y-auto" data-scroll-restoration-id="main">
          <Outlet v-if="permitted" />
          <Notice v-else :icon="ShieldOff" :title="t('forbidden.title')" :detail="t('forbidden.detail')" class="m-6">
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
