import type { Messages } from '@skillroute/i18n'
import { datetimeFormats, messages, numberFormats } from '@skillroute/i18n'
import { createClient, invalid, reason } from '@skillroute/queries'
import { MutationCache, VueQueryPlugin } from '@tanstack/vue-query'
import { RouterProvider } from '@tanstack/vue-router'
import { createApp } from 'vue'
import { createI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { router } from './router'
import './styles.css'

declare module 'vue-i18n' {
  export interface DefineLocaleMessage extends Messages {}
}

const i18n = createI18n({ legacy: false, locale: 'zh-CN', fallbackLocale: 'zh-CN', messages, numberFormats, datetimeFormats })

const queryClient = createClient({
  mutationCache: new MutationCache({
    onError: (error) => {
      if (Object.keys(invalid(error)).length) return
      toast.error(reason(error) || i18n.global.t('ui.failed'))
    },
  }),
})

createApp(RouterProvider, { router })
  .use(i18n)
  .use(VueQueryPlugin, { queryClient })
  .mount('#app')
