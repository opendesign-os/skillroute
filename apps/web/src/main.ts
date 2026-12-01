import type { Messages } from '@skillroute/i18n'
import type { Area, Screen } from './viewer'
import { datetimeFormats, messages, numberFormats } from '@skillroute/i18n'
import { ApiError, createClient } from '@skillroute/queries'
import { MutationCache, VueQueryPlugin } from '@tanstack/vue-query'
import { createRouter, RouterProvider } from '@tanstack/vue-router'
import { createApp } from 'vue'
import { createI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { routeTree } from './routeTree.gen'
import './styles.css'

const router = createRouter({
  routeTree,
  defaultPreload: 'intent',
  scrollRestoration: true,
})

declare module '@tanstack/vue-router' {
  interface Register {
    router: typeof router
  }

  interface StaticDataRouteOption {
    area?: Area
    page?: Screen
  }
}

declare module 'vue-i18n' {
  export interface DefineLocaleMessage extends Messages {}
}

const i18n = createI18n({ legacy: false, locale: 'zh-CN', fallbackLocale: 'zh-CN', messages, numberFormats, datetimeFormats })

const queryClient = createClient({
  mutationCache: new MutationCache({
    onError: (error) => {
      if (error instanceof ApiError && error.errors.some((item) => item.location)) return
      toast.error(error.message || i18n.global.t('ui.failed'))
    },
  }),
})

createApp(RouterProvider, { router })
  .use(i18n)
  .use(VueQueryPlugin, { queryClient })
  .mount('#app')
